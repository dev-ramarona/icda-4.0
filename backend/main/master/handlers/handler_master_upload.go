package handlerMaster

// ============================================================
// Upload CSV master (tabel dengan Upload: true, mis. Charter & Join Flight)
// dan sinkron Join Flight ke data penumpang.
//
//   GET  /master/template/:sub          -> CSV kosong berisi header kolom
//   POST /master/upload/:sub?save=0|1   -> multipart "file"
//        save=0: preview (baris baru / diubah / sama / ditolak)
//        save=1: simpan. Hanya jalan kalau tidak ada baris ditolak.
// Butuh permit CREATE dan UPDATE tabel itu (upload bisa menambah dan
// menimpa). Baris dicocokkan lewat prmkey (key tabel).
// ============================================================

import (
	modelMaster "backend/main/master/models"
	handlerPublic "backend/public/handlers"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	modelUser "backend/main/user/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	uploadBytes  = 5 << 20 // batas file CSV
	uploadRows   = 5000    // batas baris per file
	uploadErrors = 200     // baris ditolak yang dikirim balik
)

// ------------------------------------------------------------
// Sinkron Join Flight -> psglst_psgdtl & psglst_psgsmr
// ------------------------------------------------------------

// syncJoin mengisi flnbjn di data penumpang flight + departure + tanggal
// itu, sama dengan upload Join Flight web lama. Tanggal yang belum
// diproses tidak berubah apa-apa; proses psglst nanti membaca apndix_fljoin.
func syncJoin(ctx context.Context, _ bson.M, doc bson.M) (int64, error) {
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	set := bson.M{"$set": bson.M{"flnbjn": str(doc["flnbjn"])}}
	res, err := db.Collection("psglst_psgdtl").UpdateMany(ctx, bson.M{
		"airlfl": str(doc["airlfl"]), "flnbfl": str(doc["flnbfl"]),
		"depart": str(doc["depart"]), "datefl": doc["datefl"],
	}, set)
	if err != nil {
		return 0, fmt.Errorf("psgdtl: %w", err)
	}
	if _, err := db.Collection("psglst_psgsmr").UpdateMany(ctx, bson.M{"prmkey": str(doc["prmkey"])}, set); err != nil {
		return res.ModifiedCount, fmt.Errorf("psgsmr: %w", err)
	}
	return res.ModifiedCount, nil
}

// EnsureIndexes: psglst_psgsmr belum punya index prmkey (hanya _id), padahal
// sinkron Join Flight mencari per prmkey. Hanya menambah index, struktur data
// tidak berubah dan web lama tidak terpengaruh. Dibangun di belakang.
func EnsureIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	// Sudah ada = tidak dibuat ulang (CreateOne idempoten untuk key yang sama)
	indexes := []struct {
		col  string
		keys bson.D
		why  string
	}{
		{"psglst_psgsmr", bson.D{{Key: "prmkey", Value: 1}}, "sync join/charter"},
		// Format Revenue Error + jumlah per format: slsrpt + tanggal
		// (pasangan mnfest_1_datefl_1 untuk Manifest sudah ada)
		{"psglst_psgdtl", bson.D{{Key: "slsrpt", Value: 1}, {Key: "datefl", Value: 1}}, "revenue error list"},
		// Upload perbaikan revenue: median fare/tax per airline + rute, 90 hari
		{"psglst_psgdtl", bson.D{{Key: "airlfl", Value: 1}, {Key: "routfl", Value: 1}, {Key: "datefl", Value: 1}}, "fix upload route median"},
		// Upload perbaikan manifest: tiket/coupon dipakai penumpang lain
		{"psglst_psgdtl", bson.D{{Key: "tktnvc", Value: 1}, {Key: "cpnbvc", Value: 1}}, "fix upload duplicate ticket"},
		// Error log: dulu hanya _id, padahal proses upsert per prmkey dan
		// halaman Process menyaring status + tanggal
		{"psglst_logerr", bson.D{{Key: "prmkey", Value: 1}}, "error log upsert"},
		{"psglst_logerr", bson.D{{Key: "erstat", Value: 1}, {Key: "datefl", Value: -1}, {Key: "timeup", Value: -1}}, "pending errors list"},
		// Cek ulang Block Time: flight satu rute pada satu tanggal
		{"psglst_psgsmr", bson.D{{Key: "datefl", Value: 1}, {Key: "routfl", Value: 1}}, "block time recheck"},
		{"apndix_fljoin", bson.D{{Key: "datefl", Value: -1}}, "join data per date (revenue ready)"},
	}
	for _, ix := range indexes {
		start := time.Now()
		if _, err := db.Collection(ix.col).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: ix.keys}); err != nil {
			log.Printf("index %s %v (%s) gagal dibuat: %v", ix.col, ix.keys, ix.why, err)
			continue
		}
		if d := time.Since(start); d > time.Second {
			log.Printf("index %s %v (%s) dibuat dalam %v", ix.col, ix.keys, ix.why, d.Round(time.Second))
		}
	}
}

// ------------------------------------------------------------
// Template & upload
// ------------------------------------------------------------

// uploadFields: kolom yang dibaca dari CSV = field key + field edit
func uploadFields(t modelMaster.Table) []modelMaster.Field {
	out := []modelMaster.Field{}
	for _, f := range t.Fields {
		if !f.Virtual && (f.IsKey || f.Edit) {
			out = append(out, f)
		}
	}
	return out
}

// uploadTable: tabel yang boleh di-upload user ini (permit CREATE dicek
// middleware, UPDATE di sini). false = respons error sudah ditulis.
func uploadTable(c *gin.Context) (modelMaster.Table, *modelUser.UserJWT, bool) {
	t, ok := tableOf(c.Param("sub"))
	if !ok || !t.Upload || t.ReadOnly {
		c.JSON(http.StatusNotFound, gin.H{"error": "this table has no CSV upload"})
		return t, nil, false
	}
	claims, ok := handlerPublic.GetClaims(c)
	if !ok || !hasPermit(claims.PermitKey, permitUpdate(t.Sub)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "upload needs both create and update access for " + t.Title})
		return t, nil, false
	}
	return t, claims, true
}

// GET /master/template/:sub : header CSV + satu baris contoh dari hint
func Template(c *gin.Context) {
	t, _, ok := uploadTable(c)
	if !ok {
		return
	}
	fields := uploadFields(t)
	head, example := make([]string, len(fields)), make([]string, len(fields))
	for i, f := range fields {
		head[i] = f.Label
		example[i] = strings.TrimPrefix(f.Hint, "e.g ")
		if f.Type == modelMaster.TypeDate {
			example[i] = time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		}
	}
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // BOM supaya Excel membaca UTF-8
	w := csv.NewWriter(&buf)
	_ = w.Write(head)
	_ = w.Write(example)
	w.Flush()
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="master-%s-template.csv"`, strings.ToLower(t.Sub)))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

// Isi file CSV: BOM dibuang, Latin-1 diubah ke UTF-8, pemisah , atau ;
func readUploadCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(data) {
		runes := make([]rune, len(data))
		for i, b := range data {
			runes[i] = rune(b)
		}
		data = []byte(string(runes))
	}
	first := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		first = data[:i]
	}
	r := csv.NewReader(bytes.NewReader(data))
	if bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")) {
		r.Comma = ';'
	}
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}

type uploadReject struct {
	Line   int    `json:"line"`
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

type uploadChange struct {
	Line   int               `json:"line"`
	Key    string            `json:"key"`
	Action string            `json:"action"` // new | update
	Values map[string]string `json:"values"` // kolom yang berubah: nilai baru
}

type uploadResult struct {
	Rows     int            `json:"rows"`
	New      int            `json:"new"`
	Update   int            `json:"update"`
	Same     int            `json:"same"`
	Rejected int            `json:"rejected"`
	Errors   []uploadReject `json:"errors"`
	Changes  []uploadChange `json:"changes"` // contoh perubahan (maks uploadErrors)
	Saved    bool           `json:"saved"`
	Synced   int64          `json:"synced"` // baris data penumpang yang ikut berubah
	Note     string         `json:"note,omitempty"`
	// Urutan hari/bulan yang dipakai untuk tanggal seperti 05/12/2026
	// (dmy / mdy, kosong = file tidak berisi tanggal seperti itu)
	DateOrder string `json:"date_order"`
}

// POST /master/upload/:sub?save=0|1
func Upload(c *gin.Context) {
	t, claims, ok := uploadTable(c)
	if !ok {
		return
	}
	save := c.Query("save") == "1"
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, uploadBytes+1<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "choose a CSV file (up to 5 MB)"})
		return
	}
	if fh.Size > uploadBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is larger than 5 MB"})
		return
	}
	handlerPublic.SetLogTarget(c, t.Sub+":"+fh.Filename)
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, uploadBytes+1))
	f.Close()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	records, err := readUploadCSV(data)
	if err != nil || len(records) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is not a CSV with data rows. Use the template"})
		return
	}
	if len(records)-1 > uploadRows {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("up to %d rows per file", uploadRows)})
		return
	}

	// Header dicocokkan lewat label (template) atau key field
	fields := uploadFields(t)
	col := map[string]int{}
	for i, h := range records[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	idx := map[string]int{}
	missing := []string{}
	for _, fd := range fields {
		i, ok := col[strings.ToLower(fd.Label)]
		if !ok {
			i, ok = col[fd.Key]
		}
		if !ok {
			if fd.IsKey || fd.Required {
				missing = append(missing, fd.Label)
			}
			continue
		}
		idx[fd.Key] = i
	}
	if len(missing) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "column not found: " + strings.Join(missing, ", ") + ". Use the template"})
		return
	}

	// Urutan hari/bulan: pilihan user, atau dilihat dari isi file
	order := strings.ToLower(c.DefaultQuery("date_order", orderAuto))
	if order != orderDMY && order != orderMDY {
		order = orderAuto
	}
	if order == orderAuto {
		var hints = map[string]bool{}
		ambiguous := false
		for _, rec := range records[1:] {
			for _, fd := range fields {
				j, ok := idx[fd.Key]
				if fd.Type != modelMaster.TypeDate || !ok || j >= len(rec) {
					continue
				}
				if h := dateOrderHint(rec[j]); h != "" {
					hints[h] = true
				} else if needsOrder(rec[j]) {
					ambiguous = true
				}
			}
		}
		switch {
		case hints[orderDMY] && hints[orderMDY]:
			c.JSON(http.StatusBadRequest, gin.H{"need_order": true,
				"error": "the dates in this file mix day/month and month/day order. Use one format, e.g. 2026-12-13"})
			return
		case hints[orderDMY]:
			order = orderDMY
		case hints[orderMDY]:
			order = orderMDY
		case ambiguous:
			c.JSON(http.StatusBadRequest, gin.H{"need_order": true,
				"error": "dates like 05/12/2026 can be 5 Dec or 12 May. Choose the date order of this file and preview again"})
			return
		default:
			order = ""
		}
	}

	out := uploadResult{Errors: []uploadReject{}, Changes: []uploadChange{}, Note: t.SyncNote, DateOrder: order}
	reject := func(line int, key, reason string) {
		out.Rejected++
		if len(out.Errors) < uploadErrors {
			out.Errors = append(out.Errors, uploadReject{Line: line, Key: key, Reason: reason})
		}
	}

	// Parse tiap baris dengan aturan yang sama seperti form
	type upRow struct {
		line int
		doc  bson.M
		key  string
	}
	rows := []upRow{}
	seen := map[string]int{}
	for i, rec := range records[1:] {
		line := i + 2
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue
		}
		out.Rows++
		doc := bson.M{}
		bad := ""
		for _, fd := range fields {
			raw := ""
			if j, ok := idx[fd.Key]; ok && j < len(rec) {
				raw = rec[j]
			}
			if fd.Type == modelMaster.TypeDate && strings.TrimSpace(raw) != "" {
				d, err := uploadDate(raw, order)
				if err != nil {
					bad = fmt.Sprintf("%s %q: %v (use e.g 2026-12-13)", fd.Label, strings.TrimSpace(raw), err)
					break
				}
				doc[fd.Key] = d
				continue
			}
			v, err := parseValue(fd, raw)
			if err != nil {
				bad = err.Error()
				break
			}
			doc[fd.Key] = v
		}
		key := ""
		if bad == "" {
			stamp(t, doc, claims.Username, true)
			key = str(doc["prmkey"])
		}
		switch {
		case bad != "":
			reject(line, strings.Join(rec, " "), bad)
		case seen[key] > 0:
			reject(line, key, fmt.Sprintf("same key as line %d", seen[key]))
		default:
			seen[key] = line
			rows = append(rows, upRow{line: line, doc: doc, key: key})
		}
	}

	// Data yang sudah ada (per prmkey)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	exist := map[string]bson.M{}
	if len(rows) > 0 {
		keys := make([]string, 0, len(rows))
		for _, r := range rows {
			keys = append(keys, r.key)
		}
		cur, err := collection(t).Find(ctx, bson.M{"prmkey": bson.M{"$in": keys}})
		if err != nil {
			log.Printf("upload master %s gagal baca: %v", t.Sub, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read existing data"})
			return
		}
		var olds []bson.M
		if err := cur.All(ctx, &olds); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read existing data"})
			return
		}
		for _, o := range olds {
			exist[str(o["prmkey"])] = o
		}
	}

	// Tentukan aksi tiap baris
	plans := []uploadPlan{} // id nil = baris baru
	// Baris yang sama tetap disinkron ulang saat simpan: upload ulang file
	// yang sama memperbaiki sinkron yang sempat terhenti
	sameDocs := []bson.M{}
	show := func(line int, key, action string, vals bson.M) {
		if len(out.Changes) >= uploadErrors {
			return
		}
		m := map[string]string{}
		for _, fd := range fields {
			if v, ok := vals[fd.Key]; ok {
				if fd.Type == modelMaster.TypeDate {
					m[fd.Label] = fmtDate(v)
				} else {
					m[fd.Label] = fmt.Sprint(v)
				}
			}
		}
		out.Changes = append(out.Changes, uploadChange{Line: line, Key: key, Action: action, Values: m})
	}
	for _, r := range rows {
		old, ok := exist[r.key]
		if !ok {
			out.New++
			doc := r.doc
			if t.History != nil {
				doc["hstory"] = ""
			}
			plans = append(plans, uploadPlan{doc: doc})
			show(r.line, r.key, "new", doc)
			continue
		}
		// Key sama (prmkey dari key), jadi hanya field edit yang dibandingkan
		set, merged, _ := changeSet(t, old, r.doc, claims.Username, false)
		if len(set) == 0 {
			out.Same++
			sameDocs = append(sameDocs, old)
			continue
		}
		out.Update++
		plans = append(plans, uploadPlan{id: old["_id"], set: set, doc: merged})
		show(r.line, r.key, "update", set)
	}

	if !save {
		c.JSON(http.StatusOK, out)
		return
	}
	if out.Rejected > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%d rows are rejected. Fix them in the file and upload again", out.Rejected), "result": out})
		return
	}
	if len(plans) > 0 {
		if !saveAll(c, t, plans2models(plans), &out) {
			return
		}
	}
	out.Saved = true

	if t.AfterSave != nil {
		docs := sameDocs
		for _, p := range plans {
			docs = append(docs, p.doc)
		}
		for _, d := range docs {
			n, err := t.AfterSave(ctx, nil, d) // upload tidak mengubah key
			out.Synced += n
			if err != nil {
				log.Printf("sinkron master %s %v gagal: %v", t.Sub, d["prmkey"], err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":  "data saved, but updating the passenger data stopped. Upload the same file again",
					"result": out,
				})
				return
			}
		}
	}
	c.JSON(http.StatusOK, out)
}

// ---- dipisah supaya Upload tetap terbaca ----
type uploadPlan struct {
	id  any
	set bson.M
	doc bson.M
}

func plans2models(plans []uploadPlan) []mongo.WriteModel {
	models := make([]mongo.WriteModel, 0, len(plans))
	for _, p := range plans {
		if p.id == nil {
			models = append(models, mongo.NewInsertOneModel().SetDocument(p.doc))
		} else {
			models = append(models, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"_id": p.id}).SetUpdate(bson.M{"$set": p.set}))
		}
	}
	return models
}

// saveAll menulis semua perubahan sekaligus + catatan activity log
func saveAll(c *gin.Context, t modelMaster.Table, models []mongo.WriteModel, out *uploadResult) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if _, err := collection(t).BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
		log.Printf("upload master %s gagal simpan: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save. Nothing or only part was saved, upload the same file again"})
		return false
	}
	handlerPublic.SetLogChanges(c, []modelUser.UserLogChange{
		{Field: "rows", New: fmt.Sprintf("%d new, %d updated, %d unchanged", out.New, out.Update, out.Same)},
	})
	return true
}
