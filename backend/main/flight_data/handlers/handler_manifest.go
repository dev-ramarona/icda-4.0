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
	Formats     []string `json:"-"`
}

var manifestTabs = []mfTab{
	{Key: "OVERVIEW", Title: "Overview", DefaultDays: 7, Formats: []string{"ALL"}},
	{Key: "INFANT", Title: "Infant", DefaultDays: 30, Formats: []string{"INFANT"}},
	{Key: "PAPER", Title: "Paper ticket", DefaultDays: 30, Formats: []string{"PAPER"}},
	{Key: "BAGGAGE", Title: "Baggage & EBT", DefaultDays: 7, Formats: []string{"BAGGAGE", "SURCHARGE"}},
	{Key: "WCHR", Title: "Wheelchair", DefaultDays: 30, Formats: []string{"WCHR"}},
	{Key: "IR", Title: "Irregularity", DefaultDays: 30, Formats: []string{"IR"}},
	{Key: "CREW", Title: "Staff & non-rev", DefaultDays: 30, Formats: []string{"CREW"}},
	{Key: "DATACHECK", Title: "Data check", DefaultDays: 30, Formats: []string{"ERROR"}},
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
	if endT.Sub(startT) > (manifestMaxDays-1)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("rentang tanggal maksimal %d hari", manifestMaxDays)})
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
	cond    bson.M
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
		cond: bson.M{"isitif": "INF"}, flown: true,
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
		cond: bson.M{"codels": bson.M{"$regex": "TKT"}}, flown: true,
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
		cond: bson.M{"isitwc": "WCHR"}, flown: true,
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
		cond: bson.M{"isitir": "IR"}, flown: true,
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
		cond: bson.M{"isitnr": bson.M{"$in": bson.A{"STAFF", "NONREV"}}}, flown: true,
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
		cond: bson.M{"mnfest": "NOT CLEAR"}, flown: false,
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
	cursor, err := table.Find(ctx, s.detailMatch(def.cond, def.flown),
		options.Find().SetProjection(project).SetLimit(manifestMaxRows+1))
	if err != nil {
		return err
	}
	var rows []bson.M
	if err = cursor.All(ctx, &rows); err != nil {
		return err
	}
	if len(rows) > manifestMaxRows {
		return mfUserError{fmt.Sprintf("more than %d rows in this range, choose fewer days", manifestMaxRows)}
	}
	pax, _, err := s.basePax()
	if err != nil {
		return err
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
// Bagasi & EBT: per PNR per flight (total bagasi lama = per PNR)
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
	EbtKg  float64 `bson:"ebt_kg"`
	Unpaid float64 `bson:"unpaid"` // kg di atas jatah gratis + bayar
}

func manifestBaggage(s mfScope, res *mfResult, limit int) error {
	isBG := bson.M{"$eq": bson.A{"$gpcdae", "BG"}}
	pnrs := mongo.Pipeline{
		{{Key: "$match", Value: s.detailMatch(nil, true)}},
		{{Key: "$group", Value: bson.M{
			"_id":    bson.M{"d": "$datefl", "a": "$airlfl", "n": "$flnbfl", "o": "$depart", "p": "$pnrcde"},
			"route":  bson.M{"$first": "$routfl"},
			"lead":   bson.M{"$first": bson.M{"$concat": bson.A{bson.M{"$ifNull": bson.A{"$nmelst", ""}}, ", ", bson.M{"$ifNull": bson.A{"$nmefst", ""}}}}},
			"pax":    bson.M{"$sum": 1},
			"bags":   bson.M{"$max": num("qtotbt")},
			"weight": bson.M{"$max": num("wtotbt")},
			"free":   bson.M{"$max": num("ftotbt")},
			"paid":   bson.M{"$max": num("ptotbt")},
			"ebt":    bson.M{"$sum": bson.M{"$cond": bson.A{isBG, 1, 0}}},
			"ebt_kg": bson.M{"$sum": bson.M{"$cond": bson.A{isBG, num("wgbgae"), 0}}},
		}}},
		{{Key: "$addFields", Value: bson.M{"unpaid": bson.M{"$max": bson.A{0,
			bson.M{"$subtract": bson.A{"$weight", bson.M{"$add": bson.A{"$free", "$paid"}}}}}}}}},
	}
	var all []bagPnr
	if err := reportAggregate(detailCollection, pnrs, &all); err != nil {
		return err
	}
	pax, _, err := s.basePax()
	if err != nil {
		return err
	}

	var withBags, bags, weight, free, paid, over, unpaidN, unpaidKg, ebt, ebtKg, paxBags float64
	perDay, perDayFlag := map[int32]float64{}, map[int32]float64{}
	dep, airl, route, unpaidRoute := newTally(), newTally(), newTally(), newTally()
	cases := []bagPnr{}
	for _, p := range all {
		ebt += p.Ebt
		ebtKg += p.EbtKg
		if p.Weight <= 0 {
			continue
		}
		fkey := fmt.Sprint(p.ID.Date, p.ID.Airline, p.ID.Number, p.ID.Dep)
		withBags++
		paxBags += p.Pax
		bags += p.Bags
		weight += p.Weight
		free += p.Free
		paid += p.Paid
		if p.Weight > p.Free {
			over++
		}
		flagged := p.Unpaid > 0
		perDay[p.ID.Date] += p.Weight
		dep.add(p.ID.Dep, p.Weight, flagged, fkey)
		airl.add(p.ID.Airline, p.Weight, flagged, fkey)
		route.add(p.Route, p.Weight, flagged, fkey)
		if flagged {
			unpaidN++
			unpaidKg += p.Unpaid
			perDayFlag[p.ID.Date]++
			unpaidRoute.add(p.Route, p.Unpaid, true, fkey)
			cases = append(cases, p)
		}
	}
	used := 0.0
	if free > 0 {
		used = weight / free * 100
	}
	res.Kpis = []mfKpi{
		{Key: "pnrs", Label: "PNRs with checked baggage", Value: withBags, Unit: "count",
			Hint: fmt.Sprintf("%.0f passengers in these PNRs", paxBags)},
		{Key: "bags", Label: "Bags", Value: bags, Unit: "count"},
		{Key: "weight", Label: "Baggage weight", Value: weight, Unit: "kg"},
		{Key: "perpax", Label: "Kg per 100 passengers", Value: per100(weight, pax), Unit: "rate"},
		{Key: "used", Label: "Free allowance used", Value: used, Unit: "percent",
			Hint: "Baggage weight ÷ free allowance of the same PNRs"},
		{Key: "over", Label: "PNRs over free allowance", Value: over, Unit: "count"},
		{Key: "ebt", Label: "EBT bought (baggage EMD)", Value: ebt, Unit: "count",
			Hint: fmt.Sprintf("%.0f kg bought. Price not shown", ebtKg)},
		{Key: "unpaid", Label: "Over allowance, not paid", Value: unpaidN, Unit: "count", Flag: true,
			Hint: fmt.Sprintf("%.0f kg above free allowance + paid baggage", unpaidKg)},
	}
	res.Trend = mfTrend{Label: "Baggage weight (kg)", FlagLabel: "PNRs not paid"}
	for _, d := range s.days() {
		res.Trend.Points = append(res.Trend.Points, mfPoint{Date: d, Value: perDay[d], Flagged: perDayFlag[d]})
	}
	flights := func(t *tally) func(string) string {
		return func(k string) string { return plural(float64(len(t.sub[k])), "flight", "flights") }
	}
	res.Breakdowns = []mfBreak{
		{Key: "unpaid_route", Title: "Unpaid excess by route", Unit: "kg", Items: unpaidRoute.items(flights(unpaidRoute))},
		{Key: "departure", Title: "Weight by departure", Unit: "kg", Items: dep.items(flights(dep))},
		{Key: "route", Title: "Weight by route", Unit: "kg", Items: route.items(flights(route))},
		{Key: "airline", Title: "Weight by airline", Unit: "kg", Items: airl.items(flights(airl))},
	}

	sort.Slice(cases, func(i, j int) bool { return cases[i].Unpaid > cases[j].Unpaid })
	res.Cases = mfCases{
		Title: "PNRs over allowance, not paid", Total: len(cases), Flagged: len(cases),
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
	for i, p := range cases {
		if limit > 0 && i >= limit {
			break
		}
		res.Cases.Rows = append(res.Cases.Rows, map[string]any{
			"date": p.ID.Date, "flight": p.ID.Airline + "-" + p.ID.Number, "route": p.Route,
			"pnr": p.ID.Pnr, "passenger": strings.TrimSuffix(p.Lead, ", "), "pax": p.Pax,
			"bags": p.Bags, "weight": p.Weight, "free": p.Free, "paid": p.Paid,
			"unpaid": p.Unpaid, "ebt": p.Ebt,
		})
	}
	res.Cases.Note = caseNote(res.Cases, limit)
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
