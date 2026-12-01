package handlerFlight

import (
	modelFlight "backend/main/flight_data/models"
	"testing"
	"time"
)

// satu hari data: 10 flight, 100 seat, 80 pax, 5 jam, rev 1000, cost 600
func day(date int32) modelFlight.FlightInsightTrend {
	return modelFlight.FlightInsightTrend{Date: date, Flight: 10, Seat: 100, Pax: 80,
		Flh: 5, Rev: 1000, Cost: 600, Cargo: 50, ProfitFlight: 7}
}

func days(from, to time.Time) []modelFlight.FlightInsightTrend {
	out := []modelFlight.FlightInsightTrend{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		out = append(out, day(yymmdd(d)))
	}
	return out
}

var anchor = time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC) // Selasa

func TestBucketWeekly(t *testing.T) {
	rows := days(anchor.AddDate(0, 0, -100), anchor.AddDate(0, 0, 2))
	got := bucketTrend(rows, periodWeekly, anchor)
	if len(got) != trendWeeks {
		t.Fatalf("weeks = %d, want %d", len(got), trendWeeks)
	}
	last := got[len(got)-1]
	if last.Dot != "28 Oct – 03 Nov" || last.Date != 261103 {
		t.Errorf("last week = %q %d", last.Dot, last.Date)
	}
	if got[0].Dot != "12 Aug – 18 Aug" {
		t.Errorf("first week = %q", got[0].Dot)
	}
	// 7 hari: total dijumlah, rasio dihitung ulang dari total
	if last.Flight != 70 || last.Rev != 7000 || last.Lf != 80 || last.Rph != 200 ||
		last.Cph != 120 || last.Profit != 2800 || last.ProfitPrstnc != 70 {
		t.Errorf("last week values = %+v", last)
	}
}

func TestBucketDow(t *testing.T) {
	rows := days(anchor.AddDate(0, 0, -100), anchor)
	got := bucketTrend(rows, periodDow, anchor)
	if len(got) != 15 { // semua Selasa dalam 101 hari (filter 12 minggu ada di query DB)
		t.Fatalf("dow rows = %d", len(got))
	}
	for _, r := range got {
		if r.Day != "Tue" || r.Flight != 10 {
			t.Errorf("row %q day %q flight %d", r.Dot, r.Day, r.Flight)
		}
	}
	if got[len(got)-1].Dot != "Tue 03-Nov" {
		t.Errorf("last = %q", got[len(got)-1].Dot)
	}
}

func TestBucketMonthly(t *testing.T) {
	rows := days(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), anchor)
	got := bucketTrend(rows, periodMonthly, anchor)
	if len(got) != 12 {
		t.Fatalf("months = %d", len(got))
	}
	first, last := got[0], got[len(got)-1]
	if first.Dot != "Dec 25" || first.Flight != 310 {
		t.Errorf("first = %q flight %d", first.Dot, first.Flight)
	}
	if last.Dot != "Nov 26 MTD" || last.Flight != 30 || last.Date != 261101 {
		t.Errorf("last = %q flight %d date %d", last.Dot, last.Flight, last.Date)
	}
	// akhir bulan: bukan MTD
	end := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	got = bucketTrend(days(end.AddDate(0, 0, -5), end), periodMonthly, end)
	if got[len(got)-1].Dot != "Oct 26" {
		t.Errorf("month end label = %q", got[len(got)-1].Dot)
	}
}

func TestBucketEmpty(t *testing.T) {
	if got := bucketTrend(nil, periodWeekly, anchor); len(got) != 0 {
		t.Errorf("empty = %v", got)
	}
	if trendPeriod("x") != periodDaily || trendPeriod("monthly") != periodMonthly {
		t.Error("trendPeriod whitelist")
	}
}
