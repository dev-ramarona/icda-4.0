package handlerFlight

import (
	"slices"
	"testing"
)

// CANCEL hanya menambah counter cancelled; rasio dari jumlah, bukan rata-rata
func TestAggSumValues(t *testing.T) {
	s := aggSum{}
	s.add(aggFlight{Flown: 1, Seats: 200, Pax: 150, Hours: 2, Revenue: 300, Cost: 200})
	s.add(aggFlight{Flown: 1, Seats: 100, Pax: 100, Hours: 1, Revenue: 50, Cost: 100})
	s.add(aggFlight{Cancelled: 1, Seats: 180, Pax: 5, Hours: 2, Revenue: 10, Cost: 50})
	v := s.values()

	if v["flights"] != 2.0 || v["cancelled"] != 1.0 {
		t.Fatalf("flights/cancelled = %v/%v", v["flights"], v["cancelled"])
	}
	if v["total_passenger"] != 250.0 || v["total_seat_configuration"] != 300.0 {
		t.Fatalf("cancel ikut terhitung: pax %v seats %v", v["total_passenger"], v["total_seat_configuration"])
	}
	if lf := v["load_factor"].(float64); lf != 250.0/300.0 {
		t.Fatalf("load factor = %v", lf)
	}
	if cr := v["cancel_rate"].(float64); cr != 1.0/3.0 {
		t.Fatalf("cancel rate = %v", cr)
	}
	if ps := v["profit_share"].(float64); ps != 0.5 {
		t.Fatalf("profit share = %v", ps)
	}
	if v["profit_loss"] != 50.0 {
		t.Fatalf("profit = %v", v["profit_loss"])
	}
}

// Pembagi 0 -> nil (tampil "–"), bukan 0
func TestAggSumEmptyRatios(t *testing.T) {
	v := aggSum{Cancelled: 1}.values()
	for _, k := range []string{"load_factor", "revenue_perhour", "profit_share", "break_even_load_factor"} {
		if v[k] != nil {
			t.Errorf("%s = %v, want nil", k, v[k])
		}
	}
}

// Tabel grup: kolom grup, counter, kolom terdepan, pendamping; kolom teks dibuang
func TestAggVisibleGroup(t *testing.T) {
	cols := aggVisible([]string{"route_operating", "aircraft_type", "total_passenger", "load_factor", "profit_loss"}, "route")
	keys := []string{}
	for _, c := range cols {
		keys = append(keys, c.Key)
	}
	want := []string{"route_operating", "flights", "profit_share", "load_factor", "profit_loss",
		"profit_loss_perflight", "cancelled", "cancel_rate", "total_passenger", "passenger_perflight"}
	if !slices.Equal(keys, want) {
		t.Fatalf("columns\n got %v\nwant %v", keys, want)
	}
}

func TestMatchSearch(t *testing.T) {
	f := aggFlight{Airline: "JT", Number: "853", Route: "PLW-UPG",
		Marketing: []aggMarketing{{Number: "853"}, {Number: "1853"}}}
	for q, want := range map[string]bool{
		"": true, "JT-853": true, "JT 1853": true, "853": true, "ID-853": false,
		"PLW": true, "UPG-SUB": false, "774": false,
	} {
		if got := matchSearch(f, q); got != want {
			t.Errorf("matchSearch(%q) = %v, want %v", q, got, want)
		}
	}
}

func TestLessFlightNumber(t *testing.T) {
	list := []string{"7A", "774", "98", "1853"}
	slices.SortFunc(list, func(a, b string) int {
		if lessFlightNumber(a, b) {
			return -1
		}
		return 1
	})
	if !slices.Equal(list, []string{"98", "774", "1853", "7A"}) {
		t.Fatalf("got %v", list)
	}
}
