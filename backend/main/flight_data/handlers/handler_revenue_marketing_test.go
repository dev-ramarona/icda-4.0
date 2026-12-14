package handlerFlight

import (
	"math"
	"testing"
)

// Porsi per marketing harus menjumlah ke total penerbangan fisik
func TestMarketingRowsSumToTotal(t *testing.T) {
	f := aggFlight{
		Airline: "JT", Number: "885", Seats: 200, Pax: 180, Hours: 2, Revenue: 90e6, Cost: 60e6, Flown: 1,
		Keys: []string{"a", "b"},
		Marketing: []aggMarketing{
			{Number: "885", Key: "a", Passengers: 135, Revenue: 70e6},
			{Number: "1885", Key: "b", Passengers: 45, Revenue: 20e6},
		},
	}
	rows := marketingRows(f, map[string]float64{"a": 1e6, "b": 2e6})
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	var lf, rph, cost, cargo float64
	for _, r := range rows {
		lf += r["load_factor"].(float64)
		rph += r["revenue_perhour"].(float64)
		cost += r["total_cost"].(float64)
		cargo += r["cargo_revenue"].(float64)
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	if !near(lf, 180.0/200) || !near(rph, 90e6/2) || !near(cost, 60e6) || cargo != 3e6 {
		t.Fatalf("lf %v rph %v cost %v cargo %v", lf, rph, cost, cargo)
	}
	if rows[0]["load_factor"].(float64) != 135.0/200 || rows[0]["total_cost"].(float64) != 45e6 {
		t.Fatalf("porsi marketing pertama salah: %v", rows[0])
	}
	if marketingRows(aggFlight{Marketing: []aggMarketing{{Number: "1"}}}, nil) != nil {
		t.Fatal("tanpa join harus nil")
	}
}
