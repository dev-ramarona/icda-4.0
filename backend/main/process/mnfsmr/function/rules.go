// Package fncMnfsmr membangun summary manifest per flight (mnfest_mnfsmr)
// dari psglst_psgdtl. Aturan kasus (infant, seat assignment, ...) ada di
// sini supaya summary, insight, dan tabel detail memakai aturan yang sama.
package fncMnfsmr

import (
	handlerPublic "backend/public/handlers"
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	SmrCollection = "mnfest_mnfsmr"
	LogCollection = "mnfest_mnflog"
	ChkCollection = "mnfest_mnfchk" // status pemeriksaan kasus (user)
	FileBucket    = "mnfest_mnffle" // GridFS: file bukti pemeriksaan
	lckCollection = "mnfest_mnflck"
	dtlCollection = "psglst_psgdtl"
)

// Str: nilai field sebagai teks ("" kalau tidak ada)
func Str(row bson.M, key string) string {
	if v, ok := row[key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

// Number: nilai field angka (int32/int64/float64), 0 kalau bukan angka
func Number(row bson.M, key string) float64 {
	switch v := row[key].(type) {
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}

// SeatAssign: status seat assignment, sama dengan format SABDA ICDA lama
func SeatAssign(row bson.M, free map[string]bool) (status, note string) {
	first, last := Str(row, "nmefst"), Str(row, "nmelst")
	switch {
	case Str(row, "isitct") == "CT":
		return "CLEAR", "CHARTER FLIGHT"
	case free[Str(row, "airlfl")+Str(row, "seatcn")+Str(row, "seatpx")]:
		return "CLEAR", "SEAT FREE"
	case Str(row, "seatcn") == "436" || Str(row, "seatcn") == "440":
		return "CLEAR", "WIDE BODY"
	case strings.Contains(first, "STCR") || strings.Contains(last, "STCR"):
		return "CLEAR", "STCR"
	case strings.Contains(Str(row, "gpcdae"), "SA"):
		return "CLEAR", "EMD PRE RESERVED SEAT ASSIGNMENT"
	case strings.Contains(Str(row, "agtdcr"), "OT1"):
		return "UNCLEAR", "BOOKING BY BOOK CABIN"
	}
	return "UNCLEAR", "PRINT HISTORY CHECK-IN"
}

// SeatFreeSet: kursi gratis per airline+konfigurasi+kursi (apndix_seatsa).
// Dibaca setiap dipakai (±500 dokumen kecil) supaya perubahan di Master
// Data langsung berlaku.
func SeatFreeSet() map[string]bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	set := map[string]bool{}
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("apndix_seatsa")
	cursor, err := table.Find(ctx, bson.M{})
	if err == nil {
		var rows []struct {
			Airline string `bson:"airlfl"`
			Config  string `bson:"seatcn"`
			Seat    string `bson:"seatpx"`
		}
		if err = cursor.All(ctx, &rows); err == nil {
			for _, r := range rows {
				set[r.Airline+r.Config+r.Seat] = true
			}
		}
	}
	if err != nil {
		log.Printf("apndix_seatsa gagal dibaca: %v", err)
	}
	return set
}

var dobRe = regexp.MustCompile(`^(\d{2})([A-Z]{3})(\d{2})$`)

// InfantAge: umur (tahun penuh) dari tanggal lahir "01APR26" pada tanggal terbang
func InfantAge(dob string, flown time.Time) (int, bool) {
	m := dobRe.FindStringSubmatch(strings.TrimSpace(dob))
	if m == nil {
		return 0, false
	}
	born, err := time.Parse("02Jan06", m[1]+m[2][:1]+strings.ToLower(m[2][1:])+m[3])
	if err != nil {
		return 0, false
	}
	if born.After(flown) {
		born = born.AddDate(-100, 0, 0)
	}
	// Bandingkan bulan & tanggal (bukan YearDay, yang bergeser di tahun kabisat)
	age := flown.Year() - born.Year()
	if flown.Month() < born.Month() || (flown.Month() == born.Month() && flown.Day() < born.Day()) {
		age--
	}
	return age, true
}

// InfantDob: nama infant dan tanggal lahir dari paxsif ("NAMA,DEPAN,01APR26")
func InfantDob(paxsif string) (name, dob string) {
	parts := strings.Split(paxsif, ",")
	if len(parts) >= 3 {
		return strings.Join(parts[:len(parts)-1], ", "), parts[len(parts)-1]
	}
	return paxsif, ""
}

// InfantFlags: alasan infant perlu dicek (umur 2+, tanpa tiket infant)
func InfantFlags(row bson.M) (age int, hasAge bool, flags []string) {
	_, dob := InfantDob(Str(row, "paxsif"))
	if a, ok := InfantAge(dob, DayOf(toInt32(row["datefl"]))); ok {
		age, hasAge = a, true
		if a >= 2 {
			flags = append(flags, "Age 2+ (child fare)")
		}
	}
	if Str(row, "tktnif") == "" {
		flags = append(flags, "No infant ticket")
	}
	return age, hasAge, flags
}

// IsPaper: paper ticket = codels berisi TKT
func IsPaper(row bson.M) bool { return strings.Contains(Str(row, "codels"), "TKT") }

// IsJeddah: rute VCR lengkap lewat JED
func IsJeddah(row bson.M) bool { return strings.Contains(Str(row, "routvf"), "JED") }

// Reasons: alasan NOT CLEAR (noterr dipisah "|")
func Reasons(noterr string) []string {
	out := []string{}
	for _, p := range strings.Split(noterr, "|") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// DayOf: YYMMDD -> tanggal (lokal)
func DayOf(d int32) time.Time {
	t, err := time.ParseInLocation("060102", fmt.Sprintf("%06d", d), time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

// YmdOf: tanggal -> YYMMDD
func YmdOf(t time.Time) int32 {
	return int32(t.Year()%100*10000 + int(t.Month())*100 + t.Day())
}

func toInt32(v any) int32 {
	switch x := v.(type) {
	case int32:
		return x
	case int64:
		return int32(x)
	case float64:
		return int32(x)
	case int:
		return int32(x)
	}
	return 0
}

// FlightKey: prmkey summary = prmkey psglst_psgsmr (airline+flight+depart+tanggal)
func FlightKey(airlfl, flnbfl, depart string, datefl int32) string {
	return fmt.Sprintf("%s%s%s%06d", airlfl, flnbfl, depart, datefl)
}

// Batas berat satu koli bagasi. Lebih dari koli x batas = Suspect.
const SuspectKgPerBag = 32

// IsSuspect: berat bagasi penumpang > koli x 32 kg (aturan sheet surcharge
// lama: Wghtbt > Qntybt*32). Per penumpang, bukan total PNR.
func IsSuspect(r bson.M) bool {
	return Number(r, "wghtbt") > Number(r, "qntybt")*SuspectKgPerBag
}

// CouponKey: kunci kupon kasus. Tiket + nomor kupon; tanpa tiket memakai
// PNR + nama supaya tetap unik di satu flight.
func CouponKey(r bson.M) string {
	if t := Str(r, "tktnvc"); t != "" {
		return fmt.Sprintf("%s/%d", t, int(Number(r, "cpnbvc")))
	}
	return "PNR " + Str(r, "pnrcde") + " " + Str(r, "nmelst") + "/" + Str(r, "nmefst")
}

// NowStamp: waktu sekarang YYMMDDhhmm (sama dengan updtme summary)
func NowStamp() int64 { return nowStamp() }

func nowStamp() int64 {
	var v int64
	fmt.Sscan(time.Now().Format("0601021504"), &v)
	return v
}
