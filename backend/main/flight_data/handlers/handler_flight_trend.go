package handlerFlight

// ============================================================
// Periode chart trend insight (chart pertama):
//   daily   : tiap hari, 31 hari terakhir (data trend_revph biasa)
//   dow     : day to day, hari yang sama tiap minggu (Sun ke Sun, ...)
//             selama trendWeeks minggu terakhir
//   weekly  : week to week, blok 7 hari yang berakhir di tanggal terpilih
//   monthly : month to month, bulan kalender; bulan berjalan = MTD
// Data diambil per tanggal dari DB, lalu dikelompokkan di sini supaya
// metrik rasio (LF, RPH, CPH, ...) dihitung ulang dari total, bukan rata-rata.
// ============================================================

import (
	modelFlight "backend/main/flight_data/models"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	periodDaily   = "daily"
	periodDow     = "dow"
	periodWeekly  = "weekly"
	periodMonthly = "monthly"

	trendWeeks  = 12 // dow & weekly
	trendMonths = 12
)

// trendPeriod memvalidasi query trend_period (default daily)
func trendPeriod(value string) string {
	switch value {
	case periodDow, periodWeekly, periodMonthly:
		return value
	}
	return periodDaily
}

func yymmdd(t time.Time) int32 {
	n, _ := strconv.Atoi(t.Format("060102"))
	return int32(n)
}

// trendStart = tanggal pertama yang dibutuhkan periode tsb
func trendStart(period string, anchor time.Time) time.Time {
	switch period {
	case periodDow:
		return anchor.AddDate(0, 0, -7*(trendWeeks-1))
	case periodWeekly:
		return anchor.AddDate(0, 0, -(7*trendWeeks - 1))
	case periodMonthly:
		first := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, anchor.Location())
		return first.AddDate(0, -(trendMonths - 1), 0)
	}
	return anchor.AddDate(0, 0, -30)
}

// GetTrendPeriod mengambil data per tanggal untuk periode panjang lalu
// mengelompokkannya. findGeneral = filter role + airline/region (tanpa tanggal).
func GetTrendPeriod(findGeneral bson.M, period string, anchor time.Time) ([]modelFlight.FlightInsightTrend, error) {
	start := trendStart(period, anchor)
	dateRange := bson.D{
		{Key: "$gte", Value: yymmdd(start)},
		{Key: "$lte", Value: yymmdd(anchor)}}

	find := bson.M{}
	for k, v := range findGeneral {
		find[k] = v
	}
	find["date_operating"] = dateRange
	match := bson.M{"date_operating": dateRange, "total_revenue": bson.D{{Key: "$gt", Value: 0}}}
	if period == periodDow {
		// hanya hari yang sama dengan tanggal terpilih
		dates := bson.A{}
		for d := anchor; !d.Before(start); d = d.AddDate(0, 0, -7) {
			dates = append(dates, yymmdd(d))
		}
		match["date_operating"] = bson.M{"$in": dates}
	}

	rows, err := GetTrendDays(find, match)
	if err != nil {
		return nil, err
	}
	return bucketTrend(rows, period, anchor), nil
}

// bucketTrend mengelompokkan baris harian per periode (urut lama ke baru)
func bucketTrend(rows []modelFlight.FlightInsightTrend, period string, anchor time.Time) []modelFlight.FlightInsightTrend {
	type bucket struct {
		key   int
		label string
		date  int32
		day   string
		sum   modelFlight.FlightInsightTrend
	}
	buckets := map[int]*bucket{}
	anchorDay := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, time.UTC)

	for _, row := range rows {
		day, err := time.Parse("060102", fmt.Sprintf("%06d", row.Date))
		if err != nil || day.After(anchorDay) {
			continue
		}
		var key int
		var label, dayName string
		var date int32
		switch period {
		case periodDow:
			if day.Weekday() != anchorDay.Weekday() {
				continue
			}
			key, label, date, dayName = int(row.Date), day.Format("Mon 02-Jan"), row.Date, day.Format("Mon")
		case periodWeekly:
			index := int(anchorDay.Sub(day).Hours()/24) / 7
			if index >= trendWeeks {
				continue
			}
			end := anchorDay.AddDate(0, 0, -7*index)
			begin := end.AddDate(0, 0, -6)
			key = -index // urut naik = minggu lama dulu
			label = begin.Format("02 Jan") + " – " + end.Format("02 Jan")
			date = yymmdd(end)
		case periodMonthly:
			key = day.Year()*100 + int(day.Month())
			first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
			label = first.Format("Jan 06")
			if day.Year() == anchorDay.Year() && day.Month() == anchorDay.Month() &&
				anchorDay.AddDate(0, 0, 1).Month() == anchorDay.Month() {
				label += " MTD" // bulan berjalan belum penuh
			}
			date = yymmdd(first)
		default:
			continue
		}
		b, ok := buckets[key]
		if !ok {
			b = &bucket{key: key, label: label, date: date, day: dayName}
			buckets[key] = b
		}
		b.sum.Flight += row.Flight
		b.sum.Seat += row.Seat
		b.sum.Pax += row.Pax
		b.sum.Flh += row.Flh
		b.sum.Rev += row.Rev
		b.sum.Cargo += row.Cargo
		b.sum.Cost += row.Cost
		b.sum.ProfitFlight += row.ProfitFlight
	}

	keys := make([]int, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	out := make([]modelFlight.FlightInsightTrend, 0, len(keys))
	for _, k := range keys {
		b := buckets[k]
		t := b.sum
		t.Date, t.Day = b.date, b.day
		t.Cph = safeDiv(t.Cost, t.Flh)
		t.Lf = safeDiv(float64(t.Pax), float64(t.Seat))
		t.Rph = safeDiv(t.Rev, t.Flh)
		t.Rpp = safeDiv(t.Rev, float64(t.Pax))
		t.Profit = t.Rev - t.Cost
		t.ProfitPrstnc = safeDiv(float64(t.ProfitFlight), float64(t.Flight))
		out = append(out, finalizeTrend(t, b.label))
	}
	return out
}

// finalizeTrend: format tampilan (persen & pembulatan), sama untuk semua periode
func finalizeTrend(t modelFlight.FlightInsightTrend, label string) modelFlight.FlightInsightTrend {
	t.Dot = label
	t.Lf = round(t.Lf*100, 1)
	t.Flh = round(t.Flh, 2)
	t.ProfitPrstnc = round(t.ProfitPrstnc*100, 1)
	return t
}
