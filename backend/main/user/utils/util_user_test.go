package utilUser

import (
	mdlUsrconf "backend/main/user/models"
	"slices"
	"testing"
	"time"
)

// Token role besar harus tetap kecil (cookie browser & header load balancer)
// dan isinya kembali utuh setelah ParseToken.
func TestJWTAccessPack(t *testing.T) {
	var permits []string
	for _, sub := range []string{"MILEAGE", "BLOCKTIME", "CHARTER", "JOINFLIGHT",
		"FAREBASE", "TAXES", "REGION", "SEATASSIGN", "FLIGHTLIST", "FLIGHTHOUR",
		"FLIGHTNUMBER", "CURRENCY", "CLASSLEVEL", "FREEBAGGAGE", "COSTPERHOUR"} {
		for _, act := range []string{"VIEW", "CREATE", "UPDATE", "DOWNLOAD"} {
			permits = append(permits, mdlUsrconf.PermitKey("MASTER", sub, "DATA", act))
		}
	}
	permits = append(permits, "PMT:FLIGHT:MANIFEST:DETAIL:VIEW",
		"PMT:FLIGHT:REVENUE:DETAIL:DOWNLOAD")
	formats := []string{"FMT:FLIGHT:MANIFEST:DETAIL:ALL", "FMT:FLIGHT:MANIFEST:AGGREGATES:DEFAULT",
		"FMT:FLIGHT:MANIFEST:DETAIL:TICKET", "FMT:FLIGHT:MANIFEST:DETAIL:BAGGAGE", "FMT:FLIGHT:REVENUE:DETAIL:ALL"}
	menus := []mdlUsrconf.UserMenuClaim{
		{Key: "MASTER", Title: "Master Data", Detail: "Master & reference data",
			Description: "Centralized management of master and reference data",
			Path:        "/master", Icon: "database", Subs: []string{"MILEAGE", "TAXES"}},
		{Key: "FLIGHT", Title: "Flight Data", Detail: "Manifest & Sales data",
			Description: "Flight related passenger and sales information",
			Path:        "/flight", Icon: "plane", Subs: []string{"MANIFEST", "REVENUE"}},
	}
	user := mdlUsrconf.UserAccounts{Username: "TESTER", NameFull: "TESTER NAME", Role: "RLE:TEST:ALL:VIEW:NONE"}
	role := mdlUsrconf.UserRoles{Permits: permits, Formats: formats}

	token, err := GenerateJWTAccess(user, role, menus, time.Minute, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if len(token) > 2000 {
		t.Errorf("token %d byte untuk %d permit, terlalu besar", len(token), len(permits))
	}

	claims, err := ParseToken(token, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(claims.PermitKey, permits) || !slices.Equal(claims.FormatKey, formats) {
		t.Error("permit/format tidak kembali utuh")
	}
	if len(claims.Menus) != 2 || claims.Menus[1].Path != "/flight" || claims.Menus[0].Subs[1] != "TAXES" {
		t.Errorf("menu tidak kembali utuh: %+v", claims.Menus)
	}
	if claims.Username != "TESTER" || claims.Role != "RLE:TEST:ALL:VIEW:NONE" || claims.Pack != "" {
		t.Errorf("identitas salah: %+v", claims)
	}

	// Pack rusak (tetap ditandatangani benar) harus ditolak
	if _, err := unpackClaims("bukan-deflate"); err == nil {
		t.Error("pack rusak seharusnya error")
	}
}

// Token akun passive: tanpa hak akses, hanya tanda wajib ganti password
func TestJWTPassword(t *testing.T) {
	user := mdlUsrconf.UserAccounts{Username: "TESTER", Role: "RLE:TEST:ALL:VIEW:NONE"}
	token, err := GenerateJWTPassword(user, time.Minute, "secret")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseToken(token, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if !claims.MustChange || len(claims.PermitKey) != 0 || len(claims.Menus) != 0 {
		t.Errorf("token passive salah: %+v", claims)
	}
}
