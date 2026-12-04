package handlerFlight

import (
	modelUser "backend/main/user/models"
	"testing"
	"time"
)

func TestInfantAge(t *testing.T) {
	flown := time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		dob  string
		want int
		ok   bool
	}{
		{"01APR26", 0, true},
		{"07NOV24", 1, true},
		{"17SEP24", 2, true}, // tepat 2 tahun saat terbang
		{"18SEP24", 1, true},
		{"01JAN20", 6, true},
		{"BUKAN", 0, false},
	}
	for _, c := range cases {
		got, ok := infantAge(c.dob, flown)
		if ok != c.ok || got != c.want {
			t.Errorf("infantAge(%s) = %d,%v mau %d,%v", c.dob, got, ok, c.want, c.ok)
		}
	}
}

func TestUserTabs(t *testing.T) {
	f := func(key string) modelUser.UserFormats { return modelUser.UserFormats{Key: key, Sub: "MANIFEST"} }
	// Role infant: hanya tab Infant
	tabs, _ := userTabs(map[string]modelUser.UserFormats{"INFANT": f("FMT:FLIGHT:MANIFEST:DETAIL:INFANT")})
	if len(tabs) != 1 || tabs[0].Key != "INFANT" {
		t.Errorf("role infant: %+v", tabs)
	}
	// Surcharge saja tetap membuka tab bagasi; Jeddah/Ticket tidak punya tab
	tabs, byTab := userTabs(map[string]modelUser.UserFormats{
		"SURCHARGE": f("FMT:FLIGHT:MANIFEST:DETAIL:SURCHARGE"),
		"JEDDAH":    f("FMT:FLIGHT:MANIFEST:DETAIL:JEDDAH"),
		"TICKET":    f("FMT:FLIGHT:MANIFEST:DETAIL:TICKET"),
	})
	if len(tabs) != 1 || tabs[0].Key != "BAGGAGE" || byTab["BAGGAGE"].Key != "FMT:FLIGHT:MANIFEST:DETAIL:SURCHARGE" {
		t.Errorf("surcharge: %+v", tabs)
	}
	// Admin (semua format): overview dulu, semua tab ada
	all := map[string]modelUser.UserFormats{}
	for _, n := range []string{"ALL", "INFANT", "PAPER", "BAGGAGE", "WCHR", "IR", "CREW", "ERROR"} {
		all[n] = f("FMT:FLIGHT:MANIFEST:DETAIL:" + n)
	}
	tabs, _ = userTabs(all)
	if len(tabs) != len(manifestTabs) || tabs[0].Key != "OVERVIEW" {
		t.Errorf("admin: %d tab", len(tabs))
	}
}
