package fncMnfsmr

import (
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func newAcc() *flightAcc {
	return &flightAcc{keys: map[string]map[string]int64{}, pnrs: map[string]*pnrAcc{},
		susp: map[string]mdlMnfsmr.MdlMnfsmrSuspct{}}
}

func row(extra bson.M) bson.M {
	r := bson.M{"airlfl": "JT", "flnbfl": "30", "depart": "CGK", "datefl": int32(261208), "isitfl": "F",
		"routfl": "CGK-DPS", "seatcn": "215", "tktnvc": "990", "statvc": "USED", "pnrcde": "AAA"}
	for k, v := range extra {
		r[k] = v
	}
	return r
}

func TestFlightAcc(t *testing.T) {
	a := newAcc()
	free := map[string]bool{"JT2151A": true}
	rows := []bson.M{
		// PNR AAA: 2 penumpang, bagasi 30 kg, gratis 20, bayar 5 -> lebih 10, belum bayar 5
		row(bson.M{"wtotbt": int32(30), "ftotbt": int32(20), "ptotbt": int32(5), "qtotbt": int32(2), "seatpx": "1A"}),
		row(bson.M{"wtotbt": int32(30), "ftotbt": int32(20), "ptotbt": int32(5), "qtotbt": int32(2),
			"isitif": "INF", "paxsif": "BAYI,ANAK,01JAN20", "tktnif": "", "gpcdae": "BG", "wgbgae": int32(10)}),
		// PNR BBB: tanpa bagasi, paper ticket, WCHR, IR, staff, transit, kupon OK
		row(bson.M{"pnrcde": "BBB", "codels": "F|TKT", "hmeloc": "JKT", "agtdie": "5GWB", "isitwc": "WCHR",
			"arrivl": "DPS", "isitir": "IR", "codeir": "MXP", "isitnr": "STAFF", "isittx": "TX", "statvc": "OK",
			"isitiv": "INVL", "routvf": "CGK-JED", "tourcd": ""}),
		// Tidak flown + NOT CLEAR (data check tetap dihitung)
		row(bson.M{"pnrcde": "CCC", "isitfl": "N", "mnfest": "NOT CLEAR", "noterr": "PNR NIL|FARE NIL", "tktnvc": ""}),
	}
	for _, r := range rows {
		a.add(r, free)
	}
	d := a.finish(2612081200)

	check := func(name string, got, want int64) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %d, mau %d", name, got, want)
		}
	}
	check("totpsg", d.Totpsg, 4)
	check("totfln", d.Totfln, 3)
	check("totnfl", d.Totnfl, 1)
	check("totinf", d.Totinf, 1)
	check("infage", d.Infage, 1)
	check("infntk", d.Infntk, 1)
	check("infflg", d.Infflg, 1)
	check("totppr", d.Totppr, 1)
	check("totwch", d.Totwch, 1)
	check("totirr", d.Totirr, 1)
	check("totstf", d.Totstf, 1)
	check("tottrx", d.Tottrx, 1)
	check("totinv", d.Totinv, 1)
	check("vcrunu", d.Vcrunu, 1) // BBB statvc OK
	check("vcrnil", d.Vcrnil, 0) // CCC tanpa tiket tapi tidak flown
	check("totntc", d.Totntc, 1)
	check("totjed", d.Totjed, 1)
	check("jedntr", d.Jedntr, 1)
	check("totbpn", d.Totbpn, 1) // hanya AAA yang punya bagasi
	check("bagpax", d.Bagpax, 2)
	check("totbqt", d.Totbqt, 2)
	check("excpnr", d.Excpnr, 1)
	check("unppnr", d.Unppnr, 1)
	check("totebt", d.Totebt, 1)
	check("sasclr", d.Sasclr, 1) // kursi 1A gratis
	check("sasunc", d.Sasunc, 2)
	if d.Totbwt != 30 || d.Excwgt != 10 || d.Unpwgt != 5 || d.Ebtwgt != 10 {
		t.Errorf("bagasi: berat %v lebih %v belum bayar %v ebt %v", d.Totbwt, d.Excwgt, d.Unpwgt, d.Ebtwgt)
	}
	if len(d.Notrsn) != 2 {
		t.Errorf("notrsn: %+v", d.Notrsn)
	}
	if d.Routfl != "CGK-DPS" || d.Seatcn != "215" || d.Updtme != 2612081200 {
		t.Errorf("kunci: %+v", d)
	}
}

func TestFlightKeyAndDates(t *testing.T) {
	if k := FlightKey("JT", "2792", "CGK", 261208); k != "JT2792CGK261208" {
		t.Errorf("FlightKey = %s (harus sama dengan prmkey psgsmr)", k)
	}
	if k := FlightKey("JT", "30", "CGK", 10101); k != "JT30CGK010101" {
		t.Errorf("FlightKey tanggal pendek = %s", k)
	}
	days, err := dateRange(261130, 261128)
	if err != nil || len(days) != 3 || days[0] != 261128 || days[2] != 261130 {
		t.Errorf("dateRange terbalik: %v %v", days, err)
	}
	if _, err := dateRange(491231, 491231); err == nil {
		t.Errorf("tanggal masa depan harus ditolak")
	}
	if _, err := dateRange(261340, 261340); err == nil {
		t.Errorf("tanggal tidak valid harus ditolak")
	}
}

func TestSuspect(t *testing.T) {
	a := newAcc()
	rows := []bson.M{
		// 1 koli 33 kg -> Suspect
		row(bson.M{"pnrcde": "SZW", "tktnvc": "9902153457179", "cpnbvc": int32(1), "qntybt": int32(1), "wghtbt": int32(33),
			"qtotbt": int32(1), "wtotbt": int32(33), "nmelst": "KRISNUGROHO", "nmefst": "BONDAN MR", "clssvc": "N",
			"timeis": int64(2611051200), "totpax": int32(1)}),
		// baris ganda kupon yang sama -> tetap satu kasus
		row(bson.M{"pnrcde": "SZW", "tktnvc": "9902153457179", "cpnbvc": int32(1), "qntybt": int32(1), "wghtbt": int32(33)}),
		// 1 koli tepat 32 kg -> bukan Suspect
		row(bson.M{"pnrcde": "AAA", "tktnvc": "1", "cpnbvc": int32(1), "qntybt": int32(1), "wghtbt": int32(32)}),
		// 2 koli 70 kg -> Suspect (70 > 64)
		row(bson.M{"pnrcde": "AAB", "tktnvc": "2", "cpnbvc": int32(2), "qntybt": int32(2), "wghtbt": int32(70)}),
		// tanpa koli tapi ada berat -> Suspect, tanpa tiket
		row(bson.M{"pnrcde": "AAC", "tktnvc": "", "nmelst": "X", "nmefst": "Y", "qntybt": int32(0), "wghtbt": int32(5)}),
		// tidak flown -> tidak dihitung
		row(bson.M{"pnrcde": "AAD", "isitfl": "N", "tktnvc": "3", "qntybt": int32(1), "wghtbt": int32(40)}),
	}
	for _, r := range rows {
		a.add(r, nil)
	}
	d := a.finish(2611061200)
	if d.Totsus != 3 || len(d.Suslst) != 3 {
		t.Fatalf("suspect = %d %+v", d.Totsus, d.Suslst)
	}
	keys := []string{d.Suslst[0].Cpnkey, d.Suslst[1].Cpnkey, d.Suslst[2].Cpnkey}
	want := []string{"2/2", "PNR AAC X/Y", "9902153457179/1"} // urut PNR
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("urutan/kunci = %v, mau %v", keys, want)
			break
		}
	}
	s := d.Suslst[2]
	if s.Wghtbt != 33 || s.Qntybt != 1 || s.Nmelst != "KRISNUGROHO" || s.Clssvc != "N" || s.Timeis != 2611051200 || s.Totpax != 1 {
		t.Errorf("isi kupon: %+v", s)
	}
}
