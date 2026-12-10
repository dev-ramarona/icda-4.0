package fncPsglst

import (
	mdlPsglst "backend/main/process/psglst/model"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// reCache menyimpan regex yang sudah dikompilasi (dulu dikompilasi ulang per
// penumpang x per aturan, R-2). Pola yang tidak valid disimpan sebagai nil
// supaya tidak panic (dulu MustCompile dengan data master, K-1).
var reCache sync.Map

func reMatch(pattern, s string) bool {
	v, ok := reCache.Load(pattern)
	if !ok {
		re, err := regexp.Compile(pattern)
		if err != nil {
			log.Printf("psglst: regex tidak valid %q: %v", pattern, err)
			re = nil
		}
		v, _ = reCache.LoadOrStore(pattern, re)
	}
	re, _ := v.(*regexp.Regexp)
	return re != nil && re.MatchString(s)
}

// Filter upsert psgdtl. Kode lama memakai prmkey ATAU (psgrid+flnbfl+depart);
// kalau psgrid kosong, penumpang berbeda bisa saling timpa (S-4), jadi
// kondisi psgrid hanya dipakai kalau psgrid terisi.
func psgdtlFilter(p mdlPsglst.MdlPsglstPsgdtlDtbase) bson.M {
	if p.Psgrid == "" {
		return bson.M{"prmkey": p.Prmkey}
	}
	return bson.M{"$or": bson.A{
		bson.M{"prmkey": p.Prmkey},
		bson.M{"psgrid": p.Psgrid, "flnbfl": p.Flnbfl, "depart": p.Depart},
	}}
}

// segtktJourney memotong segmen tiket (format "waktuBerangkat:waktuTiba-
// DEP-ARR-...-FLNB-...", dipisah "|") menjadi perjalanan, lalu mengembalikan
// perjalanan yang memuat flight ini. Dipakai untuk FBA tertinggi (hfbabt).
//
// Perjalanan baru dimulai kalau jeda dari segmen sebelumnya > 24 jam, atau
// tiket pulang-pergi berbalik arah (rute = kebalikan segmen sebelumnya).
//
// Kode lama menghitung jeda dengan tanda terbalik (selalu negatif, jadi
// aturan 24 jam tidak pernah jalan), membuang segmen pertama perjalanan baru,
// dan untuk flight pulang mengambil perjalanan berangkat. Kalau tidak ada
// segmen yang cocok, semua segmen dipakai (sama dengan hasil lama).
func segtktJourney(segs []string, timefl int64, routvc, flnbfl string) []string {
	if len(segs) == 0 {
		return segs
	}
	first := strings.Split(segs[0], "-")
	last := strings.Split(segs[len(segs)-1], "-")
	roundTrip := first[1] == last[2]

	var journeys [][]string
	var cur []string
	match := -1
	prvTime, prvBack := "", ""
	for _, seg := range segs {
		cpn := strings.Split(seg, "-")
		tm := strings.Split(cpn[0], ":")
		route := cpn[1] + "-" + cpn[2]

		if len(cur) > 0 {
			gap := false
			p, e1 := time.Parse("0601021504", prvTime)
			n, e2 := time.Parse("0601021504", tm[0])
			if e1 == nil && e2 == nil && n.Sub(p).Hours() > 24 {
				gap = true
			}
			if gap || (roundTrip && route == prvBack) {
				journeys = append(journeys, cur)
				cur = nil
			}
		}
		cur = append(cur, seg)

		if t, _ := strconv.ParseInt(tm[0], 10, 64); match < 0 &&
			(t == timefl || (routvc == route && flnbfl == cpn[5])) {
			match = len(journeys)
		}

		// Waktu tiba (kalau ada) dipakai sebagai acuan jeda segmen berikutnya
		prvBack = cpn[2] + "-" + cpn[1]
		prvTime = tm[0]
		if tm[1] != "0101010000" {
			prvTime = tm[1]
		}
	}
	journeys = append(journeys, cur)
	if match < 0 {
		return segs
	}
	return journeys[match]
}

// provinceOf = region satu rute, aturan sama dengan region per penumpang:
// JED/MED = REG Umroh, SL = REG Thai Lion, OD = REG Malindo, selain itu
// dari master apndix_provnc.
func provinceOf(route, airline string, sycProvnc *sync.Map) string {
	switch {
	case strings.Contains(route, "JED") || strings.Contains(route, "MED"):
		return "REG Umroh"
	case airline == "SL":
		return "REG Thai Lion"
	case airline == "OD":
		return "REG Malindo"
	}
	if v, ok := sycProvnc.Load(route); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
