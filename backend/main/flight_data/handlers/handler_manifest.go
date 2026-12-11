package handlerFlight

// ============================================================
// Flight Data > Manifest: insight per kasus (docs/flight/07-manifest-cases.md).
//
// Tab yang boleh dibuka = format manifest yang dipegang role user:
//   ALL -> Overview, TICKET, INFANT, PAPER, BAGGAGE, SURCHARGE,
//   SEATASSIGN, WCHR, IR, CREW, JEDDAH, PALL -> Booked vs flown,
//   ERROR -> Data check.
// Filter baris format ikut dipasang, jadi user Infant tidak bisa melihat
// angka penumpang lain. Tanpa baseline: fokus ke kasus dalam rentang tanggal.
//
// Sumber:
//   - Overview : psglst_psgsmr (penerbangan fisik, sama dengan Revenue)
//   - Tab kasus: summary per flight mnfest_mnfsmr (handler_manifest_summary.go),
//                penumpang per flight dari psglst_psgdtl
//                (handler_manifest_flight.go)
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
	manifestMaxDays  = 31   // tab yang membaca psgdtl mentah (Overview)
	manifestSmrDays  = 3660 // tab berbasis summary per flight: ringan, boleh "All"
	manifestCaseRows = 500  // baris daftar kasus yang dikirim ke tabel
	manifestTopItems = 30   // item per daftar sebaran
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
	{Key: "OVERVIEW", Title: "Overview", DefaultDays: 7, MaxDays: manifestMaxDays, Formats: []string{"ALL"}},
	{Key: "TICKET", Title: "Ticket", DefaultDays: 7, MaxDays: manifestSmrDays, Formats: []string{"TICKET"}},
	{Key: "INFANT", Title: "Infant", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"INFANT"}},
	{Key: "PAPER", Title: "Paper ticket", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"PAPER"}},
	{Key: "BAGGAGE", Title: "Baggage & EBT", DefaultDays: 7, MaxDays: manifestSmrDays, Formats: []string{"BAGGAGE"}},
	{Key: "SURCHARGE", Title: "Surcharge", DefaultDays: 7, MaxDays: manifestSmrDays, Formats: []string{"SURCHARGE"}},
	{Key: "SEATASSIGN", Title: "Seat assignment", DefaultDays: 7, MaxDays: manifestSmrDays, Formats: []string{"SEATASSIGN"}},
	{Key: "WCHR", Title: "Wheelchair", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"WCHR"}},
	{Key: "IR", Title: "Irregularity", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"IR"}},
	{Key: "CREW", Title: "Staff & non-rev", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"CREW"}},
	{Key: "JEDDAH", Title: "Jeddah", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"JEDDAH"}},
	{Key: "BOOKED", Title: "Booked vs flown", DefaultDays: 7, MaxDays: manifestSmrDays, Formats: []string{"PALL"}},
	{Key: "DATACHECK", Title: "Data check", DefaultDays: 30, MaxDays: manifestSmrDays, Formats: []string{"ERROR"}},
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
	Unit     string           `json:"unit"` // isi baris: flight | case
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
	// Tab summary: waktu rebuild terbaru (YYMMDDHHmm) dan tanggal di
	// rentang yang summary-nya belum dibangun
	Updated int64   `json:"updated,omitempty"`
	Missing []int32 `json:"missing,omitempty"`
	// Tab dengan status pemeriksaan (Clear / Not clear) yang diisi user
	Check *mfCheck `json:"check,omitempty"`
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

// Filter role + airline/departure. pre = nama field lama (psgdtl, psgsmr &
// summary), app = nama aplikasi (untuk pipeline penerbangan fisik).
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
	airlines, departs := manifestCodes(pre)
	c.JSON(http.StatusOK, gin.H{"tabs": tabs, "first_date": rng[0], "last_date": rng[1], "max_days": manifestMaxDays,
		"airlines": airlines, "departures": departs})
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
	var fe mfForbidden
	if errors.As(err, &fe) {
		c.JSON(http.StatusForbidden, gin.H{"error": fe.msg})
		return
	}
	log.Printf("manifest insight gagal: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "manifest insight not available"})
}

// limit = jumlah baris kasus (0 = semua, untuk download)
func manifestBuild(s mfScope, limit int) (mfResult, error) {
	res := mfResult{Tab: s.tab.Key, From: s.from, To: s.to, Breakdowns: []mfBreak{}, Kpis: []mfKpi{}}
	var err error
	if s.tab.Key == "OVERVIEW" {
		err = manifestOverview(s, &res, limit)
	} else {
		err = manifestSummary(s, &res, limit)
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

func caseNote(c mfCases, limit int) string {
	unit := c.Unit
	if unit == "" {
		unit = "case"
	}
	if c.Total == 0 {
		return fmt.Sprintf("No %ss in this period", unit)
	}
	note := plural(float64(c.Total), unit, unit+"s")
	if c.FlagNote != "" && c.Flagged > 0 {
		note += fmt.Sprintf(", %d need checking (%s) and are listed first", c.Flagged, strings.ToLower(c.FlagNote))
	}
	if limit > 0 && c.Total > limit {
		note += fmt.Sprintf(". Showing the first %d, download for all", limit)
	}
	return note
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
