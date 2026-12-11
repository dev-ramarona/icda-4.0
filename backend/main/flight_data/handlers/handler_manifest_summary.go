package handlerFlight

// ============================================================
// Manifest insight dari summary per flight (mnfest_mnfsmr). Semua tab
// kecuali Overview membaca summary: kartu angka, tren, sebaran, dan daftar
// flight yang punya kasus. Penumpangnya dibuka per flight dari psgdtl
// (handler_manifest_flight.go). Summary dibangun oleh proses psglst dan
// rebuild manual di halaman Process (backend/main/process/mnfsmr).
// ============================================================

import (
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	handlerPublic "backend/public/handlers"
	"context"
	"fmt"
	"log"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type mfDoc = mdlMnfsmr.MdlMnfsmrDtbase

// Daftar hitungan per kunci yang dijadikan sebaran
type mfList struct {
	field string // nama field daftar di summary (mis. codeir)
	title string
}

// Hasil penjumlahan semua flight di rentang
type mfSum struct {
	t       mfDoc                       // jumlah semua angka
	lists   map[string]map[string]int64 // daftar -> kunci -> jumlah
	listFlt map[string]map[string]int64 // daftar -> kunci -> jumlah flight
	flights float64                     // flight di summary (rentang + filter)
	cases   float64                     // flight yang punya kasus tab ini
	most    float64                     // nilai terbesar di satu flight
}

func (s *mfSum) distinct(list string) float64 {
	n := 0
	for k := range s.lists[list] {
		if k != "-" {
			n++
		}
	}
	return float64(n)
}

type mfSpec struct {
	fields    []string               // field summary yang dibaca (selain kunci)
	unit      string                 // satuan nilai utama: count | kg
	value     func(d *mfDoc) float64 // nilai utama per flight (tren, sebaran)
	flag      func(d *mfDoc) float64 // yang perlu dicek per flight (nil = tidak ada)
	isCase    func(d *mfDoc) bool    // flight masuk daftar (nil = value > 0)
	trend     string
	flagLabel string // label "perlu dicek" di tren
	flagNoun  string // isi kolom "Need checking", mis. "not paid"
	lists     []mfList
	kpis      func(s *mfSum) []mfKpi
	title     string // judul daftar flight
	flagNote  string
	columns   []mfColumn
	row       func(d *mfDoc, out map[string]any)
}

func n64(v int64) float64 { return float64(v) }

func pct(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return a / b * 100
}

func mfCol(key, label, kind string) mfColumn { return mfColumn{Key: key, Label: label, Kind: kind} }

var summarySpecs = map[string]mfSpec{
	"TICKET": {
		fields: []string{"vcrnil", "vcrunu", "totinv", "totexc", "tottrx", "vcrstt"},
		value:  func(d *mfDoc) float64 { return n64(d.Totfln) },
		flag:   func(d *mfDoc) float64 { return n64(d.Vcrnil + d.Vcrunu) },
		isCase: func(d *mfDoc) bool { return d.Vcrnil+d.Vcrunu+d.Totinv+d.Totexc > 0 },
		trend:  "Passengers flown", flagLabel: "Ticket to check", flagNoun: "to check",
		lists: []mfList{{"vcrstt", "Coupon status"}},
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "flown", Label: "Passengers flown", Value: n64(t.Totfln), Unit: "count"},
				{Key: "unused", Label: "Flown, coupon not USED", Value: n64(t.Vcrunu), Unit: "count", Flag: true,
					Hint: "The passenger flew but the VCR coupon status is not USED"},
				{Key: "noticket", Label: "Flown without ticket", Value: n64(t.Vcrnil), Unit: "count", Flag: true},
				{Key: "invol", Label: "Involuntary (INVL)", Value: n64(t.Totinv), Unit: "count"},
				{Key: "exch", Label: "Exchanged (EXCH)", Value: n64(t.Totexc), Unit: "count"},
				{Key: "transit", Label: "Transit passengers", Value: n64(t.Tottrx), Unit: "count"},
				{Key: "transit_rate", Label: "Transit per 100 passengers", Value: per100(n64(t.Tottrx), n64(t.Totfln)), Unit: "rate"},
			}
		},
		title: "Flights with tickets to check", flagNote: "Flown without ticket or coupon not USED",
		columns: []mfColumn{mfCol("flown", "Flown", "number"), mfCol("unused", "Coupon not USED", "number"),
			mfCol("noticket", "No ticket", "number"), mfCol("invol", "INVL", "number"),
			mfCol("exch", "EXCH", "number"), mfCol("transit", "Transit", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["flown"], o["unused"], o["noticket"] = d.Totfln, d.Vcrunu, d.Vcrnil
			o["invol"], o["exch"], o["transit"] = d.Totinv, d.Totexc, d.Tottrx
		},
	},
	"INFANT": {
		fields: []string{"totinf", "infage", "infntk", "infflg", "infstt"},
		value:  func(d *mfDoc) float64 { return n64(d.Totinf) },
		flag:   func(d *mfDoc) float64 { return n64(d.Infflg) },
		trend:  "Infants", flagLabel: "Need checking", flagNoun: "to check",
		lists: []mfList{{"infstt", "Infant ticket status"}},
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "infants", Label: "Infants flown", Value: n64(t.Totinf), Unit: "count"},
				{Key: "rate", Label: "Infants per 100 passengers", Value: per100(n64(t.Totinf), n64(t.Totfln)), Unit: "rate"},
				{Key: "flights", Label: "Flights with infants", Value: s.cases, Unit: "count"},
				{Key: "age2", Label: "Aged 2 or older", Value: n64(t.Infage), Unit: "count", Flag: true,
					Hint: "Age at flight date from the birth date on the infant record; 2+ should pay a child fare"},
				{Key: "noticket", Label: "Without infant ticket", Value: n64(t.Infntk), Unit: "count", Flag: true},
			}
		},
		title: "Flights with infants", flagNote: "Aged 2+ or without infant ticket",
		columns: []mfColumn{mfCol("infants", "Infants", "number"), mfCol("age2", "Age 2+", "number"),
			mfCol("noticket", "No infant ticket", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["infants"], o["age2"], o["noticket"] = d.Totinf, d.Infage, d.Infntk
		},
	},
	"PAPER": {
		fields: []string{"totppr", "pprofc", "pptagt"},
		value:  func(d *mfDoc) float64 { return n64(d.Totppr) },
		trend:  "Paper tickets",
		lists:  []mfList{{"pprofc", "Issuing office"}, {"pptagt", "Agent"}},
		kpis: func(s *mfSum) []mfKpi {
			return []mfKpi{
				{Key: "paper", Label: "Paper tickets flown", Value: n64(s.t.Totppr), Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(n64(s.t.Totppr), n64(s.t.Totfln)), Unit: "rate"},
				{Key: "offices", Label: "Issuing offices", Value: s.distinct("pprofc"), Unit: "count"},
				{Key: "flights", Label: "Flights with paper tickets", Value: s.cases, Unit: "count"},
			}
		},
		title:   "Flights with paper tickets",
		columns: []mfColumn{mfCol("paper", "Paper tickets", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["paper"] = d.Totppr },
	},
	"BAGGAGE": {
		fields: []string{"totbpn", "bagpax", "totbqt", "totbwt", "totfwt", "totpwt", "excpnr", "unppnr", "unpwgt", "totebt", "ebtwgt"},
		unit:   "kg",
		value:  func(d *mfDoc) float64 { return d.Totbwt },
		flag:   func(d *mfDoc) float64 { return n64(d.Unppnr) },
		isCase: func(d *mfDoc) bool { return d.Totbpn > 0 || d.Totebt > 0 },
		trend:  "Baggage weight (kg)", flagLabel: "PNRs not paid", flagNoun: "PNR not paid",
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "pnrs", Label: "PNRs with checked baggage", Value: n64(t.Totbpn), Unit: "count",
					Hint: fmt.Sprintf("%.0f passengers in these PNRs", n64(t.Bagpax))},
				{Key: "bags", Label: "Bags", Value: n64(t.Totbqt), Unit: "count"},
				{Key: "weight", Label: "Baggage weight", Value: t.Totbwt, Unit: "kg"},
				{Key: "perpax", Label: "Kg per 100 passengers", Value: per100(t.Totbwt, n64(t.Totfln)), Unit: "rate"},
				{Key: "used", Label: "Free allowance used", Value: pct(t.Totbwt, t.Totfwt), Unit: "percent",
					Hint: "Baggage weight ÷ free allowance of the same PNRs"},
				{Key: "over", Label: "PNRs over free allowance", Value: n64(t.Excpnr), Unit: "count"},
				{Key: "ebt", Label: "EBT bought (baggage EMD)", Value: n64(t.Totebt), Unit: "count",
					Hint: fmt.Sprintf("%.0f kg bought. Price not shown", t.Ebtwgt)},
				{Key: "unpaid", Label: "Over allowance, not paid", Value: n64(t.Unppnr), Unit: "count", Flag: true,
					Hint: fmt.Sprintf("%.0f kg above free allowance + paid baggage", t.Unpwgt)},
			}
		},
		title: "Flights with checked baggage", flagNote: "Has PNRs over free allowance + paid baggage",
		columns: []mfColumn{mfCol("pnrs", "PNRs", "number"), mfCol("bags", "Bags", "number"),
			mfCol("weight", "Weight (kg)", "number"), mfCol("free", "Free (kg)", "number"),
			mfCol("paid", "Paid (kg)", "number"), mfCol("ebt", "EBT", "number"), mfCol("unpaid_kg", "Unpaid (kg)", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["pnrs"], o["bags"], o["weight"], o["free"] = d.Totbpn, d.Totbqt, d.Totbwt, d.Totfwt
			o["paid"], o["ebt"], o["unpaid_kg"] = d.Totpwt, d.Totebt, d.Unpwgt
		},
	},
	"SURCHARGE": {
		fields: []string{"totbpn", "totbwt", "totpwt", "excpnr", "excwgt", "unppnr", "unpwgt", "totsus", "suslst"},
		unit:   "kg",
		value:  func(d *mfDoc) float64 { return d.Excwgt },
		flag:   func(d *mfDoc) float64 { return n64(d.Totsus) },
		isCase: func(d *mfDoc) bool { return d.Excpnr > 0 || d.Totsus > 0 },
		trend:  "Excess weight (kg)", flagLabel: "Suspect coupons", flagNoun: "suspect",
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "over", Label: "PNRs over free allowance", Value: n64(t.Excpnr), Unit: "count",
					Hint: fmt.Sprintf("%.1f%% of %.0f PNRs with baggage", pct(n64(t.Excpnr), n64(t.Totbpn)), n64(t.Totbpn))},
				{Key: "excess", Label: "Excess weight", Value: t.Excwgt, Unit: "kg", Hint: "Weight above free allowance"},
				{Key: "paid", Label: "Paid baggage", Value: t.Totpwt, Unit: "kg"},
				{Key: "unpaid", Label: "Over allowance, not paid", Value: n64(t.Unppnr), Unit: "count", Flag: true,
					Hint: "PNRs heavier than free allowance + paid baggage"},
				{Key: "unpaid_kg", Label: "Unpaid excess", Value: t.Unpwgt, Unit: "kg", Flag: true},
				{Key: "unpaid_share", Label: "Excess not paid", Value: pct(t.Unpwgt, t.Excwgt), Unit: "percent",
					Hint: "Unpaid excess ÷ excess weight"},
				{Key: "suspect", Label: "Suspect coupons", Value: n64(t.Totsus), Unit: "count", Flag: true,
					Hint: fmt.Sprintf("Bag weight above pieces × %d kg (per passenger)", fncMnfsmr.SuspectKgPerBag)},
			}
		},
		title: "Flights with excess baggage or suspect coupons", flagNote: "Has suspect coupons",
		columns: []mfColumn{mfCol("over", "PNRs over", "number"), mfCol("excess", "Excess (kg)", "number"),
			mfCol("paid", "Paid (kg)", "number"), mfCol("unpaid", "PNRs not paid", "number"), mfCol("unpaid_kg", "Unpaid (kg)", "number"),
			mfCol("suspect", "Suspect", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["over"], o["excess"], o["paid"], o["unpaid"], o["unpaid_kg"] = d.Excpnr, d.Excwgt, d.Totpwt, d.Unppnr, d.Unpwgt
			o["suspect"] = d.Totsus
		},
	},
	"SEATASSIGN": {
		fields: []string{"sasclr", "sasunc", "sasnte"},
		value:  func(d *mfDoc) float64 { return n64(d.Sasclr + d.Sasunc) },
		flag:   func(d *mfDoc) float64 { return n64(d.Sasunc) },
		isCase: func(d *mfDoc) bool { return d.Sasunc > 0 },
		trend:  "Passengers checked", flagLabel: "Unclear", flagNoun: "unclear",
		lists: []mfList{{"sasnte", "Reason"}},
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			total := n64(t.Sasclr + t.Sasunc)
			return []mfKpi{
				{Key: "checked", Label: "Passengers checked", Value: total, Unit: "count"},
				{Key: "clear", Label: "Clear", Value: n64(t.Sasclr), Unit: "count"},
				{Key: "unclear", Label: "Unclear", Value: n64(t.Sasunc), Unit: "count", Flag: true,
					Hint: "Seat assigned without a reason that makes it free (EMD SA, seat free, STCR, ...)"},
				{Key: "unclear_rate", Label: "Unclear share", Value: pct(n64(t.Sasunc), total), Unit: "percent"},
				{Key: "flights", Label: "Flights with unclear seats", Value: s.cases, Unit: "count"},
			}
		},
		title: "Flights with unclear seat assignment", flagNote: "Unclear seat assignment",
		columns: []mfColumn{mfCol("checked", "Passengers", "number"), mfCol("clear", "Clear", "number"), mfCol("unclear", "Unclear", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["checked"], o["clear"], o["unclear"] = d.Sasclr+d.Sasunc, d.Sasclr, d.Sasunc
		},
	},
	"WCHR": {
		fields: []string{"totwch", "wcharv"},
		value:  func(d *mfDoc) float64 { return n64(d.Totwch) },
		trend:  "Wheelchair passengers",
		lists:  []mfList{{"wcharv", "Arrival"}},
		kpis: func(s *mfSum) []mfKpi {
			return []mfKpi{
				{Key: "wchr", Label: "Wheelchair passengers", Value: n64(s.t.Totwch), Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(n64(s.t.Totwch), n64(s.t.Totfln)), Unit: "rate"},
				{Key: "flights", Label: "Flights with wheelchair", Value: s.cases, Unit: "count"},
				{Key: "most", Label: "Most on one flight", Value: s.most, Unit: "count"},
			}
		},
		title:   "Flights with wheelchair passengers",
		columns: []mfColumn{mfCol("wchr", "Wheelchair", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["wchr"] = d.Totwch },
	},
	"IR": {
		fields: []string{"totirr", "codeir"},
		value:  func(d *mfDoc) float64 { return n64(d.Totirr) },
		trend:  "Irregularity passengers",
		lists:  []mfList{{"codeir", "IR code"}},
		kpis: func(s *mfSum) []mfKpi {
			return []mfKpi{
				{Key: "ir", Label: "Irregularity passengers", Value: n64(s.t.Totirr), Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(n64(s.t.Totirr), n64(s.t.Totfln)), Unit: "rate"},
				{Key: "flights", Label: "Flights affected", Value: s.cases, Unit: "count"},
				{Key: "codes", Label: "IR codes", Value: s.distinct("codeir"), Unit: "count"},
			}
		},
		title:   "Flights with irregularity passengers",
		columns: []mfColumn{mfCol("ir", "IR passengers", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["ir"] = d.Totirr },
	},
	"CREW": {
		fields: []string{"totstf", "totnrv"},
		value:  func(d *mfDoc) float64 { return n64(d.Totstf + d.Totnrv) },
		trend:  "Staff & non-rev passengers",
		kpis: func(s *mfSum) []mfKpi {
			return []mfKpi{
				{Key: "staff", Label: "Staff", Value: n64(s.t.Totstf), Unit: "count"},
				{Key: "nonrev", Label: "Non-revenue", Value: n64(s.t.Totnrv), Unit: "count"},
				{Key: "rate", Label: "Per 100 passengers", Value: per100(n64(s.t.Totstf+s.t.Totnrv), n64(s.t.Totfln)), Unit: "rate"},
				{Key: "flights", Label: "Flights with staff / non-rev", Value: s.cases, Unit: "count"},
			}
		},
		title:   "Flights with staff & non-rev",
		columns: []mfColumn{mfCol("staff", "Staff", "number"), mfCol("nonrev", "Non-rev", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["staff"], o["nonrev"] = d.Totstf, d.Totnrv },
	},
	"JEDDAH": {
		fields: []string{"totjed", "jedntr", "jedinf", "jedtur"},
		value:  func(d *mfDoc) float64 { return n64(d.Totjed) },
		flag:   func(d *mfDoc) float64 { return n64(d.Jedntr) },
		trend:  "Jeddah passengers", flagLabel: "Without tour code", flagNoun: "no tour code",
		lists: []mfList{{"jedtur", "Tour code"}},
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "pax", Label: "Jeddah passengers flown", Value: n64(t.Totjed), Unit: "count"},
				{Key: "flights", Label: "Flights", Value: s.cases, Unit: "count"},
				{Key: "tours", Label: "Tour codes", Value: s.distinct("jedtur"), Unit: "count"},
				{Key: "infants", Label: "Infants", Value: n64(t.Jedinf), Unit: "count"},
				{Key: "notour", Label: "Without tour code", Value: n64(t.Jedntr), Unit: "count", Flag: true},
			}
		},
		title: "Flights with Jeddah passengers", flagNote: "Passengers without tour code",
		columns: []mfColumn{mfCol("pax", "Passengers", "number"), mfCol("infants", "Infants", "number"), mfCol("notour", "No tour code", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["pax"], o["infants"], o["notour"] = d.Totjed, d.Jedinf, d.Jedntr },
	},
	"BOOKED": {
		fields: []string{"totnfl", "bookdc", "bookdy", "seatcn"},
		value:  func(d *mfDoc) float64 { return n64(d.Totfln) },
		flag:   func(d *mfDoc) float64 { return n64(d.Totnfl) },
		isCase: func(d *mfDoc) bool { return true },
		trend:  "Passengers flown", flagLabel: "Not flown", flagNoun: "not flown",
		kpis: func(s *mfSum) []mfKpi {
			t := s.t
			return []mfKpi{
				{Key: "flights", Label: "Flights", Value: s.flights, Unit: "count"},
				{Key: "bookc", Label: "Booked business (C)", Value: n64(t.Bookdc), Unit: "count"},
				{Key: "booky", Label: "Booked economy (Y)", Value: n64(t.Bookdy), Unit: "count"},
				{Key: "flown", Label: "Passengers flown", Value: n64(t.Totfln), Unit: "count"},
				{Key: "notflown", Label: "Passengers not flown", Value: n64(t.Totnfl), Unit: "count", Flag: true,
					Hint: "In the manifest but not flown on this flight"},
			}
		},
		title: "Booked vs flown per flight", flagNote: "Has passengers not flown",
		columns: []mfColumn{mfCol("seats", "Seat config", "text"), mfCol("bookc", "Booked C", "number"),
			mfCol("booky", "Booked Y", "number"), mfCol("flown", "Flown", "number"), mfCol("notflown", "Not flown", "number")},
		row: func(d *mfDoc, o map[string]any) {
			o["seats"], o["bookc"], o["booky"], o["flown"], o["notflown"] = d.Seatcn, d.Bookdc, d.Bookdy, d.Totfln, d.Totnfl
		},
	},
	"DATACHECK": {
		fields: []string{"totntc", "notrsn"},
		value:  func(d *mfDoc) float64 { return n64(d.Totntc) },
		flag:   func(d *mfDoc) float64 { return n64(d.Totntc) },
		trend:  "Rows not clear", flagLabel: "Not clear", flagNoun: "not clear",
		lists: []mfList{{"notrsn", "Reason"}},
		kpis: func(s *mfSum) []mfKpi {
			return []mfKpi{
				{Key: "notclear", Label: "Manifest rows not clear", Value: n64(s.t.Totntc), Unit: "count", Flag: true},
				{Key: "flights", Label: "Flights affected", Value: s.cases, Unit: "count"},
				{Key: "reasons", Label: "Different reasons", Value: s.distinct("notrsn"), Unit: "count"},
			}
		},
		title: "Flights with rows not clear", flagNote: "All flights here have rows not clear",
		columns: []mfColumn{mfCol("notclear", "Rows not clear", "number")},
		row:     func(d *mfDoc, o map[string]any) { o["notclear"] = d.Totntc },
	},
}

// ------------------------------------------------------------
// Filter: role + airline/region/departure + filter format
// ------------------------------------------------------------

// Field kunci yang ada di summary (filter role boleh memakai field ini)
var summaryKeyFields = map[string]bool{
	"prmkey": true, "airlfl": true, "airtyp": true, "depart": true, "flnbfl": true, "ndayfl": true,
	"datefl": true, "mnthfl": true, "timefl": true, "provnc": true, "routfl": true, "seatcn": true,
}

// Field filter format yang sudah menjadi definisi tab (sudah terpenuhi
// karena summary menghitung kasus itu saja)
var tabDefining = map[string]string{
	"INFANT": "isitif", "WCHR": "isitwc", "PAPER": "codels", "IR": "isitir",
	"CREW": "isitnr", "DATACHECK": "mnfest", "JEDDAH": "routvf",
}

// mfForbidden: filter role/format yang tidak bisa dipasang di summary
type mfForbidden struct{ msg string }

func (e mfForbidden) Error() string { return e.msg }

// fieldsOf: semua nama field di filter (termasuk di dalam $and/$or)
func fieldsOf(m bson.M, out *[]string) {
	for k, v := range m {
		if strings.HasPrefix(k, "$") {
			if arr, ok := v.(bson.A); ok {
				for _, it := range arr {
					if sub, ok := it.(bson.M); ok {
						fieldsOf(sub, out)
					}
				}
			}
			continue
		}
		*out = append(*out, k)
	}
}

func (s mfScope) summaryMatch() (bson.M, error) {
	fields := []string{}
	fieldsOf(s.pre, &fields)
	for _, f := range fields {
		if !summaryKeyFields[f] {
			return nil, mfForbidden{fmt.Sprintf("role filter on %s cannot be applied to manifest insight, ask the admin to update the role", f)}
		}
	}
	conds := bson.A{bson.M{"datefl": bson.M{"$gte": s.from, "$lte": s.to}}}
	for k, v := range s.pre {
		conds = append(conds, bson.M{k: v})
	}
	for _, f := range s.format.Filters {
		field := f.Field
		if legacy, ok := legacyField[field]; ok {
			field = legacy
		}
		if field == "" || strings.EqualFold(field, "all") || len(f.Value) == 0 || tabDefining[s.tab.Key] == field {
			continue
		}
		if !summaryKeyFields[field] {
			return nil, mfForbidden{fmt.Sprintf("format filter on %s cannot be applied to manifest insight, ask the admin to update the format", field)}
		}
	}
	// Filter format pada field kunci (mis. region) ikut dipasang
	keyFilters := s.format.Filters[:0:0]
	for _, f := range s.format.Filters {
		field := f.Field
		if legacy, ok := legacyField[field]; ok {
			field = legacy
		}
		if summaryKeyFields[field] {
			keyFilters = append(keyFilters, f)
		}
	}
	conds = append(conds, formatConds(keyFilters)...)
	return bson.M{"$and": conds}, nil
}

// ------------------------------------------------------------
// Hitung insight
// ------------------------------------------------------------

var baseSummaryFields = []string{"prmkey", "airlfl", "depart", "flnbfl", "datefl", "routfl", "totfln", "updtme"}

// sumDoc menambahkan semua angka int64/float64 (kecuali waktu) ke dst
func sumDoc(dst, src *mfDoc, s *mfSum) {
	dv, sv := reflect.ValueOf(dst).Elem(), reflect.ValueOf(src).Elem()
	typ := dv.Type()
	for i := 0; i < dv.NumField(); i++ {
		name := typ.Field(i).Name
		if name == "Timefl" || name == "Updtme" {
			continue
		}
		f := dv.Field(i)
		switch f.Kind() {
		case reflect.Int64:
			f.SetInt(f.Int() + sv.Field(i).Int())
		case reflect.Float64:
			f.SetFloat(f.Float() + sv.Field(i).Float())
		case reflect.Slice:
			list := strings.ToLower(name)
			items, _ := sv.Field(i).Interface().([]mdlMnfsmr.MdlMnfsmrKeycnt)
			if len(items) == 0 {
				continue
			}
			if s.lists[list] == nil {
				s.lists[list], s.listFlt[list] = map[string]int64{}, map[string]int64{}
			}
			for _, it := range items {
				s.lists[list][it.Keystr] += it.Totcnt
				s.listFlt[list][it.Keystr]++
			}
		}
	}
}

func manifestSummary(s mfScope, res *mfResult, limit int) error {
	spec, ok := summarySpecs[s.tab.Key]
	if !ok {
		return fmt.Errorf("tab %s belum ada", s.tab.Key)
	}
	match, err := s.summaryMatch()
	if err != nil {
		return err
	}
	project := bson.M{"_id": 0}
	for _, f := range append(slices.Clone(baseSummaryFields), spec.fields...) {
		project[f] = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), aggregateTimeout)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	cursor, err := db.Collection(fncMnfsmr.SmrCollection).Find(ctx, match, options.Find().SetProjection(project))
	if err != nil {
		return err
	}
	var docs []mfDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return err
	}

	isCase := spec.isCase
	if isCase == nil {
		isCase = func(d *mfDoc) bool { return spec.value(d) > 0 }
	}
	flagOf := func(d *mfDoc) float64 {
		if spec.flag == nil {
			return 0
		}
		return spec.flag(d)
	}
	// Tab dengan status pemeriksaan: yang perlu dicek = kasus belum Clear
	// (Not clear + Proses)
	if _, ok := checkTabs[s.tab.Key]; ok {
		keys := []string{}
		for i := range docs {
			if len(checkTabs[s.tab.Key](&docs[i])) > 0 {
				keys = append(keys, docs[i].Prmkey)
			}
		}
		checks, err := findChecks(ctx, bson.M{"tabnme": s.tab.Key, "prmkey": bson.M{"$in": keys}}, false)
		if err != nil {
			return err
		}
		stat, per := checkStats(s.tab.Key, docs, checks, time.Now())
		res.Check = stat
		flagOf = func(d *mfDoc) float64 { return float64(per[d.Prmkey].notClear + per[d.Prmkey].process) }
		spec.flagLabel, spec.flagNoun = stat.Label+" not clear yet", "open"
		spec.flagNote = "Has " + strings.ToLower(stat.Label) + " coupons not clear yet"
		spec.columns = append(slices.Clone(spec.columns), mfCol("clear", "Clear", "number"),
			mfCol("process", "Process", "number"), mfCol("not_clear", "Not clear", "number"))
		row := spec.row
		spec.row = func(d *mfDoc, o map[string]any) {
			row(d, o)
			n := per[d.Prmkey]
			o["clear"], o["process"], o["not_clear"] = n.clear, n.process, n.notClear
		}
	}
	sum := &mfSum{lists: map[string]map[string]int64{}, listFlt: map[string]map[string]int64{}}
	perDay, perDayFlag := map[int32]float64{}, map[int32]float64{}
	route, dep, airl := newTally(), newTally(), newTally()
	cases := []*mfDoc{}
	for i := range docs {
		d := &docs[i]
		sumDoc(&sum.t, d, sum)
		sum.flights++
		res.Updated = max(res.Updated, d.Updtme)
		v, fl := spec.value(d), flagOf(d)
		perDay[d.Datefl] += v
		perDayFlag[d.Datefl] += fl
		if !isCase(d) {
			continue
		}
		sum.cases++
		sum.most = max(sum.most, v)
		cases = append(cases, d)
		fkey := d.Prmkey
		route.add(d.Routfl, v, fl > 0, fkey)
		dep.add(d.Depart, v, fl > 0, fkey)
		airl.add(d.Airlfl, v, fl > 0, fkey)
	}

	res.Kpis = spec.kpis(sum)
	res.Trend = mfTrend{Label: spec.trend, FlagLabel: spec.flagLabel}
	for _, day := range s.days() {
		res.Trend.Points = append(res.Trend.Points, mfPoint{Date: day, Value: perDay[day], Flagged: perDayFlag[day]})
	}

	unit := spec.unit
	if unit == "" {
		unit = "count"
	}
	flightDetail := func(t *tally) func(string) string {
		return func(k string) string {
			detail := plural(float64(len(t.sub[k])), "flight", "flights")
			if spec.flagLabel != "" && t.flag[k] > 0 {
				detail += " · has cases to check"
			}
			return detail
		}
	}
	for _, l := range spec.lists {
		t := newTally()
		for k, v := range sum.lists[l.field] {
			t.add(k, float64(v), false, "")
		}
		items := t.items(func(k string) string {
			return plural(float64(sum.listFlt[l.field][k]), "flight", "flights")
		})
		res.Breakdowns = append(res.Breakdowns, mfBreak{Key: l.field, Title: l.title, Unit: "count", Items: items})
	}
	res.Breakdowns = append(res.Breakdowns,
		mfBreak{Key: "route", Title: "Route", Unit: unit, Items: route.items(flightDetail(route))},
		mfBreak{Key: "departure", Title: "Departure", Unit: unit, Items: dep.items(flightDetail(dep))},
		mfBreak{Key: "airline", Title: "Airline", Unit: unit, Items: airl.items(flightDetail(airl))},
	)

	// Daftar flight: yang perlu dicek dulu, lalu tanggal & flight
	sort.SliceStable(cases, func(i, j int) bool {
		fi, fj := flagOf(cases[i]), flagOf(cases[j])
		if (fi > 0) != (fj > 0) {
			return fi > 0
		}
		if cases[i].Datefl != cases[j].Datefl {
			return cases[i].Datefl < cases[j].Datefl
		}
		return cases[i].Prmkey < cases[j].Prmkey
	})
	flagged := 0
	for _, d := range cases {
		if flagOf(d) > 0 {
			flagged++
		}
	}
	res.Cases = mfCases{Title: spec.title, Total: len(cases), Flagged: flagged, FlagNote: spec.flagNote, Unit: "flight"}
	res.Cases.Columns = append([]mfColumn{mfCol("date", "Date", "date"), mfCol("flight", "Flight", "text"),
		mfCol("route", "Route", "text")}, spec.columns...)
	if spec.flagNote != "" {
		res.Cases.Columns = append(res.Cases.Columns, mfCol("flag", "Need checking", "text"))
	}
	for i, d := range cases {
		if limit > 0 && i >= limit {
			break
		}
		o := map[string]any{"key": d.Prmkey, "date": d.Datefl, "flight": d.Airlfl + "-" + d.Flnbfl,
			"route": d.Routfl}
		spec.row(d, o)
		if fl := flagOf(d); fl > 0 {
			o["flag"] = fmt.Sprintf("%.0f %s", fl, spec.flagNoun)
		}
		res.Cases.Rows = append(res.Cases.Rows, o)
	}
	res.Cases.Note = caseNote(res.Cases, limit)
	if len(cases) > 0 {
		res.Cases.Note += ". Click a flight to see its passengers"
	}

	// Tanggal di rentang yang summary-nya belum dibangun
	var built []int32
	if err := db.Collection(fncMnfsmr.LogCollection).Distinct(ctx, "datefl",
		bson.M{"datefl": bson.M{"$gte": s.from, "$lte": s.to}}).Decode(&built); err == nil {
		for _, day := range s.days() {
			if !slices.Contains(built, day) {
				res.Missing = append(res.Missing, day)
			}
		}
	}
	return nil
}

// manifestCodes: pilihan filter airline / origin dari summary per flight
// (kecil), dibatasi filter role. Gagal = daftar kosong, filter tetap jalan.
func manifestCodes(pre bson.M) ([]string, []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.SmrCollection)
	get := func(field string) []string {
		var vals []string
		if err := table.Distinct(ctx, field, pre).Decode(&vals); err != nil {
			log.Printf("manifest options %s: %v", field, err)
			return []string{}
		}
		vals = slices.DeleteFunc(vals, func(v string) bool { return v == "" })
		slices.Sort(vals)
		return vals
	}
	return get("airlfl"), get("depart")
}
