package handlerFlight

// ============================================================
// Trend weekly / monthly (Trends and comparison): satu titik per minggu
// (Senin-Minggu, 12 minggu) atau per bulan (12 bulan) s.d. tanggal dipilih.
// Dimuat terpisah (saat tab Weekly / Monthly dibuka) karena rentangnya jauh
// lebih panjang dari history insight. Hari yang data Join Flight-nya belum
// masuk tidak dijumlahkan, kecuali tanggal dipilih sendiri.
// ============================================================

import (
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const trendBuckets = 12

type trendBucket struct {
	revMetric
	From    int32 `json:"from"`    // hari pertama yang dihitung (yymmdd)
	To      int32 `json:"to"`      // hari terakhir yang dihitung (yymmdd)
	Days    int   `json:"days"`    // hari kalender di rentang from..to
	Ready   int   `json:"ready"`   // hari yang dijumlahkan (join sudah masuk)
	Partial bool  `json:"partial"` // minggu / bulan belum penuh
}

// GET /flight/revenue-trend dan /flight/cargo-trend
// ?period=week|month&date&airline&region&departure
func RevenueTrend(c *gin.Context) { trend(c, "revenue") }
func CargoTrend(c *gin.Context)   { trend(c, "cargo") }

func trend(c *gin.Context, page string) {
	base, ok := revenueBase(c)
	if !ok {
		return
	}
	period := c.Query("period")
	if period != "week" && period != "month" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "period must be week or month"})
		return
	}
	var rng [2]int32
	var err error
	if page == "cargo" {
		rng, err = cargoDateRange(cargoScope(base))
	} else {
		pre, _ := legacyMatch(revenueScope(base))
		rng, err = flightDateRange(pre)
	}
	if err != nil {
		log.Printf("trend %s: rentang tanggal gagal: %v", page, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "trend not available"})
		return
	}
	if rng[1] == 0 {
		c.JSON(http.StatusOK, gin.H{"period": period, "buckets": []trendBucket{}})
		return
	}
	first := dayOf(rng[0])
	date, day, ok := parseDay(c.Query("date"))
	if !ok || date > rng[1] {
		date, day = rng[1], dayOf(rng[1])
	}

	startOf, nextOf := weekStart, func(t time.Time) time.Time { return t.AddDate(0, 0, 7) }
	if period == "month" {
		startOf, nextOf = monthStart, func(t time.Time) time.Time { return t.AddDate(0, 1, 0) }
	}
	from := startOf(day)
	for range trendBuckets - 1 {
		from = startOf(from.AddDate(0, 0, -1))
	}
	hist, err := dailyHistory(page, base, laterDay(from, first), day)
	if err != nil {
		log.Printf("trend %s gagal: %v", page, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "trend not available"})
		return
	}
	joined := joinedCheck(date)
	byDay := map[int32]revMetric{}
	for _, h := range hist {
		d, _ := toNumber(h.Key)
		byDay[int32(d)] = h
	}

	buckets := []trendBucket{}
	for bs := from; !bs.After(day); bs = nextOf(bs) {
		be := nextOf(bs).AddDate(0, 0, -1)
		lo, hi := laterDay(bs, first), be
		if hi.After(day) {
			hi = day
		}
		if hi.Before(lo) {
			continue // sebelum data pertama
		}
		b := trendBucket{From: yymmddOf(lo), To: yymmddOf(hi),
			Partial: be.After(day) || lo.After(bs)}
		b.Key = yymmddOf(bs)
		for d := lo; !d.After(hi); d = d.AddDate(0, 0, 1) {
			b.Days++
			ymd := yymmddOf(d)
			if !joined(ymd) && ymd != date {
				continue
			}
			b.Ready++
			if m, ok := byDay[ymd]; ok {
				b.add(m)
			}
		}
		buckets = append(buckets, b)
	}
	c.JSON(http.StatusOK, gin.H{"period": period, "date": date, "buckets": buckets})
}

func weekStart(t time.Time) time.Time {
	return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7)) // Senin
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// dailyHistory: metrik per hari (flight + kargo) from..to, sama dengan
// history Insight halaman Revenue (kargo: revenue + berat) / Cargo (lengkap).
func dailyHistory(page string, base bson.M, from, to time.Time) ([]revMetric, error) {
	withDates := func(find bson.M) bson.M {
		f := cloneFind(find)
		f["date_operating"] = bson.M{"$gte": yymmddOf(from), "$lte": yymmddOf(to)}
		return f
	}
	var (
		flights []revMetric
		cargo   map[int32]cargoValue
		cRows   []cargoRow
		errs    = make(chan error, 2)
	)
	go func() {
		errs <- reportAggregate(flightCollection, append(revenueFlights(withDates(base)),
			revMetricGroup("$date_operating"), sortByKey), &flights)
	}()
	go func() {
		if page == "cargo" {
			p := mongo.Pipeline{{{Key: "$match", Value: withDates(cargoScope(base))}}}
			for _, s := range cargoGroup("$date_operating") {
				for k, v := range s {
					p = append(p, bson.D{{Key: k, Value: v}})
				}
			}
			errs <- cargoAggregate(p, &cRows)
			return
		}
		f := withDates(base)
		addCond(f, "region", bson.M{"$ne": charterRegion})
		var err error
		cargo, err = getCargoDates(f)
		errs <- err
	}()
	var err error
	for range 2 {
		if e := <-errs; e != nil && err == nil {
			err = e
		}
	}
	if err != nil {
		return nil, err
	}
	if page == "cargo" {
		out := mergeCargo(flights, cRows)
		sort.Slice(out, func(i, j int) bool {
			a, _ := toNumber(out[i].Key)
			b, _ := toNumber(out[j].Key)
			return a < b
		})
		return out, nil
	}
	for i := range flights {
		d, _ := toNumber(flights[i].Key)
		flights[i].Cargo = cargo[int32(d)].Rev
		flights[i].Weight = cargo[int32(d)].Cw
	}
	return flights, nil
}
