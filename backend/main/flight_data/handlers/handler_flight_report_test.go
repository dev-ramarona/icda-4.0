package handlerFlight

import (
	modelFlight "backend/main/flight_data/models"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestReportRange(t *testing.T) {
	anchor := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	start, end, _ := reportRange(periodDaily, anchor)
	if start != 261001 || end != 261031 {
		t.Fatalf("daily = %d-%d, mau 261001-261031", start, end)
	}
	_, _, dates := reportRange(periodDow, anchor)
	list, ok := dates["$in"].(bson.A)
	if !ok || len(list) != trendWeeks || list[0] != int32(261031) || list[1] != int32(261024) {
		t.Fatalf("dow = %v", dates)
	}
	start, _, _ = reportRange(periodMonthly, anchor)
	if start != 251101 {
		t.Fatalf("monthly start = %d, mau 251101", start)
	}
}

func TestFinishReport(t *testing.T) {
	total := modelFlight.FlightReportRow{}
	addReport(&total, modelFlight.FlightReportRow{Flight: 2, Seat: 200, Pax: 150, Flh: 4, Rev: 400, Cost: 300, ProfitFlight: 1, CargoCw: 10, CargoRev: 50})
	addReport(&total, modelFlight.FlightReportRow{Flight: 2, Seat: 200, Pax: 50, Flh: 4, Rev: 100, Cost: 300, CargoCw: 15, CargoRev: 50})
	r := finishReport(total)
	// rasio dari total, bukan rata-rata rasio
	if r.Lf != 50 || r.Profit != -100 || r.Rph != 62.5 || r.ProfitPrstnc != 25 || r.CargoYield != 4 || r.TotalRev != 600 {
		t.Fatalf("finishReport = %+v", r)
	}
}

func TestSortFlightNumbers(t *testing.T) {
	list := []string{"740", "98", "A1", "1740", "12"}
	sortFlightNumbers(list)
	if !slices.Equal(list, []string{"12", "98", "740", "1740", "A1"}) {
		t.Fatalf("urutan = %v", list)
	}
}
