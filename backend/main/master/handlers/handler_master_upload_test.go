package handlerMaster

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestNoLeadingZero(t *testing.T) {
	cases := map[string]string{
		"940": "940", "0940": "940", "0007A": "7A", "0": "0", "000": "0", "": "", "12B": "12B",
	}
	for in, want := range cases {
		if got := noLeadingZero(in); got != want {
			t.Errorf("noLeadingZero(%q) = %q, want %q", in, got, want)
		}
	}
}

// Join Flight dari CSV: nol di depan dibuang, prmkey sama dengan data lama
func TestJoinFlightRowParse(t *testing.T) {
	tb, ok := tableOf("JOINFLIGHT")
	if !ok || !tb.Upload || tb.AfterSave == nil {
		t.Fatal("JOINFLIGHT harus bisa upload dan punya sinkron")
	}
	raw := map[string]string{
		"datefl": "2026-03-30", "airlfl": "jt", "flnbfl": "01881", "depart": "amq",
		"arrivl": "upg", "flnbjn": "0881", "totpax": "24", "statjn": "",
	}
	doc := bson.M{}
	for _, f := range uploadFields(tb) {
		v, err := parseValue(f, raw[f.Key])
		if err != nil {
			t.Fatalf("%s: %v", f.Key, err)
		}
		doc[f.Key] = v
	}
	stamp(tb, doc, "tester", true)
	if doc["prmkey"] != "JT1881AMQ260330" || doc["flnbjn"] != "881" || doc["datefl"] != int32(260330) {
		t.Fatalf("hasil parse salah: %v", doc)
	}
}

func TestUploadOnlyCharterJoin(t *testing.T) {
	for _, tb := range tables {
		want := tb.Sub == "CHARTER" || tb.Sub == "JOINFLIGHT"
		if tb.Upload != want {
			t.Errorf("%s Upload = %v", tb.Sub, tb.Upload)
		}
	}
}

func TestUploadDate(t *testing.T) {
	ok := []struct {
		raw, order string
		want       int32
	}{
		{"2026-12-13", orderAuto, 261213},
		{"2026/12/13", orderAuto, 261213},
		{"261213", orderAuto, 261213},
		{"12/13/2026", orderMDY, 261213},
		{"13/12/2026", orderDMY, 261213},
		{"13-12-26", orderDMY, 261213},
		{"13.12.2026", orderDMY, 261213},
		{"5/12/2026", orderDMY, 261205},
		{"5/12/2026", orderMDY, 260512},
		{"13-Dec-26", orderAuto, 261213},
		{"13 Dec 2026", orderAuto, 261213},
		{"Dec 13, 2026", orderAuto, 261213},
		{"46369", orderAuto, 261213},
		{"12/13/2026 0:00", orderMDY, 261213},
	}
	for _, c := range ok {
		got, err := uploadDate(c.raw, c.order)
		if err != nil || got != c.want {
			t.Errorf("uploadDate(%q, %s) = %d, %v; want %d", c.raw, c.order, got, err, c.want)
		}
	}
	for _, c := range []struct{ raw, order string }{
		{"5/12/2026", orderAuto}, {"13/12/2026", orderMDY}, {"31/02/2026", orderDMY}, {"abc", orderAuto},
	} {
		if _, err := uploadDate(c.raw, c.order); err == nil {
			t.Errorf("uploadDate(%q, %s) harus gagal", c.raw, c.order)
		}
	}
	if dateOrderHint("12/13/2026") != orderMDY || dateOrderHint("13/12/2026") != orderDMY || dateOrderHint("5/12/2026") != "" {
		t.Error("dateOrderHint salah")
	}
}
