package handlerMaster

// ============================================================
// Master data: baca & tulis langsung ke collection apndix_* lama.
// Permit per sub:
//   PMT:MASTER:<SUB>:DATA:VIEW
//   PMT:MASTER:<SUB>:DATA:CREATE
//   PMT:MASTER:<SUB>:DATA:UPDATE
//   PMT:MASTER:<SUB>:DATA:DOWNLOAD
// ============================================================

import (
	modelMaster "backend/main/master/models"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const maxLimit = 100

// Permit key per sub
func permitView(sub string) string     { return modelUser.PermitKey("MASTER", sub, "DATA", "VIEW") }
func permitCreate(sub string) string   { return modelUser.PermitKey("MASTER", sub, "DATA", "CREATE") }
func permitUpdate(sub string) string   { return modelUser.PermitKey("MASTER", sub, "DATA", "UPDATE") }
func permitDownload(sub string) string { return modelUser.PermitKey("MASTER", sub, "DATA", "DOWNLOAD") }

func hasPermit(keys []string, key string) bool {
	return slices.Contains(keys, "SUPER") || slices.Contains(keys, key)
}

// today = tanggal hari ini dalam format YYMMDD (int32), sama seperti data lama
func today() int32 {
	t := time.Now()
	return int32((t.Year()%100)*10000 + int(t.Month())*100 + t.Day())
}

func collection(t modelMaster.Table) *mongo.Collection {
	return handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(t.Collection)
}

// ---------------------------------------------------------------
// GET /master/tables : tabel yang boleh dilihat user + hak create/update
// ---------------------------------------------------------------
func Tables(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	list := []modelMaster.TableMeta{}
	for _, t := range tables {
		if !hasPermit(claims.PermitKey, permitView(t.Sub)) {
			continue
		}
		meta := modelMaster.TableMeta{
			Table:     t,
			CanCreate: !t.ReadOnly && hasPermit(claims.PermitKey, permitCreate(t.Sub)),
			CanUpdate: !t.ReadOnly && hasPermit(claims.PermitKey, permitUpdate(t.Sub)),

			CanDownload: hasPermit(claims.PermitKey, permitDownload(t.Sub)),
		}
		meta.CanUpload = t.Upload && meta.CanCreate && meta.CanUpdate
		meta.CanDelete = t.Delete && meta.CanUpdate
		// Salin fields supaya isi Options tidak mengubah definisi global
		meta.Fields = slices.Clone(t.Fields)
		for i, f := range meta.Fields {
			if f.OptionsFrom && (meta.CanCreate || meta.CanUpdate) {
				meta.Fields[i].Options = distinctOf(t, f.Key)
			}
		}
		list = append(list, meta)
	}
	if len(list) == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "tidak punya akses master data"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tables": list})
}

func distinctOf(t modelMaster.Table, field string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var values []string
	res := collection(t).Distinct(ctx, field, bson.M{field: bson.M{"$type": "string", "$ne": ""}})
	if err := res.Decode(&values); err != nil {
		log.Printf("distinct %s.%s gagal: %v", t.Collection, field, err)
		return nil
	}
	slices.Sort(values)
	return values
}

// ---------------------------------------------------------------
// GET /master/data/:sub?search=&date_start=&date_end=&page=&limit=
// ---------------------------------------------------------------
func Data(c *gin.Context) {
	t, find, ok := dataQuery(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	limit = min(max(limit, 1), maxLimit)

	project := bson.D{{Key: "_id", Value: 0}, {Key: "id", Value: bson.M{"$toString": "$_id"}}}
	for _, f := range t.Fields {
		if !f.Virtual {
			project = append(project, bson.E{Key: f.Key, Value: 1})
		}
	}
	pipeline := mongo.Pipeline{{{Key: "$match", Value: find}}}
	sort := dataSort(t)
	if t.Blank != "" {
		// Baris yang perlu dilengkapi (field Blank kosong) paling atas
		pipeline = append(pipeline, bson.D{{Key: "$addFields", Value: bson.M{"_blank": bson.M{"$cond": bson.A{
			bson.M{"$in": bson.A{bson.M{"$ifNull": bson.A{"$" + t.Blank, ""}}, bson.A{"", 0}}}, 0, 1}}}}})
		sort = append(bson.D{{Key: "_blank", Value: 1}}, sort...)
	}
	pipeline = append(pipeline, bson.D{{Key: "$sort", Value: sort}})
	after := mongo.Pipeline{{{Key: "$project", Value: project}}}
	res, err := handlerPublic.GetPagedataThen[bson.M](t.Collection, pipeline, after, page, limit)
	if err != nil && !errors.Is(err, handlerPublic.ErrNotFound) {
		log.Printf("master %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data"})
		return
	}
	out := gin.H{"sub": t.Sub, "data": res.Data, "total": res.Total}
	if t.Blank != "" {
		// Jumlah semua baris kosong (tanpa filter search), untuk chip di atas tabel
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		if n, err := collection(t).CountDocuments(ctx, bson.M{t.Blank: blankValues()}); err == nil {
			out["blank"] = n
		}
	}
	c.JSON(http.StatusOK, out)
}

// Nilai field Blank yang berarti belum diisi (null juga cocok untuk field yang tidak ada)
func blankValues() bson.M { return bson.M{"$in": bson.A{"", nil, 0}} }

func dataSort(t modelMaster.Table) bson.D {
	return append(slices.Clone(t.Sort), bson.E{Key: "_id", Value: 1})
}

// ---------------------------------------------------------------
// GET /master/download/:sub?search=&date_start=&date_end=
// Semua baris (filter sama dengan tabel) sebagai CSV, termasuk riwayat.
// ---------------------------------------------------------------
func Download(c *gin.Context) {
	t, find, ok := dataQuery(c)
	if !ok {
		return
	}
	cols := []handlerPublic.CSVColumn{}
	project := bson.M{"_id": 0}
	for _, f := range t.Fields {
		if f.Virtual {
			continue
		}
		cols = append(cols, handlerPublic.CSVColumn{Key: f.Key, Label: f.Label, Kind: masterCSVKind(f)})
		project[f.Key] = 1
	}
	if _, shown := project["hstory"]; t.History != nil && !shown {
		cols = append(cols, handlerPublic.CSVColumn{Key: "hstory", Label: "History", Kind: handlerPublic.CSVText})
		project["hstory"] = 1
	}
	handlerPublic.StreamCSV(c, "master-"+t.Sub, cols, t.Collection, mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$sort", Value: dataSort(t)}},
		{{Key: "$project", Value: project}},
	}, nil)
}

func masterCSVKind(f modelMaster.Field) string {
	switch {
	case f.Kind == "yymmdd" || f.Type == modelMaster.TypeDate:
		return handlerPublic.CSVDate
	case f.Kind == "yymmddhhmm":
		return handlerPublic.CSVDateTime
	case f.Kind == "money":
		return handlerPublic.CSVMoney
	case f.Type == modelMaster.TypeString:
		return handlerPublic.CSVText
	}
	return handlerPublic.CSVNumber
}

// dataQuery: tabel + filter (search & rentang tanggal) untuk tabel dan download.
// Return false kalau response error sudah ditulis.
func dataQuery(c *gin.Context) (modelMaster.Table, bson.M, bool) {
	t, ok := tableOf(c.Param("sub"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "tabel master tidak ditemukan"})
		return t, nil, false
	}
	find := bson.M{}
	if search := strings.TrimSpace(c.Query("search")); search != "" && len(t.Search) > 0 {
		re := handlerPublic.SearchRegex(search)
		or := bson.A{}
		for _, f := range t.Search {
			or = append(or, bson.M{f: re})
		}
		find["$or"] = or
	}
	// eq_<field> = nilai persis field key (link dari Pending errors ke satu baris)
	for _, f := range t.Fields {
		if v := strings.TrimSpace(c.Query("eq_" + f.Key)); f.IsKey && f.Type == modelMaster.TypeString && v != "" {
			find[f.Key] = v
		}
	}
	// blank=1 = hanya baris yang perlu dilengkapi
	if t.Blank != "" && c.Query("blank") == "1" {
		find[t.Blank] = blankValues()
	}
	if t.DateField != "" {
		rng := bson.M{}
		if v := c.Query("date_start"); v != "" {
			d, err := parseDate(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "date_start tidak valid"})
				return t, nil, false
			}
			rng["$gte"] = d
		}
		if v := c.Query("date_end"); v != "" {
			d, err := parseDate(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "date_end tidak valid"})
				return t, nil, false
			}
			rng["$lte"] = d
		}
		if len(rng) > 0 {
			find[t.DateField] = rng
		}
	}
	return t, find, true
}

// ---------------------------------------------------------------
// POST /master/create/:sub
// ---------------------------------------------------------------
func Create(c *gin.Context) {
	t, body, claims, ok := readBody(c)
	if !ok {
		return
	}
	doc := bson.M{}
	for _, f := range t.Fields {
		if !f.IsKey && !f.Edit && !f.Virtual {
			continue
		}
		v, err := parseValue(f, body.Values[f.Key])
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		doc[f.Key] = v
	}
	stamp(t, doc, claims.Username, true)
	for _, f := range t.Fields {
		if f.Virtual {
			delete(doc, f.Key)
		}
	}
	if t.History != nil {
		doc["hstory"] = ""
	}

	if taken, err := keyTaken(t, doc, nil); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal cek data"})
		return
	} else if taken {
		c.JSON(http.StatusConflict, gin.H{"error": "data dengan key yang sama sudah ada"})
		return
	}

	handlerPublic.SetLogTarget(c, str(doc["prmkey"]))
	handlerPublic.SetLogChanges(c, handlerPublic.LogDiff(nil, doc, "hstory"))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := collection(t).InsertOne(ctx, doc); err != nil {
		log.Printf("create master %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan data"})
		return
	}
	afterSave(c, t, nil, doc, "data dibuat")
}

// ---------------------------------------------------------------
// PATCH /master/update/:sub  (body: id + values)
// Record diubah di tempat. Kalau tabel punya history, nilai lama
// ditambahkan ke hstory dan datend diisi hari ini (cara ICDA lama).
// ---------------------------------------------------------------
func Update(c *gin.Context) {
	t, body, claims, ok := readBody(c)
	if !ok {
		return
	}
	id, err := bson.ObjectIDFromHex(body.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var old bson.M
	if err := collection(t).FindOne(ctx, bson.M{"_id": id}).Decode(&old); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data"})
		return
	}

	// Hanya field edit (dan key kalau tabel mengizinkan) yang diambil dari body
	values := bson.M{}
	for _, f := range t.Fields {
		if f.Virtual || !(f.Edit || (f.IsKey && t.KeyEdit)) {
			continue
		}
		v, err := parseValue(f, body.Values[f.Key])
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		values[f.Key] = v
	}
	set, merged, keyChanged := changeSet(t, old, values, claims.Username, t.KeyEdit)
	if len(set) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tidak ada perubahan"})
		return
	}

	if keyChanged {
		if taken, err := keyTaken(t, merged, &id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal cek data"})
			return
		} else if taken {
			c.JSON(http.StatusConflict, gin.H{"error": "data dengan key yang sama sudah ada"})
			return
		}
	}

	target := str(old["prmkey"])
	if target == "" {
		target = id.Hex()
	}
	handlerPublic.SetLogTarget(c, target)
	handlerPublic.SetLogChanges(c, handlerPublic.LogDiff(old, set, "hstory"))

	if _, err := collection(t).UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": set}); err != nil {
		log.Printf("update master %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan data"})
		return
	}
	afterSave(c, t, old, merged, "data diubah")
}

// changeSet: field yang berubah dibanding dokumen lama (values = nilai yang
// sudah di-parse), ditambah riwayat (hstory) dan field turunan. keys = field
// key ikut dibandingkan. Dipakai Update dan upload CSV.
func changeSet(t modelMaster.Table, old, values bson.M, username string, keys bool) (set, merged bson.M, keyChanged bool) {
	set = bson.M{}
	for _, f := range t.Fields {
		v, ok := values[f.Key]
		if !ok || f.Virtual || !(f.Edit || (f.IsKey && keys)) {
			continue
		}
		if !same(v, old[f.Key]) {
			set[f.Key] = v
			keyChanged = keyChanged || f.IsKey
		}
	}
	if len(set) == 0 {
		return set, old, false
	}
	if t.History != nil {
		entry := fmt.Sprintf("%d@%s", today(), t.History(old))
		if prev := str(old["hstory"]); prev != "" {
			entry = prev + "|" + entry
		}
		set["hstory"] = entry
	}
	// Dokumen gabungan untuk menghitung prmkey & field turunan
	merged = bson.M{}
	for k, v := range old {
		merged[k] = v
	}
	for k, v := range set {
		merged[k] = v
	}
	stamp(t, merged, username, false)
	for _, k := range []string{"prmkey", "depart", "flhour", "floath", "datend", "dateup", "updtby", "scdkey"} {
		if v, ok := merged[k]; ok && !same(v, old[k]) {
			set[k] = v
		}
	}
	return set, merged, keyChanged
}

// afterSave menjalankan hook tabel (mis. sinkron Join Flight ke data
// penumpang) lalu mengirim respons. Data master sudah tersimpan, jadi
// kalau hook gagal pesannya menjelaskan hal itu.
func afterSave(c *gin.Context, t modelMaster.Table, old, doc bson.M, msg string) {
	if t.AfterSave == nil {
		c.JSON(http.StatusOK, gin.H{"message": msg})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	n, err := t.AfterSave(ctx, old, doc)
	if err != nil {
		log.Printf("sinkron master %s %v gagal: %v", t.Sub, doc["prmkey"], err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "data saved, but updating the passenger data failed. Save it again"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": msg, "synced": n})
}

// ---------------------------------------------------------------
// Helper
// ---------------------------------------------------------------

func readBody(c *gin.Context) (modelMaster.Table, modelMaster.Body, *modelUser.UserJWT, bool) {
	var body modelMaster.Body
	t, ok := tableOf(c.Param("sub"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "tabel master tidak ditemukan"})
		return t, body, nil, false
	}
	if t.ReadOnly {
		c.JSON(http.StatusForbidden, gin.H{"error": "tabel ini hanya bisa dilihat"})
		return t, body, nil, false
	}
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return t, body, nil, false
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Values == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return t, body, nil, false
	}
	return t, body, claims, true
}

// stamp mengisi datend, updtby, field turunan dan prmkey
func stamp(t modelMaster.Table, doc bson.M, username string, create bool) {
	if t.Datend {
		doc["datend"] = today()
	}
	if t.Updtby {
		doc["updtby"] = username
	}
	if t.Derive != nil {
		t.Derive(doc, create)
	}
	if t.Prmkey != nil {
		doc["prmkey"] = t.Prmkey(doc)
	}
}

// keyTaken cek apakah key sudah dipakai record lain
func keyTaken(t modelMaster.Table, doc bson.M, self *bson.ObjectID) (bool, error) {
	find := bson.M{}
	if t.Prmkey != nil {
		find["prmkey"] = doc["prmkey"]
	} else {
		for _, f := range t.Fields {
			if f.IsKey {
				find[f.Key] = doc[f.Key]
			}
		}
	}
	if self != nil {
		find["_id"] = bson.M{"$ne": *self}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	n, err := collection(t).CountDocuments(ctx, find, options.Count().SetLimit(1))
	if err != nil {
		log.Printf("cek key master %s gagal: %v", t.Sub, err)
	}
	return n > 0, err
}

var dateISO = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var dateYMD = regexp.MustCompile(`^\d{6}$`)

// parseDate menerima "2026-05-15" atau "260515" -> 260515
func parseDate(s string) (int32, error) {
	s = strings.TrimSpace(s)
	switch {
	case dateISO.MatchString(s):
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return 0, err
		}
		return int32((t.Year()%100)*10000 + int(t.Month())*100 + t.Day()), nil
	case dateYMD.MatchString(s):
		if _, err := time.Parse("060102", s); err != nil {
			return 0, err
		}
		n, _ := strconv.Atoi(s)
		return int32(n), nil
	}
	return 0, errors.New("format tanggal salah")
}

// parseValue mengubah teks dari form menjadi tipe yang sama dengan data lama
func parseValue(f modelMaster.Field, raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if f.Upper {
		raw = strings.ToUpper(raw)
	}
	if raw == "" {
		if f.Required {
			return nil, fmt.Errorf("%s wajib diisi", f.Label)
		}
		switch f.Type {
		case modelMaster.TypeString:
			return "", nil
		case modelMaster.TypeInt32, modelMaster.TypeDate:
			return int32(0), nil
		case modelMaster.TypeInt64:
			return int64(0), nil
		case modelMaster.TypeDouble:
			return float64(0), nil
		}
	}
	switch f.Type {
	case modelMaster.TypeString:
		if f.Max > 0 && len([]rune(raw)) > f.Max {
			return nil, fmt.Errorf("%s maksimal %d karakter", f.Label, f.Max)
		}
		if f.NoZero {
			raw = noLeadingZero(raw)
		}
		if f.Pattern != "" && !regexp.MustCompile(f.Pattern).MatchString(raw) {
			if f.Hint != "" {
				return nil, fmt.Errorf("format %s salah (%s)", f.Label, f.Hint)
			}
			return nil, fmt.Errorf("format %s salah", f.Label)
		}
		if len(f.Options) > 0 && !f.OptionsFrom && !slices.Contains(f.Options, raw) {
			return nil, fmt.Errorf("%s harus salah satu dari %s", f.Label, strings.Join(f.Options, ", "))
		}
		return raw, nil
	case modelMaster.TypeInt32, modelMaster.TypeInt64:
		clean := strings.NewReplacer(",", "", ".", "", " ", "", "_", "").Replace(raw)
		bits := 32
		if f.Type == modelMaster.TypeInt64 {
			bits = 64
		}
		n, err := strconv.ParseInt(clean, 10, bits)
		if err != nil {
			return nil, fmt.Errorf("%s harus angka bulat", f.Label)
		}
		if n < 0 {
			return nil, fmt.Errorf("%s tidak boleh negatif", f.Label)
		}
		if bits == 32 {
			return int32(n), nil
		}
		return n, nil
	case modelMaster.TypeDouble:
		n, err := strconv.ParseFloat(strings.ReplaceAll(raw, ",", "."), 64)
		if err != nil {
			return nil, fmt.Errorf("%s harus angka", f.Label)
		}
		if n < 0 {
			return nil, fmt.Errorf("%s tidak boleh negatif", f.Label)
		}
		return n, nil
	case modelMaster.TypeDate:
		d, err := parseDate(raw)
		if err != nil {
			return nil, fmt.Errorf("%s tidak valid", f.Label)
		}
		return d, nil
	}
	return nil, fmt.Errorf("tipe %s tidak dikenal", f.Type)
}

// noLeadingZero: "0940" -> "940", "0007A" -> "7A" (nomor flight di psgdtl
// tanpa nol di depan, sama dengan upload web lama strconv.Atoi)
func noLeadingZero(s string) string {
	t := strings.TrimLeft(s, "0")
	if t == "" || t[0] < '0' || t[0] > '9' {
		if s == "" {
			return s
		}
		return "0" + t
	}
	return t
}

// same membandingkan nilai baru dengan nilai lama. Field yang belum ada
// di dokumen lama dianggap sama dengan nilai kosong/nol.
func same(v, old any) bool {
	if old == nil {
		switch x := v.(type) {
		case string:
			return x == ""
		case int32:
			return x == 0
		case int64:
			return x == 0
		case float64:
			return x == 0
		}
		return v == nil
	}
	return fmt.Sprint(v) == fmt.Sprint(old)
}
