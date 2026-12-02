package handlerFlight

// ============================================================
// Flight Data > Cargo. Data dari koleksi cargo_crgsmr (1 dokumen
// per penerbangan per route segmen, lihat modelFlight.CargoAgregates).
// Fokus per penerbangan: chargeable weight & revenue IDR. Kargo tidak
// punya profit/loss. Filter role (region) berlaku langsung karena
// nama field di koleksi ini sudah nama aplikasi.
// ============================================================

import (
	modelFlight "backend/main/flight_data/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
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

const cargoCollection = "cargo_crgsmr"

// Jendela pembanding KPI & ranking route (hari)
const cargoWindow = 30

// Jumlah titik tren per periode
const (
	cargoTrendDays   = 30
	cargoTrendWeeks  = 12
	cargoTrendMonths = 6
)

// EnsureCargoIndexes membuat index koleksi kargo (aman dipanggil berulang).
// Koleksi ini milik aplikasi baru, bukan koleksi legacy.
func EnsureCargoIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(cargoCollection)
	_, err := table.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "date_operating", Value: -1}, {Key: "primary_key", Value: -1}}},
		{Keys: bson.D{{Key: "region", Value: 1}, {Key: "date_operating", Value: -1}}},
		{Keys: bson.D{{Key: "cargo_key", Value: 1}}},
	})
	if err != nil {
		log.Printf("index %s gagal dibuat: %v", cargoCollection, err)
	}
}

// cargoAggregate menjalankan pipeline kecil (hasil sudah ringkas)
func cargoAggregate(pipeline mongo.Pipeline, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(cargoCollection)
	cursor, err := table.Aggregate(ctx, pipeline, options.Aggregate().SetAllowDiskUse(true))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, out)
}

// GET /flight/cargo/initials: airline, region, tanggal yang punya data
func CargoInitials(c *gin.Context) {
	findRole, ok := roleFilter(c)
	if !ok {
		return
	}
	var rows []struct {
		Airlines []string `bson:"airlines"`
		Regions  []string `bson:"regions"`
		Dates    []int32  `bson:"dates"`
	}
	err := cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: findRole}},
		{{Key: "$group", Value: bson.M{
			"_id":      nil,
			"airlines": bson.M{"$addToSet": "$airline_operating"},
			"regions":  bson.M{"$addToSet": "$region"},
			"dates":    bson.M{"$addToSet": "$date_operating"},
		}}},
	}, &rows)
	if err != nil {
		log.Printf("cargo initials: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "initial data not available"})
		return
	}
	airlines, regions, dates := []string{}, []string{}, []int32{}
	if len(findRole) == 0 {
		regions = append(regions, "All Region")
	}
	if len(rows) > 0 {
		airlines = cleanSorted(rows[0].Airlines)
		regions = append(regions, cleanSorted(rows[0].Regions)...)
		dates = rows[0].Dates
		slicesSortInt32(dates)
	}
	c.JSON(http.StatusOK, gin.H{"airlines": airlines, "regions": regions, "dates": dates})
}

func cleanSorted(list []string) []string {
	out := []string{}
	for _, v := range list {
		if v != "" {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return slices.Compact(out) // tanpa duplikat
}

func slicesSortInt32(list []int32) {
	sort.Slice(list, func(i, j int) bool { return list[i] < list[j] })
}

// cargoMetricGroup: $group yang menghasilkan CargoMetric (flight = prmkey unik)
func cargoMetricGroup(id any) bson.D {
	return bson.D{{Key: "$group", Value: bson.M{
		"_id":     id,
		"flights": bson.M{"$addToSet": "$primary_key"},
		"awb":     bson.M{"$sum": "$total_awb"},
		"cw":      bson.M{"$sum": "$total_chargeable_weight"},
		"rev":     bson.M{"$sum": "$total_revenue"},
	}}}
}

// cargoMetricProject melengkapi flight & yield setelah cargoMetricGroup
var cargoMetricProject = bson.D{{Key: "$project", Value: bson.M{
	"flight": bson.M{"$size": "$flights"},
	"awb":    1, "cw": 1, "rev": 1,
	"yield": bson.M{"$cond": bson.A{
		bson.M{"$gt": bson.A{"$cw", 0}},
		bson.M{"$divide": bson.A{"$rev", "$cw"}}, 0}},
}}}

// GET /flight/cargo/insight?date_operating=&airline=&region=&trend_period=
func CargoInsight(c *gin.Context) {
	find, ok := roleFilter(c)
	if !ok {
		return
	}
	if v := strings.TrimSpace(c.Query("airline")); v != "" {
		find["airline_operating"] = strings.ToUpper(v)
	}
	// Region pilihan user tidak boleh keluar dari filter role
	if v := strings.TrimSpace(c.Query("region")); v != "" && v != "All Region" {
		if _, limited := find["region"]; limited {
			find["$and"] = bson.A{bson.M{"region": v}}
		} else {
			find["region"] = v
		}
	}

	// Tanggal laporan: yang diminta, atau tanggal terakhir yang punya data
	var anchor time.Time
	if v := c.Query("date_operating"); v != "" {
		_, t, err := parseDateOperating(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "format date_operating harus YYYY-MM-DD"})
			return
		}
		anchor = t
	}
	var last []struct {
		Date int32 `bson:"date_operating"`
	}
	lastFind := bson.M{}
	for k, v := range find {
		lastFind[k] = v
	}
	if !anchor.IsZero() {
		lastFind["date_operating"] = bson.M{"$lte": yymmdd(anchor)}
	}
	err := cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: lastFind}},
		{{Key: "$sort", Value: bson.D{{Key: "date_operating", Value: -1}}}},
		{{Key: "$limit", Value: 1}},
		{{Key: "$project", Value: bson.M{"date_operating": 1}}},
	}, &last)
	if err != nil {
		log.Printf("cargo insight: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}
	if len(last) == 0 {
		c.JSON(http.StatusOK, gin.H{"kpi": modelFlight.CargoKpi{}, "trend": []any{},
			"routes": []any{}, "time_bucket": []any{}, "trend_period": "daily"})
		return
	}
	dataDate := last[0].Date
	// yymmdd tahun 200x tersimpan tanpa nol depan (mis. 50101) -> padding
	anchor, _ = time.Parse("060102", leftPad(strconv.Itoa(int(dataDate)), 6))

	period := c.DefaultQuery("trend_period", "daily")
	trendFrom := anchor.AddDate(0, 0, -(cargoTrendDays - 1))
	switch period {
	case "weekly":
		trendFrom = weekStart(anchor).AddDate(0, 0, -7*(cargoTrendWeeks-1))
	case "monthly":
		trendFrom = time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -(cargoTrendMonths - 1), 0)
	default:
		period = "daily"
	}
	windowFrom := anchor.AddDate(0, 0, -cargoWindow)
	from := trendFrom
	if windowFrom.Before(from) {
		from = windowFrom
	}

	match := bson.M{}
	for k, v := range find {
		match[k] = v
	}
	match["date_operating"] = bson.M{"$gte": yymmdd(from), "$lte": dataDate}
	inWindow := bson.M{"date_operating": bson.M{"$gte": yymmdd(anchor.AddDate(0, 0, -(cargoWindow - 1))), "$lte": dataDate}}
	onDay := bson.M{"date_operating": dataDate}

	var facet []struct {
		Daily  []modelFlight.CargoGroup `bson:"daily"`
		Routes []modelFlight.CargoGroup `bson:"routes"`
		SlotD  []modelFlight.CargoGroup `bson:"slot_day"`
		SlotM  []modelFlight.CargoGroup `bson:"slot_window"`
	}
	err = cargoAggregate(mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$facet", Value: bson.M{
			// Total per tanggal (KPI, pembanding, tren); _id = "260630"
			"daily": bson.A{
				cargoMetricGroup(bson.M{"$toString": "$date_operating"}),
				cargoMetricProject,
			},
			// Route teratas 30 hari terakhir (berdasarkan revenue)
			"routes": bson.A{
				bson.D{{Key: "$match", Value: inWindow}},
				cargoMetricGroup("$route_operating"),
				cargoMetricProject,
				bson.D{{Key: "$sort", Value: bson.D{{Key: "rev", Value: -1}}}},
				bson.D{{Key: "$limit", Value: 10}},
			},
			"slot_day": bson.A{
				bson.D{{Key: "$match", Value: onDay}},
				cargoMetricGroup("$time_bucket_operating"),
				cargoMetricProject,
			},
			"slot_window": bson.A{
				bson.D{{Key: "$match", Value: inWindow}},
				cargoMetricGroup("$time_bucket_operating"),
				cargoMetricProject,
			},
		}}},
	}, &facet)
	if err != nil {
		log.Printf("cargo insight: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insight not available"})
		return
	}
	res := facet[0]

	// Per tanggal -> KPI hari ini vs rata-rata harian 30 hari sebelumnya
	byDate := map[int32]modelFlight.CargoMetric{}
	for _, d := range res.Daily {
		n, _ := strconv.Atoi(d.Key)
		byDate[int32(n)] = d.CargoMetric
	}
	kpi := modelFlight.CargoKpi{Date: dataDate, Now: byDate[dataDate]}
	for i := 1; i <= cargoWindow; i++ {
		m, has := byDate[yymmdd(anchor.AddDate(0, 0, -i))]
		if !has {
			continue
		}
		kpi.Days++
		kpi.Prev.Flight += m.Flight
		kpi.Prev.Awb += m.Awb
		kpi.Prev.Cw += m.Cw
		kpi.Prev.Rev += m.Rev
	}
	if kpi.Days > 0 {
		n := float64(kpi.Days)
		kpi.Prev = modelFlight.CargoMetric{Flight: round(kpi.Prev.Flight/n, 1), Awb: round(kpi.Prev.Awb/n, 1),
			Cw: kpi.Prev.Cw / n, Rev: kpi.Prev.Rev / n}
		kpi.Prev.Yield = safeDiv(kpi.Prev.Rev, kpi.Prev.Cw)
	}

	c.JSON(http.StatusOK, gin.H{
		"kpi":          kpi,
		"trend":        cargoTrend(byDate, period, trendFrom, anchor),
		"trend_period": period,
		"routes":       res.Routes,
		"time_bucket": gin.H{
			"daily":   orderSlots(res.SlotD),
			"monthly": orderSlots(res.SlotM),
		},
	})
}

func leftPad(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat("0", n-len(s)) + s
}

// Senin minggu tersebut
func weekStart(t time.Time) time.Time {
	offset := (int(t.Weekday()) + 6) % 7
	return t.AddDate(0, 0, -offset)
}

// cargoTrend mengelompokkan total harian per hari / minggu / bulan (urut lama ke baru).
// Periode tanpa data tetap muncul dengan nilai 0 supaya sumbu waktu tidak bolong.
func cargoTrend(byDate map[int32]modelFlight.CargoMetric, period string, from, to time.Time) []modelFlight.CargoTrend {
	out := []modelFlight.CargoTrend{}
	index := map[string]int{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		var key, label string
		start := d
		switch period {
		case "weekly":
			start = weekStart(d)
			key = start.Format("060102")
			label = start.Format("02 Jan")
		case "monthly":
			start = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
			key = start.Format("0601")
			label = start.Format("Jan 06")
		default:
			key = d.Format("060102")
			label = d.Format("02 Jan")
		}
		i, has := index[key]
		if !has {
			i = len(out)
			index[key] = i
			out = append(out, modelFlight.CargoTrend{Label: label, Date: yymmdd(start)})
		}
		m := byDate[yymmdd(d)]
		out[i].Flight += m.Flight
		out[i].Awb += m.Awb
		out[i].Cw += m.Cw
		out[i].Rev += m.Rev
	}
	for i := range out {
		out[i].Yield = safeDiv(out[i].Rev, out[i].Cw)
	}
	return out
}

// Slot waktu selalu urut Dawn..Night (slot tanpa data diisi 0)
func orderSlots(rows []modelFlight.CargoGroup) []modelFlight.CargoGroup {
	out := []modelFlight.CargoGroup{}
	for _, slot := range []string{"Dawn", "Morning", "Afternoon", "Evening", "Night"} {
		row := modelFlight.CargoGroup{Key: slot}
		for _, r := range rows {
			if r.Key == slot {
				row = r
			}
		}
		out = append(out, row)
	}
	return out
}

// cargoFind: filter role + filter user untuk tabel & download
func cargoFind(c *gin.Context) (bson.M, bool) {
	find, ok := roleFilter(c)
	if !ok {
		return nil, false
	}
	conds := bson.A{}
	dateRange := bson.M{}
	for param, op := range map[string]string{"date_start": "$gte", "date_end": "$lte"} {
		if v := c.Query(param); v != "" {
			d, _, err := parseDateOperating(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "format " + param + " harus YYYY-MM-DD"})
				return nil, false
			}
			dateRange[op] = d
		}
	}
	if len(dateRange) > 0 {
		conds = append(conds, bson.M{"date_operating": dateRange})
	}
	if v := strings.TrimSpace(c.Query("airline")); v != "" {
		conds = append(conds, bson.M{"airline_operating": strings.ToUpper(v)})
	}
	if v := strings.TrimSpace(c.Query("departure")); v != "" {
		conds = append(conds, bson.M{"departure": strings.ToUpper(v)})
	}
	if v := strings.TrimSpace(c.Query("flight_number")); v != "" {
		conds = append(conds, bson.M{"flight_number_operating": handlerPublic.SearchRegex(v)})
	}
	if v := strings.TrimSpace(c.Query("route")); v != "" {
		conds = append(conds, bson.M{"route_operating": handlerPublic.SearchRegex(v)})
	}
	if len(conds) > 0 {
		find["$and"] = conds
	}
	return find, true
}

var cargoSort = bson.D{
	{Key: "date_operating", Value: -1},
	{Key: "primary_key", Value: -1},
	{Key: "arrival", Value: 1}}

// GET /flight/cargo/agregates
func CargoAgregates(c *gin.Context) {
	find, ok := cargoFind(c)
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
	base := mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$sort", Value: cargoSort}},
	}
	shape := mongo.Pipeline{{{Key: "$project", Value: bson.M{"_id": 0, "created": 0}}}}
	rows, err := handlerPublic.GetPageCount[modelFlight.CargoAgregates](cargoCollection, find, base, shape, page, limit)
	if err != nil && !errors.Is(err, handlerPublic.ErrNotFound) {
		log.Printf("cargo agregates: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "agregates not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"agregates": rows})
}

// Kolom file download (label sama dengan tabel di frontend)
var cargoCSV = []handlerPublic.CSVColumn{
	{Key: "date_operating", Label: "Date", Kind: handlerPublic.CSVDate},
	{Key: "day_operating", Label: "Day", Kind: handlerPublic.CSVText},
	{Key: "time_operating", Label: "Time", Kind: handlerPublic.CSVDateTime},
	{Key: "time_bucket_operating", Label: "Time slot", Kind: handlerPublic.CSVText},
	{Key: "airline_operating", Label: "Airline", Kind: handlerPublic.CSVText},
	{Key: "flight_number_operating", Label: "Flight no.", Kind: handlerPublic.CSVText},
	{Key: "departure", Label: "Departure", Kind: handlerPublic.CSVText},
	{Key: "arrival", Label: "Arrival", Kind: handlerPublic.CSVText},
	{Key: "route_operating", Label: "Route", Kind: handlerPublic.CSVText},
	{Key: "region", Label: "Region", Kind: handlerPublic.CSVText},
	{Key: "aircraft_type", Label: "Aircraft", Kind: handlerPublic.CSVText},
	{Key: "registration", Label: "Registration", Kind: handlerPublic.CSVText},
	{Key: "total_awb", Label: "AWB", Kind: handlerPublic.CSVNumber},
	{Key: "total_pieces", Label: "Pieces", Kind: handlerPublic.CSVNumber},
	{Key: "total_gross_weight", Label: "Gross weight (kg)", Kind: handlerPublic.CSVMoney},
	{Key: "total_chargeable_weight", Label: "Chargeable weight (kg)", Kind: handlerPublic.CSVMoney},
	{Key: "total_revenue", Label: "Revenue (IDR)", Kind: handlerPublic.CSVMoney},
	{Key: "revenue_perkg", Label: "Revenue / kg (IDR)", Kind: handlerPublic.CSVMoney},
	{Key: "primary_key", Label: "ID", Kind: handlerPublic.CSVText},
}

// GET /flight/cargo/agregates/download
func CargoAgregatesDownload(c *gin.Context) {
	find, ok := cargoFind(c)
	if !ok {
		return
	}
	name := "cargo"
	if start, end := c.Query("date_start"), c.Query("date_end"); start != "" || end != "" {
		name += "-" + start + "-" + end
	}
	handlerPublic.StreamCSV(c, name, cargoCSV, cargoCollection, mongo.Pipeline{
		{{Key: "$match", Value: find}},
		{{Key: "$sort", Value: cargoSort}},
	}, nil)
}
