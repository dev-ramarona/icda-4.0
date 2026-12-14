package handlerFlight

// ============================================================
// Upload perbaikan data penumpang dari format Error (pengganti
// FncPsglstPsgdtlUpload web lama). Alur: Detail -> format Revenue Error /
// Manifest Error -> Download -> perbaiki di Excel -> upload (preview, save).
//
//   POST /flight/details/upload?format=<FMT ...:ERROR>&save=0|1 (multipart "file")
//
// Beda dengan web lama (yang menulis semua kolom berdasarkan posisi):
//   - kolom dicocokkan lewat nama header (label download atau key field)
//   - hanya kolom whitelist per divisi yang ditulis, lainnya diabaikan
//   - prmkey yang tidak ada / di luar role ditolak (tidak ada upsert)
//   - status jadi CLEAR, updtby = user, noteup + "UPLOAD SLSERR/MNFERR"
//   - nilai manual disimpan (mnlval) + nilai asli dicadangkan (mnlbkp);
//     proses ulang memasang nilai manual lagi (lihat fncApndix/manual.go)
//   - revenue: total psgsmr dihitung ulang; manifest yang mengubah tiket /
//     coupon / rute mengembalikan slsrpt ke NOT CLEAR (revenue cek ulang)
// Permit: PMT:FLIGHT:<REVENUE|MANIFEST>:DETAIL:UPLOAD (SUPER = semua).
// ============================================================

import (
	fncApndix "backend/main/process/apndix/function"
	fncMnfsmr "backend/main/process/mnfsmr/function"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	fixUploadBytes = 5 << 20
	fixUploadRows  = 20000
	fixErrorRows   = 200
)

// Satu kolom yang boleh diperbaiki
type fixField struct {
	key   string
	parse func(raw string) (any, error)
}

// Satu divisi: format Error, field status, kolom whitelist
type fixMode struct {
	name   string // SLSERR / MNFERR
	status string // slsrpt / mnfest
	fields []fixField
}

var (
	reTicket  = regexp.MustCompile(`^\d{13}$`)
	reAirline = regexp.MustCompile(`^[A-Z0-9]{2}$`)
	reFlight  = regexp.MustCompile(`^\d{1,4}[A-Z]?$`)
	reRoute   = regexp.MustCompile(`^[A-Z]{3}-[A-Z]{3}$`)
	reCurr    = regexp.MustCompile(`^[A-Z]{3}$`)
	reStamp   = regexp.MustCompile(`^(\d{4})[-/](\d{1,2})[-/](\d{1,2})[ T](\d{1,2}):(\d{2})(?::\d{2})?$`)
	statusVcr = []string{"CKIN", "CTRL", "EXCH", "LFTD", "NOGO", "OK", "RFND", "USED", "VOID", "XXXX", "FLOWN"}
	nonRev    = []string{"", "CREW", "NONREV", "STAFF", "ZEROFB"}
)

// parseAmount: angka dari Excel: 1014735 / 1014735.5 / 1,014,735 / 1.014.735,50
func parseAmount(raw string) (any, error) {
	s := strings.ReplaceAll(strings.TrimSpace(raw), " ", "")
	if s == "" {
		return 0.0, nil
	}
	dot, comma := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
	switch {
	case dot >= 0 && comma >= 0 && comma > dot: // 1.014.735,50
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	case dot >= 0 && comma >= 0: // 1,014,735.50
		s = strings.ReplaceAll(s, ",", "")
	case comma >= 0 && regexp.MustCompile(`^\d{1,3}(,\d{3})+$`).MatchString(s):
		s = strings.ReplaceAll(s, ",", "")
	case comma >= 0:
		s = strings.Replace(s, ",", ".", 1)
	case strings.Count(s, ".") > 1: // 1.014.735
		s = strings.ReplaceAll(s, ".", "")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 || math.IsInf(f, 0) {
		return nil, fmt.Errorf("must be a number of 0 or more")
	}
	return f, nil
}

// amountMax: batas mutlak per penumpang per segmen (IDR). Diambil dari data
// (persentil 99,9: NTA ~7,3 jt, YQ ~2,5 jt, YR ~0,4 jt, Q ~1,3 jt) dengan
// ruang besar; di atas ini hampir pasti salah ketik (nol berlebih, angka
// dalam sen, nilai satu PNR, dll.) dan ditolak.
func amountMax(limit float64) func(string) (any, error) {
	return func(raw string) (any, error) {
		v, err := parseAmount(raw)
		if err != nil {
			return nil, err
		}
		if f := v.(float64); f > limit {
			return nil, fmt.Errorf("is above the limit of %s IDR per passenger segment, check for extra zeros", fmtIDR(limit))
		}
		return v, nil
	}
}

// rateMax: rate mata uang di data selalu 0 - 1,5; di atas batas = salah kolom
func rateMax(limit float64) func(string) (any, error) {
	return func(raw string) (any, error) {
		v, err := parseAmount(raw)
		if err != nil {
			return nil, err
		}
		if v.(float64) > limit {
			return nil, fmt.Errorf("a currency rate above %v is not valid (rates in the data are 0 to 1.5)", limit)
		}
		return v, nil
	}
}

func fmtIDR(v float64) string {
	s := strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	out := []byte{}
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}

func upperText(re *regexp.Regexp, hint string, empty bool) func(string) (any, error) {
	return func(raw string) (any, error) {
		v := strings.ToUpper(strings.TrimSpace(raw))
		if v == "" && empty {
			return "", nil
		}
		if !re.MatchString(v) {
			return nil, fmt.Errorf("format must be %s", hint)
		}
		return v, nil
	}
}

func oneOf(list []string) func(string) (any, error) {
	return func(raw string) (any, error) {
		v := strings.ToUpper(strings.TrimSpace(raw))
		if !slices.Contains(list, v) {
			return nil, fmt.Errorf("must be one of %s", strings.Join(slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == "" }), ", "))
		}
		return v, nil
	}
}

var fixModes = map[string]fixMode{
	revenueSub: {name: "SLSERR", status: "slsrpt", fields: []fixField{
		{"ntafvc", amountMax(50e6)}, {"yqtxvc", amountMax(20e6)}, {"yrtxvc", amountMax(5e6)}, {"qsrcvc", amountMax(20e6)},
		{"ntacrr", upperText(reCurr, "a 3-letter currency, e.g IDR", true)}, {"ntacrt", rateMax(10)},
		{"taxcrr", upperText(reCurr, "a 3-letter currency, e.g IDR", true)}, {"taxcrt", rateMax(10)},
		{"isitnr", oneOf(nonRev)},
	}},
	"MANIFEST": {name: "MNFERR", status: "mnfest", fields: []fixField{
		{"tktnvc", upperText(reTicket, "13 digits without +", false)},
		{"cpnbvc", func(raw string) (any, error) {
			n, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || n < 1 || n > 4 {
				return nil, fmt.Errorf("must be 1 to 4")
			}
			return int32(n), nil
		}},
		{"statvc", oneOf(statusVcr)},
		{"airlvc", upperText(reAirline, "2 letters, e.g JT", false)},
		{"flnbvc", upperText(reFlight, "a flight number, e.g 885", false)},
		{"routvc", upperText(reRoute, "AAA-BBB, e.g CGK-DPS", false)},
		{"timeis", func(raw string) (any, error) {
			s := strings.TrimSpace(raw)
			if regexp.MustCompile(`^\d{10}$`).MatchString(s) {
				n, _ := strconv.ParseInt(s, 10, 64)
				return n, nil
			}
			m := reStamp.FindStringSubmatch(s)
			if m == nil {
				return nil, fmt.Errorf("format must be 2026-09-17 21:30")
			}
			t, err := time.Parse("2006-1-2 15:04", fmt.Sprintf("%s-%s-%s %s:%s", m[1], m[2], m[3], m[4], m[5]))
			if err != nil {
				return nil, fmt.Errorf("not a real date and time")
			}
			if t.After(time.Now().Add(24 * time.Hour)) {
				return nil, fmt.Errorf("is in the future")
			}
			n, _ := strconv.ParseInt(t.Format("0601021504"), 10, 64)
			return n, nil
		}},
		{"rmkusr", func(raw string) (any, error) { return strings.Join(strings.Fields(raw), " "), nil }},
	}},
}

// Perubahan manifest yang membuat angka revenue perlu dicek ulang
var fixRecheckRevenue = []string{"tktnvc", "cpnbvc", "routvc"}

type fixReject struct {
	Line   int    `json:"line"`
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

type fixChange struct {
	Line    int    `json:"line"`
	Key     string `json:"key"`
	Field   string `json:"field"`
	Old     string `json:"old"`
	New     string `json:"new"`
	Recheck bool   `json:"recheck,omitempty"` // revenue dikembalikan ke NOT CLEAR
}

type fixResult struct {
	Format   string      `json:"format"`
	Rows     int         `json:"rows"`
	Changed  int         `json:"changed"` // baris dengan nilai yang berubah
	Cleared  int         `json:"cleared"` // baris NOT CLEAR -> CLEAR tanpa ubah nilai
	Same     int         `json:"same"`    // sudah CLEAR, tidak ada perubahan
	Recheck  int         `json:"recheck"` // revenue kembali NOT CLEAR (manifest)
	Rejected int         `json:"rejected"`
	Errors   []fixReject `json:"errors"`
	// Nilai yang tidak wajar (bukan ditolak): harus dikonfirmasi sebelum simpan
	Warnings []fixReject `json:"warnings"`
	Changes  []fixChange `json:"changes"`
	Columns  []string    `json:"columns"` // kolom yang dibaca dari file
	Ignored  []string    `json:"ignored"` // kolom di file yang tidak diubah
	Saved    bool        `json:"saved"`
}

func fixText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func fixSame(a, b any) bool {
	fa, okA := fixFloat(a)
	fb, okB := fixFloat(b)
	if okA && okB {
		return math.Abs(fa-fb) < 0.005
	}
	return fixText(a) == fixText(b)
}

func fixFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	}
	return 0, false
}

// POST /flight/details/upload
func DetailsUpload(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	formats, err := allowedDetailFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	idx := slices.IndexFunc(formats, func(f modelUser.UserFormats) bool { return f.Key == c.Query("format") })
	if idx < 0 || !strings.HasSuffix(formats[idx].Key, ":ERROR") {
		c.JSON(http.StatusForbidden, gin.H{"error": "upload is only for the Revenue Error / Manifest Error format you can open"})
		return
	}
	format := formats[idx]
	mode, ok := fixModes[format.Sub]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "this format has no upload"})
		return
	}
	handlerPublic.SetLogSub(c, format.Sub)
	if !canFixUpload(claims, format.Sub) {
		c.JSON(http.StatusForbidden, gin.H{"error": "your role cannot upload " + strings.ToLower(format.Sub) + " fixes"})
		return
	}
	save := c.Query("save") == "1"

	// Baris hanya boleh di dalam cakupan role (region dsb.)
	findRole, ok := roleFilter(c)
	if !ok {
		return
	}
	pre, post := splitFilter(findRole)
	if len(post) > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "role filter cannot be applied to detail data, ask the admin to update the role"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, fixUploadBytes+1<<20)
	fh, err := c.FormFile("file")
	if err != nil || fh.Size > fixUploadBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "choose a CSV file (up to 5 MB)"})
		return
	}
	handlerPublic.SetLogTarget(c, mode.name+":"+fh.Filename)
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, fixUploadBytes+1))
	f.Close()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be read"})
		return
	}
	records, err := readCheckCSV(data)
	if err != nil || len(records) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is not a CSV with data rows. Download the error format first"})
		return
	}
	if len(records)-1 > fixUploadRows {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("up to %d rows per file", fixUploadRows)})
		return
	}

	// Header -> field: label download ("NTA VCR") atau key ("ntafvc")
	byName := map[string]string{}
	for k, col := range detailField {
		byName[strings.ToLower(col.Label)] = k
		byName[k] = k
	}
	col := map[string]int{}
	out := fixResult{Format: mode.name, Errors: []fixReject{}, Warnings: []fixReject{}, Changes: []fixChange{}, Columns: []string{}, Ignored: []string{}}
	for i, h := range records[0] {
		name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\xEF\xBB\xBF")))
		if k, ok := byName[name]; ok {
			col[k] = i
		} else if name != "" {
			out.Ignored = append(out.Ignored, h)
		}
	}
	keyCol, ok := col["prmkey"]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": `column "Primary key" not found. Download the error format, fix it, then upload`})
		return
	}
	editable := []fixField{}
	for _, fd := range mode.fields {
		if _, ok := col[fd.key]; ok {
			editable = append(editable, fd)
			out.Columns = append(out.Columns, detailField[fd.key].Label)
		}
	}
	for k := range col {
		if k != "prmkey" && !slices.ContainsFunc(editable, func(fd fixField) bool { return fd.key == k }) {
			out.Ignored = append(out.Ignored, detailField[k].Label)
		}
	}
	slices.Sort(out.Ignored)

	reject := func(line int, key, reason string) {
		out.Rejected++
		if len(out.Errors) < fixErrorRows {
			out.Errors = append(out.Errors, fixReject{Line: line, Key: key, Reason: reason})
		}
	}
	cell := func(rec []string, i int) string {
		if i < len(rec) {
			return rec[i]
		}
		return ""
	}

	// Parse baris
	type fixRow struct {
		line   int
		key    string
		values bson.M
	}
	rows := []fixRow{}
	seen := map[string]int{}
	for i, rec := range records[1:] {
		line := i + 2
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue
		}
		out.Rows++
		key := strings.TrimSpace(cell(rec, keyCol))
		if key == "" {
			reject(line, "", "Primary key is empty")
			continue
		}
		if prev := seen[key]; prev > 0 {
			reject(line, key, fmt.Sprintf("same passenger as line %d", prev))
			continue
		}
		seen[key] = line
		values := bson.M{}
		bad := ""
		for _, fd := range editable {
			v, err := fd.parse(cell(rec, col[fd.key]))
			if err != nil {
				bad = fmt.Sprintf("%s %q: %v", detailField[fd.key].Label, strings.TrimSpace(cell(rec, col[fd.key])), err)
				break
			}
			values[fd.key] = v
		}
		if bad != "" {
			reject(line, key, bad)
			continue
		}
		rows = append(rows, fixRow{line: line, key: key, values: values})
	}

	// Data sekarang (hanya di dalam cakupan role)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(detailCollection)
	current := map[string]bson.M{}
	for start := 0; start < len(rows); start += 1000 {
		end := min(start+1000, len(rows))
		keys := make([]string, 0, end-start)
		for _, r := range rows[start:end] {
			keys = append(keys, r.key)
		}
		find := bson.M{"prmkey": bson.M{"$in": keys}}
		for k, v := range pre {
			find[k] = v
		}
		cur, err := table.Find(ctx, find)
		if err != nil {
			log.Printf("upload perbaikan %s gagal baca: %v", mode.name, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read passenger data"})
			return
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read passenger data"})
			return
		}
		for _, d := range docs {
			current[fixText(d["prmkey"])] = d
		}
	}

	// Nilai wajar per rute (revenue) untuk peringatan anomali
	// Hanya rute yang nilai fare/tax-nya benar-benar diubah file ini
	medians := map[string]map[string]float64{}
	if mode.status == "slsrpt" {
		changed := map[string]bson.M{}
		for _, r := range rows {
			doc, ok := current[r.key]
			if !ok {
				continue
			}
			for _, k := range fixAmountFields {
				if v, ok := r.values[k]; ok && !fixSame(v, doc[k]) {
					changed[r.key] = doc
					break
				}
			}
		}
		medians = routeMedians(ctx, table, changed)
	}
	warn := func(line int, key, reason string) {
		if len(out.Warnings) < fixErrorRows {
			out.Warnings = append(out.Warnings, fixReject{Line: line, Key: key, Reason: reason})
		}
	}
	warned := 0

	// Rencana perubahan per baris
	stamp := time.Now().Format("060102")
	note := "UPLOAD " + mode.name + " " + stamp
	models := []mongo.WriteModel{}
	flights := map[fncApndix.FlightRef]bool{}
	for _, r := range rows {
		doc, ok := current[r.key]
		if !ok {
			reject(r.line, r.key, "passenger not found, or outside the data your role can see")
			continue
		}
		manual := toM(doc[fncApndix.ManualValues])
		backup := toM(doc[fncApndix.ManualBackup])
		set := bson.M{}
		recheck := false
		for k, v := range r.values {
			old := doc[k]
			if k == "rmkusr" {
				// Remark ditambahkan, tidak menimpa
				oldText, add := fixText(old), fixText(v)
				if add == "" || add == oldText || strings.HasSuffix(oldText, add) {
					continue
				}
				if oldText != "" && !strings.HasPrefix(add, oldText) {
					add = oldText + " | " + add
				}
				v = add
			}
			if fixSame(v, old) {
				continue
			}
			set[k] = v
			manual[k] = v
			if _, kept := backup[k]; !kept {
				backup[k] = old
			}
			if len(out.Changes) < fixErrorRows {
				out.Changes = append(out.Changes, fixChange{Line: r.line, Key: r.key, Field: detailField[k].Label, Old: fixText(old), New: fixText(v)})
			}
			if mode.status == "mnfest" && slices.Contains(fixRecheckRevenue, k) {
				recheck = true
			}
		}
		// Anomali: hanya diperingatkan (harus dikonfirmasi), bukan ditolak
		if reasons := fixAnomalies(ctx, table, mode, doc, set, medians); len(reasons) > 0 {
			warned++
			for _, why := range reasons {
				warn(r.line, r.key, why)
			}
		}
		wasClear := fixText(doc[mode.status]) == "CLEAR"
		switch {
		case len(set) > 0:
			out.Changed++
		case !wasClear:
			out.Cleared++
		default:
			out.Same++
			continue
		}
		set[mode.status] = "CLEAR"
		manual[mode.status] = "CLEAR"
		if _, kept := backup[mode.status]; !kept {
			backup[mode.status] = doc[mode.status]
		}
		if recheck && fixText(doc["slsrpt"]) != "NOT CLEAR" {
			out.Recheck++
			set["slsrpt"] = "NOT CLEAR"
			set["noterr"] = fncApndix.NoteAppend(fixText(doc["noterr"]), "MANIFEST FIXED, CHECK REVENUE")
			if len(out.Changes) > 0 && out.Changes[len(out.Changes)-1].Key == r.key {
				out.Changes[len(out.Changes)-1].Recheck = true
			}
		}
		set["updtby"] = claims.Username
		set["noteup"] = fncApndix.NoteAppend(fixText(doc["noteup"]), note)
		set[fncApndix.ManualValues] = manual
		set[fncApndix.ManualBackup] = backup
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": doc["_id"]}).SetUpdate(bson.M{"$set": set}))
		d, _ := doc["datefl"].(int32)
		flights[fncApndix.FlightRef{Airlfl: fixText(doc["airlfl"]), Flnbfl: fixText(doc["flnbfl"]), Depart: fixText(doc["depart"]), Datefl: d}] = true
	}

	if !save {
		c.JSON(http.StatusOK, out)
		return
	}
	if out.Rejected > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%d rows are rejected. Fix them in the file and upload again", out.Rejected), "result": out})
		return
	}
	if warned > 0 && c.Query("confirm") != "1" {
		c.JSON(http.StatusBadRequest, gin.H{"need_confirm": true, "result": out,
			"error": fmt.Sprintf("%d rows have unusual values. Check them and confirm before saving", warned)})
		return
	}
	if len(models) > 0 {
		if _, err := table.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
			log.Printf("upload perbaikan %s gagal simpan: %v", mode.name, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save. Upload the same file again"})
			return
		}
	}
	handlerPublic.SetLogChanges(c, []modelUser.UserLogChange{{Field: "rows",
		New: fmt.Sprintf("%d changed, %d cleared, %d unchanged, %d revenue to recheck", out.Changed, out.Cleared, out.Same, out.Recheck)}})
	out.Saved = true

	// Total psgsmr (revenue) + summary manifest flight yang tersentuh
	refs := make([]fncApndix.FlightRef, 0, len(flights))
	for ref := range flights {
		refs = append(refs, ref)
		fncMnfsmr.QueueRebuild(fncMnfsmr.Scope{Datefl: ref.Datefl, Airlfl: []string{ref.Airlfl}, Flnbfl: ref.Flnbfl, Depart: ref.Depart}, "UPLOAD")
	}
	if mode.status == "slsrpt" {
		if err := fncApndix.RecalcSmr(ctx, refs); err != nil {
			log.Printf("upload perbaikan: total psgsmr gagal dihitung ulang: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "fixes saved, but the flight totals were not updated. Upload the same file again", "result": out})
			return
		}
	}
	c.JSON(http.StatusOK, out)
}

// canFixUpload: permit upload per divisi (SUPER = semua)
func canFixUpload(claims *modelUser.UserJWT, sub string) bool {
	return slices.Contains(claims.PermitKey, "SUPER") ||
		slices.Contains(claims.PermitKey, modelUser.PermitKey("FLIGHT", sub, "DETAIL", "UPLOAD"))
}

func toM(v any) bson.M {
	switch x := v.(type) {
	case bson.M:
		return x
	case bson.D:
		m := bson.M{}
		for _, e := range x {
			m[e.Key] = e.Value
		}
		return m
	}
	return bson.M{}
}

// ------------------------------------------------------------
// Anomali
// ------------------------------------------------------------

var fixAmountFields = []string{"ntafvc", "yqtxvc", "yrtxvc", "qsrcvc"}

func routeKey(doc bson.M) string { return fixText(doc["airlfl"]) + "|" + fixText(doc["routfl"]) }

// routeMedians: nilai tengah fare/tax per airline + rute, 90 hari sebelum
// tanggal terbang terakhir di file, dari data yang tidak error (nilai > 0).
// Rute dengan kurang dari 5 data tidak dipakai (terlalu sedikit pembanding).
// Batas waktu pembanding median per upload
const medianBudget = 20 * time.Second

func routeMedians(ctx context.Context, table *mongo.Collection, docs map[string]bson.M) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	routes := map[string]bson.M{}
	var last int32
	for _, d := range docs {
		routes[routeKey(d)] = bson.M{"airlfl": d["airlfl"], "routfl": d["routfl"]}
		if v, _ := d["datefl"].(int32); v > last {
			last = v
		}
	}
	if len(routes) == 0 || last == 0 {
		return out
	}
	lt, err := time.Parse("060102", fmt.Sprintf("%06d", last))
	if err != nil {
		return out
	}
	from, _ := strconv.Atoi(lt.AddDate(0, 0, -90).Format("060102"))
	project := bson.M{"_id": 0}
	for _, f := range fixAmountFields {
		project[f] = 1
	}
	// Paralel (maks 6) dan dibatasi waktu: rute yang belum selesai dalam
	// batas waktu tidak diberi pembanding median (batas keras & perbandingan
	// dengan nilai lama tetap jalan), jadi preview tidak pernah menggantung.
	budget, stop := context.WithTimeout(ctx, medianBudget)
	defer stop()
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, 6)
	)
	for key, r := range routes {
		wg.Add(1)
		go func(key string, r bson.M) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-budget.Done():
				return
			}
			defer func() { <-sem }()
			// Data benar = bukan NOT CLEAR (kebanyakan baris tidak punya slsrpt).
			// Index airlfl_1_routfl_1_datefl_1 (handlerMaster.EnsureIndexes).
			find := bson.M{"airlfl": r["airlfl"], "routfl": r["routfl"], "slsrpt": bson.M{"$ne": "NOT CLEAR"},
				"datefl": bson.M{"$gte": int32(from), "$lte": last}}
			cur, err := table.Find(budget, find, options.Find().SetProjection(project).SetLimit(3000))
			if err != nil {
				return
			}
			var xs []bson.M
			if err := cur.All(budget, &xs); err != nil {
				return
			}
			med := map[string]float64{}
			for _, f := range fixAmountFields {
				vals := []float64{}
				for _, x := range xs {
					if v, ok := fixFloat(x[f]); ok && v > 0 {
						vals = append(vals, v)
					}
				}
				if len(vals) >= 5 {
					slices.Sort(vals)
					med[f] = vals[len(vals)/2]
				}
			}
			mu.Lock()
			out[key] = med
			mu.Unlock()
		}(key, r)
	}
	wg.Wait()
	if budget.Err() != nil {
		log.Printf("upload perbaikan: median rute dihentikan setelah %v (%d/%d rute)", medianBudget, len(out), len(routes))
	}
	return out
}

// fixAnomalies: alasan nilai baru tidak wajar (kosong = wajar)
func fixAnomalies(ctx context.Context, table *mongo.Collection, mode fixMode, doc, set bson.M, medians map[string]map[string]float64) []string {
	out := []string{}
	if mode.status == "slsrpt" {
		med := medians[routeKey(doc)]
		route := fixText(doc["airlfl"]) + " " + fixText(doc["routfl"])
		nonRev := fixText(doc["isitnr"]) != ""
		if v, ok := set["isitnr"]; ok {
			nonRev = fixText(v) != ""
		}
		for _, f := range fixAmountFields {
			v, changed := set[f]
			if !changed {
				continue
			}
			nv, _ := fixFloat(v)
			ov, _ := fixFloat(doc[f])
			label := detailField[f].Label
			if m := med[f]; m > 0 && nv > 4*m {
				out = append(out, fmt.Sprintf("%s %s is %.1f× the usual for %s (median %s)", label, fmtIDR(nv), nv/m, route, fmtIDR(m)))
			} else if m > 0 && nv > 0 && nv < m/10 {
				out = append(out, fmt.Sprintf("%s %s is under a tenth of the usual for %s (median %s)", label, fmtIDR(nv), route, fmtIDR(m)))
			}
			if ov > 0 && nv > 5*ov {
				out = append(out, fmt.Sprintf("%s goes up %.1f× (from %s to %s)", label, nv/ov, fmtIDR(ov), fmtIDR(nv)))
			} else if ov > 0 && nv > 0 && nv < ov/10 {
				out = append(out, fmt.Sprintf("%s drops to under a tenth (from %s to %s)", label, fmtIDR(ov), fmtIDR(nv)))
			}
			if f == "ntafvc" && nv == 0 && ov > 0 && !nonRev && fixText(doc["isitfl"]) == "F" {
				out = append(out, fmt.Sprintf("%s set to 0 for a flown revenue passenger (was %s)", label, fmtIDR(ov)))
			}
		}
		return out
	}
	// Manifest: tiket/coupon dipakai penumpang lain, tiket terbit setelah terbang
	_, tkt := set["tktnvc"]
	_, cpn := set["cpnbvc"]
	if tkt || cpn {
		t, cp := set["tktnvc"], set["cpnbvc"]
		if !tkt {
			t = doc["tktnvc"]
		}
		if !cpn {
			cp = doc["cpnbvc"]
		}
		n, err := table.CountDocuments(ctx, bson.M{"tktnvc": fixText(t), "cpnbvc": cp, "prmkey": bson.M{"$ne": doc["prmkey"]}}, options.Count().SetLimit(1))
		if err == nil && n > 0 {
			out = append(out, fmt.Sprintf("ticket %s coupon %v is already used by another passenger", fixText(t), cp))
		}
	}
	if v, ok := set["timeis"]; ok {
		is, _ := fixFloat(v)
		fl, ok := fixFloat(doc["timefl"])
		if ok && fl > 0 && is > fl {
			out = append(out, fmt.Sprintf("ticket issued (%v) after the flight time (%v)", fixText(v), fixText(doc["timefl"])))
		}
	}
	return out
}
