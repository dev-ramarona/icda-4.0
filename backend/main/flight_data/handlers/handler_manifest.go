package handlerFlight

// ============================================================
// Flight Data > Manifest: insight per kasus (docs/flight/07-manifest-cases.md).
//
// Tab yang boleh dibuka = format manifest yang dipegang role user:
//   ALL -> Overview, INFANT -> Infant, PAPER -> Paper ticket,
//   BAGGAGE/SURCHARGE -> Baggage & EBT, WCHR, IR, CREW, ERROR -> Data check.
// Filter baris format ikut dipasang, jadi user Infant tidak bisa melihat
// angka penumpang lain. Tanpa baseline: fokus ke kasus dalam rentang tanggal.
//
// Sumber:
//   - Overview: psglst_psgsmr (penerbangan fisik, sama dengan Revenue)
//   - Kasus   : psglst_psgdtl. Kasus jarang (infant, paper, WCHR, IR, crew,
//               NOT CLEAR) dibaca ke memori lalu dihitung di Go; bagasi
//               diagregasi di Mongo per PNR (total bagasi lama = per PNR,
//               diulang di setiap penumpang PNR itu).
// Tidak ada uang: harga EBT tidak diambil.
// ============================================================

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	manifestMaxDays  = 31
	manifestMaxRows  = 200000 // baris kasus jarang yang boleh dibaca ke memori
	manifestCaseRows = 500    // baris daftar kasus yang dikirim ke tabel
	manifestTopItems = 30     // item per daftar sebaran
)

// Satu tab insight. Formats = segmen terakhir key format yang membuka tab.
type mfTab struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	DefaultDays int      `json:"default_days"`
	MaxDays     int      `json:"max_days"`
	Formats     []string `json:"-"`
}

var manifestTabs = []mfTab{
	// Baggage membaca semua penumpang flown (bukan kasus jarang): di server
	// 34 juta baris, 7 hari sudah ~1,8 juta penumpang, jadi dibatasi 7 hari.
	{Key: "OVERVIEW", Title: "Overview", DefaultDays: 7, MaxDays: manifestMaxDays, Formats: []string{"ALL"}},
	{Key: "INFANT", Title: "Infant", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"INFANT"}},
	{Key: "PAPER", Title: "Paper ticket", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"PAPER"}},
	{Key: "BAGGAGE", Title: "Baggage & EBT", DefaultDays: 3, MaxDays: 7, Formats: []string{"BAGGAGE", "SURCHARGE"}},
	{Key: "WCHR", Title: "Wheelchair", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"WCHR"}},
	{Key: "IR", Title: "Irregularity", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"IR"}},
	{Key: "CREW", Title: "Staff & non-rev", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"CREW"}},
	{Key: "DATACHECK", Title: "Data check", DefaultDays: 30, MaxDays: manifestMaxDays, Formats: []string{"ERROR"}},
}

// ------------------------------------------------------------
// Bentuk respons (sama untuk semua tab, supaya frontend generik)
// ------------------------------------------------------------

type mfKpi struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"` // count | percent | kg | rate (per 100 pax) | hours
	Hint  string  `json:"hint,omitempty"`
	Flag  bool    `json:"flag,omitempty"` // angka "perlu dicek" (merah kalau > 0)
}
type mfItem struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail,omitempty"`
	Flag   bool    `json:"flag,omitempty"`
}
type mfBreak struct {
	Key   string   `json:"key"`
	Title string   `json:"title"`
	Unit  string   `json:"unit"`
	Items []mfItem `json:"items"`
}
type mfPoint struct {
	Date    int32   `json:"date"`
	Value   float64 `json:"value"`
	Flagged float64 `json:"flagged"`
}
type mfTrend struct {
	Label     string    `json:"label"`
	FlagLabel string    `json:"flag_label,omitempty"`
	Points    []mfPoint `json:"points"`
}
type mfColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Kind  string `json:"kind"` // text | number | date
}
type mfCases struct {
	Title    string           `json:"title"`
	Note     string           `json:"note"`
	Total    int              `json:"total"`
	Flagged  int              `json:"flagged"`
	Columns  []mfColumn       `json:"columns"`
	Rows     []map[string]any `json:"rows"`
	FlagNote string           `json:"flag_note,omitempty"`
}
type mfResult struct {
	Tab        string    `json:"tab"`
	From       int32     `json:"from"`
	To         int32     `json:"to"`
	Kpis       []mfKpi   `json:"kpis"`
	Trend      mfTrend   `json:"trend"`
	Breakdowns []mfBreak `json:"breakdowns"`
	Cases      mfCases   `json:"cases"`
}

// ------------------------------------------------------------
// Scope: tab, format, role, filter, tanggal
// ------------------------------------------------------------

type mfScope struct {
	tab        mfTab
	format     modelUser.UserFormats
	pre        bson.M // filter role + airline + departure (nama field lama)
	app        bson.M // filter yang sama dengan nama field aplikasi (psgsmr)
	from, to   int32
	fromT, toT time.Time
}

// Format manifest user per segmen terakhir key (ALL, INFANT, ...)
func manifestFormats(claims *modelUser.UserJWT) (map[string]modelUser.UserFormats, error) {
	formats, err := allowedDetailFormats(claims)
	if err != nil {
		return nil, err
	}
	out := map[string]modelUser.UserFormats{}
	for _, f := range formats {
		if f.Sub != "MANIFEST" {
			continue
		}
		out[f.Key[strings.LastIndex(f.Key, ":")+1:]] = f
	}
	return out, nil
}

// Tab yang boleh dibuka + format yang membukanya
func userTabs(formats map[string]modelUser.UserFormats) ([]mfTab, map[string]modelUser.UserFormats) {
	tabs := []mfTab{}
	byTab := map[string]modelUser.UserFormats{}
	for _, t := range manifestTabs {
		for _, name := range t.Formats {
			if f, ok := formats[name]; ok {
				tabs = append(tabs, t)
				byTab[t.Key] = f
				break
			}
		}
	}
	return tabs, byTab
}

// Filter role + airline/departure. pre = nama field lama (psgdtl & psgsmr),
// app = nama aplikasi (untuk pipeline penerbangan fisik).
func manifestPre(c *gin.Context) (pre, app bson.M, ok bool) {
	app, ok = revenueBase(c)
	if !ok {
		return nil, nil, false
	}
	pre, post := splitFilter(app)
	if len(post) > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "role filter cannot be applied to manifest data, ask the admin to update the role"})
		return nil, nil, false
	}
	return pre, app, true
}

// Tanggal pertama / terakhir data detail penumpang (index datefl)
func detailDateRange(pre bson.M) ([2]int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(detailCollection)
	var out [2]int32
	for i, dir := range []int{1, -1} {
		var row struct {
			Date int32 `bson:"datefl"`
		}
		opts := options.FindOne().SetSort(bson.D{{Key: "datefl", Value: dir}}).SetProjection(bson.M{"datefl": 1})
		err := table.FindOne(ctx, pre, opts).Decode(&row)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out[i] = row.Date
	}
	return out, nil
}

func manifestScope(c *gin.Context) (mfScope, bool) {
	var s mfScope
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return s, false
	}
	formats, err := manifestFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return s, false
	}
	tabs, byTab := userTabs(formats)
	if len(tabs) == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "no manifest insight for this role"})
		return s, false
	}
	key := strings.ToUpper(c.DefaultQuery("tab", tabs[0].Key))
	idx := slices.IndexFunc(tabs, func(t mfTab) bool { return t.Key == key })
	if idx < 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "tab tidak tersedia untuk user ini"})
		return s, false
	}
	s.tab, s.format = tabs[idx], byTab[tabs[idx].Key]
	handlerPublic.SetLogTarget(c, s.tab.Key)

	if s.pre, s.app, ok = manifestPre(c); !ok {
		return s, false
	}

	// Tanggal: default = DefaultDays terakhir yang ada datanya
	end, endT, errEnd := parseDateOperating(c.Query("date_end"))
	if c.Query("date_end") == "" {
		rng, err := detailDateRange(s.pre)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "data not available"})
			return s, false
		}
		endT, errEnd = dayOf(rng[1]), nil
		if rng[1] == 0 {
			endT = time.Now()
		}
		end = yymmddOf(endT)
	}
	start, startT, errStart := parseDateOperating(c.Query("date_start"))
	if c.Query("date_start") == "" {
		startT, errStart = endT.AddDate(0, 0, -(s.tab.DefaultDays-1)), nil
		start = yymmddOf(startT)
	}
	if errStart != nil || errEnd != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tanggal tidak valid (YYYY-MM-DD)"})
		return s, false
	}
	if endT.Before(startT) {
		start, end, startT, endT = end, start, endT, startT
	}
	if endT.Sub(startT) > time.Duration(s.tab.MaxDays-1)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s: up to %d days, choose a shorter range", s.tab.Title, s.tab.MaxDays)})
		return s, false
	}
	s.from, s.to, s.fromT, s.toT = start, end, startT, endT
	return s, true
}

// Filter psgdtl untuk satu kasus: role/filter + tanggal + kondisi kasus +
// filter baris format. flown = hanya segmen yang diterbangkan.
func (s mfScope) detailMatch(cond bson.M, flown bool) bson.M {
	conds := bson.A{bson.M{"datefl": bson.M{"$gte": s.from, "$lte": s.to}}}
	for k, v := range s.pre {
		conds = append(conds, bson.M{k: v})
	}
	if flown {
		conds = append(conds, bson.M{"isitfl": "F"})
	}
	if len(cond) > 0 {
		conds = append(conds, cond)
	}
	conds = append(conds, formatConds(s.format.Filters)...)
	return bson.M{"$and": conds}
}

// Penumpang & flight flown (PDC) di psgsmr untuk rentang & filter yang sama:
// penyebut "per 100 penumpang".
func (s mfScope) basePax() (pax, flights float64, err error) {
	match := bson.M{"datefl": bson.M{"$gte": s.from, "$lte": s.to}, "flstat": "PDC"}
	for k, v := range s.pre {
		addCond(match, k, v)
	}
	var rows []struct {
		Pax     float64 `bson:"pax"`
		Flights float64 `bson:"flights"`
	}
	err = reportAggregate(flightCollection, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.M{"_id": nil, "pax": bson.M{"$sum": num("totpax")}, "flights": bson.M{"$sum": 1}}}},
	}, &rows)
	if err == nil && len(rows) > 0 {
		pax, flights = rows[0].Pax, rows[0].Flights
	}
	return pax, flights, err
}

// Semua tanggal di rentang (trend tanpa lubang)
func (s mfScope) days() []int32 {
	out := []int32{}
	for d := s.fromT; !d.After(s.toT); d = d.AddDate(0, 0, 1) {
		out = append(out, yymmddOf(d))
	}
	return out
}

// ------------------------------------------------------------
// Endpoint
// ------------------------------------------------------------

// GET /flight/manifest-options: tab yang boleh dibuka + rentang data
func ManifestOptions(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	formats, err := manifestFormats(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	tabs, _ := userTabs(formats)
	pre, _, ok := manifestPre(c)
	if !ok {
		return
	}
	rng, err := detailDateRange(pre)
	if err != nil {
		log.Printf("manifest options gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "data not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tabs": tabs, "first_date": rng[0], "last_date": rng[1], "max_days": manifestMaxDays})
}

// GET /flight/manifest-insight?tab=&date_start=&date_end=&airline=&departure=
func ManifestInsight(c *gin.Context) {
	s, ok := manifestScope(c)
	if !ok {
		return
	}
	res, err := manifestBuild(s, manifestCaseRows)
	if err != nil {
		manifestFail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"insight": res})
}

// GET /flight/manifest-cases/download: semua baris daftar kasus tab tsb
func ManifestCasesDownload(c *gin.Context) {
	s, ok := manifestScope(c)
	if !ok {
		return
	}
	res, err := manifestBuild(s, 0)
	if err != nil {
		manifestFail(c, err)
		return
	}
	cols := make([]handlerPublic.CSVColumn, 0, len(res.Cases.Columns))
	for _, col := range res.Cases.Columns {
		kind := handlerPublic.CSVText
		switch col.Kind {
		case "date":
			kind = handlerPublic.CSVDate
		case "number":
			kind = handlerPublic.CSVNumber
		}
		cols = append(cols, handlerPublic.CSVColumn{Key: col.Key, Label: col.Label, Kind: kind})
	}
	rows := make([][]string, 0, len(res.Cases.Rows))
	for _, r := range res.Cases.Rows {
		rows = append(rows, handlerPublic.CSVRow(bson.M(r), cols))
	}
	name := fmt.Sprintf("manifest-%s-%d-%d", strings.ToLower(s.tab.Key), s.from, s.to)
	handlerPublic.WriteCSV(c, name, cols, rows)
}

// Kesalahan yang boleh dibaca user (rentang terlalu besar) vs server
type mfUserError struct{ msg string }

func (e mfUserError) Error() string { return e.msg }

func manifestFail(c *gin.Context, err error) {
	var ue mfUserError
	if errors.As(err, &ue) {
		c.JSON(http.StatusBadRequest, gin.H{"error": ue.msg})
		return
	}
	log.Printf("manifest insight gagal: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "manifest insight not available"})
}

// limit = jumlah baris kasus (0 = semua, untuk download)
func manifestBuild(s mfScope, limit int) (mfResult, error) {
	res := mfResult{Tab: s.tab.Key, From: s.from, To: s.to, Breakdowns: []mfBreak{}, Kpis: []mfKpi{}}
	var err error
	switch s.tab.Key {
	case "OVERVIEW":
		err = manifestOverview(s, &res, limit)
	case "BAGGAGE":
		err = manifestBaggage(s, &res, limit)
	default:
		err = manifestSmall(s, &res, limit)
	}
	if res.Cases.Rows == nil {
		res.Cases.Rows = []map[string]any{}
	}
	return res, err
}

// ------------------------------------------------------------
// Helper hitung
// ------------------------------------------------------------

// tally: hitungan per kunci (+ jumlah yang ditandai)
type tally struct {
	n    map[string]float64
	flag map[string]float64
	sub  map[string]map[string]bool // mis. flight unik per kunci
}

func newTally() *tally {
	return &tally{n: map[string]float64{}, flag: map[string]float64{}, sub: map[string]map[string]bool{}}
}

func (t *tally) add(key string, v float64, flagged bool, sub string) {
	if key == "" {
		key = "-"
	}
	t.n[key] += v
	if flagged {
		t.flag[key] += v
	}
	if sub != "" {
		if t.sub[key] == nil {
			t.sub[key] = map[string]bool{}
		}
		t.sub[key][sub] = true
	}
}

// items: terbesar dulu. detail(key) boleh nil.
func (t *tally) items(detail func(key string) string) []mfItem {
	out := make([]mfItem, 0, len(t.n))
	for k, v := range t.n {
		it := mfItem{Key: k, Label: k, Value: v, Flag: t.flag[k] > 0}
		if detail != nil {
			it.Detail = detail(k)
		}
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > manifestTopItems {
		out = out[:manifestTopItems]
	}
	return out
}

func per100(n, pax float64) float64 {
	if pax <= 0 {
		return 0
	}
	return n / pax * 100
}

func plural(n float64, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%.0f %s", n, one)
	}
	return fmt.Sprintf("%.0f %s", n, many)
}

// Identitas flight dari baris psgdtl
func rowFlight(r bson.M) (key, label string) {
	airline, number, dep := str(r, "airlfl"), str(r, "flnbfl"), str(r, "depart")
	return fmt.Sprint(r["datefl"], airline, number, dep), airline + "-" + number
}

func rowName(r bson.M) string {
	last, first := str(r, "nmelst"), str(r, "nmefst")
	if first == "" {
		return last
	}
	return last + ", " + first
}

func toInt32(v any) int32 {
	switch x := v.(type) {
	case int32:
		return x
	case int64:
		return int32(x)
	case float64:
		return int32(x)
	case int:
		return int32(x)
	}
	return 0
}

// ------------------------------------------------------------
// Kasus jarang: dibaca ke memori lalu dihitung di Go
// ------------------------------------------------------------

type mfSmall struct {
	cond  bson.M
	index string // index psgdtl untuk kasus ini (hint), lihat EnsureManifestIndexes
	// Kondisi yang dibentuk saat query (Paper: daftar nilai codels ber-TKT)
	dynamic func(ctx context.Context, table *mongo.Collection) (bson.M, error)
	flown   bool
	fields  []string
	columns []mfColumn
	// isi kolom tambahan + alasan ditandai ("" = tidak ditandai)
	row func(r bson.M, out map[string]any) (flag string)
	// KPI, trend, sebaran (dipanggil setelah semua baris dibaca)
	finish func(st *smallStats, pax float64, res *mfResult)
}

// Kumpulan hitungan umum kasus jarang
type smallStats struct {
	rows       []bson.M
	flags      []string
	total      float64
	flagged    float64
	flights    map[string]float64 // jumlah kasus per flight
	perDay     map[int32]float64
	perDayFlag map[int32]float64
	route, dep *tally
	arr, airl  *tally
	extra      map[string]*tally // sebaran khusus tab
}

var baseColumns = []mfColumn{
	{Key: "date", Label: "Date", Kind: "date"},
	{Key: "flight", Label: "Flight", Kind: "text"},
	{Key: "route", Label: "Route", Kind: "text"},
	{Key: "pnr", Label: "PNR", Kind: "text"},
	{Key: "passenger", Label: "Passenger", Kind: "text"},
}
var baseFields = []string{"datefl", "airlfl", "flnbfl", "depart", "arrivl", "routfl", "pnrcde", "nmelst", "nmefst", "prmkey"}

var dobRe = regexp.MustCompile(`^(\d{2})([A-Z]{3})(\d{2})$`)

// Umur (tahun penuh) dari tanggal lahir "01APR26" pada tanggal terbang
func infantAge(dob string, flown time.Time) (int, bool) {
	m := dobRe.FindStringSubmatch(strings.TrimSpace(dob))
	if m == nil {
		return 0, false
	}
	born, err := time.Parse("02Jan06", m[1]+m[2][:1]+strings.ToLower(m[2][1:])+m[3])
	if err != nil {
		return 0, false
	}
	if born.After(flown) {
		born = born.AddDate(-100, 0, 0)
	}
	// Bandingkan bulan & tanggal (bukan YearDay, yang bergeser di tahun kabisat)
	age := flown.Year() - born.Year()
	if flown.Month() < born.Month() || (flown.Month() == born.Month() && flown.Day() < born.Day()) {
		age--
	}
	return age, true
}

var smallTabs = map[string]mfSmall{
	"INFANT": {
		index: "isitif_1_datefl_1",
		cond:  bson.M{"isitif": "INF"}, flown: true,
		fields: []string{"tktnif", "statif", "clssif", "paxsif"},
		columns: []mfColumn{
			{Key: "infant", Label: "Infant", Kind: "text"},
			{Key: "birth_date", Label: "Birth date", Kind: "text"},
			{Key: "age", Label: "Age", Kind: "number"},
			{Key: "infant_ticket", Label: "Infant ticket", Kind: "text"},
			{Key: "infant_status", Label: "Ticket status", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			parts := strings.Split(str(r, "paxsif"), ",")
			dob := ""
			if len(parts) >= 3 {
				dob = parts[len(parts)-1]
				out["infant"] = strings.Join(parts[:len(parts)-1], ", ")
			} else {
				out["infant"] = str(r, "paxsif")
			}
			out["birth_date"] = dob
			out["infant_ticket"] = str(r, "tktnif")
			out["infant_status"] = str(r, "statif")
			flags := []string{}
			if age, ok := infantAge(dob, dayOf(toInt32(r["datefl"]))); ok {
				out["age"] = age
				if age >= 2 {
					flags = append(flags, "Age 2+ (child fare)")
				}
			}
			if str(r, "tktnif") == "" {
				flags = append(flags, "No infant ticket")
			}
			return strings.Join(flags, "; ")
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			age2, noTkt := 0.0, 0.0
			for _, f := range st.flags {
				if strings.Contains(f, "Age 2+") {
					age2++
				}
				if strings.Contains(f, "No infant ticket") {
					noTkt++
				}
			}
			res.Kpis = []mfKpi{
				{Key: "infants", Label: "Infants flown", Value: st.total, Unit: "count"},
				{Key: "rate", Label: "Infants per 100 passengers", Value: per100(st.total, pax), Unit: "rate"},
				{Key: "flights", Label: "Flights with infants", Value: float64(len(st.flights)), Unit: "count"},
				{Key: "age2", Label: "Aged 2 or older", Value: age2, Unit: "count", Flag: true,
					Hint: "Age at flight date from the birth date on the infant record; 2+ should pay a child fare"},
				{Key: "noticket", Label: "Without infant ticket", Value: noTkt, Unit: "count", Flag: true},
			}
			res.Trend = mfTrend{Label: "Infants", FlagLabel: "Need checking"}
			res.Breakdowns = []mfBreak{
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
				{Key: "departure", Title: "Departure", Unit: "count", Items: st.dep.items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
				{Key: "status", Title: "Infant ticket status", Unit: "count", Items: st.extra["status"].items(nil)},
			}
			res.Cases.Title = "Infants"
			res.Cases.FlagNote = "Aged 2+ or without infant ticket"
		},
	},
	"PAPER": {
		index: "codels_1_datefl_1",
		// codels = daftar kode digabung ("F|CM|TKT"), TKT bisa di mana saja.
		// Regex langsung membaca seluruh index (34 juta baris = lewat 1 menit),
		// jadi ambil dulu nilai codels unik (DISTINCT_SCAN, ribuan key), saring
		// yang mengandung TKT, lalu cari dengan $in (index tepat sasaran).
		dynamic: paperCond, flown: true,
		fields: []string{"tktnvc", "statvc", "hmeloc", "agtdie", "codels"},
		columns: []mfColumn{
			{Key: "ticket", Label: "Ticket", Kind: "text"},
			{Key: "coupon_status", Label: "Coupon status", Kind: "text"},
			{Key: "issued_at", Label: "Issued at", Kind: "text"},
			{Key: "agent", Label: "Agent", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			out["ticket"] = str(r, "tktnvc")
			out["coupon_status"] = str(r, "statvc")
			out["issued_at"] = str(r, "hmeloc")
			out["agent"] = str(r, "agtdie")
			return ""
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			res.Kpis = []mfKpi{
				{Key: "paper", Label: "Paper tickets flown", Value: st.total, Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(st.total, pax), Unit: "rate"},
				{Key: "offices", Label: "Issuing offices", Value: float64(len(st.extra["office"].n)), Unit: "count"},
				{Key: "flights", Label: "Flights with paper tickets", Value: float64(len(st.flights)), Unit: "count"},
			}
			res.Trend = mfTrend{Label: "Paper tickets"}
			res.Breakdowns = []mfBreak{
				{Key: "office", Title: "Issuing office", Unit: "count", Items: st.extra["office"].items(nil)},
				{Key: "agent", Title: "Agent", Unit: "count", Items: st.extra["agent"].items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
			}
			res.Cases.Title = "Paper tickets"
		},
	},
	"WCHR": {
		index: "isitwc_1_datefl_1",
		cond:  bson.M{"isitwc": "WCHR"}, flown: true,
		fields: []string{"clssfl", "seatpx"},
		columns: []mfColumn{
			{Key: "class", Label: "Class", Kind: "text"},
			{Key: "seat", Label: "Seat", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			out["class"], out["seat"] = str(r, "clssfl"), str(r, "seatpx")
			return ""
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			most := 0.0
			for _, v := range st.flights {
				most = max(most, v)
			}
			res.Kpis = []mfKpi{
				{Key: "wchr", Label: "Wheelchair passengers", Value: st.total, Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(st.total, pax), Unit: "rate"},
				{Key: "flights", Label: "Flights with wheelchair", Value: float64(len(st.flights)), Unit: "count"},
				{Key: "most", Label: "Most on one flight", Value: most, Unit: "count"},
			}
			res.Trend = mfTrend{Label: "Wheelchair passengers"}
			res.Breakdowns = []mfBreak{
				{Key: "departure", Title: "Departure", Unit: "count", Items: st.dep.items(nil)},
				{Key: "arrival", Title: "Arrival", Unit: "count", Items: st.arr.items(nil)},
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
			}
			res.Cases.Title = "Wheelchair passengers"
		},
	},
	"IR": {
		index: "isitir_1_datefl_1",
		cond:  bson.M{"isitir": "IR"}, flown: true,
		fields: []string{"codeir", "airlir", "flnbir", "dateir"},
		columns: []mfColumn{
			{Key: "ir_code", Label: "IR code", Kind: "text"},
			{Key: "irregularity", Label: "Irregularity", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			out["ir_code"] = str(r, "codeir")
			if code := str(r, "codeir"); code != "" {
				out["irregularity"] = fmt.Sprintf("%s %s%s/%v", code, str(r, "airlir"), str(r, "flnbir"), r["dateir"])
			}
			return ""
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			res.Kpis = []mfKpi{
				{Key: "ir", Label: "Irregularity passengers", Value: st.total, Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(st.total, pax), Unit: "rate"},
				{Key: "flights", Label: "Flights affected", Value: float64(len(st.flights)), Unit: "count"},
				{Key: "codes", Label: "IR codes", Value: float64(len(st.extra["code"].n)), Unit: "count"},
			}
			res.Trend = mfTrend{Label: "Irregularity passengers"}
			res.Breakdowns = []mfBreak{
				{Key: "code", Title: "IR code", Unit: "count", Items: st.extra["code"].items(nil)},
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
				{Key: "departure", Title: "Departure", Unit: "count", Items: st.dep.items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
			}
			res.Cases.Title = "Irregularity passengers"
		},
	},
	"CREW": {
		index: "isitnr_1_datefl_1",
		cond:  bson.M{"isitnr": bson.M{"$in": bson.A{"STAFF", "NONREV"}}}, flown: true,
		fields: []string{"isitnr", "clssfl", "seatpx"},
		columns: []mfColumn{
			{Key: "type", Label: "Type", Kind: "text"},
			{Key: "class", Label: "Class", Kind: "text"},
			{Key: "seat", Label: "Seat", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			out["type"], out["class"], out["seat"] = str(r, "isitnr"), str(r, "clssfl"), str(r, "seatpx")
			return ""
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			typ := st.extra["type"].n
			res.Kpis = []mfKpi{
				{Key: "staff", Label: "Staff", Value: typ["STAFF"], Unit: "count"},
				{Key: "nonrev", Label: "Non-revenue", Value: typ["NONREV"], Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(st.total, pax), Unit: "rate"},
				{Key: "flights", Label: "Flights with staff / non-rev", Value: float64(len(st.flights)), Unit: "count"},
			}
			res.Trend = mfTrend{Label: "Staff & non-rev passengers"}
			res.Breakdowns = []mfBreak{
				{Key: "type", Title: "Type", Unit: "count", Items: st.extra["type"].items(nil)},
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
				{Key: "departure", Title: "Departure", Unit: "count", Items: st.dep.items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
			}
			res.Cases.Title = "Staff & non-rev passengers"
		},
	},
	"DATACHECK": {
		index: "mnfest_1_datefl_1",
		cond:  bson.M{"mnfest": "NOT CLEAR"}, flown: false,
		fields: []string{"tktnvc", "noterr", "noteup"},
		columns: []mfColumn{
			{Key: "ticket", Label: "Ticket", Kind: "text"},
			{Key: "reason", Label: "Why not clear", Kind: "text"},
			{Key: "filled_by", Label: "Filled by system", Kind: "text"},
		},
		row: func(r bson.M, out map[string]any) string {
			out["ticket"], out["filled_by"] = str(r, "tktnvc"), str(r, "noteup")
			out["reason"] = strings.ReplaceAll(str(r, "noterr"), "|", ", ")
			return "Not clear"
		},
		finish: func(st *smallStats, pax float64, res *mfResult) {
			res.Kpis = []mfKpi{
				{Key: "notclear", Label: "Manifest rows not clear", Value: st.total, Unit: "count", Flag: true},
				{Key: "flights", Label: "Flights affected", Value: float64(len(st.flights)), Unit: "count"},
				{Key: "reasons", Label: "Different reasons", Value: float64(len(st.extra["reason"].n)), Unit: "count"},
			}
			res.Trend = mfTrend{Label: "Rows not clear", FlagLabel: "Not clear"}
			res.Breakdowns = []mfBreak{
				{Key: "reason", Title: "Reason", Unit: "count", Items: st.extra["reason"].items(nil)},
				{Key: "departure", Title: "Departure", Unit: "count", Items: st.dep.items(nil)},
				{Key: "airline", Title: "Airline", Unit: "count", Items: st.airl.items(nil)},
				{Key: "route", Title: "Route", Unit: "count", Items: st.route.items(nil)},
			}
			res.Cases.Title = "Rows not clear"
			res.Cases.FlagNote = "All rows here are not clear"
		},
	},
}

// Kunci sebaran khusus tab
var smallExtra = map[string]map[string]func(r bson.M) []string{
	"INFANT": {"status": func(r bson.M) []string { return []string{str(r, "statif")} }},
	"PAPER": {
		"office": func(r bson.M) []string { return []string{str(r, "hmeloc")} },
		"agent":  func(r bson.M) []string { return []string{str(r, "agtdie")} },
	},
	"IR":   {"code": func(r bson.M) []string { return []string{str(r, "codeir")} }},
	"CREW": {"type": func(r bson.M) []string { return []string{str(r, "isitnr")} }},
	"DATACHECK": {"reason": func(r bson.M) []string {
		out := []string{}
		for _, p := range strings.Split(str(r, "noterr"), "|") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}},
}

var paperRe = regexp.MustCompile("TKT")

func paperCond(ctx context.Context, table *mongo.Collection) (bson.M, error) {
	var values []string
	if err := table.Distinct(ctx, "codels", bson.M{}).Decode(&values); err != nil {
		return nil, err
	}
	in := bson.A{}
	for _, v := range values {
		if paperRe.MatchString(v) {
			in = append(in, v)
		}
	}
	return bson.M{"codels": bson.M{"$in": in}}, nil
}

// findCases: baca baris kasus memakai index kasus (hint). Kalau index belum
// ada (mis. masih dibangun), query diulang tanpa hint.
func findCases(ctx context.Context, table *mongo.Collection, match, project bson.M, index string) ([]bson.M, error) {
	run := func(hint bool) ([]bson.M, error) {
		opts := options.Find().SetProjection(project).SetLimit(manifestMaxRows + 1)
		if hint && index != "" {
			opts.SetHint(index)
		}
		cursor, err := table.Find(ctx, match, opts)
		if err != nil {
			return nil, err
		}
		var rows []bson.M
		err = cursor.All(ctx, &rows)
		return rows, err
	}
	rows, err := run(true)
	if err != nil && index != "" && strings.Contains(strings.ToLower(err.Error()), "hint") {
		log.Printf("index %s belum ada, query tanpa hint: %v", index, err)
		rows, err = run(false)
	}
	return rows, err
}

func manifestSmall(s mfScope, res *mfResult, limit int) error {
	def, ok := smallTabs[s.tab.Key]
	if !ok {
		return fmt.Errorf("tab %s belum ada", s.tab.Key)
	}
	project := bson.M{"_id": 0}
	for _, f := range append(slices.Clone(baseFields), def.fields...) {
		project[f] = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(detailCollection)

	// Penyebut (psgsmr) dihitung bersamaan dengan baca kasus (psgdtl)
	var pax float64
	paxErr := make(chan error, 1)
	go func() {
		var err error
		pax, _, err = s.basePax()
		paxErr <- err
	}()

	cond := def.cond
	if def.dynamic != nil {
		var err error
		if cond, err = def.dynamic(ctx, table); err != nil {
			return err
		}
	}
	rows, err := findCases(ctx, table, s.detailMatch(cond, def.flown), project, def.index)
	if err != nil {
		return err
	}
	if err := <-paxErr; err != nil {
		return err
	}
	if len(rows) > manifestMaxRows {
		return mfUserError{fmt.Sprintf("more than %d rows in this range, choose fewer days", manifestMaxRows)}
	}

	st := &smallStats{
		flights: map[string]float64{}, perDay: map[int32]float64{}, perDayFlag: map[int32]float64{},
		route: newTally(), dep: newTally(), arr: newTally(), airl: newTally(), extra: map[string]*tally{},
	}
	for k := range smallExtra[s.tab.Key] {
		st.extra[k] = newTally()
	}
	type caseRow struct {
		flag string
		row  map[string]any
	}
	cases := make([]caseRow, 0, len(rows))
	for _, r := range rows {
		fkey, flabel := rowFlight(r)
		out := map[string]any{
			"date": r["datefl"], "flight": flabel, "route": str(r, "routfl"),
			"pnr": str(r, "pnrcde"), "passenger": rowName(r),
		}
		flag := def.row(r, out)
		out["flag"] = flag
		flagged := flag != ""
		day := toInt32(r["datefl"])

		st.rows = append(st.rows, r)
		st.flags = append(st.flags, flag)
		st.total++
		st.flights[fkey]++
		st.perDay[day]++
		if flagged {
			st.flagged++
			st.perDayFlag[day]++
		}
		st.route.add(str(r, "routfl"), 1, flagged, fkey)
		st.dep.add(str(r, "depart"), 1, flagged, fkey)
		st.arr.add(str(r, "arrivl"), 1, flagged, fkey)
		st.airl.add(str(r, "airlfl"), 1, flagged, fkey)
		for k, keys := range smallExtra[s.tab.Key] {
			for _, key := range keys(r) {
				st.extra[k].add(key, 1, flagged, fkey)
			}
		}
		cases = append(cases, caseRow{flag, out})
	}

	def.finish(st, pax, res)
	for _, d := range s.days() {
		res.Trend.Points = append(res.Trend.Points, mfPoint{Date: d, Value: st.perDay[d], Flagged: st.perDayFlag[d]})
	}
	// Detail "n flights" di setiap item sebaran
	for i := range res.Breakdowns {
		for j := range res.Breakdowns[i].Items {
			it := &res.Breakdowns[i].Items[j]
			var t *tally
			switch res.Breakdowns[i].Key {
			case "route":
				t = st.route
			case "departure":
				t = st.dep
			case "arrival":
				t = st.arr
			case "airline":
				t = st.airl
			default:
				t = st.extra[res.Breakdowns[i].Key]
			}
			if t != nil {
				detail := plural(float64(len(t.sub[it.Key])), "flight", "flights")
				if f := t.flag[it.Key]; f > 0 && res.Cases.FlagNote != "" {
					detail += fmt.Sprintf(" · %.0f need checking", f)
				}
				it.Detail = detail
			}
		}
	}

	// Daftar kasus: yang ditandai dulu, lalu tanggal & flight
	sort.SliceStable(cases, func(i, j int) bool {
		fi, fj := cases[i].flag != "", cases[j].flag != ""
		if fi != fj {
			return fi
		}
		di, dj := toInt32(cases[i].row["date"]), toInt32(cases[j].row["date"])
		if di != dj {
			return di < dj
		}
		return fmt.Sprint(cases[i].row["flight"]) < fmt.Sprint(cases[j].row["flight"])
	})
	res.Cases.Total, res.Cases.Flagged = len(cases), int(st.flagged)
	res.Cases.Columns = append(slices.Clone(baseColumns), def.columns...)
	if res.Cases.FlagNote != "" {
		res.Cases.Columns = append(res.Cases.Columns, mfColumn{Key: "flag", Label: "Need checking", Kind: "text"})
	}
	for i, cr := range cases {
		if limit > 0 && i >= limit {
			break
		}
		res.Cases.Rows = append(res.Cases.Rows, cr.row)
	}
	res.Cases.Note = caseNote(res.Cases, limit)
	return nil
}

func caseNote(c mfCases, limit int) string {
	if c.Total == 0 {
		return "No cases in this period"
	}
	note := plural(float64(c.Total), "case", "cases")
	if c.FlagNote != "" {
		note += fmt.Sprintf(", %d need checking (%s) and are listed first", c.Flagged, strings.ToLower(c.FlagNote))
	}
	if limit > 0 && c.Total > limit {
		note += fmt.Sprintf(". Showing the first %d, download for all", limit)
	}
	return note
}

// ------------------------------------------------------------
// Bagasi & EBT: per PNR per flight (total bagasi lama = per PNR).
// Semua hitungan di Mongo ($facet), yang dikirim ke backend hanya hasil
// ringkas: di server, 7 hari bisa ratusan ribu PNR.
// ------------------------------------------------------------

type bagPnr struct {
	ID struct {
		Date    int32  `bson:"d"`
		Airline string `bson:"a"`
		Number  string `bson:"n"`
		Dep     string `bson:"o"`
		Pnr     string `bson:"p"`
	} `bson:"_id"`
	Route  string  `bson:"route"`
	Lead   string  `bson:"lead"`
	Pax    float64 `bson:"pax"`
	Bags   float64 `bson:"bags"`
	Weight float64 `bson:"weight"`
	Free   float64 `bson:"free"`
	Paid   float64 `bson:"paid"`
	Ebt    float64 `bson:"ebt"`
	Unpaid float64 `bson:"unpaid"` // kg di atas jatah gratis + bayar
}

type bagGroup struct {
	Key     any     `bson:"_id"`
	Value   float64 `bson:"value"`
	Flagged float64 `bson:"flagged"`
	Flights float64 `bson:"flights"`
}

type bagTotals struct {
	Pnrs     float64 `bson:"pnrs"`
	Pax      float64 `bson:"pax"`
	Bags     float64 `bson:"bags"`
	Weight   float64 `bson:"weight"`
	Free     float64 `bson:"free"`
	Paid     float64 `bson:"paid"`
	Over     float64 `bson:"over"`
	UnpaidN  float64 `bson:"unpaid_n"`
	UnpaidKg float64 `bson:"unpaid_kg"`
	Ebt      float64 `bson:"ebt"`
	EbtKg    float64 `bson:"ebt_kg"`
}

type bagFacet struct {
	Totals      []bagTotals `bson:"totals"`
	Days        []bagGroup  `bson:"days"`
	Departure   []bagGroup  `bson:"departure"`
	Route       []bagGroup  `bson:"route"`
	Airline     []bagGroup  `bson:"airline"`
	UnpaidRoute []bagGroup  `bson:"unpaid_route"`
	Cases       []bagPnr    `bson:"cases"`
}

// Batas baris kasus di dalam $facet (dokumen hasil maks 16 MB)
const bagCaseMax = 20000

func manifestBaggage(s mfScope, res *mfResult, limit int) error {
	isBG := bson.M{"$eq": bson.A{"$gpcdae", "BG"}}
	str := func(f string) bson.M { return bson.M{"$toString": bson.M{"$ifNull": bson.A{f, ""}}} }
	cond := func(c any, then, otherwise any) bson.M { return bson.M{"$cond": bson.A{c, then, otherwise}} }
	hasBag := bson.M{"$gt": bson.A{"$weight", 0}}
	unpaid := bson.M{"$gt": bson.A{"$unpaid", 0}}
	// Sebaran: total per kunci, jumlah flight unik, dan yang perlu dicek
	group := func(key any, value, flagged any) mongo.Pipeline {
		return mongo.Pipeline{
			{{Key: "$group", Value: bson.M{"_id": key, "value": bson.M{"$sum": value},
				"flagged": bson.M{"$sum": flagged}, "fl": bson.M{"$addToSet": "$fkey"}}}},
			{{Key: "$project", Value: bson.M{"value": 1, "flagged": 1, "flights": bson.M{"$size": "$fl"}}}},
			{{Key: "$sort", Value: bson.D{{Key: "value", Value: -1}, {Key: "_id", Value: 1}}}},
			{{Key: "$limit", Value: manifestTopItems}},
		}
	}
	withBags := func(p mongo.Pipeline) mongo.Pipeline {
		return append(mongo.Pipeline{{{Key: "$match", Value: bson.M{"weight": bson.M{"$gt": 0}}}}}, p...)
	}
	caseLimit := bagCaseMax
	if limit > 0 {
		caseLimit = limit
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: s.detailMatch(nil, true)}},
		{{Key: "$group", Value: bson.M{
			"_id":    bson.M{"d": "$datefl", "a": "$airlfl", "n": "$flnbfl", "o": "$depart", "p": "$pnrcde"},
			"route":  bson.M{"$first": "$routfl"},
			"lead":   bson.M{"$first": bson.M{"$concat": bson.A{str("$nmelst"), ", ", str("$nmefst")}}},
			"pax":    bson.M{"$sum": 1},
			"bags":   bson.M{"$max": num("qtotbt")},
			"weight": bson.M{"$max": num("wtotbt")},
			"free":   bson.M{"$max": num("ftotbt")},
			"paid":   bson.M{"$max": num("ptotbt")},
			"ebt":    bson.M{"$sum": cond(isBG, 1, 0)},
			"ebt_kg": bson.M{"$sum": cond(isBG, num("wgbgae"), 0)},
		}}},
		{{Key: "$addFields", Value: bson.M{
			"unpaid": bson.M{"$max": bson.A{0, bson.M{"$subtract": bson.A{"$weight", bson.M{"$add": bson.A{"$free", "$paid"}}}}}},
			"fkey":   bson.M{"$concat": bson.A{str("$_id.d"), str("$_id.a"), str("$_id.n"), str("$_id.o")}},
		}}},
		{{Key: "$facet", Value: bson.M{
			"totals": mongo.Pipeline{{{Key: "$group", Value: bson.M{
				"_id":       nil,
				"pnrs":      bson.M{"$sum": cond(hasBag, 1, 0)},
				"pax":       bson.M{"$sum": cond(hasBag, "$pax", 0)},
				"bags":      bson.M{"$sum": cond(hasBag, "$bags", 0)},
				"weight":    bson.M{"$sum": "$weight"},
				"free":      bson.M{"$sum": cond(hasBag, "$free", 0)},
				"paid":      bson.M{"$sum": cond(hasBag, "$paid", 0)},
				"over":      bson.M{"$sum": cond(bson.M{"$and": bson.A{hasBag, bson.M{"$gt": bson.A{"$weight", "$free"}}}}, 1, 0)},
				"unpaid_n":  bson.M{"$sum": cond(unpaid, 1, 0)},
				"unpaid_kg": bson.M{"$sum": "$unpaid"},
				"ebt":       bson.M{"$sum": "$ebt"},
				"ebt_kg":    bson.M{"$sum": "$ebt_kg"},
			}}}},
			"days": withBags(mongo.Pipeline{{{Key: "$group", Value: bson.M{"_id": "$_id.d",
				"value": bson.M{"$sum": "$weight"}, "flagged": bson.M{"$sum": cond(unpaid, 1, 0)}}}}}),
			"departure": withBags(group("$_id.o", "$weight", "$unpaid")),
			"route":     withBags(group("$route", "$weight", "$unpaid")),
			"airline":   withBags(group("$_id.a", "$weight", "$unpaid")),
			"unpaid_route": append(mongo.Pipeline{{{Key: "$match", Value: bson.M{"unpaid": bson.M{"$gt": 0}}}}},
				group("$route", "$unpaid", "$unpaid")...),
			"cases": mongo.Pipeline{
				{{Key: "$match", Value: bson.M{"unpaid": bson.M{"$gt": 0}}}},
				{{Key: "$sort", Value: bson.D{{Key: "unpaid", Value: -1}}}},
				{{Key: "$limit", Value: caseLimit}},
				{{Key: "$project", Value: bson.M{"fkey": 0, "ebt_kg": 0}}},
			},
		}}},
	}

	var facet []bagFacet
	paxErr := make(chan error, 1)
	var pax float64
	go func() {
		var err error
		pax, _, err = s.basePax()
		paxErr <- err
	}()
	if err := reportAggregate(detailCollection, pipeline, &facet); err != nil {
		return err
	}
	if err := <-paxErr; err != nil {
		return err
	}
	f, t := bagFacet{}, bagTotals{}
	if len(facet) > 0 {
		f = facet[0]
	}
	if len(f.Totals) > 0 {
		t = f.Totals[0]
	}

	used := 0.0
	if t.Free > 0 {
		used = t.Weight / t.Free * 100
	}
	res.Kpis = []mfKpi{
		{Key: "pnrs", Label: "PNRs with checked baggage", Value: t.Pnrs, Unit: "count",
			Hint: fmt.Sprintf("%.0f passengers in these PNRs", t.Pax)},
		{Key: "bags", Label: "Bags", Value: t.Bags, Unit: "count"},
		{Key: "weight", Label: "Baggage weight", Value: t.Weight, Unit: "kg"},
		{Key: "perpax", Label: "Kg per 100 passengers", Value: per100(t.Weight, pax), Unit: "rate"},
		{Key: "used", Label: "Free allowance used", Value: used, Unit: "percent",
			Hint: "Baggage weight ÷ free allowance of the same PNRs"},
		{Key: "over", Label: "PNRs over free allowance", Value: t.Over, Unit: "count"},
		{Key: "ebt", Label: "EBT bought (baggage EMD)", Value: t.Ebt, Unit: "count",
			Hint: fmt.Sprintf("%.0f kg bought. Price not shown", t.EbtKg)},
		{Key: "unpaid", Label: "Over allowance, not paid", Value: t.UnpaidN, Unit: "count", Flag: true,
			Hint: fmt.Sprintf("%.0f kg above free allowance + paid baggage", t.UnpaidKg)},
	}

	res.Trend = mfTrend{Label: "Baggage weight (kg)", FlagLabel: "PNRs not paid"}
	byDay := map[int32]bagGroup{}
	for _, d := range f.Days {
		byDay[toInt32(d.Key)] = d
	}
	for _, d := range s.days() {
		res.Trend.Points = append(res.Trend.Points, mfPoint{Date: d, Value: byDay[d].Value, Flagged: byDay[d].Flagged})
	}

	items := func(rows []bagGroup) []mfItem {
		out := make([]mfItem, 0, len(rows))
		for _, r := range rows {
			key := fmt.Sprint(r.Key)
			if key == "" || key == "<nil>" {
				key = "-"
			}
			detail := plural(r.Flights, "flight", "flights")
			if r.Flagged > 0 {
				detail += fmt.Sprintf(" · %.0f kg not paid", r.Flagged)
			}
			out = append(out, mfItem{Key: key, Label: key, Value: r.Value, Detail: detail, Flag: r.Flagged > 0})
		}
		return out
	}
	res.Breakdowns = []mfBreak{
		{Key: "unpaid_route", Title: "Unpaid excess by route", Unit: "kg", Items: items(f.UnpaidRoute)},
		{Key: "departure", Title: "Weight by departure", Unit: "kg", Items: items(f.Departure)},
		{Key: "route", Title: "Weight by route", Unit: "kg", Items: items(f.Route)},
		{Key: "airline", Title: "Weight by airline", Unit: "kg", Items: items(f.Airline)},
	}

	res.Cases = mfCases{
		Title: "PNRs over allowance, not paid", Total: int(t.UnpaidN), Flagged: int(t.UnpaidN),
		FlagNote: "Over free allowance + paid baggage",
		Columns: []mfColumn{
			{Key: "date", Label: "Date", Kind: "date"},
			{Key: "flight", Label: "Flight", Kind: "text"},
			{Key: "route", Label: "Route", Kind: "text"},
			{Key: "pnr", Label: "PNR", Kind: "text"},
			{Key: "passenger", Label: "Lead passenger", Kind: "text"},
			{Key: "pax", Label: "Pax", Kind: "number"},
			{Key: "bags", Label: "Bags", Kind: "number"},
			{Key: "weight", Label: "Weight (kg)", Kind: "number"},
			{Key: "free", Label: "Free (kg)", Kind: "number"},
			{Key: "paid", Label: "Paid (kg)", Kind: "number"},
			{Key: "unpaid", Label: "Unpaid (kg)", Kind: "number"},
			{Key: "ebt", Label: "EBT", Kind: "number"},
		},
	}
	for _, p := range f.Cases {
		res.Cases.Rows = append(res.Cases.Rows, map[string]any{
			"date": p.ID.Date, "flight": p.ID.Airline + "-" + p.ID.Number, "route": p.Route,
			"pnr": p.ID.Pnr, "passenger": strings.TrimSuffix(p.Lead, ", "), "pax": p.Pax,
			"bags": p.Bags, "weight": p.Weight, "free": p.Free, "paid": p.Paid,
			"unpaid": p.Unpaid, "ebt": p.Ebt,
		})
	}
	res.Cases.Note = caseNote(res.Cases, limit)
	if limit == 0 && res.Cases.Total > bagCaseMax {
		res.Cases.Note += fmt.Sprintf(". Download holds the %d largest, choose fewer days for all", bagCaseMax)
	}
	return nil
}

// ------------------------------------------------------------
// Overview: penerbangan fisik dari psglst_psgsmr (tanpa uang)
// ------------------------------------------------------------

type ovFlight struct {
	Date    int32   `bson:"date_operating"`
	Airline string  `bson:"airline_operating"`
	Number  string  `bson:"flight_number_operating"`
	Route   string  `bson:"route_operating"`
	Dep     string  `bson:"departure"`
	Status  string  `bson:"flight_status"`
	Pax     float64 `bson:"total_passenger"`
	Seats   float64 `bson:"total_seat_configuration"`
	Hours   float64 `bson:"flight_hour"`
}

func manifestOverview(s mfScope, res *mfResult, limit int) error {
	app := cloneFind(s.app)
	addCond(app, "date_operating", bson.M{"$gte": s.from, "$lte": s.to})
	addCond(app, "flight_status", bson.M{"$in": bson.A{"PDC", "CANCEL"}})
	addCond(app, "region", bson.M{"$ne": charterRegion})
	pipeline := append(flightOperated(app), bson.D{{Key: "$project", Value: bson.M{
		"date_operating": 1, "airline_operating": 1, "flight_number_operating": 1,
		"route_operating": 1, "departure": 1, "flight_status": 1, "total_passenger": 1,
		"total_seat_configuration": 1, "flight_hour": 1}}})
	var rows []ovFlight
	if err := reportAggregate(flightCollection, pipeline, &rows); err != nil {
		return err
	}

	var flights, cancelled, pax, seats, hours float64
	perDay, perDayCancel := map[int32]float64{}, map[int32]float64{}
	route, dep, airl, cancelDep := newTally(), newTally(), newTally(), newTally()
	over := []ovFlight{}
	for _, f := range rows {
		fkey := fmt.Sprint(f.Date, f.Airline, f.Number, f.Route)
		if f.Status == "CANCEL" {
			cancelled++
			perDayCancel[f.Date]++
			cancelDep.add(f.Dep, 1, true, fkey)
			continue
		}
		flights++
		pax += f.Pax
		seats += f.Seats
		hours += f.Hours
		perDay[f.Date] += f.Pax
		route.add(f.Route, f.Pax, false, fkey)
		dep.add(f.Dep, 1, false, fkey)
		airl.add(f.Airline, f.Pax, false, fkey)
		if f.Seats > 0 && f.Pax > f.Seats {
			over = append(over, f)
		}
	}
	lf := 0.0
	if seats > 0 {
		lf = pax / seats * 100
	}
	perFlight := 0.0
	if flights > 0 {
		perFlight = pax / flights
	}
	res.Kpis = []mfKpi{
		{Key: "flights", Label: "Flights flown", Value: flights, Unit: "count"},
		{Key: "pax", Label: "Passengers flown", Value: pax, Unit: "count"},
		{Key: "lf", Label: "Load factor", Value: lf, Unit: "percent"},
		{Key: "ppf", Label: "Passengers per flight", Value: perFlight, Unit: "number"},
		{Key: "hours", Label: "Flight hours", Value: hours, Unit: "hours"},
		{Key: "cancelled", Label: "Cancelled flights", Value: cancelled, Unit: "count", Flag: true},
		{Key: "over", Label: "Passengers over seats", Value: float64(len(over)), Unit: "count", Flag: true,
			Hint: "Flights with more passengers than seats: seat configuration or manifest needs checking"},
	}
	res.Trend = mfTrend{Label: "Passengers flown", FlagLabel: "Cancelled flights"}
	for _, d := range s.days() {
		res.Trend.Points = append(res.Trend.Points, mfPoint{Date: d, Value: perDay[d], Flagged: perDayCancel[d]})
	}
	flightsOf := func(t *tally) func(string) string {
		return func(k string) string { return plural(float64(len(t.sub[k])), "flight", "flights") }
	}
	res.Breakdowns = []mfBreak{
		{Key: "route", Title: "Busiest routes (passengers)", Unit: "count", Items: route.items(flightsOf(route))},
		{Key: "departure", Title: "Busiest departure airports (flights)", Unit: "count", Items: dep.items(nil)},
		{Key: "airline", Title: "Airline (passengers)", Unit: "count", Items: airl.items(flightsOf(airl))},
		{Key: "cancel", Title: "Cancellations by airport", Unit: "count", Items: cancelDep.items(nil)},
	}

	sort.Slice(over, func(i, j int) bool { return over[i].Pax/over[i].Seats > over[j].Pax/over[j].Seats })
	res.Cases = mfCases{
		Title: "Passengers over seats", Total: len(over), Flagged: len(over),
		FlagNote: "More passengers than seats",
		Columns: []mfColumn{
			{Key: "date", Label: "Date", Kind: "date"},
			{Key: "flight", Label: "Flight", Kind: "text"},
			{Key: "route", Label: "Route", Kind: "text"},
			{Key: "pax", Label: "Passengers", Kind: "number"},
			{Key: "seats", Label: "Seats", Kind: "number"},
			{Key: "lf", Label: "LF %", Kind: "number"},
		},
	}
	for i, f := range over {
		if limit > 0 && i >= limit {
			break
		}
		res.Cases.Rows = append(res.Cases.Rows, map[string]any{
			"date": f.Date, "flight": f.Airline + "-" + f.Number, "route": f.Route,
			"pax": f.Pax, "seats": f.Seats, "lf": float64(int(f.Pax/f.Seats*1000)) / 10,
		})
	}
	res.Cases.Note = caseNote(res.Cases, limit)
	return nil
}

// EnsureManifestIndexes: index psglst_psgdtl untuk kasus jarang, supaya
// tab Infant/WCHR/IR/Crew/Data check/Paper tidak membaca semua penumpang
// di rentang tanggal. Hanya menambah index (struktur data tidak berubah,
// web lama tidak terpengaruh). Dibangun di belakang saat server start.
func EnsureManifestIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(detailCollection)
	models := []mongo.IndexModel{}
	for _, f := range []string{"isitif", "isitwc", "isitir", "isitnr", "mnfest", "codels"} {
		models = append(models, mongo.IndexModel{Keys: bson.D{{Key: f, Value: 1}, {Key: "datefl", Value: 1}}})
	}
	if _, err := table.Indexes().CreateMany(ctx, models); err != nil {
		log.Printf("index manifest %s gagal dibuat: %v", detailCollection, err)
	}
}
