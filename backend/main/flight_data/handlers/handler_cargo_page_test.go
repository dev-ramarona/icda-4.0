package handlerFlight

import "testing"

// Kargo ditempel ke metrik flight per key; key yang hanya ada di kargo tetap ikut
func TestMergeCargo(t *testing.T) {
	flights := []revMetric{{Key: "UPG-CGK", Flights: 3, Passengers: 450}}
	cargo := []cargoRow{
		{Key: "UPG-CGK", Rev: 1000, Weight: 50, Flights: 2},
		{Key: "CGK-KNO", Rev: 300, Weight: 20, Flights: 1},
	}
	out := mergeCargo(flights, cargo)
	if len(out) != 2 {
		t.Fatalf("want 2 rows, got %d", len(out))
	}
	if out[0].Flights != 3 || out[0].Cargo != 1000 || out[0].Weight != 50 || out[0].CargoFlights != 2 {
		t.Errorf("merged row wrong: %+v", out[0])
	}
	if out[1].Key != "CGK-KNO" || out[1].Flights != 0 || out[1].Cargo != 300 {
		t.Errorf("cargo-only row wrong: %+v", out[1])
	}
	if flights[0].Cargo != 0 {
		t.Errorf("input slice must not be modified")
	}
}

// Penerbangan dihitung distinct primary_key (2 segmen 1 flight = 1 flight)
func TestCargoSum(t *testing.T) {
	s := cargoSum{}
	s.add(cargoLeg{PrimaryKey: "A", Revenue: 100, Weight: 10})
	s.add(cargoLeg{PrimaryKey: "A", Revenue: 50, Weight: 5})
	s.add(cargoLeg{PrimaryKey: "B", Revenue: 30, Weight: 0})
	v := s.values()
	if v["flights"] != 2.0 {
		t.Errorf("flights = %v, want 2", v["flights"])
	}
	if v["revenue_perkg"] != 180.0/15.0 {
		t.Errorf("revenue_perkg = %v", v["revenue_perkg"])
	}
	if (cargoSum{}).values()["revenue_perkg"] != nil {
		t.Errorf("zero weight must give nil ratio")
	}
}
