package handlerFlight

import (
	modelFlight "backend/main/flight_data/models"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"errors"
	"log"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Ambil role user dari token lalu bangun filter mongo sesuai role.
// Return false kalau sudah menulis response error.
func roleFilter(c *gin.Context) (bson.M, bool) {
	claimFmt, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return nil, false
	}
	pipeline := mongo.Pipeline{{{Key: "$match", Value: bson.M{"key": claimFmt.Role}}}}
	roles, err := handlerPublic.GetPagedata[modelUser.UserRoles]("user_role", pipeline, 1, 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return nil, false
	}
	return handlerPublic.RoleFilter(roles.Data[0].Filters, bson.M{}), true
}

// insightFilter: filter role + pilihan airline/region (query airline, region)
// untuk insight dan report. Filter role tidak bisa ditimpa query user:
// kalau field sudah dikunci role, pilihan user masuk lewat $and.
func insightFilter(c *gin.Context) (bson.M, bool) {
	find, ok := roleFilter(c)
	if !ok {
		return nil, false
	}
	if getQuery := c.Query("airline"); getQuery != "" {
		addCond(find, "airline_operating", getQuery)
	}
	if getQuery := c.Query("region"); getQuery != "" && getQuery != "All Region" {
		addCond(find, "region", getQuery)
	}
	return find, true
}

// addCond menambah kondisi field = value tanpa menimpa filter yang sudah
// ada (mis. dari role): kalau field sudah dipakai, masuk lewat $and.
func addCond(find bson.M, field string, value any) {
	if _, locked := find[field]; !locked {
		find[field] = value
		return
	}
	and, _ := find["$and"].(bson.A)
	find["$and"] = append(and, bson.M{field: value})
}

// insightRoutes: daftar route yang terbang sesuai filter (untuk dropdown)
func insightRoutes(find bson.M) []string {
	pipeline := append(flightSource(find, nil),
		bson.D{{Key: "$group", Value: bson.M{"_id": "$route_operating"}}})
	var rows []struct {
		Route string `bson:"_id"`
	}
	if err := reportAggregate(flightCollection, pipeline, &rows); err != nil {
		log.Printf("daftar route insight gagal: %v", err)
		return []string{}
	}
	routes := make([]string, 0, len(rows))
	for _, r := range rows {
		routes = append(routes, r.Route)
	}
	return cleanSorted(routes)
}

// Ubah tanggal "2006-01-02" menjadi int32 format yymmdd (format date_operating di DB)
func parseDateOperating(value string) (int32, time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return 0, time.Time{}, err
	}
	intDate, _ := strconv.Atoi(parsed.Format("060102"))
	return int32(intDate), parsed, nil
}

// Pembagian aman, hasil 0 kalau pembagi 0 (NaN/Inf tidak bisa di-encode JSON)
func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// Round ke n digit desimal
func round(v float64, digit int) float64 {
	p := math.Pow(10, float64(digit))
	return math.Round(v*p) / p
}

// Initial data flight
func Initials(c *gin.Context) {

	// Filter berdasarkan role
	findBsonm, ok := roleFilter(c)
	if !ok {
		return
	}

	// get initial
	slcInitials, err := GetInitial(findBsonm, bson.D{{Key: "primary_key", Value: -1}}, 1, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "initial data not available"})
		return
	}
	slcAirlines := []string{}
	for _, val := range slcInitials.Data[0].Airlines {
		if val.ID != "" {
			slcAirlines = append(slcAirlines, val.ID)
		}
	}
	slcRegions := []string{}
	if len(findBsonm) == 0 {
		slcRegions = append(slcRegions, "All Region")
	}
	for _, val := range slcInitials.Data[0].Regions {
		if val.ID != "" {
			slcRegions = append(slcRegions, val.ID)
		}
	}
	slcDatesOfTravel := []int32{}
	for _, val := range slcInitials.Data[0].Dates {
		slcDatesOfTravel = append(slcDatesOfTravel, val.ID)
	}
	c.JSON(http.StatusOK, gin.H{"airlines": slcAirlines, "regions": slcRegions, "dates": slcDatesOfTravel})
}

// Insight data flight
func Insight(c *gin.Context) {

	// Filter role + airline/region
	findGeneral, ok := insightFilter(c)
	if !ok {
		return
	}

	// Get query
	dateOfTravel := c.Query("date_operating")
	if dateOfTravel == "" {
		dateOfTravel = time.Now().Format("2006-01-02")
	}
	nowDateOfTravel, rawDateOfTravel, err := parseDateOperating(dateOfTravel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format date_operating harus YYYY-MM-DD"})
		return
	}
	prvDateOfTravel, _ := strconv.Atoi(rawDateOfTravel.AddDate(0, 0, -31).Format("060102"))

	// Spesific date and rev
	findSpesific := bson.M{}
	findDate := bson.M{"date_operating": bson.D{
		{Key: "$gt", Value: int32(prvDateOfTravel)},
		{Key: "$lte", Value: nowDateOfTravel}}}
	findDate["total_revenue"] = bson.D{{Key: "$gt", Value: 0}}
	findSpesific["find_date"] = findDate
	// Batasi 31 hari di awal pipeline (memakai field lama, sebelum proyeksi)
	findGeneral["date_operating"] = findDate["date_operating"]
	findSpesific["find_last_date"] = bson.D{{Key: "$eq",
		Value: bson.A{"$date_operating", nowDateOfTravel}}}

	// Pilihan route. Daftar route untuk dropdown dihitung tanpa filter
	// route (31 hari yang sama) supaya route lain tetap bisa dipilih.
	findRoutes := maps.Clone(findGeneral)
	routesDone := make(chan []string, 1)
	go func() { routesDone <- insightRoutes(findRoutes) }()

	// Top/bottom: per route; kalau satu route dipilih, per flight number
	// (flight number join, kalau kosong flight number biasa) di route itu.
	topbotBy := "route"
	findSpesific["topbot_group"] = "$route_operating"
	findSpesific["topbot_label"] = "$_id"
	if route := strings.ToUpper(strings.TrimSpace(c.Query("route"))); route != "" {
		addCond(findGeneral, "route_operating", route)
		topbotBy = "flight"
		findSpesific["topbot_group"] = bson.M{"a": "$airline_operating", "f": "$flight_number_operating"}
		findSpesific["topbot_label"] = bson.M{"$concat": bson.A{
			bson.M{"$ifNull": bson.A{"$_id.a", ""}}, " ",
			bson.M{"$ifNull": bson.A{"$_id.f", ""}}}}
	}

	// Spesific Top and bottom
	topbot := c.Query("topbot")        // "top" (default) | "bottom"
	period := c.Query("topbot_period") // "monthly" (default) | "daily"
	value := c.Query("topbot_value")   // "score" (default) | "rph"

	// whitelist, supaya input aneh tidak jadi nama field
	if topbot != "bottom" {
		topbot = "top"
	}
	suffix := "monthly"
	if period == "daily" {
		suffix = "daily"
	}
	if value != "rph" {
		value = "score"
	}

	var rankField string
	sortDir := -1 // top = terbesar dulu
	switch value {
	case "rph":
		rankField = "rph_" + suffix
		if topbot == "bottom" {
			sortDir = 1 // bottom = rph terkecil dulu
		}
	default: // score
		if topbot == "bottom" {
			rankField = "loss_score_" + suffix
		} else {
			rankField = "profit_score_" + suffix
		}
		// score: top maupun bottom sama-sama urut terbesar (loss_score makin besar = makin buruk)
	}

	// filter: rute harus terbang di periode tsb.
	matchCond := bson.D{{Key: "flight_" + suffix, Value: bson.D{{Key: "$gt", Value: 0}}}}
	if value == "score" {
		matchCond = append(matchCond, bson.E{Key: rankField, Value: bson.D{{Key: "$gt", Value: 0}}})
	}
	findSpesific["find_topbot"] = bson.D{{Key: "$match", Value: matchCond}}
	findSpesific["sort_topbot"] = bson.D{{Key: "$sort", Value: bson.D{
		{Key: rankField, Value: sortDir},
		{Key: "flh_" + suffix, Value: -1}, // tie-breaker
	}}}

	// Trend periode panjang (kalau dipilih) dijalankan bersamaan dengan
	// query insight utama. Filter disalin supaya tidak dibaca bersamaan.
	chartPeriod := trendPeriod(c.Query("trend_period"))
	type trendResult struct {
		rows []modelFlight.FlightInsightTrend
		err  error
	}
	trendDone := make(chan trendResult, 1)
	if chartPeriod != periodDaily {
		findTrend := maps.Clone(findGeneral)
		go func() {
			rows, err := GetTrendPeriod(findTrend, chartPeriod, rawDateOfTravel)
			trendDone <- trendResult{rows, err}
		}()
	}

	// get insight
	slcInsight, err := GetInsight(findGeneral, findSpesific, bson.D{}, 1, 0)
	if err != nil {
		log.Printf("insight gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}
	insight := slcInsight.Data[0]

	// Trend insight
	trendInsight := []modelFlight.FlightInsightTrend{}
	for _, trend := range insight.Trend {
		parseDate, _ := time.Parse("060102", strconv.Itoa(int(trend.Date)))
		trendInsight = append(trendInsight, finalizeTrend(trend, parseDate.Format("02-Jan")))
	}

	// Data chart trend sesuai periode pilihan. KPI card tetap memakai harian.
	trendChart := trendInsight
	if chartPeriod != periodDaily {
		res := <-trendDone
		trendChart = res.rows
		if res.err != nil {
			log.Printf("trend %s gagal: %v", chartPeriod, res.err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "trend not available"})
			return
		}
	}

	// KPI: hari terakhir dibanding rata-rata hari-hari sebelumnya
	kpiInsight := modelFlight.FlightInsightKpi{}
	if n := len(trendInsight); n > 0 {
		last := trendInsight[n-1]
		prev := modelFlight.FlightInsightKpiPrev{}
		for _, trend := range trendInsight[:n-1] {
			prev.Pax += trend.Pax
			prev.Seat += trend.Seat
			prev.Flh += trend.Flh
			prev.Rev += trend.Rev
			prev.Cost += trend.Cost
			prev.Flight += trend.Flight
			prev.ProfitFlight += trend.ProfitFlight
		}
		prevDays := float64(n - 1)
		kpiInsight = modelFlight.FlightInsightKpi{
			Date:            last.Date,
			Cph:             last.Cph,
			Cphprv:          safeDiv(prev.Cost, prev.Flh),
			Profit:          last.Profit,
			Profitprv:       safeDiv(prev.Rev-prev.Cost, prevDays),
			ProfitPrstnc:    last.ProfitPrstnc,
			ProfitPrstncprv: round(safeDiv(float64(prev.ProfitFlight), float64(prev.Flight))*100, 1),
			Flight:          last.Flight,
			Flightprv:       int32(math.Round(safeDiv(float64(prev.Flight), prevDays))),
			Rph:             last.Rph,
			Rphprv:          safeDiv(prev.Rev, prev.Flh),
			Rpp:             last.Rpp,
			Rppprv:          safeDiv(prev.Rev, float64(prev.Pax)),
			Pax:             last.Pax,
			Paxprv:          int32(math.Round(safeDiv(float64(prev.Pax), prevDays))),
			Lf:              last.Lf,
			Lfprv:           round(safeDiv(float64(prev.Pax), float64(prev.Seat))*100, 1),
			Flh:             last.Flh,
			Flhprv:          round(safeDiv(prev.Flh, prevDays), 2),
		}
	}

	// Trend Top bottom
	topbotInsight := []modelFlight.FlightInsightTopbot{}
	for _, topbot := range insight.Topbot {
		topbot.LfMonthly = round(topbot.LfMonthly*100, 1)
		topbot.LfDaily = round(topbot.LfDaily*100, 1)
		topbot.ProfitPrstncMonthly = round(topbot.ProfitPrstncMonthly*100, 1)
		topbot.ProfitPrstncDaily = round(topbot.ProfitPrstncDaily*100, 1)
		topbot.LossPrstncMonthly = round(topbot.LossPrstncMonthly*100, 1)
		topbot.LossPrstncDaily = round(topbot.LossPrstncDaily*100, 1)
		topbotInsight = append(topbotInsight, topbot)
	}

	// Time bucket
	tbucketInsight := []modelFlight.FlightInsightTbucket{}
	for _, tbucket := range insight.Tbucket {
		tbucket.ProfitPrstncMonthly = round(tbucket.ProfitPrstncMonthly*100, 1)
		tbucket.ProfitPrstncDaily = round(tbucket.ProfitPrstncDaily*100, 1)
		tbucket.LfMonthly = round(tbucket.LfMonthly*100, 1)
		tbucket.LfDaily = round(tbucket.LfDaily*100, 1)
		tbucketInsight = append(tbucketInsight, tbucket)
	}

	// Result
	c.JSON(http.StatusOK, gin.H{
		"card_kpi":     kpiInsight,
		"trend_revph":  trendInsight,
		"trend_chart":  trendChart,
		"trend_period": chartPeriod,
		"top_bottom":   topbotInsight,
		"time_bucket":  tbucketInsight,
		"topbot_by":    topbotBy,
		"routes":       <-routesDone})
}

// agregateFind: filter role + filter user untuk tabel aggregates dan download.
// Return false kalau response error sudah ditulis.
func agregateFind(c *gin.Context) (bson.M, bool) {
	return agregateFilter(c, true)
}

// agregateFilter: withFlightNumber=false kalau filter flight number dipasang
// sendiri setelah record join disatukan (lihat flightNumberMatch).
func agregateFilter(c *gin.Context, withFlightNumber bool) (bson.M, bool) {

	// Filter berdasarkan role (sebelumnya endpoint ini tidak memfilter role,
	// sehingga user bisa melihat data di luar hak aksesnya)
	findRole, ok := roleFilter(c)
	if !ok {
		return nil, false
	}

	// Filter dari user, digabung dengan $and supaya tidak menimpa filter role
	conds := bson.A{}
	dateRange := bson.M{}
	if v := c.Query("date_start"); v != "" {
		d, _, err := parseDateOperating(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "format date_start harus YYYY-MM-DD"})
			return nil, false
		}
		dateRange["$gte"] = d
	}
	if v := c.Query("date_end"); v != "" {
		d, _, err := parseDateOperating(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "format date_end harus YYYY-MM-DD"})
			return nil, false
		}
		dateRange["$lte"] = d
	}
	if v := strings.TrimSpace(c.Query("airline")); v != "" {
		conds = append(conds, bson.M{"airline_operating": strings.ToUpper(v)})
	}
	if v := strings.TrimSpace(c.Query("departure")); v != "" {
		conds = append(conds, bson.M{"departure": strings.ToUpper(v)})
	}
	if v := strings.TrimSpace(c.Query("flight_number")); v != "" && withFlightNumber {
		regex := handlerPublic.SearchRegex(v)
		conds = append(conds, bson.M{"$or": bson.A{
			bson.M{"flight_number_operating": regex},
			bson.M{"flight_number_marketing": regex},
		}})
	}
	if v := strings.TrimSpace(c.Query("route")); v != "" {
		conds = append(conds, bson.M{"route_operating": handlerPublic.SearchRegex(v)})
	}
	findBsonm := findRole
	// Tanggal di level atas (role tidak pernah membatasi tanggal), supaya
	// tetap difilter di field lama walaupun ada filter lain yang dihitung
	// setelah proyeksi (mis. flight number)
	if len(dateRange) > 0 {
		findBsonm["date_operating"] = dateRange
	}
	if len(conds) > 0 {
		findBsonm["$and"] = conds
	}
	return findBsonm, true
}

// Urutan baris aggregates (tabel & download sama)
var agregateSort = bson.D{
	{Key: "date_operating", Value: -1},
	{Key: "primary_key", Value: -1}}

// Get Agregates view
func Agregates(c *gin.Context) {
	findBsonm, ok := agregateFind(c)
	if !ok {
		return
	}
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}
	limit = min(limit, 100)

	slcAgregates, err := GetAgregates(findBsonm, agregateSort, page, limit)
	if err != nil && !errors.Is(err, handlerPublic.ErrNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "agregates not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"agregates": slcAgregates})
}

// Kolom file download aggregates (label sama dengan tabel di frontend)
var agregateCSV = []handlerPublic.CSVColumn{
	{Key: "date_operating", Label: "Date", Kind: handlerPublic.CSVDate},
	{Key: "day_operating", Label: "Day", Kind: handlerPublic.CSVText},
	{Key: "month_operating", Label: "Month", Kind: handlerPublic.CSVMonth},
	{Key: "time_operating", Label: "Time", Kind: handlerPublic.CSVDateTime},
	{Key: "time_bucket_operating", Label: "Time slot", Kind: handlerPublic.CSVText},
	{Key: "airline_operating", Label: "Airline", Kind: handlerPublic.CSVText},
	{Key: "flight_number_operating", Label: "Flight no.", Kind: handlerPublic.CSVText},
	{Key: "flight_number_marketing", Label: "Flight no. (mkt)", Kind: handlerPublic.CSVText},
	{Key: "flight_number_join", Label: "Flight no. (join)", Kind: handlerPublic.CSVText},
	{Key: "flight_status", Label: "Flight status", Kind: handlerPublic.CSVText},
	{Key: "region", Label: "Region", Kind: handlerPublic.CSVText},
	{Key: "departure", Label: "Departure", Kind: handlerPublic.CSVText},
	{Key: "route_operating", Label: "Route", Kind: handlerPublic.CSVText},
	{Key: "aircraft_type", Label: "Aircraft", Kind: handlerPublic.CSVText},
	{Key: "seat_configuration", Label: "Seat config", Kind: handlerPublic.CSVText},
	{Key: "total_seat_configuration", Label: "Seats", Kind: handlerPublic.CSVNumber},
	{Key: "total_passenger", Label: "Passengers", Kind: handlerPublic.CSVNumber},
	{Key: "load_factor", Label: "Load factor (%)", Kind: handlerPublic.CSVRatio},
	{Key: "flight_hour", Label: "Flight hours", Kind: handlerPublic.CSVMoney},
	{Key: "total_fare_nta", Label: "Fare NTA", Kind: handlerPublic.CSVMoney},
	{Key: "total_taxes_yq", Label: "Tax YQ", Kind: handlerPublic.CSVMoney},
	{Key: "total_taxes_yr", Label: "Tax YR", Kind: handlerPublic.CSVMoney},
	{Key: "total_fare_q", Label: "Fare Q", Kind: handlerPublic.CSVMoney},
	{Key: "total_fare_ancillary", Label: "Ancillary", Kind: handlerPublic.CSVMoney},
	{Key: "total_revenue", Label: "Total revenue", Kind: handlerPublic.CSVMoney},
	{Key: "total_cost", Label: "Total cost", Kind: handlerPublic.CSVMoney},
	{Key: "revenue_perhour", Label: "Revenue / hr", Kind: handlerPublic.CSVMoney},
	{Key: "cost_perhour", Label: "Cost / hr", Kind: handlerPublic.CSVMoney},
	{Key: "primary_key", Label: "ID", Kind: handlerPublic.CSVText},
}

// GET /flight/agregates/download: semua baris aggregates (filter sama) sebagai CSV
func AgregatesDownload(c *gin.Context) {
	findBsonm, ok := agregateFind(c)
	if !ok {
		return
	}
	base, shape, _ := flightStages(findBsonm, agregateSort)
	cols := append(slices.Clone(agregateCSV), handlerPublic.CSVColumn{Key: "result", Label: "Result"})
	name := "aggregates"
	if start, end := c.Query("date_start"), c.Query("date_end"); start != "" || end != "" {
		name += "-" + start + "-" + end
	}
	handlerPublic.StreamCSV(c, name, cols, flightCollection, append(base, shape...),
		func(doc bson.M) []string {
			row := handlerPublic.CSVRow(doc, cols)
			// Profit / Loss sama dengan badge di tabel (revenue/hr vs cost/hr)
			rph, _ := doc["revenue_perhour"].(float64)
			cph, _ := doc["cost_perhour"].(float64)
			switch {
			case cph <= 0:
				row[len(row)-1] = ""
			case rph >= cph:
				row[len(row)-1] = "Profit"
			default:
				row[len(row)-1] = "Loss"
			}
			return row
		})
}
