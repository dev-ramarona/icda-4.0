package handlerFlight

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCheckText(t *testing.T) {
	for in, want := range map[string]string{"c": "C", " Clear ": "C", "nc": "NC", "not  clear": "NC", "O": "NC", "p": "P", "Proses": "P"} {
		if got, ok := checkStatus(in); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	if _, ok := checkStatus("X"); ok {
		t.Error("X harus ditolak")
	}
	if d, ok := keyDate("JT2792CGK261208"); !ok || d != 261208 {
		t.Errorf("keyDate %d %v", d, ok)
	}
	if _, ok := keyDate("JT2792CGK261399"); ok {
		t.Error("tanggal 261399 harus ditolak")
	}
	for sign, want := range map[string]string{"KULC1S": "KUL", "penp8e": "", "SUBGAD": "SUB", "AB": "", "1BCDEF": ""} {
		s, _ := cleanSign(sign)
		if sign == "penp8e" {
			want = "PEN" // huruf kecil dibesarkan dulu
		}
		if got := stationOf(s); got != want {
			t.Errorf("station %q = %q, mau %q", sign, got, want)
		}
	}
	if _, ok := cleanSign("KUL C1S"); !ok {
		t.Error("spasi di SIGN dibuang")
	}
	if _, ok := cleanSign("KUL-C1S"); ok {
		t.Error("tanda - di SIGN harus ditolak")
	}
	for in, want := range map[string]int32{"2026-11-04": 261104, "04-Nov-26": 261104, "4/11/2026": 261104, "": 0} {
		if got, ok := parseSent(in); !ok || got != want {
			t.Errorf("sent %q = %d %v", in, got, ok)
		}
	}
	if _, ok := parseSent("besok"); ok {
		t.Error("bukan tanggal harus ditolak")
	}
	if got := cleanText("'=HYPERLINK(1)", 300); got != "=HYPERLINK(1)" {
		t.Errorf("tanda ' pelindung CSV: %q", got)
	}
	if got := csvSafe("=1+1"); got != "'=1+1" {
		t.Errorf("csvSafe %q", got)
	}
	if sheetDate(261101) != "01-Nov-26" {
		t.Errorf("sheetDate %s", sheetDate(261101))
	}
}

func TestReadCheckCSV(t *testing.T) {
	// Excel lokal Indonesia: pemisah ; dan BOM
	rows, err := readCheckCSV([]byte("\xEF\xBB\xBFFlight key;Coupon key;STATUS\nJT1CGK261208;990/1;C\n"))
	if err != nil || len(rows) != 2 || rows[0][0] != "Flight key" || rows[1][2] != "C" {
		t.Fatalf("%v %v", rows, err)
	}
	// Latin-1 (bukan UTF-8) tetap terbaca
	rows, err = readCheckCSV([]byte("Flight key,Coupon key,COMMENT\nK,P,caf\xe9\n"))
	if err != nil || rows[1][2] != "café" {
		t.Fatalf("%v %v", rows, err)
	}
}

func TestSplitDepart(t *testing.T) {
	pre := bson.M{"airlfl": bson.M{"$in": bson.A{"JT"}}, "depart": bson.M{"$in": bson.A{"CGK"}},
		"$and": bson.A{bson.M{"depart": bson.M{"$in": bson.A{"SUB"}}}, bson.M{"provnc": "X"}}}
	rest, station := splitDepart(pre)
	if _, ok := rest["depart"]; ok || rest["airlfl"] == nil || len(station) != 2 {
		t.Fatalf("rest %v station %v", rest, station)
	}
	if and, _ := rest["$and"].(bson.A); len(and) != 1 {
		t.Fatalf("$and %v", rest["$and"])
	}
}

func suspects(keys ...string) []mfSuspect {
	out := []mfSuspect{}
	for _, k := range keys {
		out = append(out, mfSuspect{Cpnkey: k, Pnrcde: "P" + k})
	}
	return out
}

func TestCheckStats(t *testing.T) {
	today := time.Date(2026, 12, 9, 0, 0, 0, 0, time.Local)
	docs := []mfDoc{
		{Prmkey: "A", Depart: "CGK", Datefl: 261201, Suslst: suspects("1", "2", "3")},
		{Prmkey: "B", Depart: "SUB", Datefl: 261208, Suslst: suspects("4")},
		{Prmkey: "C", Depart: "SUB", Datefl: 261208},
	}
	checks := map[string]*mfChk{
		checkKey("A", "1"): {Statck: "C", Stncde: "PEN", Updtme: 2612091200},
		checkKey("A", "2"): {Statck: "P", Stncde: "PEN"},
		checkKey("B", "4"): {Statck: "NC", Stncde: "SUB"},
		checkKey("A", "9"): {Statck: "C", Stncde: "PEN"}, // bukan kasus lagi: diabaikan
	}
	st, per := checkStats("SURCHARGE", docs, checks, today)
	if st.Total != 4 || st.Clear != 1 || st.Process != 1 || st.NotClear != 2 || st.Stations != 2 ||
		st.NoSign != 1 || st.Aged != 1 || st.Updated != 2612091200 || st.Label != "Suspect" {
		t.Fatalf("%+v", st)
	}
	if per["A"] != (checkCount{clear: 1, process: 1, notClear: 1}) || per["B"].notClear != 1 {
		t.Fatalf("%v", per)
	}
	if last := st.ByStation[len(st.ByStation)-1]; last.Key != "" {
		t.Fatalf("tanpa SIGN harus paling akhir: %v", st.ByStation)
	}
}

func TestResolveEdit(t *testing.T) {
	str := func(v string) *string { return &v }
	p := &checkRow{Status: "P", Sign: "PENP8E", Station: "PEN"}
	if _, err := resolveEdit(p, checkEdit{Status: "NC"}); err == nil {
		t.Error("P -> NC tanpa alasan harus ditolak")
	}
	n, err := resolveEdit(p, checkEdit{Status: "NC", Note: str("bukti kurang")})
	if err != nil || n.status != "NC" || !n.changed {
		t.Errorf("P -> NC dengan alasan: %+v %v", n, err)
	}
	nc := &checkRow{Status: "NC"}
	if _, err := resolveEdit(nc, checkEdit{Status: "P"}); err == nil {
		t.Error("admin tidak boleh mengisi P")
	}
	if _, err := resolveEdit(nc, checkEdit{Sign: str("12AB")}); err == nil {
		t.Error("SIGN tanpa kode station harus ditolak")
	}
	n, err = resolveEdit(nc, checkEdit{Sign: str("subgad"), Sent: str("04-Nov-26"), Region: str("indonesia")})
	if err != nil || n.sign != "SUBGAD" || n.sent != 261104 || n.region != "INDONESIA" || n.status != "NC" {
		t.Errorf("isian admin: %+v %v", n, err)
	}
	if n, _ := resolveEdit(p, checkEdit{Status: "P"}); n.changed {
		t.Error("P tetap P = tidak berubah")
	}
}

func TestFileKind(t *testing.T) {
	cases := []struct {
		name string
		head []byte
		kind string
		ok   bool
	}{
		{"a.JPG", []byte{0xFF, 0xD8, 0xFF, 0xE0}, "jpg", true},
		{"a.png", []byte("\x89PNG\r\n\x1a\n...."), "png", true},
		{"a.pdf", []byte("%PDF-1.7"), "pdf", true},
		{"a.pdf", []byte("MZ\x90\x00"), "pdf", false}, // exe diganti nama
		{"a.msg", []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, "msg", true},
		{"mail.eml", []byte("From: a@b\r\nSubject: x\r\n"), "eml", true},
		{"a.txt", []byte("ab\x00cd"), "txt", false},
		{"a.exe", []byte("MZ"), "exe", false},
	}
	for _, c := range cases {
		kind, ok := fileKind(c.name, c.head)
		if kind != c.kind || ok != c.ok {
			t.Errorf("%s: %s %v", c.name, kind, ok)
		}
	}
	if got := safeFileName(`..\..\bukti "SUB" ;.PDF`, "pdf"); strings.ContainsAny(got, `\/";`) || !strings.HasSuffix(got, ".pdf") {
		t.Errorf("nama file %q", got)
	}
}

// Uji nyata alur lengkap memakai flight palsu ZZ9999 CGK 261208 dengan 3
// kupon Suspect (DB dev tidak punya kasus Suspect). Semua data uji
// (summary, status, file GridFS) dihapus lagi.
//
//	MANIFEST_LIVE=1 go test ./main/flight_data/handlers -run TestLiveCheckFlow -v
func TestLiveCheckFlow(t *testing.T) {
	if os.Getenv("MANIFEST_LIVE") != "1" {
		t.Skip("set MANIFEST_LIVE=1")
	}
	_ = godotenv.Load("../../../.env")
	handlerPublic.GetAllenv()
	handlerPublic.ConnectDB()
	fncMnfsmr.EnsureIndexes()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)

	// Role tanpa filter
	var roles []modelUser.UserRoles
	cur, err := db.Collection("user_role").Find(ctx, bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	_ = cur.All(ctx, &roles)
	role := ""
	for _, r := range roles {
		plain := true
		for _, f := range r.Filters {
			if f.Field != "" && !strings.EqualFold(f.Field, "all") {
				plain = false
			}
		}
		if plain {
			role = r.Key
			break
		}
	}
	if role == "" {
		t.Skip("tidak ada role tanpa filter")
	}

	const key, day = "ZZ9999CGK261208", int32(261208)
	smr, chk := db.Collection(fncMnfsmr.SmrCollection), db.Collection(fncMnfsmr.ChkCollection)
	if n, _ := smr.CountDocuments(ctx, bson.M{"prmkey": key}); n > 0 {
		t.Skip("flight uji sudah ada")
	}
	fake := mfDoc{Prmkey: key, Airlfl: "ZZ", Flnbfl: "9999", Depart: "CGK", Datefl: day, Mnthfl: 2612,
		Routfl: "CGK-DPS", Totfln: 3, Totsus: 3, Updtme: 2612081200, Suslst: []mfSuspect{
			{Cpnkey: "9900000000001/1", Tktnvc: "9900000000001", Cpnbvc: 1, Pnrcde: "ZZAAAA", Nmelst: "ONE", Nmefst: "A MR", Qntybt: 1, Wghtbt: 33, Qtotbt: 1, Wtotbt: 33, Clssvc: "Y", Timeis: 2611011200, Totpax: 1, Seatpx: "1A", Arrivl: "DPS"},
			{Cpnkey: "9900000000002/1", Tktnvc: "9900000000002", Cpnbvc: 1, Pnrcde: "ZZAAAA", Nmelst: "TWO", Nmefst: "B MS", Qntybt: 1, Wghtbt: 35},
			{Cpnkey: "9900000000003/2", Tktnvc: "9900000000003", Cpnbvc: 2, Pnrcde: "ZZBBBB", Nmelst: "THREE", Nmefst: "C MR", Qntybt: 2, Wghtbt: 70},
		}}
	if _, err := smr.InsertOne(ctx, fake); err != nil {
		t.Fatal(err)
	}
	defer func() {
		smr.DeleteOne(ctx, bson.M{"prmkey": key})
		chk.DeleteMany(ctx, bson.M{"prmkey": key})
		files := db.Collection(fncMnfsmr.FileBucket + ".files")
		cur, _ := files.Find(ctx, bson.M{"metadata.prmkey": key})
		var fs []bson.M
		_ = cur.All(ctx, &fs)
		for _, f := range fs {
			_ = fileBucket().Delete(ctx, f["_id"])
		}
		t.Logf("dibersihkan: %d file GridFS", len(fs))
	}()
	c1, c2, c3 := fake.Suslst[0].Cpnkey, fake.Suslst[1].Cpnkey, fake.Suslst[2].Cpnkey

	engine := func(permit string) *gin.Engine {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("claims", &modelUser.UserJWT{Username: "LIVE" + permit[len(permit)-6:], Role: role,
				FormatKey: []string{"SUPER"}, PermitKey: []string{permit, "PMT:FLIGHT:MANIFEST:DETAIL:VIEW"}})
		})
		r.GET("/cases", ManifestCheckCases)
		r.GET("/case", ManifestCheckCase)
		r.POST("/save", ManifestCheckSave)
		r.POST("/submit", ManifestCheckSubmit)
		r.GET("/file/:id", ManifestCheckFile)
		r.POST("/file-delete", ManifestCheckFileDelete)
		r.GET("/template", ManifestCheckTemplate)
		r.POST("/upload", ManifestCheckUpload)
		return r
	}
	admin, station := engine(PmtCheckReview), engine(PmtCheckSubmit)
	const q = "tab=SURCHARGE&date_start=2026-12-08&date_end=2026-12-08&airline=ZZ"
	call := func(e *gin.Engine, method, path string, body io.Reader, ctype string) (int, []byte) {
		req := httptest.NewRequest(method, path, body)
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	type casesOut struct {
		Cases struct {
			Rows   []checkRow     `json:"rows"`
			Total  int            `json:"total"`
			Counts map[string]int `json:"counts"`
		} `json:"cases"`
	}
	list := func(e *gin.Engine, extra string) casesOut {
		t.Helper()
		code, raw := call(e, "GET", "/cases?"+q+extra, nil, "")
		var out casesOut
		if code != 200 || json.Unmarshal(raw, &out) != nil {
			t.Fatalf("cases %d %s", code, raw)
		}
		return out
	}
	postJSON := func(e *gin.Engine, path string, body any) (int, string) {
		b, _ := json.Marshal(body)
		code, raw := call(e, "POST", path+"?tab=SURCHARGE", bytes.NewReader(b), "application/json")
		return code, string(raw)
	}

	// 1. Admin melihat 3 kasus NC tanpa STATION; station belum melihat apa-apa
	if out := list(admin, ""); out.Cases.Total != 3 || out.Cases.Counts["not_clear"] != 3 || out.Cases.Rows[0].Station != "" {
		t.Fatalf("admin awal %+v", out.Cases)
	}
	if out := list(station, "&departure=PEN"); out.Cases.Total != 0 {
		t.Fatalf("station sebelum SIGN harus kosong: %+v", out.Cases)
	}

	// 2. Admin mengisi SIGN: 2 kupon station PEN, 1 kupon SUB
	str := func(v string) *string { return &v }
	code, raw := postJSON(admin, "/save", map[string]any{"items": []checkEdit{
		{Key: key, Cpn: c1, Sign: str("PENP8E"), Staff: str("AHMAD FITRI"), Comment: str("SURCHARGE BAGGAGE"), Region: str("Malaysia"), Sent: str("04-Nov-26"), Bagtag: str("855072")},
		{Key: key, Cpn: c2, Sign: str("penp8e")},
		{Key: key, Cpn: c3, Sign: str("SUBGAD")},
	}})
	if code != 200 || !strings.Contains(raw, `"changed":3`) {
		t.Fatalf("admin save %d %s", code, raw)
	}
	pen := list(station, "&departure=PEN")
	if pen.Cases.Total != 2 || !pen.Cases.Rows[0].CanSubmit || pen.Cases.Rows[0].CanEdit || pen.Cases.Rows[0].Station != "PEN" {
		t.Fatalf("station PEN %+v", pen.Cases)
	}
	if r := pen.Cases.Rows[0]; r.Region != "MALAYSIA" || r.Sent != 261104 || r.Staff != "AHMAD FITRI" || r.Surcharge != "Suspect" || r.Arrive != "DPS" {
		t.Errorf("isian admin %+v", r)
	}

	// 3. Station mengirim settlement + 2 file untuk 2 kupon sekaligus
	submit := func(e *gin.Engine, cpns []string, settle string, files map[string][]byte) (int, string) {
		body := &bytes.Buffer{}
		w := multipart.NewWriter(body)
		w.WriteField("key", key)
		for _, c := range cpns {
			w.WriteField("cpn", c)
		}
		w.WriteField("settlement", settle)
		for name, data := range files {
			fw, _ := w.CreateFormFile("file", name)
			fw.Write(data)
		}
		w.Close()
		code, raw := call(e, "POST", "/submit?tab=SURCHARGE&departure=PEN", body, w.FormDataContentType())
		return code, string(raw)
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{1}, 100)...)
	if code, raw := submit(station, []string{c1, c2}, "APPROVED BY DATUK", map[string][]byte{"fake.pdf": []byte("MZ\x90")}); code != 400 {
		t.Errorf("pdf palsu harus ditolak: %d %s", code, raw)
	}
	if code, raw := submit(station, []string{c1}, "tanpa file", nil); code != 400 {
		t.Errorf("tanpa file harus ditolak: %d %s", code, raw)
	}
	if code, raw := submit(station, []string{c3}, "bukan station saya", map[string][]byte{"a.png": png}); code != 400 {
		t.Errorf("kupon station lain harus ditolak: %d %s", code, raw)
	}
	code, raw = submit(station, []string{c1, c2}, "APPROVED BY DATUK CHANDRAN", map[string][]byte{"bukti.png": png, "email.txt": []byte("Dear team,\nsudah bayar.")})
	if code != 200 || !strings.Contains(raw, `"files":2`) {
		t.Fatalf("submit %d %s", code, raw)
	}
	pen = list(station, "&departure=PEN")
	if pen.Cases.Counts["process"] != 2 || len(pen.Cases.Rows[0].Files) != 2 || pen.Cases.Rows[0].Settlement != "APPROVED BY DATUK CHANDRAN" {
		t.Fatalf("setelah submit %+v", pen.Cases)
	}
	if q := list(station, "&departure=PEN&queue=1"); q.Cases.Total != 0 {
		t.Errorf("antrian station (NC) harus kosong: %d", q.Cases.Total)
	}
	if q := list(admin, "&queue=1"); q.Cases.Total != 2 {
		t.Errorf("antrian admin (P) = %d", q.Cases.Total)
	}

	// 4. Buka file: station & admin boleh, isinya sama
	var pngID string
	for _, f := range pen.Cases.Rows[0].Files {
		if f.Type == "png" {
			pngID = f.ID
		}
	}
	code, body := call(station, "GET", "/file/"+pngID+"?tab=SURCHARGE&departure=PEN", nil, "")
	if code != 200 || !bytes.Equal(body, png) {
		t.Fatalf("file station %d (%d byte)", code, len(body))
	}
	if code, _ := call(station, "GET", "/file/"+pngID+"?tab=SURCHARGE&departure=SUB", nil, ""); code != 404 {
		t.Errorf("station lain tidak boleh membuka file: %d", code)
	}

	// 5. Review admin: NC tanpa alasan ditolak, dengan alasan boleh; C
	if code, raw := postJSON(admin, "/save", map[string]any{"items": []checkEdit{{Key: key, Cpn: c1, Status: "NC"}}}); code != 400 {
		t.Errorf("NC tanpa alasan: %d %s", code, raw)
	}
	if code, raw := postJSON(admin, "/save", map[string]any{"items": []checkEdit{
		{Key: key, Cpn: c1, Status: "NC", Note: str("bukti kurang jelas")}, {Key: key, Cpn: c2, Status: "C"}}}); code != 200 {
		t.Fatalf("review %d %s", code, raw)
	}
	// File kupon Clear tidak bisa dihapus station; admin boleh, file tetap
	// ada karena masih dipakai kupon lain
	if code, raw := postJSON(station, "/file-delete", map[string]string{"key": key, "cpn": c2, "id": pngID}); code != 404 && code != 403 {
		t.Errorf("station hapus file kupon C: %d %s", code, raw)
	}
	if code, raw := postJSON(admin, "/file-delete", map[string]string{"key": key, "cpn": c2, "id": pngID}); code != 200 {
		t.Errorf("admin hapus file: %d %s", code, raw)
	}
	if code, _ := call(admin, "GET", "/file/"+pngID+"?tab=SURCHARGE", nil, ""); code != 200 {
		t.Errorf("file masih dipakai kupon 1 harus tetap ada: %d", code)
	}
	code, raw2 := call(admin, "GET", "/case?tab=SURCHARGE&key="+key+"&cpn="+c1, nil, "")
	var detail struct {
		Case    checkRow                    `json:"case"`
		History []mdlMnfsmr.MdlMnfchkHistry `json:"history"`
	}
	_ = json.Unmarshal(raw2, &detail)
	if code != 200 || detail.Case.Status != "NC" || len(detail.History) != 3 || detail.History[2].Noteck != "bukti kurang jelas" {
		t.Errorf("detail %d %+v", code, detail)
	}

	// 6. Template + upload: kolom sheet, link file, status P ditolak
	code, raw2 = call(admin, "GET", "/template?"+q+"&link_base=https://icda.example.com", nil, "")
	rows, err := readCheckCSV(raw2)
	if code != 200 || err != nil || len(rows) != 4 {
		t.Fatalf("template %d %v %s", code, err, raw2)
	}
	col := func(name string) int { return slices.Index(rows[0], name) }
	if rows[0][2] != "STATION" || col("SENT EMAIL") < 0 || col("FILES") < 0 {
		t.Fatalf("header %v", rows[0])
	}
	var row1 []string
	for _, r := range rows[1:] {
		if r[1] == c1 {
			row1 = r
		}
	}
	if row1[col("CPN")] != "C01" || row1[col("SENT EMAIL")] != "04-Nov-26" || row1[col("DOI")] != "01-Nov-26" ||
		!strings.Contains(row1[col("FILES")], "https://icda.example.com/private/manifest-file/") || row1[col("MONTH")] != "2026-12" {
		t.Errorf("baris template %v", row1)
	}
	toCSV := func(rs [][]string) string {
		b := &bytes.Buffer{}
		w := csv.NewWriter(b)
		w.Comma = ';'
		w.WriteAll(rs)
		return b.String()
	}
	upload := func(text string, save bool) (int, checkUpload) {
		body := &bytes.Buffer{}
		w := multipart.NewWriter(body)
		fw, _ := w.CreateFormFile("file", "check.csv")
		fw.Write([]byte(text))
		w.Close()
		s := "0"
		if save {
			s = "1"
		}
		code, raw := call(admin, "POST", "/upload?tab=SURCHARGE&save="+s, body, w.FormDataContentType())
		var out struct {
			Upload checkUpload `json:"upload"`
		}
		_ = json.Unmarshal(raw, &out)
		return code, out.Upload
	}
	if code, up := upload(toCSV(rows), false); code != 200 || up.Changed != 0 || up.Valid != 3 || up.Rejected != 0 {
		t.Errorf("template apa adanya: %d %+v", code, up)
	}
	edit := [][]string{rows[0]}
	for _, r := range rows[1:] {
		r2 := slices.Clone(r)
		switch r[1] {
		case c3:
			r2[col("COMMENT")], r2[col("STATUS")] = "'=cek ulang", "C"
		case c1:
			r2[col("STATUS")] = "P" // admin tidak boleh mengisi P
		}
		edit = append(edit, r2)
	}
	code, up := upload(toCSV(edit), true)
	if code != 200 || up.Changed != 1 || up.Rejected != 1 || !up.Saved {
		t.Fatalf("upload %d %+v", code, up)
	}
	var doc mfChk
	_ = chk.FindOne(ctx, bson.M{"tabnme": "SURCHARGE", "prmkey": key, "cpnkey": c3}).Decode(&doc)
	if doc.Statck != "C" || doc.Coment != "=cek ulang" || doc.Stncde != "SUB" {
		t.Errorf("dokumen upload %+v", doc)
	}

	// 7. Insight flight uji: 3 kasus, 2 C (c2, c3), 1 NC (c1)
	var tab mfTab
	for _, x := range manifestTabs {
		if x.Key == "SURCHARGE" {
			tab = x
		}
	}
	s := mfScope{tab: tab, format: modelUser.UserFormats{}, pre: bson.M{"airlfl": bson.M{"$in": bson.A{"ZZ"}}},
		from: day, to: day, fromT: dayOf(day), toT: dayOf(day)}
	res, err := manifestBuild(s, 0)
	if err != nil || res.Check == nil || res.Check.Total != 3 || res.Check.Clear != 2 || res.Check.NotClear != 1 {
		t.Fatalf("insight %v %+v", err, res.Check)
	}
	t.Logf("insight: %+v", *res.Check)
}
