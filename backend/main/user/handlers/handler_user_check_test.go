package handlerUser

import (
	mdlUsrconf "backend/main/user/models"
	"strings"
	"testing"
)

// Validasi yang ditolak sebelum menyentuh database
func TestCheckRoleRejects(t *testing.T) {
	base := func() mdlUsrconf.UserRoles {
		return mdlUsrconf.UserRoles{Key: "RLE:REVENUE:JAWA:VIEW:NONE", Title: "x", Permits: []string{"SUPER"}}
	}
	bad := []func(*mdlUsrconf.UserRoles){
		func(r *mdlUsrconf.UserRoles) { r.Key = "RLE:REVENUE:JAWA" },                   // 3 segmen
		func(r *mdlUsrconf.UserRoles) { r.Key = "RLE:REVENUE:JAWA:VIEW:NONE:X" },       // 6 segmen
		func(r *mdlUsrconf.UserRoles) { r.Key = "ROLE:REVENUE:JAWA:VIEW:NONE" },        // prefix salah
		func(r *mdlUsrconf.UserRoles) { r.Key = "RLE:REVENUE MANIFEST:ALL:VIEW:NONE" }, // spasi
		func(r *mdlUsrconf.UserRoles) {
			r.Filters = []mdlUsrconf.UserRolesFilter{{Field: "isit:infant", Operator: "in", Value: []string{"Y"}}}
		},
	}
	for i, mutate := range bad {
		r := base()
		mutate(&r)
		msg, err := checkRole(&r)
		if err != nil || msg == "" {
			t.Errorf("kasus %d seharusnya ditolak: msg=%q err=%v", i, msg, err)
		}
	}
	// Key huruf kecil dirapikan jadi huruf besar (lolos validasi key)
	r := base()
	r.Key = "rle:revenue-manifest:all:download:farebase-taxes"
	r.Filters = []mdlUsrconf.UserRolesFilter{{Field: "isit:x", Operator: "in", Value: []string{"Y"}}}
	msg, _ := checkRole(&r)
	if r.Key != "RLE:REVENUE-MANIFEST:ALL:DOWNLOAD:FAREBASE-TAXES" || !strings.Contains(msg, "filter") {
		t.Errorf("key tidak dirapikan / filter tidak ditolak: %q %q", r.Key, msg)
	}
}

func TestCheckPermitRejectsEndpoint(t *testing.T) {
	for _, ep := range []string{"", "flight/revenue", "/icda/v1/Flight/X", "GET /icda/v1/flight/details"} {
		p := mdlUsrconf.UserPermits{Title: "x", Menu: "FLIGHT", Sub: "REVENUE", Module: "INSIGHT",
			Action: "VIEW", Method: "GET", Endpoint: ep}
		if msg, err := checkPermit(&p); err != nil || !strings.Contains(msg, "endpoint") {
			t.Errorf("endpoint %q seharusnya ditolak: %q %v", ep, msg, err)
		}
	}
}

func TestCheckFormatRejectsKey(t *testing.T) {
	for _, key := range []string{"FMT:MANIFEST:INFANT", "FMT:FLIGHT:REVENUE:DETAIL:INFANT", "FMT:FLIGHT:MANIFEST:DETAIL:", "FMT:FLIGHT:MANIFEST:DETAIL:A:B"} {
		f := mdlUsrconf.UserFormats{Key: key, Title: "x", Menu: "FLIGHT", Sub: "MANIFEST", Module: "DETAIL", Fields: []string{"a"}}
		if msg, err := checkFormat(&f); err != nil || !strings.Contains(msg, "key format") {
			t.Errorf("key %q seharusnya ditolak: %q %v", key, msg, err)
		}
	}
}
