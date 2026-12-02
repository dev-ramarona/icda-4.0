package handlerFlight

import (
	modelFlight "backend/main/flight_data/models"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReportDates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		query      string
		start, end int32
		ok         bool
	}{
		{"date_start=2026-10-01&date_end=2026-10-31", 261001, 261031, true},
		{"date_end=2026-10-31", 261001, 261031, true},   // default 31 hari
		{"date_start=2026-10-01", 261001, 261031, true}, // maksimal 31 hari ke depan (kalau belum lewat hari ini)
		{"date_start=2026-10-31&date_end=2026-10-01", 0, 0, false},
		{"date_start=2025-01-01&date_end=2026-10-31", 0, 0, false}, // > 366 hari
		{"date_start=31-10-2026", 0, 0, false},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/?"+tc.query, nil)
		start, end, ok := reportDates(c)
		if ok != tc.ok || (ok && (start != tc.start || end != tc.end)) {
			t.Errorf("%s = %d-%d %v, mau %d-%d %v", tc.query, start, end, ok, tc.start, tc.end, tc.ok)
		}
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
