package fncPsglst

import (
	fncApndix "backend/main/process/apndix/function"
	mdlPsglst "backend/main/process/psglst/model"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	fncApndix.Airlns = []string{"JT"}
	fncApndix.Mxsssn = 5
	cases := []struct {
		name   string
		in     RunParams
		ok     bool
		worker int
	}{
		{"default kemarin, semua bandara", RunParams{}, true, 5},
		{"satu flight", RunParams{Datefl: daysAgo(1), Airlfl: "JT", Depart: "CGK", Flnbfl: "890"}, true, 1},
		{"satu bandara", RunParams{Datefl: daysAgo(4), Depart: "CGK"}, true, 3},
		{"worker dibatasi", RunParams{Datefl: daysAgo(0), Worker: 99}, true, 5},
		{"lebih dari H-4", RunParams{Datefl: daysAgo(5)}, false, 0},
		{"airline belum diizinkan", RunParams{Datefl: daysAgo(1), Airlfl: "ID"}, false, 0},
		{"tanggal salah", RunParams{Datefl: 261399}, false, 0},
		{"tanggal masa depan", RunParams{Datefl: 491231}, false, 0},
		{"flight bukan angka", RunParams{Datefl: daysAgo(1), Flnbfl: "8A"}, false, 0},
	}
	for _, c := range cases {
		err := c.in.Validate()
		if c.ok != (err == nil) {
			t.Errorf("%s: err=%v", c.name, err)
			continue
		}
		if !c.ok && !errors.Is(err, ErrInput) {
			t.Errorf("%s: harus ErrInput, dapat %v", c.name, err)
		}
		if c.ok && c.in.Worker != c.worker {
			t.Errorf("%s: worker=%d, harus %d", c.name, c.in.Worker, c.worker)
		}
	}
}

func TestReMatchInvalidPattern(t *testing.T) {
	if reMatch("-(JT", "-JT-") {
		t.Fatal("pola tidak valid harus false, bukan panic")
	}
	if !reMatch("-(JT|ID)-", "x-ID-y") {
		t.Fatal("pola valid harus cocok")
	}
}

func TestPsgdtlFilter(t *testing.T) {
	f := psgdtlFilter(mdlPsglst.MdlPsglstPsgdtlDtbase{Prmkey: "A"})
	if _, ok := f["$or"]; ok {
		t.Fatal("psgrid kosong tidak boleh pakai $or (S-4)")
	}
	f = psgdtlFilter(mdlPsglst.MdlPsglstPsgdtlDtbase{Prmkey: "A", Psgrid: "P1"})
	if _, ok := f["$or"]; !ok {
		t.Fatal("psgrid terisi harus pakai $or")
	}
}

func daysAgo(n int) int32 {
	v, _ := strconv.Atoi(time.Now().AddDate(0, 0, -n).Format("060102"))
	return int32(v)
}

func TestSegtktJourney(t *testing.T) {
	// format: berangkat:tiba-DEP-ARR-STATUS-AIRL-FLNB-KELAS
	out := "2612010800:2612011000-CGK-UPG-USED-JT-890-Y"
	cnx := "2612011100:2612011300-UPG-DJJ-USED-JT-790-Y"
	back := "2612051500:2612051900-DJJ-CGK-OK-JT-791-Y"
	ret1 := "2612050900:2612051100-UPG-CGK-OK-JT-891-Y"
	join := func(s ...string) string { return strings.Join(s, "|") }
	cases := []struct {
		name  string
		segs  []string
		timef int64
		want  string
	}{
		{"pulang-pergi, flight berangkat", []string{out, ret1}, 2612010800, join(out)},
		{"pulang-pergi, flight pulang", []string{out, ret1}, 2612050900, join(ret1)},
		{"transit < 24 jam satu perjalanan", []string{out, cnx, back}, 2612011100, join(out, cnx)},
		{"jeda > 24 jam perjalanan baru", []string{out, cnx, back}, 2612051500, join(back)},
		{"tidak cocok = semua segmen", []string{out, ret1}, 2601010000, join(out, ret1)},
	}
	for _, c := range cases {
		got := strings.Join(segtktJourney(c.segs, c.timef, "", ""), "|")
		if got != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

func TestProvinceOf(t *testing.T) {
	m := &sync.Map{}
	m.Store("CGK-UPG", "REG Sul-Pap 2")
	cases := map[[2]string]string{
		{"CGK-UPG", "JT"}: "REG Sul-Pap 2",
		{"CGK-JED", "JT"}: "REG Umroh",
		{"DMK-CNX", "SL"}: "REG Thai Lion",
		{"KUL-PEN", "OD"}: "REG Malindo",
		{"CGK-XXX", "JT"}: "",
	}
	for in, want := range cases {
		if got := provinceOf(in[0], in[1], m); got != want {
			t.Errorf("%v: %q, harus %q", in, got, want)
		}
	}
}
