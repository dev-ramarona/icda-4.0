package handlerFlight

// ============================================================
// Flight Data > Revenue (spesifikasi docs/flight, disesuaikan ke DB icda).
//
// Satuan hitung = penerbangan fisik (record join disatukan, lihat
// flightOperated). Aturan status:
//   - OPENCI dibuang (belum final)
//   - CANCEL tidak ikut hitungan apa pun (pax, revenue, kursi, jam, biaya),
//     hanya dipakai untuk persentase cancel
//   - status lain (PDC, CLOSE, FINAL) = flown, asal revenue > 0. Revenue 0
//     dibuang semua (PDC revenue 0 umumnya charter, CLOSE/FINAL bisa cancel)
//   - charter (region REG Charter) tidak masuk Revenue
//   - cancel % = cancelled / (flown + cancelled)
// Filter role ketat: filter yang tidak bisa dipasang ke data flight = 403.
// Kargo (cargo_crgsmr) tetap jadi referensi di insight & kolom cargo.
// ============================================================

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	charterRegion     = "REG Charter"
	revenueMaxValues  = 60 // nilai per filter (airline, region, ...)
	revenueAggMaxDays = 31 // rentang tabel Aggregates (span Day/Week/Month)
	revenueSub        = "REVENUE"
)

// ------------------------------------------------------------
// Filter
// ------------------------------------------------------------

// listParam: nilai dipisah koma (maks revenueMaxValues). upper untuk kode.
func listParam(c *gin.Context, key string, upper bool) ([]string, bool) {
	out := []string{}
	for _, v := range strings.Split(c.Query(key), ",") {
		v = strings.TrimSpace(v)
		if upper {
			v = strings.ToUpper(v)
		}
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	if len(out) > revenueMaxValues {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s: up to %d values", key, revenueMaxValues)})
		return nil, false
	}
	return out, true
}

// revenueBase: filter role (ketat) + airline / region / departure dari query
func revenueBase(c *gin.Context) (bson.M, bool) {
	find, ok := roleFilter(c)
	if !ok {
		return nil, false
	}
	for _, p := range []struct {
		key, field string
		upper      bool
	}{
		{"airline", "airline_operating", true},
		{"region", "region", false},
		{"departure", "departure", true},
	} {
		values, ok := listParam(c, p.key, p.upper)
		if !ok {
			return nil, false
		}
		if len(values) > 0 {
			addCond(find, p.field, bson.M{"$in": values})
		}
	}
	return find, true
}

// revenueScope: base + status bukan OPENCI + bukan charter (semua di field
// lama, jadi difilter sebelum proyeksi)
func revenueScope(find bson.M) bson.M {
	f := cloneFind(find)
	addCond(f, "flight_status", bson.M{"$ne": "OPENCI"})
	addCond(f, "region", bson.M{"$ne": charterRegion})
	return f
}

// revenueFlights: penerbangan fisik + penanda flown / cancelled. Hanya
// penerbangan flown (revenue > 0) dan cancelled yang lewat.
func revenueFlights(find bson.M) mongo.Pipeline {
	isCancel := bson.M{"$eq": bson.A{"$flight_status", "CANCEL"}}
	p := flightOperated(revenueScope(find))
	return append(p,
		bson.D{{Key: "$addFields", Value: bson.M{
			"cancelled": bson.M{"$cond": bson.A{isCancel, 1, 0}},
			"flown": bson.M{"$cond": bson.A{bson.M{"$and": bson.A{
				bson.M{"$not": bson.A{isCancel}},
				bson.M{"$gt": bson.A{"$total_revenue", 0}}}}, 1, 0}},
		}}},
		bson.D{{Key: "$match", Value: bson.M{"$or": bson.A{
			bson.M{"cancelled": 1}, bson.M{"flown": 1}}}}},
	)
}

// parseDay "2006-01-02" -> yymmdd + time
func parseDay(value string) (int32, time.Time, bool) {
	d, t, err := parseDateOperating(value)
	return d, t, err == nil
}

// ------------------------------------------------------------
// Filter options
// ------------------------------------------------------------

// GET /flight/revenue-options: pilihan filter + tanggal data pertama/terakhir
func RevenueOptions(c *gin.Context) {
	find, ok := roleFilter(c)
	if !ok {
		return
	}
	pre, _ := legacyMatch(revenueScope(find))
	type item struct {
		ID string `bson:"_id"`
	}
	var out []struct {
		Airlines   []item `bson:"airlines"`
		Departures []item `bson:"departures"`
		Regions    []item `bson:"regions"`
		Dates      []struct {
			Min int32 `bson:"min"`
			Max int32 `bson:"max"`
		} `bson:"dates"`
	}
	err := reportAggregate(flightCollection, mongo.Pipeline{
		{{Key: "$match", Value: pre}},
		{{Key: "$facet", Value: bson.M{
			"airlines":   bson.A{bson.M{"$group": bson.M{"_id": "$airlfl"}}},
			"departures": bson.A{bson.M{"$group": bson.M{"_id": "$depart"}}},
			"regions":    bson.A{bson.M{"$group": bson.M{"_id": "$provnc"}}},
			"dates": bson.A{bson.M{"$group": bson.M{"_id": nil,
				"min": bson.M{"$min": "$datefl"}, "max": bson.M{"$max": "$datefl"}}}},
		}}},
	}, &out)
	if err != nil {
		log.Printf("revenue options gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "filter options not available"})
		return
	}
	ids := func(items []item) []string {
		list := []string{}
		for _, i := range items {
			list = append(list, i.ID)
		}
		return cleanSorted(list)
	}
	resp := gin.H{"min": 0, "max": 0, "airlines": []string{}, "departures": []string{}, "regions": []string{}}
	if len(out) > 0 {
		resp["airlines"] = ids(out[0].Airlines)
		resp["departures"] = ids(out[0].Departures)
		resp["regions"] = ids(out[0].Regions)
		if len(out[0].Dates) > 0 {
			resp["min"], resp["max"] = out[0].Dates[0].Min, out[0].Dates[0].Max
			// Tanggal default: data Join Flight sudah masuk
			resp["ready"] = readyDate(out[0].Dates[0].Min, out[0].Dates[0].Max)
		}
	}
	c.JSON(http.StatusOK, resp)
}

// ------------------------------------------------------------
// Insight
// ------------------------------------------------------------

// Metrik jumlah satu kelompok (rasio dihitung frontend dari jumlah ini)
type revMetric struct {
	Key        any     `bson:"_id" json:"key"`
	Flights    float64 `bson:"flights" json:"flights"`
	Cancelled  float64 `bson:"cancelled" json:"cancelled"`
	Passengers float64 `bson:"passengers" json:"passengers"`
	Seats      float64 `bson:"seats" json:"seats"`
	Hours      float64 `bson:"hours" json:"hours"`
	Revenue    float64 `bson:"revenue" json:"revenue"`
	Nta        float64 `bson:"nta" json:"nta"`
	Yq         float64 `bson:"yq" json:"yq"`
	Yr         float64 `bson:"yr" json:"yr"`
	Cost       float64 `bson:"cost" json:"cost"`
	Profitable float64 `bson:"profitable" json:"profitable"`
	// Kargo (cargo_crgsmr), diisi terpisah, tidak pernah digabung dengan uang tiket
	Cargo        float64 `bson:"-" json:"cargo"`
	Weight       float64 `bson:"-" json:"weight"` // chargeable weight (kg)
	Awb          float64 `bson:"-" json:"awb"`
	Pieces       float64 `bson:"-" json:"pieces"`
	CargoFlights float64 `bson:"-" json:"cargo_flights"` // penerbangan berkargo
	// Joined = data Join Flight tanggal ini sudah masuk (history per hari)
	Joined bool `bson:"-" json:"joined"`
}

func (m *revMetric) add(o revMetric) {
	m.Flights += o.Flights
	m.Cancelled += o.Cancelled
	m.Passengers += o.Passengers
	m.Seats += o.Seats
	m.Hours += o.Hours
	m.Revenue += o.Revenue
	m.Nta += o.Nta
	m.Yq += o.Yq
	m.Yr += o.Yr
	m.Cost += o.Cost
	m.Profitable += o.Profitable
	m.Cargo += o.Cargo
	m.Weight += o.Weight
	m.Awb += o.Awb
	m.Pieces += o.Pieces
	m.CargoFlights += o.CargoFlights
}

// revMetricGroup: $group metrik; uang/pax/kursi/jam hanya dari flight flown
func revMetricGroup(id any) bson.D {
	flown := bson.M{"$eq": bson.A{"$flown", 1}}
	sumIf := func(field string) bson.M {
		return bson.M{"$sum": bson.M{"$cond": bson.A{flown, "$" + field, 0}}}
	}
	return bson.D{{Key: "$group", Value: bson.M{
		"_id":        id,
		"flights":    bson.M{"$sum": "$flown"},
		"cancelled":  bson.M{"$sum": "$cancelled"},
		"passengers": sumIf("total_passenger"),
		"seats":      sumIf("total_seat_configuration"),
		"hours":      sumIf("flight_hour"),
		"revenue":    sumIf("total_revenue"),
		"nta":        sumIf("total_fare_nta"),
		"yq":         sumIf("total_taxes_yq"),
		"yr":         sumIf("total_taxes_yr"),
		"cost":       sumIf("total_cost"),
		"profitable": bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$and": bson.A{flown,
			bson.M{"$gt": bson.A{"$total_revenue", "$total_cost"}}}}, 1, 0}}},
	}}}
}

// Stage pengurut hasil group (supaya respons stabil)
var sortByKey = bson.D{{Key: "$sort", Value: bson.M{"_id": 1}}}

func yymmddOf(t time.Time) int32 {
	n, _ := strconv.Atoi(t.Format("060102"))
	return int32(n)
}

func dayOf(d int32) time.Time {
	t, _ := time.Parse("060102", fmt.Sprintf("%06d", d))
	return t
}

func laterDay(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// GET /flight/revenue-insight?date&airline&region&departure
// Insight selalu satu hari, dengan pembanding dari hari-hari sebelumnya.
func RevenueInsight(c *gin.Context) {
	base, ok := revenueBase(c)
	if !ok {
		return
	}

	// Tanggal data pertama/terakhir (sesuai filter) untuk memotong periode
	pre, _ := legacyMatch(revenueScope(base))
	rng, err := flightDateRange(pre)
	if err != nil {
		log.Printf("rentang tanggal revenue gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}
	if rng[1] == 0 {
		c.JSON(http.StatusOK, gin.H{"empty": true})
		return
	}
	first := dayOf(rng[0])
	date, day, ok := parseDay(c.Query("date"))
	if !ok {
		date, day = rng[1], dayOf(rng[1])
	}

	// Periode: history (perbandingan hari/minggu/30 hari/bulan; 30 hari butuh
	// 60 hari ke belakang), prime time (30 hari),
	// baseline (30 hari sebelum tanggal dipilih)
	monthAgo := time.Date(day.Year(), day.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	histFrom := day.AddDate(0, 0, -59)
	if monthAgo.Before(histFrom) {
		histFrom = monthAgo
	}
	histFrom = laterDay(histFrom, first)
	primeFrom := laterDay(day.AddDate(0, 0, -29), first)
	baseFrom := laterDay(day.AddDate(0, 0, -30), first)
	baseTo := day.AddDate(0, 0, -1)

	withDates := func(from, to time.Time) bson.M {
		f := cloneFind(base)
		f["date_operating"] = bson.M{"$gte": yymmddOf(from), "$lte": yymmddOf(to)}
		return f
	}
	stage := func(d bson.D) bson.M { return bson.M{d[0].Key: d[0].Value} }

	type dayResult struct {
		Summary  []revMetric `bson:"summary"`
		Airlines []revMetric `bson:"airlines"`
		Regions  []revMetric `bson:"regions"`
		Routes   []revMetric `bson:"routes"`
	}
	type primeResult struct {
		Hours []revMetric `bson:"hours"`
		Slots []revMetric `bson:"slots"`
	}
	var (
		dayOut   []dayResult
		histOut  []revMetric
		primeOut []primeResult
		cargo    map[int32]cargoValue
		errs     = make(chan error, 4)
	)
	go func() {
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(day, day)),
			bson.D{{Key: "$facet", Value: bson.M{
				"summary":  bson.A{stage(revMetricGroup(nil))},
				"airlines": bson.A{stage(revMetricGroup("$airline_operating")), stage(sortByKey)},
				"regions":  bson.A{stage(revMetricGroup("$region")), stage(sortByKey)},
				"routes":   bson.A{stage(revMetricGroup("$route_operating")), stage(sortByKey)},
			}}}), &dayOut)
	}()
	go func() {
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(histFrom, day)),
			revMetricGroup("$date_operating"), sortByKey), &histOut)
	}()
	go func() {
		hour := bson.M{"$toString": bson.M{"$floor": bson.M{"$divide": bson.A{
			bson.M{"$mod": bson.A{"$time_operating", 10000}}, 100}}}}
		slot := bson.M{"$concat": bson.A{
			bson.M{"$ifNull": bson.A{"$day_operating", ""}}, "|",
			bson.M{"$ifNull": bson.A{"$time_bucket_operating", ""}}}}
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(primeFrom, day)),
			bson.D{{Key: "$facet", Value: bson.M{
				"hours": bson.A{stage(revMetricGroup(hour)), stage(sortByKey)},
				"slots": bson.A{stage(revMetricGroup(slot)), stage(sortByKey)},
			}}}), &primeOut)
	}()
	go func() {
		// Kargo per tanggal (referensi), filter sama & tanpa charter
		f := withDates(histFrom, day)
		addCond(f, "region", bson.M{"$ne": charterRegion})
		var err error
		cargo, err = getCargoDates(f)
		errs <- err
	}()
	for range 4 {
		if e := <-errs; e != nil && err == nil {
			err = e
		}
	}
	if err != nil {
		log.Printf("revenue insight gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}

	// History per hari + kargo, baseline = jumlah hari-hari sebelum tanggal dipilih
	// Hanya hari yang data join-nya sudah masuk (lihat handler_flight_join.go)
	from, to := yymmddOf(baseFrom), yymmddOf(baseTo)
	joined := joinedCheck(date)
	baseline := revMetric{}
	for i := range histOut {
		d, _ := histOut[i].Key.(int32)
		histOut[i].Cargo = cargo[d].Rev
		histOut[i].Weight = cargo[d].Cw
		histOut[i].Joined = joined(d)
		if d >= from && d <= to && histOut[i].Joined {
			baseline.add(histOut[i])
		}
	}
	baselineDays := 0
	if !baseTo.Before(baseFrom) {
		baselineDays = countJoined(baseFrom, baseTo, joined)
	}
	summary := revMetric{Key: date}
	if len(dayOut) > 0 && len(dayOut[0].Summary) > 0 {
		summary = dayOut[0].Summary[0]
		summary.Key = date
	}
	summary.Cargo = cargo[date].Rev
	summary.Weight = cargo[date].Cw

	// Jumlah kemunculan tiap hari (Mon..Sun) di periode prime time
	weekdays := map[string]int{}
	for d := primeFrom; !d.After(day); d = d.AddDate(0, 0, 1) {
		weekdays[d.Format("Mon")]++
	}

	resp := gin.H{
		"date": date, "first_date": rng[0], "last_date": rng[1],
		"summary":       summary,
		"airlines":      []revMetric{},
		"regions":       []revMetric{},
		"routes":        []revMetric{},
		"history":       histOut,
		"history_from":  yymmddOf(histFrom),
		"baseline":      baseline,
		"baseline_from": from, "baseline_to": to, "baseline_days": baselineDays,
		"date_joined": joined(date),
		"hours":       []revMetric{}, "slots": []revMetric{},
		"prime_from": yymmddOf(primeFrom), "prime_days": int(day.Sub(primeFrom).Hours()/24) + 1,
		"weekdays": weekdays,
	}
	if len(dayOut) > 0 {
		resp["airlines"], resp["regions"], resp["routes"] = dayOut[0].Airlines, dayOut[0].Regions, dayOut[0].Routes
	}
	if len(primeOut) > 0 {
		resp["hours"], resp["slots"] = primeOut[0].Hours, primeOut[0].Slots
	}
	if histOut == nil {
		resp["history"] = []revMetric{}
	}
	c.JSON(http.StatusOK, resp)
}

// ------------------------------------------------------------
// Aggregates
// ------------------------------------------------------------

// Satu kolom tabel Aggregates
type aggColumn struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"` // date, time, text, status, number, decimal, percent, money
	Money bool   `json:"money,omitempty"`
	kind  string // sum | ratio | text (identitas satu flight)
}

// Katalog kolom (urutan = urutan default)
var aggCatalog = []aggColumn{
	{Key: "date_operating", Title: "Date", Type: "date", kind: "text"},
	{Key: "month_operating", Title: "Month", Type: "text", kind: "text"},
	{Key: "day_operating", Title: "Day", Type: "text", kind: "text"},
	{Key: "time_operating", Title: "Time", Type: "time", kind: "text"},
	{Key: "time_bucket_operating", Title: "Time slot", Type: "text", kind: "text"},
	{Key: "airline_operating", Title: "Airline", Type: "text", kind: "text"},
	{Key: "flight_number_operating", Title: "Operating no.", Type: "text", kind: "text"},
	{Key: "flight_number_marketing", Title: "Marketing count", Type: "number", kind: "text"},
	{Key: "departure", Title: "Origin", Type: "text", kind: "text"},
	{Key: "route_operating", Title: "Route", Type: "text", kind: "text"},
	{Key: "region", Title: "Region", Type: "text", kind: "text"},
	{Key: "flight_status", Title: "Status", Type: "status", kind: "text"},
	{Key: "remark", Title: "Remark", Type: "text", kind: "text"},
	{Key: "aircraft_type", Title: "Aircraft", Type: "text", kind: "text"},
	{Key: "seat_configuration", Title: "Configuration", Type: "text", kind: "text"},
	{Key: "flights", Title: "Flights flown", Type: "number", kind: "sum"},
	{Key: "cancelled", Title: "Cancelled", Type: "number", kind: "sum"},
	{Key: "cancel_rate", Title: "Cancelled (%)", Type: "percent", kind: "ratio"},
	{Key: "total_seat_configuration", Title: "Seats", Type: "number", kind: "sum"},
	{Key: "total_passenger", Title: "Passengers", Type: "number", kind: "sum"},
	{Key: "passenger_perflight", Title: "Passengers / flight", Type: "decimal", kind: "ratio"},
	{Key: "seat_empty", Title: "Empty seats", Type: "number", kind: "sum"},
	{Key: "load_factor", Title: "Load factor", Type: "percent", kind: "ratio"},
	{Key: "break_even_load_factor", Title: "Break-even LF", Type: "percent", Money: true, kind: "ratio"},
	{Key: "flight_hour", Title: "Flight hours", Type: "decimal", kind: "sum"},
	{Key: "total_revenue", Title: "Ticket revenue", Type: "money", Money: true, kind: "sum"},
	{Key: "total_fare_nta", Title: "NTA", Type: "money", Money: true, kind: "sum"},
	{Key: "total_taxes_yq", Title: "YQ", Type: "money", Money: true, kind: "sum"},
	{Key: "total_taxes_yr", Title: "YR", Type: "money", Money: true, kind: "sum"},
	{Key: "revenue_perhour", Title: "Revenue / hour", Type: "money", Money: true, kind: "ratio"},
	{Key: "cost_per_hour", Title: "Cost / hour", Type: "money", Money: true, kind: "ratio"},
	{Key: "total_cost", Title: "Cost", Type: "money", Money: true, kind: "sum"},
	{Key: "cost_coverage", Title: "Ticket / cost", Type: "percent", Money: true, kind: "ratio"},
	{Key: "revenue_perpassenger", Title: "Revenue / passenger", Type: "money", Money: true, kind: "ratio"},
	{Key: "cost_perpassenger", Title: "Cost / passenger", Type: "money", Money: true, kind: "ratio"},
	{Key: "profit_loss", Title: "Profit / loss", Type: "money", Money: true, kind: "sum"},
	{Key: "profit_share", Title: "Profitable flights", Type: "percent", Money: true, kind: "ratio"},
	{Key: "profit_loss_perflight", Title: "Profit / loss per flight", Type: "money", Money: true, kind: "ratio"},
	{Key: "profit_loss_perhour", Title: "Profit / loss per hour", Type: "money", Money: true, kind: "ratio"},
	{Key: "cargo_revenue", Title: "Cargo", Type: "money", Money: true, kind: "sum"},
	{Key: "total_fare_ancillary", Title: "Ancillary", Type: "money", Money: true, kind: "sum"},
	{Key: "total_fare_q", Title: "Q", Type: "money", Money: true, kind: "sum"},
}

func aggColumnOf(key string) (aggColumn, bool) {
	i := slices.IndexFunc(aggCatalog, func(c aggColumn) bool { return c.Key == key })
	if i < 0 {
		return aggColumn{}, false
	}
	return aggCatalog[i], true
}

// Kolom default kalau role tidak punya format Aggregates (= Flight list lama)
var aggDefaultFields = []string{
	"date_operating", "time_operating", "airline_operating", "flight_number_operating",
	"route_operating", "region", "flight_status", "aircraft_type",
	"total_seat_configuration", "total_passenger", "load_factor", "flight_hour",
	"total_revenue", "revenue_perhour", "cost_per_hour", "total_cost", "profit_loss",
	"cargo_revenue",
}

// Field identitas selalu dikirim (judul kartu/panel)
var aggIdentity = []string{"date_operating", "time_operating", "airline_operating",
	"flight_number_operating", "departure", "route_operating", "flight_status"}

// Kolom pendamping, ditaruh tepat setelah kolom yang dijelaskannya
var aggCompanions = map[string][]string{
	"cancelled":       {"cancel_rate"},
	"total_passenger": {"passenger_perflight"},
	"profit_loss":     {"profit_share", "profit_loss_perflight"},
}

// Urutan kolom terdepan di tabel grup
var aggFront = []string{"flights", "profit_share", "load_factor", "break_even_load_factor",
	"revenue_perhour", "cost_per_hour", "profit_loss", "profit_loss_perflight"}

// Group by -> field
var aggGroups = map[string]string{
	"route": "route_operating", "airline": "airline_operating", "region": "region",
	"aircraft": "aircraft_type", "bucket": "time_bucket_operating", "date": "date_operating",
	"number": "flight_number_operating",
}

// aggFormatFields: field dari format Aggregates milik role (menu FLIGHT,
// sub REVENUE). Tanpa format: kolom default (Flight list).
func aggFormatFields(claims *modelUser.UserJWT) ([]string, error) {
	find := bson.M{"menu": "FLIGHT", "sub": revenueSub, "module": "AGGREGATES", "status": bson.M{"$ne": "inactive"}}
	if !slices.Contains(claims.FormatKey, "SUPER") {
		keys := claims.FormatKey
		if keys == nil {
			keys = []string{}
		}
		find["key"] = bson.M{"$in": keys}
	}
	rows, err := handlerPublic.GetPagedata[modelUser.UserFormats]("user_format",
		mongo.Pipeline{{{Key: "$match", Value: find}}, {{Key: "$sort", Value: bson.M{"key": 1}}}}, 0, 0)
	if err != nil && !errors.Is(err, handlerPublic.ErrNotFound) {
		return nil, err
	}
	fields := []string{}
	for _, f := range rows.Data {
		for _, k := range f.Fields {
			if _, known := aggColumnOf(k); known && !slices.Contains(fields, k) {
				fields = append(fields, k)
			}
		}
	}
	if len(fields) == 0 {
		fields = slices.Clone(aggDefaultFields)
	}
	return fields, nil
}

// aggVisible: kolom tabel. Flight = semua kolom format. Grup = kolom grup,
// counter, kolom jumlah & rasio dari format (+ pendamping), kolom teks dibuang.
func aggVisible(fields []string, group string) []aggColumn {
	cols := []aggColumn{}
	has := func(k string) bool { return slices.ContainsFunc(cols, func(c aggColumn) bool { return c.Key == k }) }
	push := func(k string) {
		if col, ok := aggColumnOf(k); ok && !has(k) {
			cols = append(cols, col)
		}
	}
	if group == "" {
		for _, k := range fields {
			push(k)
		}
		return cols
	}

	body := []string{"flights", "cancelled"}
	for _, k := range fields {
		if col, _ := aggColumnOf(k); col.kind != "text" {
			body = append(body, k)
		}
	}
	expanded := []string{}
	for _, k := range body {
		if !slices.Contains(expanded, k) {
			expanded = append(expanded, k)
		}
		for _, comp := range aggCompanions[k] {
			if !slices.Contains(expanded, comp) {
				expanded = append(expanded, comp)
			}
		}
	}
	key := aggGroups[group]
	push(key)
	for _, k := range aggFront {
		if slices.Contains(expanded, k) {
			push(k)
		}
	}
	for _, k := range expanded {
		push(k)
	}
	return cols
}

// Satu flight marketing di balik penerbangan
type aggMarketing struct {
	Number     string  `bson:"number" json:"number"`
	Status     string  `bson:"status" json:"status"`
	Passengers float64 `bson:"passengers" json:"passengers"`
	Revenue    float64 `bson:"revenue" json:"revenue"`
	Key        string  `bson:"key" json:"-"`
	Nta        float64 `bson:"nta" json:"-"`
	Yq         float64 `bson:"yq" json:"-"`
	Yr         float64 `bson:"yr" json:"-"`
	Q          float64 `bson:"q" json:"-"`
	Ancillary  float64 `bson:"ancillary" json:"-"`
}

// Satu penerbangan fisik untuk tabel Aggregates
type aggFlight struct {
	Date      int32          `bson:"date_operating"`
	Day       string         `bson:"day_operating"`
	Time      int64          `bson:"time_operating"`
	Bucket    string         `bson:"time_bucket_operating"`
	Airline   string         `bson:"airline_operating"`
	Number    string         `bson:"flight_number_operating"`
	Departure string         `bson:"departure"`
	Route     string         `bson:"route_operating"`
	Region    string         `bson:"region"`
	Status    string         `bson:"flight_status"`
	Aircraft  string         `bson:"aircraft_type"`
	SeatConf  string         `bson:"seat_configuration"`
	Seats     float64        `bson:"total_seat_configuration"`
	Pax       float64        `bson:"total_passenger"`
	Hours     float64        `bson:"flight_hour"`
	Revenue   float64        `bson:"total_revenue"`
	Nta       float64        `bson:"total_fare_nta"`
	Yq        float64        `bson:"total_taxes_yq"`
	Yr        float64        `bson:"total_taxes_yr"`
	Cost      float64        `bson:"total_cost"`
	Ancillary float64        `bson:"total_fare_ancillary"`
	Q         float64        `bson:"total_fare_q"`
	Keys      []string       `bson:"primary_keys"`
	Marketing []aggMarketing `bson:"marketing"`
	Flown     int32          `bson:"flown"`
	Cancelled int32          `bson:"cancelled"`
	Cargo     float64        `bson:"-"`
}

// Jumlah untuk satu flight / satu grup / total
type aggSum struct {
	Flights, Cancelled, Profitable                       float64
	Pax, Seats, Empty, Hours, Revenue, Nta, Yq, Yr, Cost float64
	Cargo, Ancillary, Q                                  float64
}

// add: flight CANCEL hanya menambah counter cancelled
func (s *aggSum) add(f aggFlight) {
	if f.Cancelled == 1 {
		s.Cancelled++
		return
	}
	s.Flights++
	s.Pax += f.Pax
	s.Seats += f.Seats
	s.Empty += f.Seats - f.Pax
	s.Hours += f.Hours
	s.Revenue += f.Revenue
	s.Nta += f.Nta
	s.Yq += f.Yq
	s.Yr += f.Yr
	s.Cost += f.Cost
	s.Cargo += f.Cargo
	s.Ancillary += f.Ancillary
	s.Q += f.Q
	if f.Revenue > f.Cost {
		s.Profitable++
	}
}

// ratio: pembagi 0 -> nil (tampil "–"), bukan 0
func ratio(a, b float64) any {
	if b == 0 {
		return nil
	}
	return a / b
}

// values: semua nilai jumlah & rasio (rasio dari jumlah, tidak dirata-rata)
func (s aggSum) values() map[string]any {
	profit := s.Revenue - s.Cost
	v := map[string]any{
		"flights": s.Flights, "cancelled": s.Cancelled,
		"cancel_rate":              ratio(s.Cancelled, s.Flights+s.Cancelled),
		"total_seat_configuration": s.Seats, "total_passenger": s.Pax,
		"passenger_perflight": ratio(s.Pax, s.Flights),
		"seat_empty":          s.Empty,
		"load_factor":         ratio(s.Pax, s.Seats),
		"flight_hour":         s.Hours,
		"total_revenue":       s.Revenue, "total_fare_nta": s.Nta, "total_taxes_yq": s.Yq, "total_taxes_yr": s.Yr,
		"revenue_perhour":       ratio(s.Revenue, s.Hours),
		"cost_per_hour":         ratio(s.Cost, s.Hours),
		"total_cost":            s.Cost,
		"cost_coverage":         ratio(s.Revenue, s.Cost),
		"revenue_perpassenger":  ratio(s.Revenue, s.Pax),
		"cost_perpassenger":     ratio(s.Cost, s.Pax),
		"profit_loss":           profit,
		"profit_share":          ratio(s.Profitable, s.Flights),
		"profit_loss_perflight": ratio(profit, s.Flights),
		"profit_loss_perhour":   ratio(profit, s.Hours),
		"cargo_revenue":         s.Cargo, "total_fare_ancillary": s.Ancillary, "total_fare_q": s.Q,
		"break_even_load_factor": nil,
	}
	if s.Flights > 0 && s.Revenue > 0 && s.Seats > 0 {
		v["break_even_load_factor"] = (s.Pax * s.Cost) / (s.Revenue * s.Seats)
	}
	return v
}

// flightRow: nilai satu penerbangan (identitas + jumlah/rasio flight itu)
func flightRow(f aggFlight) map[string]any {
	s := aggSum{}
	s.add(f)
	v := s.values()
	v["date_operating"] = f.Date
	v["month_operating"] = strconv.Itoa(int(f.Date / 100))
	v["day_operating"] = f.Day
	v["time_operating"] = f.Time
	v["time_bucket_operating"] = f.Bucket
	v["airline_operating"] = f.Airline
	v["flight_number_operating"] = f.Number
	v["flight_number_marketing"] = len(f.Marketing)
	v["departure"] = f.Departure
	v["route_operating"] = f.Route
	v["region"] = f.Region
	v["flight_status"] = f.Status
	v["remark"] = ""
	v["aircraft_type"] = f.Aircraft
	v["seat_configuration"] = f.SeatConf
	return v
}

// marketingRows: rincian per flight marketing dari penerbangan gabungan
// (join). Pax, revenue, fare & tax = angka marketing itu sendiri. Seat, jam
// terbang dan cost milik penerbangan fisik, jadi per marketing dihitung
// sebagai porsi: LF = pax marketing / seat penerbangan, rev/hour = revenue
// marketing / jam terbang, cost dibagi menurut porsi pax. Jumlah semua
// marketing = total penerbangan. nil kalau bukan join atau cancel.
func marketingRows(f aggFlight, cargo map[string]float64) []map[string]any {
	if len(f.Marketing) < 2 || f.Cancelled == 1 {
		return nil
	}
	out := make([]map[string]any, 0, len(f.Marketing))
	for i, m := range f.Marketing {
		share := 1 / float64(len(f.Marketing))
		switch {
		case f.Pax > 0:
			share = m.Passengers / f.Pax
		case f.Revenue > 0:
			share = m.Revenue / f.Revenue
		}
		cost := f.Cost * share
		profit := m.Revenue - cost
		cg := 0.0
		if f.Flown == 1 {
			cg = cargo[m.Key]
		}
		id := m.Key
		if id == "" {
			id = fmt.Sprintf("%v-%d", f.Keys, i)
		}
		out = append(out, map[string]any{
			"id": id, "row_type": "Marketing", "marketing_flight": f.Airline + "-" + m.Number,
			"date_operating": f.Date, "month_operating": strconv.Itoa(int(f.Date / 100)),
			"day_operating": f.Day, "time_operating": f.Time, "time_bucket_operating": f.Bucket,
			"airline_operating": f.Airline, "flight_number_operating": m.Number,
			"departure": f.Departure, "route_operating": f.Route, "region": f.Region,
			"flight_status": m.Status, "aircraft_type": f.Aircraft, "seat_configuration": f.SeatConf,
			"total_passenger": m.Passengers, "share": share,
			"load_factor":   ratio(m.Passengers, f.Seats),
			"total_revenue": m.Revenue, "total_fare_nta": m.Nta, "total_taxes_yq": m.Yq,
			"total_taxes_yr": m.Yr, "total_fare_q": m.Q, "total_fare_ancillary": m.Ancillary,
			"revenue_perhour":      ratio(m.Revenue, f.Hours),
			"total_cost":           cost,
			"cost_per_hour":        ratio(cost, f.Hours),
			"cost_coverage":        ratio(m.Revenue, cost),
			"revenue_perpassenger": ratio(m.Revenue, m.Passengers),
			"cost_perpassenger":    ratio(cost, m.Passengers),
			"profit_loss":          profit,
			"profit_loss_perhour":  ratio(profit, f.Hours),
			"cargo_revenue":        cg,
		})
	}
	return out
}

// flight number search: JT-706 / JT 706 / 706
var flightSearch = regexp.MustCompile(`^([A-Z]{2})?[- ]?(\d{1,4})$`)

// matchSearch: nomor operating/marketing (+ airline), selain itu potongan rute
func matchSearch(f aggFlight, q string) bool {
	if q == "" {
		return true
	}
	if m := flightSearch.FindStringSubmatch(q); m != nil {
		if m[1] != "" && m[1] != f.Airline {
			return false
		}
		if f.Number == m[2] {
			return true
		}
		return slices.ContainsFunc(f.Marketing, func(x aggMarketing) bool { return x.Number == m[2] })
	}
	return strings.Contains(f.Route, q)
}

// compareValues: angka / teks, nil selalu di belakang
func compareValues(a, b any) (int, bool) {
	if a == nil || b == nil {
		return 0, false
	}
	af, aok := toNumber(a)
	bf, bok := toNumber(b)
	if aok && bok {
		switch {
		case af < bf:
			return -1, true
		case af > bf:
			return 1, true
		}
		return 0, true
	}
	return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)), true
}

func toNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}

// Hasil Aggregates (tabel & download)
type aggResult struct {
	Group   string           `json:"group"`
	Columns []aggColumn      `json:"columns"`
	Rows    []map[string]any `json:"rows"`
	Total   map[string]any   `json:"total"`
	Count   int              `json:"total_rows"`
	Page    int              `json:"page"`
	Limit   int              `json:"limit"`
	Sort    string           `json:"sort"`
	Dir     string           `json:"dir"`
	From    int32            `json:"from"`
	To      int32            `json:"to"`
}

// buildAggregates: semua baris (belum dipotong halaman) sesuai filter
func buildAggregates(c *gin.Context) (aggResult, bool) {
	res := aggResult{Rows: []map[string]any{}}
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return res, false
	}
	find, ok := revenueBase(c)
	if !ok {
		return res, false
	}

	// Rentang tanggal wajib, maksimal revenueAggMaxDays
	from, fromT, okFrom := parseDay(c.Query("from"))
	to, toT, okTo := parseDay(c.DefaultQuery("to", c.Query("from")))
	if !okFrom || !okTo {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from and to are required (yyyy-mm-dd)"})
		return res, false
	}
	if toT.Before(fromT) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "to must not be before from"})
		return res, false
	}
	if toT.Sub(fromT) > (revenueAggMaxDays-1)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("date range is limited to %d days", revenueAggMaxDays)})
		return res, false
	}
	res.From, res.To = from, to
	find["date_operating"] = bson.M{"$gte": from, "$lte": to}
	routes, ok := listParam(c, "route", true)
	if !ok {
		return res, false
	}
	if len(routes) > 0 {
		addCond(find, "route_operating", bson.M{"$in": routes})
	}

	group := c.Query("group")
	if group == "flight" {
		group = ""
	}
	if _, known := aggGroups[group]; group != "" && !known {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group"})
		return res, false
	}
	res.Group = group
	status := c.Query("status") // "" | flown | cancel
	if status != "" && status != "flown" && status != "cancel" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return res, false
	}
	q := strings.ToUpper(strings.TrimSpace(c.Query("q")))
	if len(q) > 40 {
		q = q[:40]
	}

	fields, err := aggFormatFields(claims)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return res, false
	}
	res.Columns = aggVisible(fields, group)

	// Penerbangan + kargo per primary_key (paralel)
	type cargoResult struct {
		rows []reportCargo
		err  error
	}
	cargoDone := make(chan cargoResult, 1)
	go func() {
		var rows []reportCargo
		err := reportAggregate(cargoCollection, mongo.Pipeline{
			{{Key: "$match", Value: bson.M{"date_operating": bson.M{"$gte": from, "$lte": to}}}},
			{{Key: "$group", Value: bson.M{"_id": "$primary_key", "rev": bson.M{"$sum": "$total_revenue"}}}},
		}, &rows)
		cargoDone <- cargoResult{rows, err}
	}()
	project := bson.M{"_id": 0}
	for _, k := range []string{"date_operating", "day_operating", "time_operating", "time_bucket_operating",
		"airline_operating", "flight_number_operating", "departure", "route_operating", "region",
		"flight_status", "aircraft_type", "seat_configuration", "total_seat_configuration",
		"total_passenger", "flight_hour", "total_revenue", "total_fare_nta", "total_taxes_yq",
		"total_taxes_yr", "total_cost", "total_fare_ancillary", "total_fare_q", "primary_keys",
		"marketing", "flown", "cancelled"} {
		project[k] = 1
	}
	var flights []aggFlight
	err = reportAggregate(flightCollection, append(revenueFlights(find),
		bson.D{{Key: "$project", Value: project}}), &flights)
	cargoRes := <-cargoDone
	if err == nil {
		err = cargoRes.err
	}
	if err != nil {
		log.Printf("revenue aggregates gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "aggregates not available"})
		return res, false
	}
	cargo := map[string]float64{}
	for _, r := range cargoRes.rows {
		cargo[r.Key] = r.Rev
	}

	// Filter status & pencarian, lalu total semua halaman
	kept := flights[:0]
	total := aggSum{}
	for _, f := range flights {
		if (status == "flown" && f.Flown != 1) || (status == "cancel" && f.Cancelled != 1) || !matchSearch(f, q) {
			continue
		}
		if f.Flown == 1 {
			for _, k := range f.Keys {
				f.Cargo += cargo[k]
			}
		}
		total.add(f)
		kept = append(kept, f)
	}
	res.Total = total.values()

	// Baris: per flight atau per grup
	var rows []map[string]any
	if group == "" {
		rows = make([]map[string]any, 0, len(kept))
		for _, f := range kept {
			sort.Slice(f.Marketing, func(i, j int) bool { return lessFlightNumber(f.Marketing[i].Number, f.Marketing[j].Number) })
			row := flightRow(f)
			if len(f.Keys) > 0 {
				row["id"] = f.Keys[0]
			}
			row["marketing"] = f.Marketing
			row["row_type"] = "flight"
			if children := marketingRows(f, cargo); children != nil {
				row["children"] = children
			}
			rows = append(rows, row)
		}
	} else {
		field := aggGroups[group]
		sums := map[string]*aggSum{}
		meta := map[string]map[string]any{}
		order := []string{}
		for _, f := range kept {
			value := groupValue(f, group)
			id := fmt.Sprint(value)
			if _, ok := sums[id]; !ok {
				sums[id] = &aggSum{}
				order = append(order, id)
				meta[id] = map[string]any{field: value}
				if group == "number" {
					meta[id]["airline_operating"] = f.Airline
				}
			}
			sums[id].add(f)
		}
		rows = make([]map[string]any, 0, len(order))
		for _, id := range order {
			v := sums[id].values()
			for k, x := range meta[id] {
				v[k] = x
			}
			v["id"] = id
			rows = append(rows, v)
		}
	}

	// Urutan: hanya kolom yang terlihat
	visible := func(k string) bool {
		return slices.ContainsFunc(res.Columns, func(c aggColumn) bool { return c.Key == k })
	}
	sortKey, dir := c.Query("sort"), c.DefaultQuery("dir", "desc")
	if dir != "asc" {
		dir = "desc"
	}
	if sortKey == "" {
		switch {
		case group == "" || group == "date":
			sortKey = "date_operating"
		case visible("total_revenue"):
			sortKey = "total_revenue"
		case visible("total_passenger"):
			sortKey = "total_passenger"
		default:
			sortKey = "flights"
		}
		if c.Query("dir") == "" {
			dir = "desc"
		}
	} else if !visible(sortKey) && !(group == "" && sortKey == "date_operating") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sort"})
		return res, false
	}
	res.Sort, res.Dir = sortKey, dir
	tie := "time_operating"
	if group != "" {
		tie = aggGroups[group]
	}
	sort.SliceStable(rows, func(i, j int) bool {
		cmp, ok := compareValues(rows[i][sortKey], rows[j][sortKey])
		if !ok {
			// nil selalu di belakang
			return rows[i][sortKey] != nil && rows[j][sortKey] == nil
		}
		if cmp != 0 {
			return (cmp < 0) == (dir == "asc")
		}
		t, _ := compareValues(rows[i][tie], rows[j][tie])
		if group == "" {
			if t != 0 {
				return (t < 0) == (dir == "asc")
			}
			return fmt.Sprint(rows[i]["id"]) < fmt.Sprint(rows[j]["id"])
		}
		return t < 0
	})
	res.Rows = rows
	res.Count = len(rows)
	return res, true
}

// GET /flight/revenue-aggregates
func RevenueAggregates(c *gin.Context) {
	res, ok := buildAggregates(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	page = max(page, 1)
	if limit < 1 || limit > 100 {
		limit = 20
	}
	start := min((page-1)*limit, len(res.Rows))
	end := min(start+limit, len(res.Rows))
	res.Rows = res.Rows[start:end]
	res.Page, res.Limit = page, limit
	c.JSON(http.StatusOK, res)
}

// Jenis kolom -> jenis nilai CSV
func aggCSVKind(t string) string {
	switch t {
	case "money":
		return handlerPublic.CSVMoney
	case "percent":
		return handlerPublic.CSVRatio
	case "date":
		return handlerPublic.CSVDate
	case "time":
		return handlerPublic.CSVDateTime
	case "number", "decimal":
		return handlerPublic.CSVNumber
	}
	return handlerPublic.CSVText
}

// GET /flight/revenue-aggregates/download: semua baris, filter & urutan sama
func RevenueAggregatesDownload(c *gin.Context) {
	res, ok := buildAggregates(c)
	if !ok {
		return
	}
	cols := []handlerPublic.CSVColumn{}
	// Per marketing flight (pivot): baris marketing + baris total penerbangan
	byMarketing := res.Group == "" && c.Query("view") == "marketing"
	if byMarketing {
		cols = append(cols,
			handlerPublic.CSVColumn{Key: "row_type", Label: "Row", Kind: handlerPublic.CSVText},
			handlerPublic.CSVColumn{Key: "marketing_flight", Label: "Marketing flight", Kind: handlerPublic.CSVText})
	}
	// Tampilan Flight: identitas flight selalu ikut (di layar selalu tampil
	// sebagai kolom pertama "Flight"), walau tidak ada di format role
	shown := slices.Clone(res.Columns)
	if res.Group == "" {
		ids := []aggColumn{}
		for _, k := range []string{"date_operating", "airline_operating", "flight_number_operating"} {
			if !slices.ContainsFunc(shown, func(c aggColumn) bool { return c.Key == k }) {
				col, _ := aggColumnOf(k)
				ids = append(ids, col)
			}
		}
		shown = append(ids, shown...)
	}
	for _, col := range shown {
		cols = append(cols, handlerPublic.CSVColumn{Key: col.Key, Label: col.Title, Kind: aggCSVKind(col.Type)})
	}
	rows := make([][]string, 0, len(res.Rows)+1)
	for _, r := range res.Rows {
		if byMarketing {
			children, _ := r["children"].([]map[string]any)
			for _, ch := range children {
				rows = append(rows, handlerPublic.CSVRow(bson.M(ch), cols))
			}
			r["row_type"] = "Flight"
			r["marketing_flight"] = fmt.Sprintf("%v-%v", r["airline_operating"], r["flight_number_operating"])
			if len(children) > 0 {
				r["row_type"] = "Total"
				r["marketing_flight"] = fmt.Sprintf("All %d", len(children))
			}
		}
		rows = append(rows, handlerPublic.CSVRow(bson.M(r), cols))
	}
	group := res.Group
	if group == "" {
		group = "flight"
		if byMarketing {
			group = "marketing"
		}
	}
	name := fmt.Sprintf("flight-revenue-%s-%06d-%06d", group, res.From, res.To)
	handlerPublic.WriteCSV(c, name, cols, rows)
}

// groupValue: nilai kolom grup satu penerbangan (flight number = "JT 774")
func groupValue(f aggFlight, group string) any {
	switch group {
	case "route":
		return f.Route
	case "airline":
		return f.Airline
	case "region":
		return f.Region
	case "aircraft":
		return f.Aircraft
	case "bucket":
		return f.Bucket
	case "date":
		return f.Date
	case "number":
		return f.Airline + " " + f.Number
	}
	return ""
}
