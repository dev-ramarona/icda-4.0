package handlerFlight

import (
	"testing"

	fncPsglst "backend/main/process/psglst/function"
)

// Beberapa error di flight yang sama = satu run; prmkey fllist/psglst diutamakan
func TestRetryListGroupsPerFlight(t *testing.T) {
	rows := []fncPsglst.Errlog{
		{Prmkey: "fldtilJT1CGK-DPS261210", Erpart: "fldtil", Airlfl: "JT", Flnbfl: "1", Routfl: "CGK-DPS", Datefl: 261210},
		{Prmkey: "psglstJT1CGK-DPS261210", Erpart: "psglst", Airlfl: "JT", Flnbfl: "1", Routfl: "CGK-DPS", Datefl: 261210},
		{Prmkey: "fllstlJTCGK261210", Erpart: "fllstl", Airlfl: "JT", Depart: "CGK", Datefl: 261210},
		{Prmkey: "sssionJT261210", Erpart: "sssion", Airlfl: "JT", Datefl: 261210},
	}
	list := retryList(rows, "tester")
	if len(list) != 3 {
		t.Fatalf("want 3 runs, got %d: %+v", len(list), list)
	}
	if list[0].Prmkey != "psglstJT1CGK-DPS261210" || list[0].Depart != "CGK" || list[0].Worker != 1 {
		t.Errorf("flight run = %+v", list[0])
	}
	if list[1].Flnbfl != "" || list[1].Depart != "CGK" {
		t.Errorf("airport run = %+v", list[1])
	}
	if list[2].Depart != "" || list[2].Updtby != "tester" {
		t.Errorf("airline run = %+v", list[2])
	}
}
