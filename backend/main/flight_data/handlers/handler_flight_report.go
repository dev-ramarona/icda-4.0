package handlerFlight

// ============================================================
// Flight list > Per flight number: daftar penerbangan dikelompokkan per
// airline + flight number, dengan filter yang sama seperti Flight list
// (rentang tanggal, airline, flight number, departure, route) + role.
//
// Flight number = flight number join (flnbjn); kalau kosong pakai flight
// number biasa (flnbfl), lihat flightNumberExpr. Kargo tidak berdiri
// sendiri: kargo (cargo_crgsmr) ditempelkan ke penerbangan penumpang
// lewat primary_key, jadi ikut grouping & semua filter data penumpang.
// Kargo tidak punya cost, profit tetap dari penumpang.
// ============================================================

import (
	modelFlight "backend/main/flight_data/models"
	handlerPublic "backend/public/handlers"
	"context"
	"log"
	"maps"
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

// Permit yang membuka kolom kargo di report
const cargoInsightPermit = "PMT_FLIGHT_GET_CARGO_INSIGHT_VIEW"

func hasPermit(c *gin.Context, key string) bool {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		return false
	}
	return slices.Contains(claims.PermitKey, "SUPER") || slices.Contains(claims.PermitKey, key)
}

// Hasil $group penumpang per airline + flight number
type reportGroup struct {
	ID struct {
		Airline string `bson:"a"`
		Flight  string `bson:"f"`
	} `bson:"_id"`
	Flight       int32      `bson:"flight"`
	Seat         int64      `bson:"seat"`
	Pax          int64      `bson:"pax"`
	Flh          float64    `bson:"flh"`
	Rev          float64    `bson:"rev"`
	Cost         float64    `bson:"cost"`
	ProfitFlight int32      `bson:"profit_flight"`
	Marketing    [][]string `bson:"marketing"` // per penerbangan: flight number asal
	Routes       []string   `bson:"routes"`
	Regions      []string   `bson:"regions"`
	Dates        []int32    `bson:"dates"`
	Keys         [][]string `bson:"keys"` // per penerbangan: primary_key semua record
}

// Kargo per penerbangan (primary_key)
type reportCargo struct {
	Key string  `bson:"_id"`
	Awb int64   `bson:"awb"`
	Cw  float64 `bson:"cw"`
	Rev float64 `bson:"rev"`
}

// Rentang tanggal maksimal satu permintaan
const reportMaxDays = 366

// reportDates membaca date_start/date_end (YYYY-MM-DD). Default: 31 hari
// sampai date_end (atau hari ini). Return false kalau response error ditulis.
func reportDates(c *gin.Context) (start, end int32, ok bool) {
	parse := func(key string) (time.Time, bool) {
		v := c.Query(key)
		if v == "" {
			return time.Time{}, true
		}
		_, t, err := parseDateOperating(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "format " + key + " harus YYYY-MM-DD"})
			return time.Time{}, false
		}
		return t, true
	}
	from, okFrom := parse("date_start")
	to, okTo := parse("date_end")
	if !okFrom || !okTo {
		return 0, 0, false
	}
	if to.IsZero() {
		to = time.Now().UTC().Truncate(24 * time.Hour)
		if !from.IsZero() && from.AddDate(0, 0, 30).Before(to) {
			to = from.AddDate(0, 0, 30)
		}
	}
	if from.IsZero() {
		from = to.AddDate(0, 0, -30)
	}
	if from.After(to) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date_start harus sebelum date_end"})
		return 0, 0, false
	}
	if to.Sub(from).Hours()/24 >= reportMaxDays {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rentang tanggal maksimal 366 hari"})
		return 0, 0, false
	}
	return yymmdd(from), yymmdd(to), true
}

func reportAggregate(collection string, pipeline mongo.Pipeline, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), trendTimeout)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(collection)
	cursor, err := table.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, out)
}

// buildReport menjalankan query penumpang & kargo (paralel) lalu menggabungkan.
func buildReport(c *gin.Context) (modelFlight.FlightReport, bool) {
	report := modelFlight.FlightReport{Rows: []modelFlight.FlightReportRow{}}
	start, end, ok := reportDates(c)
	if !ok {
		return report, false
	}
	// Filter role + filter Flight list; tanggal diganti rentang yang sudah divalidasi
	// (flight number difilter setelah record join disatukan, lihat bawah)
	find, ok := agregateFilter(c, false)
	if !ok {
		return report, false
	}
	dates := bson.M{"$gte": start, "$lte": end}
	find["date_operating"] = dates
	report.Start, report.End = start, end
	report.Cargo = hasPermit(c, cargoInsightPermit)

	// Penumpang: semua penerbangan PDC (sama dengan tampilan Per flight)
	// Record join sudah disatukan per penerbangan fisik (seat/flh tidak dobel)
	pipeline := flightOperated(find)
	// Filter flight number per penerbangan fisik: cocok kalau nomor join atau
	// salah satu nomor asal cocok, dan pax semua record tetap terhitung.
	if v := strings.TrimSpace(c.Query("flight_number")); v != "" {
		regex := handlerPublic.SearchRegex(v)
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: bson.M{"$or": bson.A{
			bson.M{"flight_number_operating": regex},
			bson.M{"marketing_numbers": regex},
		}}}})
	}
	pipeline = append(pipeline,
		bson.D{{Key: "$group", Value: bson.M{
			"_id":    bson.M{"a": "$airline_operating", "f": "$flight_number_operating"},
			"flight": bson.M{"$sum": 1},
			"seat":   bson.M{"$sum": "$total_seat_configuration"},
			"pax":    bson.M{"$sum": "$total_passenger"},
			"flh":    bson.M{"$sum": "$flight_hour"},
			"rev":    bson.M{"$sum": "$total_revenue"},
			"cost":   bson.M{"$sum": "$total_cost"},
			"profit_flight": bson.M{"$sum": bson.M{"$cond": bson.A{
				bson.M{"$gte": bson.A{"$revenue_perhour", "$cost_perhour"}}, 1, 0}}},
			"marketing": bson.M{"$push": "$marketing_numbers"},
			"routes":    bson.M{"$addToSet": "$route_operating"},
			"regions":   bson.M{"$addToSet": "$region"},
			"dates":     bson.M{"$addToSet": "$date_operating"},
			"keys":      bson.M{"$push": "$primary_keys"},
		}}},
	)

	// Kargo: cukup per primary_key di rentang yang sama. Filter role/airline/
	// region tidak perlu, karena hanya kargo milik penerbangan di atas yang dipakai.
	type cargoResult struct {
		rows []reportCargo
		err  error
	}
	cargoDone := make(chan cargoResult, 1)
	if report.Cargo {
		go func() {
			var rows []reportCargo
			err := reportAggregate(cargoCollection, mongo.Pipeline{
				{{Key: "$match", Value: bson.M{"date_operating": dates}}},
				{{Key: "$group", Value: bson.M{
					"_id": "$primary_key",
					"awb": bson.M{"$sum": "$total_awb"},
					"cw":  bson.M{"$sum": "$total_chargeable_weight"},
					"rev": bson.M{"$sum": "$total_revenue"},
				}}},
			}, &rows)
			cargoDone <- cargoResult{rows, err}
		}()
	}

	var groups []reportGroup
	if err := reportAggregate(flightCollection, pipeline, &groups); err != nil {
		log.Printf("report gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "report not available"})
		return report, false
	}
	cargo := map[string]reportCargo{}
	if report.Cargo {
		res := <-cargoDone
		if res.err != nil {
			log.Printf("report kargo gagal: %v", res.err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "report not available"})
			return report, false
		}
		for _, row := range res.rows {
			cargo[row.Key] = row
		}
	}

	total := modelFlight.FlightReportRow{}
	allDates := map[int32]bool{}
	for _, g := range groups {
		row := modelFlight.FlightReportRow{
			Airline:      g.ID.Airline,
			FlightNumber: g.ID.Flight,
			Routes:       cleanSorted(g.Routes),
			Regions:      cleanSorted(g.Regions),
			Flight:       g.Flight,
			Days:         int32(len(g.Dates)),
			Seat:         g.Seat,
			Pax:          g.Pax,
			Flh:          g.Flh,
			Rev:          g.Rev,
			Cost:         g.Cost,
			ProfitFlight: g.ProfitFlight,
			Marketing:    []string{},
		}
		for _, m := range cleanSorted(slices.Concat(g.Marketing...)) {
			if m != g.ID.Flight {
				row.Marketing = append(row.Marketing, m)
			}
		}
		row.Joined = len(row.Marketing) > 0
		sortFlightNumbers(row.Marketing)
		// Kargo semua record join dihitung untuk satu penerbangan fisik
		for _, keys := range g.Keys {
			hasCargo := false
			for _, key := range keys {
				if k, found := cargo[key]; found {
					hasCargo = true
					row.CargoAwb += k.Awb
					row.CargoCw += k.Cw
					row.CargoRev += k.Rev
				}
			}
			if hasCargo {
				row.CargoFlight++
			}
		}
		for _, d := range g.Dates {
			allDates[d] = true
		}
		addReport(&total, row)
		report.Rows = append(report.Rows, finishReport(row))
	}
	total.Days = int32(len(allDates))
	total.Routes, total.Regions, total.Marketing = []string{}, []string{}, []string{}
	report.Total = finishReport(total)

	sort.Slice(report.Rows, func(i, j int) bool {
		a, b := report.Rows[i], report.Rows[j]
		if a.Airline != b.Airline {
			return a.Airline < b.Airline
		}
		return lessFlightNumber(a.FlightNumber, b.FlightNumber)
	})
	return report, true
}

// addReport menjumlahkan nilai dasar (bukan rasio) ke total
func addReport(total *modelFlight.FlightReportRow, row modelFlight.FlightReportRow) {
	total.Flight += row.Flight
	total.Seat += row.Seat
	total.Pax += row.Pax
	total.Flh += row.Flh
	total.Rev += row.Rev
	total.Cost += row.Cost
	total.ProfitFlight += row.ProfitFlight
	total.CargoFlight += row.CargoFlight
	total.CargoAwb += row.CargoAwb
	total.CargoCw += row.CargoCw
	total.CargoRev += row.CargoRev
}

// finishReport menghitung rasio dari total (bukan rata-rata rasio)
func finishReport(r modelFlight.FlightReportRow) modelFlight.FlightReportRow {
	r.Lf = round(safeDiv(float64(r.Pax), float64(r.Seat))*100, 1)
	r.Profit = r.Rev - r.Cost
	r.Rph = safeDiv(r.Rev, r.Flh)
	r.Cph = safeDiv(r.Cost, r.Flh)
	r.Rpp = safeDiv(r.Rev, float64(r.Pax))
	r.ProfitPrstnc = round(safeDiv(float64(r.ProfitFlight), float64(r.Flight))*100, 1)
	r.CargoYield = safeDiv(r.CargoRev, r.CargoCw)
	r.Flh = round(r.Flh, 2)
	r.CargoCw = round(r.CargoCw, 2)
	r.TotalRev = r.Rev + r.CargoRev
	return r
}

// Urut flight number secara angka ("98" sebelum "740"), teks di belakang
func lessFlightNumber(a, b string) bool {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return na < nb
	case errA == nil:
		return true
	case errB == nil:
		return false
	}
	return a < b
}

func sortFlightNumbers(list []string) {
	sort.Slice(list, func(i, j int) bool { return lessFlightNumber(list[i], list[j]) })
}

// GET /flight/report
func Report(c *gin.Context) {
	report, ok := buildReport(c)
	if !ok {
		return
	}
	if !report.Cargo {
		// Kolom kargo tidak dikirim ke user tanpa akses kargo
		for i := range report.Rows {
			clearCargo(&report.Rows[i])
		}
		clearCargo(&report.Total)
	}
	c.JSON(http.StatusOK, report)
}

func clearCargo(r *modelFlight.FlightReportRow) {
	r.CargoFlight, r.CargoAwb, r.CargoCw, r.CargoRev, r.CargoYield = 0, 0, 0, 0, 0
	r.TotalRev = r.Rev
}

// Kolom CSV report (kolom kargo hanya untuk user dengan akses kargo)
var reportCSV = []handlerPublic.CSVColumn{
	{Key: "airline", Label: "Airline", Kind: handlerPublic.CSVText},
	{Key: "flight_number", Label: "Flight no.", Kind: handlerPublic.CSVText},
	{Key: "marketing", Label: "Joined from", Kind: handlerPublic.CSVText},
	{Key: "routes", Label: "Routes", Kind: handlerPublic.CSVText},
	{Key: "regions", Label: "Region", Kind: handlerPublic.CSVText},
	{Key: "flight", Label: "Flights", Kind: handlerPublic.CSVNumber},
	{Key: "days", Label: "Days operated", Kind: handlerPublic.CSVNumber},
	{Key: "seat", Label: "Seats", Kind: handlerPublic.CSVNumber},
	{Key: "pax", Label: "Passengers", Kind: handlerPublic.CSVNumber},
	{Key: "lf", Label: "Load factor (%)", Kind: handlerPublic.CSVNumber},
	{Key: "flh", Label: "Flight hours", Kind: handlerPublic.CSVNumber},
	{Key: "rev", Label: "Passenger revenue", Kind: handlerPublic.CSVMoney},
	{Key: "cost", Label: "Cost", Kind: handlerPublic.CSVMoney},
	{Key: "profit", Label: "Profit / loss", Kind: handlerPublic.CSVMoney},
	{Key: "rph", Label: "Revenue / hour", Kind: handlerPublic.CSVMoney},
	{Key: "cph", Label: "Cost / hour", Kind: handlerPublic.CSVMoney},
	{Key: "rpp", Label: "Revenue / pax", Kind: handlerPublic.CSVMoney},
	{Key: "profit_prstnc", Label: "Profitable flights (%)", Kind: handlerPublic.CSVNumber},
}

var reportCargoCSV = []handlerPublic.CSVColumn{
	{Key: "cargo_flight", Label: "Flights with cargo", Kind: handlerPublic.CSVNumber},
	{Key: "cargo_awb", Label: "Cargo AWB", Kind: handlerPublic.CSVNumber},
	{Key: "cargo_cw", Label: "Cargo chargeable weight (kg)", Kind: handlerPublic.CSVNumber},
	{Key: "cargo_rev", Label: "Cargo revenue", Kind: handlerPublic.CSVMoney},
	{Key: "cargo_yield", Label: "Cargo revenue / kg", Kind: handlerPublic.CSVMoney},
	{Key: "total_rev", Label: "Total revenue (pax + cargo)", Kind: handlerPublic.CSVMoney},
}

func reportDoc(r modelFlight.FlightReportRow) bson.M {
	return bson.M{
		"airline": r.Airline, "flight_number": r.FlightNumber,
		"marketing": strings.Join(r.Marketing, ", "),
		"routes":    strings.Join(r.Routes, ", "),
		"regions":   strings.Join(r.Regions, ", "),
		"flight":    r.Flight, "days": r.Days, "seat": r.Seat, "pax": r.Pax,
		"lf": r.Lf, "flh": r.Flh, "rev": r.Rev, "cost": r.Cost, "profit": r.Profit,
		"rph": r.Rph, "cph": r.Cph, "rpp": r.Rpp, "profit_prstnc": r.ProfitPrstnc,
		"cargo_flight": r.CargoFlight, "cargo_awb": r.CargoAwb, "cargo_cw": r.CargoCw,
		"cargo_rev": r.CargoRev, "cargo_yield": r.CargoYield, "total_rev": r.TotalRev,
	}
}

// GET /flight/report/download
func ReportDownload(c *gin.Context) {
	report, ok := buildReport(c)
	if !ok {
		return
	}
	cols := slices.Clone(reportCSV)
	if report.Cargo {
		cols = append(cols, reportCargoCSV...)
	}
	rows := make([][]string, 0, len(report.Rows)+1)
	for _, r := range report.Rows {
		rows = append(rows, handlerPublic.CSVRow(reportDoc(r), cols))
	}
	totalDoc := reportDoc(report.Total)
	maps.Copy(totalDoc, bson.M{"airline": "TOTAL", "flight_number": ""})
	rows = append(rows, handlerPublic.CSVRow(totalDoc, cols))
	name := "flight-number-" + strconv.Itoa(int(report.Start)) + "-" + strconv.Itoa(int(report.End))
	handlerPublic.WriteCSV(c, name, cols, rows)
}
