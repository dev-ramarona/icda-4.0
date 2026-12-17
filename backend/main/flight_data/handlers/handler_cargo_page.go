package handlerFlight

// ============================================================
// Flight Data > Cargo (halaman sendiri, docs/flight/06-cargo.md).
// Sumber: cargo_crgsmr, 1 dokumen per penerbangan per segmen rute.
//   - Uang kargo TIDAK PERNAH dijumlah atau dibagi dengan uang tiket.
//   - Pembanding non-uang (flights, passengers, seats, hours) diambil dari
//     data flight dengan filter yang sama, hanya sebagai referensi.
//   - Charter (REG Charter) tidak ikut, sama seperti Revenue.
//   - Filter role & filter halaman sama dengan Revenue (nama field koleksi
//     kargo sudah nama aplikasi).
// ============================================================

import (
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// cargoScope: filter + tanpa charter
func cargoScope(find bson.M) bson.M {
	f := cloneFind(find)
	addCond(f, "region", bson.M{"$ne": charterRegion})
	return f
}

// cargoDateRange: tanggal kargo pertama & terakhir untuk filter tsb
// (dua query sort+limit 1, memakai index date_operating)
func cargoDateRange(match bson.M) ([2]int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(cargoCollection)
	var out [2]int32
	for i, dir := range []int{1, -1} {
		var row struct {
			Date int32 `bson:"date_operating"`
		}
		opts := options.FindOne().SetSort(bson.D{{Key: "date_operating", Value: dir}}).
			SetProjection(bson.M{"date_operating": 1})
		err := table.FindOne(ctx, match, opts).Decode(&row)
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

// ------------------------------------------------------------
// Filter options
// ------------------------------------------------------------

// GET /flight/cargo-options: pilihan filter + tanggal kargo pertama/terakhir
func CargoOptions(c *gin.Context) {
	find, ok := roleFilter(c)
	if !ok {
		return
	}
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
	err := cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: cargoScope(find)}},
		{{Key: "$facet", Value: bson.M{
			"airlines":   bson.A{bson.M{"$group": bson.M{"_id": "$airline_operating"}}},
			"departures": bson.A{bson.M{"$group": bson.M{"_id": "$departure"}}},
			"regions":    bson.A{bson.M{"$group": bson.M{"_id": "$region"}}},
			"dates": bson.A{bson.M{"$group": bson.M{"_id": nil,
				"min": bson.M{"$min": "$date_operating"}, "max": bson.M{"$max": "$date_operating"}}}},
		}}},
	}, &out)
	if err != nil {
		log.Printf("cargo options gagal: %v", err)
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

// Jumlah kargo satu kelompok (flights = penerbangan berkargo, distinct primary_key)
type cargoRow struct {
	Key     any     `bson:"_id"`
	Rev     float64 `bson:"rev"`
	Weight  float64 `bson:"weight"`
	Awb     float64 `bson:"awb"`
	Pieces  float64 `bson:"pieces"`
	Flights float64 `bson:"flights"`
}

// cargoGroup: $group + hitung penerbangan berkargo
func cargoGroup(id any) []bson.M {
	return []bson.M{
		{"$group": bson.M{
			"_id":     id,
			"rev":     bson.M{"$sum": "$total_revenue"},
			"weight":  bson.M{"$sum": "$total_chargeable_weight"},
			"awb":     bson.M{"$sum": "$total_awb"},
			"pieces":  bson.M{"$sum": "$total_pieces"},
			"flights": bson.M{"$addToSet": "$primary_key"},
		}},
		{"$addFields": bson.M{"flights": bson.M{"$size": "$flights"}}},
		{"$sort": bson.M{"_id": 1}},
	}
}

func withCargo(m *revMetric, r cargoRow) {
	m.Cargo = r.Rev
	m.Weight = r.Weight
	m.Awb = r.Awb
	m.Pieces = r.Pieces
	m.CargoFlights = r.Flights
}

// mergeCargo: metrik flight (referensi) + kargo per key yang sama. Key yang
// hanya ada di kargo (mis. segmen rute) tetap ikut, flight-nya 0.
func mergeCargo(flights []revMetric, cargo []cargoRow) []revMetric {
	out := slices.Clone(flights)
	index := map[string]int{}
	for i, f := range out {
		index[fmt.Sprint(f.Key)] = i
	}
	for _, r := range cargo {
		k := fmt.Sprint(r.Key)
		i, ok := index[k]
		if !ok {
			out = append(out, revMetric{Key: r.Key})
			i = len(out) - 1
			index[k] = i
		}
		withCargo(&out[i], r)
	}
	return out
}

// GET /flight/cargo-insight?date&airline&region&departure
// Satu hari kargo + pembanding hari-hari sebelumnya (sama dengan Revenue,
// tanpa prime time).
func CargoInsight(c *gin.Context) {
	base, ok := revenueBase(c)
	if !ok {
		return
	}
	cargoFind := cargoScope(base)
	rng, err := cargoDateRange(cargoFind)
	if err != nil {
		log.Printf("rentang tanggal kargo gagal: %v", err)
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

	// Periode sama dengan Revenue: history 60 hari / sejak bulan lalu,
	// baseline 30 hari sebelum tanggal dipilih
	monthAgo := time.Date(day.Year(), day.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	histFrom := day.AddDate(0, 0, -59)
	if monthAgo.Before(histFrom) {
		histFrom = monthAgo
	}
	histFrom = laterDay(histFrom, first)
	baseFrom := laterDay(day.AddDate(0, 0, -30), first)
	baseTo := day.AddDate(0, 0, -1)

	withDates := func(find bson.M, from, to time.Time) bson.M {
		f := cloneFind(find)
		f["date_operating"] = bson.M{"$gte": yymmddOf(from), "$lte": yymmddOf(to)}
		return f
	}
	stage := func(d bson.D) bson.M { return bson.M{d[0].Key: d[0].Value} }
	facetOf := func(id any) bson.A {
		a := bson.A{}
		for _, s := range cargoGroup(id) {
			a = append(a, s)
		}
		return a
	}

	type flightDay struct {
		Summary  []revMetric `bson:"summary"`
		Airlines []revMetric `bson:"airlines"`
		Regions  []revMetric `bson:"regions"`
		Routes   []revMetric `bson:"routes"`
	}
	type cargoDay struct {
		Summary  []cargoRow `bson:"summary"`
		Airlines []cargoRow `bson:"airlines"`
		Regions  []cargoRow `bson:"regions"`
		Routes   []cargoRow `bson:"routes"`
	}
	var (
		fDay  []flightDay
		fHist []revMetric
		cDay  []cargoDay
		cHist []cargoRow
		errs  = make(chan error, 4)
	)
	go func() {
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(base, day, day)),
			bson.D{{Key: "$facet", Value: bson.M{
				"summary":  bson.A{stage(revMetricGroup(nil))},
				"airlines": bson.A{stage(revMetricGroup("$airline_operating")), stage(sortByKey)},
				"regions":  bson.A{stage(revMetricGroup("$region")), stage(sortByKey)},
				"routes":   bson.A{stage(revMetricGroup("$route_operating")), stage(sortByKey)},
			}}}), &fDay)
	}()
	go func() {
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(base, histFrom, day)),
			revMetricGroup("$date_operating"), sortByKey), &fHist)
	}()
	go func() {
		errs <- cargoAggregate(mongo.Pipeline{
			{{Key: "$match", Value: withDates(cargoFind, day, day)}},
			{{Key: "$facet", Value: bson.M{
				"summary":  facetOf(nil),
				"airlines": facetOf("$airline_operating"),
				"regions":  facetOf("$region"),
				"routes":   facetOf("$route_operating"),
			}}},
		}, &cDay)
	}()
	go func() {
		p := mongo.Pipeline{{{Key: "$match", Value: withDates(cargoFind, histFrom, day)}}}
		for _, s := range cargoGroup("$date_operating") {
			for k, v := range s {
				p = append(p, bson.D{{Key: k, Value: v}})
			}
		}
		errs <- cargoAggregate(p, &cHist)
	}()
	for range 4 {
		if e := <-errs; e != nil && err == nil {
			err = e
		}
	}
	if err != nil {
		log.Printf("cargo insight gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}

	// History per hari (flight + kargo), urut tanggal; baseline = jumlah
	// hari-hari sebelum tanggal dipilih
	history := mergeCargo(fHist, cHist)
	sort.Slice(history, func(i, j int) bool {
		a, _ := toNumber(history[i].Key)
		b, _ := toNumber(history[j].Key)
		return a < b
	})
	// Hanya hari yang data join-nya sudah masuk (lihat handler_flight_join.go)
	from, to := yymmddOf(baseFrom), yymmddOf(baseTo)
	joined := joinedCheck(date)
	baseline := revMetric{}
	for i := range history {
		d, _ := toNumber(history[i].Key)
		history[i].Joined = joined(int32(d))
		if int32(d) >= from && int32(d) <= to && history[i].Joined {
			baseline.add(history[i])
		}
	}
	baselineDays := 0
	if !baseTo.Before(baseFrom) {
		baselineDays = countJoined(baseFrom, baseTo, joined)
	}

	summary := revMetric{Key: date}
	resp := gin.H{
		"date": date, "first_date": rng[0], "last_date": rng[1],
		"airlines": []revMetric{}, "regions": []revMetric{}, "routes": []revMetric{},
		"history": history, "history_from": yymmddOf(histFrom),
		"baseline":      baseline,
		"baseline_from": from, "baseline_to": to, "baseline_days": baselineDays,
		"date_joined": joined(date),
	}
	var fd flightDay
	if len(fDay) > 0 {
		fd = fDay[0]
	}
	var cd cargoDay
	if len(cDay) > 0 {
		cd = cDay[0]
	}
	if len(fd.Summary) > 0 {
		summary = fd.Summary[0]
		summary.Key = date
	}
	if len(cd.Summary) > 0 {
		withCargo(&summary, cd.Summary[0])
	}
	resp["summary"] = summary
	resp["airlines"] = mergeCargo(fd.Airlines, cd.Airlines)
	resp["regions"] = mergeCargo(fd.Regions, cd.Regions)
	resp["routes"] = mergeCargo(fd.Routes, cd.Routes)
	if history == nil {
		resp["history"] = []revMetric{}
	}
	c.JSON(http.StatusOK, resp)
}

// ------------------------------------------------------------
// Aggregates (tabel per penerbangan/segmen atau per grup)
// ------------------------------------------------------------

// Satu segmen penerbangan berkargo
type cargoLeg struct {
	CargoKey     string  `bson:"cargo_key"`
	PrimaryKey   string  `bson:"primary_key"`
	Date         int32   `bson:"date_operating"`
	Time         int64   `bson:"time_operating"`
	Airline      string  `bson:"airline_operating"`
	Number       string  `bson:"flight_number_operating"`
	Route        string  `bson:"route_operating"`
	Region       string  `bson:"region"`
	Aircraft     string  `bson:"aircraft_type"`
	Registration string  `bson:"registration"`
	Revenue      float64 `bson:"total_revenue"`
	Weight       float64 `bson:"total_chargeable_weight"`
	Gross        float64 `bson:"total_gross_weight"`
	Pieces       float64 `bson:"total_pieces"`
	Awb          float64 `bson:"total_awb"`
}

// Kolom tabel kargo (tetap, tidak dari format role)
var cargoColumns = map[string]aggColumn{
	"date_operating":          {Key: "date_operating", Title: "Date", Type: "date"},
	"time_operating":          {Key: "time_operating", Title: "Time", Type: "time"},
	"airline_operating":       {Key: "airline_operating", Title: "Airline", Type: "text"},
	"flight_number_operating": {Key: "flight_number_operating", Title: "Flight no.", Type: "text"},
	"route_operating":         {Key: "route_operating", Title: "Route", Type: "text"},
	"region":                  {Key: "region", Title: "Region", Type: "text"},
	"aircraft_type":           {Key: "aircraft_type", Title: "Aircraft", Type: "text"},
	"registration":            {Key: "registration", Title: "Registration", Type: "text"},
	"flights":                 {Key: "flights", Title: "Flights with cargo", Type: "number"},
	"total_awb":               {Key: "total_awb", Title: "AWB", Type: "number"},
	"total_pieces":            {Key: "total_pieces", Title: "Pieces", Type: "number"},
	"total_gross_weight":      {Key: "total_gross_weight", Title: "Gross weight (kg)", Type: "decimal"},
	"total_chargeable_weight": {Key: "total_chargeable_weight", Title: "Chargeable weight (kg)", Type: "decimal"},
	"weight_perflight":        {Key: "weight_perflight", Title: "Kg / flight", Type: "decimal"},
	"cargo_revenue":           {Key: "cargo_revenue", Title: "Cargo revenue", Type: "money", Money: true},
	"revenue_perkg":           {Key: "revenue_perkg", Title: "Yield / kg", Type: "money", Money: true},
}

var cargoFlightFields = []string{"date_operating", "time_operating", "airline_operating",
	"flight_number_operating", "route_operating", "region", "aircraft_type", "registration",
	"total_awb", "total_pieces", "total_gross_weight", "total_chargeable_weight",
	"cargo_revenue", "revenue_perkg"}

var cargoGroupFields = []string{"flights", "total_chargeable_weight", "weight_perflight",
	"cargo_revenue", "revenue_perkg", "total_awb", "total_pieces",
	"total_gross_weight"}

var cargoGroups = map[string]string{
	"route": "route_operating", "airline": "airline_operating", "region": "region",
	"aircraft": "aircraft_type", "date": "date_operating", "number": "flight_number_operating",
}

// Jumlah satu segmen / grup / total
type cargoSum struct {
	flights                             map[string]bool
	Revenue, Weight, Gross, Pieces, Awb float64
}

func (s *cargoSum) add(l cargoLeg) {
	if s.flights == nil {
		s.flights = map[string]bool{}
	}
	s.flights[l.PrimaryKey] = true
	s.Revenue += l.Revenue
	s.Weight += l.Weight
	s.Gross += l.Gross
	s.Pieces += l.Pieces
	s.Awb += l.Awb
}

func (s cargoSum) values() map[string]any {
	n := float64(len(s.flights))
	return map[string]any{
		"flights": n, "total_awb": s.Awb, "total_pieces": s.Pieces,
		"total_gross_weight": s.Gross, "total_chargeable_weight": s.Weight,
		"weight_perflight": ratio(s.Weight, n),
		"cargo_revenue":    s.Revenue,
		"revenue_perkg":    ratio(s.Revenue, s.Weight),
	}
}

// matchCargoSearch: nomor flight (JT-706 / 706) atau potongan rute
func matchCargoSearch(l cargoLeg, q string) bool {
	if q == "" {
		return true
	}
	if m := flightSearch.FindStringSubmatch(q); m != nil {
		return (m[1] == "" || m[1] == l.Airline) && l.Number == m[2]
	}
	return strings.Contains(l.Route, q)
}

func cargoGroupValue(l cargoLeg, group string) any {
	switch group {
	case "route":
		return l.Route
	case "airline":
		return l.Airline
	case "region":
		return l.Region
	case "aircraft":
		return l.Aircraft
	case "date":
		return l.Date
	case "number":
		return l.Airline + " " + l.Number
	}
	return ""
}

// buildCargoAggregates: semua baris (belum dipotong halaman) sesuai filter
func buildCargoAggregates(c *gin.Context) (aggResult, bool) {
	res := aggResult{Rows: []map[string]any{}}
	base, ok := revenueBase(c)
	if !ok {
		return res, false
	}
	find := cargoScope(base)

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
	if _, known := cargoGroups[group]; group != "" && !known {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group"})
		return res, false
	}
	res.Group = group
	keys := cargoFlightFields
	if group != "" {
		keys = append([]string{cargoGroups[group]}, cargoGroupFields...)
	}
	for _, k := range keys {
		res.Columns = append(res.Columns, cargoColumns[k])
	}
	q := strings.ToUpper(strings.TrimSpace(c.Query("q")))
	if len(q) > 40 {
		q = q[:40]
	}

	project := bson.M{"_id": 0}
	for _, k := range []string{"cargo_key", "primary_key", "date_operating", "time_operating",
		"airline_operating", "flight_number_operating", "route_operating", "region", "aircraft_type",
		"registration", "total_revenue", "total_chargeable_weight", "total_gross_weight",
		"total_pieces", "total_awb"} {
		project[k] = 1
	}
	var legs []cargoLeg
	if err := cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$project", Value: project}},
	}, &legs); err != nil {
		log.Printf("cargo aggregates gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "aggregates not available"})
		return res, false
	}

	total := cargoSum{}
	var rows []map[string]any
	sums := map[string]*cargoSum{}
	order := []string{}
	for _, l := range legs {
		if !matchCargoSearch(l, q) {
			continue
		}
		total.add(l)
		if group == "" {
			s := cargoSum{}
			s.add(l)
			v := s.values()
			v["id"] = l.CargoKey
			v["date_operating"] = l.Date
			v["time_operating"] = l.Time
			v["airline_operating"] = l.Airline
			v["flight_number_operating"] = l.Number
			v["route_operating"] = l.Route
			v["region"] = l.Region
			v["aircraft_type"] = l.Aircraft
			v["registration"] = l.Registration
			rows = append(rows, v)
			continue
		}
		id := fmt.Sprint(cargoGroupValue(l, group))
		if _, ok := sums[id]; !ok {
			sums[id] = &cargoSum{}
			order = append(order, id)
		}
		sums[id].add(l)
	}
	if group != "" {
		field := cargoGroups[group]
		for _, id := range order {
			v := sums[id].values()
			v["id"] = id
			v[field] = id
			if group == "date" {
				d, _ := strconv.Atoi(id)
				v[field] = int32(d)
			}
			rows = append(rows, v)
		}
	}
	res.Total = total.values()

	// Urutan: hanya kolom yang terlihat
	visible := func(k string) bool { return slices.Contains(keys, k) }
	sortKey, dir := c.Query("sort"), c.DefaultQuery("dir", "desc")
	if dir != "asc" {
		dir = "desc"
	}
	if sortKey == "" {
		sortKey = "cargo_revenue"
		if group == "" || group == "date" {
			sortKey = "date_operating"
		}
	} else if !visible(sortKey) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sort"})
		return res, false
	}
	res.Sort, res.Dir = sortKey, dir
	tie := "time_operating"
	if group != "" {
		tie = cargoGroups[group]
	}
	sort.SliceStable(rows, func(i, j int) bool {
		cmp, ok := compareValues(rows[i][sortKey], rows[j][sortKey])
		if !ok {
			return rows[i][sortKey] != nil && rows[j][sortKey] == nil
		}
		if cmp != 0 {
			return (cmp < 0) == (dir == "asc")
		}
		t, _ := compareValues(rows[i][tie], rows[j][tie])
		if t != 0 {
			return (t < 0) == (dir == "asc")
		}
		return fmt.Sprint(rows[i]["id"]) < fmt.Sprint(rows[j]["id"])
	})
	if rows == nil {
		rows = []map[string]any{}
	}
	res.Rows = rows
	res.Count = len(rows)
	return res, true
}

// GET /flight/cargo-aggregates
func CargoAggregates(c *gin.Context) {
	res, ok := buildCargoAggregates(c)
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

// GET /flight/cargo-aggregates/download: semua baris, filter & urutan sama
func CargoAggregatesDownload(c *gin.Context) {
	res, ok := buildCargoAggregates(c)
	if !ok {
		return
	}
	cols := []handlerPublic.CSVColumn{}
	for _, col := range res.Columns {
		cols = append(cols, handlerPublic.CSVColumn{Key: col.Key, Label: col.Title, Kind: aggCSVKind(col.Type)})
	}
	rows := make([][]string, 0, len(res.Rows))
	for _, r := range res.Rows {
		rows = append(rows, handlerPublic.CSVRow(bson.M(r), cols))
	}
	group := res.Group
	if group == "" {
		group = "flight"
	}
	handlerPublic.WriteCSV(c, fmt.Sprintf("flight-cargo-%s-%06d-%06d", group, res.From, res.To), cols, rows)
}
