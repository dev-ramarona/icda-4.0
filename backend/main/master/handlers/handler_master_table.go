package handlerMaster

// ============================================================
// Daftar tabel master (sub menu MASTER) -> collection apndix_* lama.
// Aturan prmkey & riwayat diambil dari data lama:
//   - prmkey unik, satu record per key (tidak membuat record baru saat edit)
//   - edit: nilai lama ditambahkan ke `hstory` sebagai "YYMMDD@<nilai>",
//     dipisah "|", lalu `datend` = tanggal perubahan
// ============================================================

import (
	modelMaster "backend/main/master/models"
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	kText     = "text"
	kInt      = "int"
	kDecimal  = "decimal"
	kMoney    = "money"
	kDate     = "yymmdd"
	kDateTime = "yymmddhhmm"
)

const (
	patRoute   = `^[A-Z]{3}(-[A-Z]{3})+$`  // CGK-DPS / CGK-DPS-UPG
	patAirline = `^[A-Z0-9]{2}$`           // JT, 8B
	patFlight  = `^[0-9]{1,4}[A-Z]?$`      // 885
	patAirport = `^[A-Z]{3}$`              // CGK
	patHour    = `^[0-9]{1,2}:[0-5][0-9]$` // 1:40
)

// Pembentuk field supaya definisi tabel tetap ringkas
func text(key, label string) modelMaster.Field {
	return modelMaster.Field{Key: key, Label: label, Kind: kText, Type: modelMaster.TypeString}
}
func num(key, label, kind, typ string) modelMaster.Field {
	return modelMaster.Field{Key: key, Label: label, Kind: kind, Type: typ}
}
func date(key, label string) modelMaster.Field {
	return modelMaster.Field{Key: key, Label: label, Kind: kDate, Type: modelMaster.TypeDate}
}

// Opsi field
type opt func(*modelMaster.Field)

func with(f modelMaster.Field, opts ...opt) modelMaster.Field {
	for _, o := range opts {
		o(&f)
	}
	return f
}

var (
	isKey   opt = func(f *modelMaster.Field) { f.IsKey, f.Required = true, true }
	edit    opt = func(f *modelMaster.Field) { f.Edit = true }
	req     opt = func(f *modelMaster.Field) { f.Required = true }
	upper   opt = func(f *modelMaster.Field) { f.Upper = true }
	virtual opt = func(f *modelMaster.Field) { f.Virtual = true }
	distinc opt = func(f *modelMaster.Field) { f.OptionsFrom = true }
	noZero  opt = func(f *modelMaster.Field) { f.NoZero = true }
)

func maxLen(n int) opt  { return func(f *modelMaster.Field) { f.Max = n } }
func hint(s string) opt { return func(f *modelMaster.Field) { f.Hint = s } }
func pattern(p string) opt {
	return func(f *modelMaster.Field) { f.Pattern = p }
}
func choices(o ...string) opt { return func(f *modelMaster.Field) { f.Options = o } }

// Field yang sering dipakai
func fAirline(o ...opt) modelMaster.Field {
	return with(text("airlfl", "Airline"), append([]opt{upper, maxLen(2), pattern(patAirline), hint("e.g JT")}, o...)...)
}
func fFlight(o ...opt) modelMaster.Field {
	return with(text("flnbfl", "Flight number"), append([]opt{upper, maxLen(5), pattern(patFlight), hint("e.g 885")}, o...)...)
}
func fRoute(o ...opt) modelMaster.Field {
	return with(text("routfl", "Route"), append([]opt{upper, maxLen(15), pattern(patRoute), hint("e.g CGK-DPS")}, o...)...)
}
func fAirport(key, label string, o ...opt) modelMaster.Field {
	return with(text(key, label), append([]opt{upper, maxLen(3), pattern(patAirport), hint("e.g CGK")}, o...)...)
}

var fUpdtby = text("updtby", "Updated by")
var fHstory = text("hstory", "History")
var fDatend = date("datend", "Last update")

// str membaca nilai dokumen lama sebagai teks ("" / "0" kalau kosong)
func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func numStr(v any) string {
	if v == nil {
		return "0"
	}
	return fmt.Sprint(v)
}

// hourOf "1:40" -> 1.6666
func hourOf(fmhour string) (float64, bool) {
	h, m, ok := strings.Cut(fmhour, ":")
	if !ok {
		return 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return float64(hh) + float64(mm)/60, true
}

var tables = []modelMaster.Table{
	{
		Sub: "MILEAGE", Title: "Mileage", Collection: "apndix_milege",
		Description: "Jarak (mile) per rute.",
		Fields: []modelMaster.Field{
			fRoute(isKey),
			with(num("milege", "Mileage", kInt, modelMaster.TypeInt64), edit, req),
			fUpdtby,
		},
		Search: []string{"routfl"}, Sort: bson.D{{Key: "routfl", Value: 1}},
		Updtby: true,
	},
	{
		Sub: "BLOCKTIME", Title: "Block Time", Collection: "apndix_blockt",
		Description: "Block time (menit) per rute & tipe pesawat.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			fRoute(isKey, pattern(`^[A-Z]{3,4}(-[A-Z]{3,4})+$`)),
			with(text("plntyp", "Plane type"), isKey, upper, maxLen(5), hint("e.g NBJ")),
			with(num("blockt", "Block time (minute)", kInt, modelMaster.TypeInt32), edit, req),
			with(text("Source", "Source"), edit, upper, maxLen(20), hint("e.g REV 8")),
		},
		Search: []string{"prmkey", "routfl", "plntyp"}, Sort: bson.D{{Key: "prmkey", Value: 1}},
		Prmkey:  func(d bson.M) string { return str(d["routfl"]) + "-" + str(d["plntyp"]) },
		Missing: &modelMaster.Missing{Erpart: "blockt", Keys: []string{"routfl", "plntyp"}, Value: "blockt"},
	},
	{
		Sub: "CHARTER", Title: "Charter", Collection: "apndix_chrter",
		Description: "Daftar flight charter.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			with(date("datefl", "Date flown"), isKey),
			fAirline(isKey),
			fFlight(isKey, noZero),
			fRoute(isKey),
			fUpdtby,
		},
		DateField: "datefl", KeyEdit: true, Upload: true,
		// Flight di daftar: region REG Charter + fare/tax 0 di data penumpang
		// (nilai asli dicadangkan, kembali lagi kalau charter dikoreksi)
		AfterSave: syncCharter,
		Delete:    true, OnDelete: removeCharter,
		SyncNote: "Saving sets the region of this flight to REG Charter and its fare and tax to 0 in the passenger data. The original values are kept, so correcting the flight, route or date puts the old flight back as it was.",
		Search:   []string{"prmkey", "airlfl", "flnbfl", "routfl"},
		Sort:     bson.D{{Key: "datefl", Value: -1}, {Key: "prmkey", Value: 1}},
		Prmkey: func(d bson.M) string {
			return str(d["airlfl"]) + str(d["flnbfl"]) + str(d["routfl"]) + str(d["datefl"])
		},
		Updtby: true,
	},
	{
		Sub: "JOINFLIGHT", Title: "Join Flight", Collection: "apndix_fljoin",
		Description: "Penggabungan flight (flight dioperasikan bersama flight lain).",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			with(date("datefl", "Date flown"), isKey),
			fAirline(isKey),
			fFlight(isKey, noZero),
			fAirport("depart", "Departure", isKey),
			fAirport("arrivl", "Arrival", edit, req),
			with(text("flnbjn", "Join to flight"), edit, req, upper, noZero, maxLen(5), pattern(patFlight), hint("e.g 940")),
			with(num("totpax", "Total pax", kInt, modelMaster.TypeInt32), edit),
			with(text("statjn", "Status join"), edit, upper, maxLen(20)),
		},
		DateField: "datefl", Upload: true,
		// Sama dengan upload Join Flight web lama: flnbjn ikut diisi di data
		// penumpang yang sudah diproses, jadi tanggal lama (> H-4) juga benar
		AfterSave: syncJoin,
		Delete:    true, OnDelete: removeJoin,
		SyncNote: "Saving also sets the join flight on passengers already processed for this flight and date (Revenue groups by it).",
		Search:   []string{"prmkey", "airlfl", "flnbfl", "flnbjn", "depart", "arrivl"},
		Sort:     bson.D{{Key: "datefl", Value: -1}, {Key: "prmkey", Value: 1}},
		Prmkey: func(d bson.M) string {
			return str(d["airlfl"]) + str(d["flnbfl"]) + str(d["depart"]) + str(d["datefl"])
		},
	},
	{
		Sub: "FAREBASE", Title: "Fare Base", Collection: "apndix_frbase",
		Description: "Fare basis per airline, rute dan kelas. Edit menyimpan fare lama ke history.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			text("scdkey", "Second key"),
			fAirline(isKey),
			fRoute(isKey),
			with(text("clssfl", "Class"), isKey, upper, maxLen(1), pattern(`^[A-Z]$`), hint("e.g Y")),
			with(text("frbcde", "Fare basis"), isKey, upper, maxLen(15), pattern(`^[A-Z0-9/]+$`), hint("e.g YIURTCH")),
			with(text("trip", "Trip type"), virtual, req, choices("OW", "RT"), hint("OW = one way, RT = round trip")),
			with(num("frbnta", "Fare NTA", kMoney, modelMaster.TypeInt32), edit, req),
			with(num("frbsbr", "Fare Sabre", kMoney, modelMaster.TypeInt32), edit, req),
			fDatend, fHstory, fUpdtby,
		},
		Search: []string{"prmkey", "frbcde"}, Sort: bson.D{{Key: "prmkey", Value: 1}},
		Prmkey: func(d bson.M) string { return str(d["airlfl"]) + str(d["routfl"]) + str(d["frbcde"]) },
		Derive: func(d bson.M, create bool) {
			if create {
				scd := str(d["airlfl"]) + str(d["routfl"]) + str(d["clssfl"])
				if d["trip"] == "RT" {
					scd += "RT"
				}
				d["scdkey"] = scd
			}
		},
		History: func(old bson.M) string { return numStr(old["frbsbr"]) },
		Datend:  true, Updtby: true,
	},
	{
		Sub: "TAXES", Title: "Taxes", Collection: "apndix_frtaxs",
		Description: "Pajak & surcharge per airline, rute dan kabin. Edit menyimpan nilai lama ke history.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			fAirline(isKey),
			fRoute(isKey),
			with(text("cbinfl", "Cabin"), isKey, choices("C", "Y")),
			text("depart", "Departure"),
			with(num("ftfuel", "Fuel surcharge (YQ)", kMoney, modelMaster.TypeInt32), edit, req),
			with(num("ftaptx", "Airport tax", kMoney, modelMaster.TypeInt32), edit, req),
			with(num("ftiwjr", "IWJR (P4)", kMoney, modelMaster.TypeInt32), edit, req),
			with(num("ftaxyr", "Tax YR", kMoney, modelMaster.TypeInt32), edit, req),
			with(num("ftppnx", "PPN rate", kDecimal, modelMaster.TypeDouble), edit, req, hint("e.g 0.11")),
			with(text("ftothr", "Other taxes"), edit, upper, maxLen(200), pattern(`^([A-Z0-9]{2,3}:-?[0-9]+%?(/[A-Z0-9]{2,3}:-?[0-9]+%?)*)?$`), hint("e.g G1:87300/H8:4400")),
			fDatend, fHstory, fUpdtby,
		},
		Search: []string{"prmkey", "routfl"}, Sort: bson.D{{Key: "prmkey", Value: 1}},
		Prmkey: func(d bson.M) string { return str(d["airlfl"]) + str(d["routfl"]) + str(d["cbinfl"]) },
		Derive: func(d bson.M, create bool) {
			if r := str(d["routfl"]); len(r) >= 3 {
				d["depart"] = r[:3]
			}
		},
		// Format sama dengan data lama: yq:../apt:../p4:../yr:../id:..
		History: func(old bson.M) string {
			return fmt.Sprintf("yq:%s/apt:%s/p4:%s/yr:%s/id:%s",
				numStr(old["ftfuel"]), numStr(old["ftaptx"]), numStr(old["ftiwjr"]),
				numStr(old["ftaxyr"]), numStr(old["ftppnx"]))
		},
		Datend: true, Updtby: true,
	},
	{
		Sub: "REGION", Title: "Region", Collection: "apndix_provnc",
		Description: "Mapping rute ke region.",
		Fields: []modelMaster.Field{
			fRoute(isKey),
			with(text("provnc", "Region"), edit, req, maxLen(24), distinc, hint("e.g REG Jawa")),
			fUpdtby,
		},
		Search: []string{"routfl", "provnc"}, Sort: bson.D{{Key: "routfl", Value: 1}},
		Updtby: true,
		// Route baru dari proses masuk dengan region kosong (error "Region missing")
		Blank: "provnc",
	},
	{
		Sub: "SEATASSIGN", Title: "Seat Assignment", Collection: "apndix_seatsa",
		Description: "Kursi bebas biaya seat assignment per airline & konfigurasi kursi.",
		Fields: []modelMaster.Field{
			fAirline(isKey),
			with(text("seatcn", "Seat config"), isKey, upper, maxLen(10), pattern(`^[0-9]+/[0-9]+$`), hint("e.g 12/150")),
			with(text("seatpx", "Seat"), isKey, upper, maxLen(4), pattern(`^[0-9]{1,2}[A-Z]$`), hint("e.g 27E")),
		},
		KeyEdit: true,
		Search:  []string{"airlfl", "seatcn", "seatpx"},
		Sort:    bson.D{{Key: "airlfl", Value: 1}, {Key: "seatcn", Value: 1}, {Key: "seatpx", Value: 1}},
	},
	{
		Sub: "FLIGHTLIST", Title: "Flight List", Collection: "apndix_fllist",
		Description: "Jadwal flight harian (hasil proses sistem, hanya bisa dilihat).",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			date("datefl", "Date flown"),
			text("airlfl", "Airline"),
			text("flnbfl", "Flight number"),
			text("depart", "Departure"),
			text("arrivl", "Arrival"),
			text("routfl", "Route"),
			text("routac", "Route actual"),
			text("airtyp", "Aircraft type"),
			text("seatcn", "Seat config"),
			text("flstat", "Flight status"),
			text("flgate", "Gate"),
			num("timefl", "Departure time", kDateTime, modelMaster.TypeInt64),
			num("timerv", "Revised time", kDateTime, modelMaster.TypeInt64),
			num("flhour", "Flight hour", kDecimal, modelMaster.TypeDouble),
			num("timeup", "Updated", kDateTime, modelMaster.TypeInt64),
		},
		ReadOnly: true, DateField: "datefl",
		Search: []string{"prmkey", "routfl", "flstat"},
		Sort:   bson.D{{Key: "datefl", Value: -1}, {Key: "prmkey", Value: 1}},
	},
	{
		Sub: "FLIGHTHOUR", Title: "Flight Hour", Collection: "apndix_flhour",
		Description: "Flight hour per flight & rute. Edit menyimpan jam lama ke history.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			fAirline(isKey),
			fFlight(isKey),
			fRoute(isKey),
			with(text("fmhour", "Flight hour (H:MM)"), edit, req, maxLen(5), pattern(patHour), hint("e.g 1:40")),
			num("flhour", "Flight hour (decimal)", kDecimal, modelMaster.TypeDouble),
			with(text("airtyp", "Aircraft type"), edit, upper, maxLen(5), hint("e.g 738")),
			with(num("airmls", "Air miles", kInt, modelMaster.TypeInt32), edit),
			num("timefl", "Departure time", kDateTime, modelMaster.TypeInt64),
			num("timerv", "Revised time", kDateTime, modelMaster.TypeInt64),
			fDatend, fHstory, fUpdtby,
		},
		Search: []string{"prmkey", "routfl"}, Sort: bson.D{{Key: "prmkey", Value: 1}},
		Prmkey:  func(d bson.M) string { return str(d["airlfl"]) + str(d["flnbfl"]) + str(d["routfl"]) },
		Missing: &modelMaster.Missing{Erpart: "flhour", Keys: []string{"airlfl", "flnbfl", "routfl"}, Value: "flhour"},
		Derive: func(d bson.M, create bool) {
			if h, ok := hourOf(str(d["fmhour"])); ok {
				d["floath"] = h
				d["flhour"] = math.Round(h*100) / 100
			}
			if v, ok := d["datend"]; ok {
				d["dateup"] = v
			}
		},
		History: func(old bson.M) string { return str(old["fmhour"]) },
		Datend:  true, Updtby: true,
	},
	{
		Sub: "FLIGHTNUMBER", Title: "Flight Number", Collection: "apndix_flnbls",
		Description: "Rute (multi leg) per nomor flight. Edit menyimpan rute lama ke history.",
		Fields: []modelMaster.Field{
			text("prmkey", "Primary key"),
			fAirline(isKey),
			fFlight(isKey),
			with(text("routmx", "Route"), edit, req, upper, maxLen(40), pattern(patRoute), hint("e.g CGK-DPS-UPG")),
			date("datefl", "Date"),
			fHstory,
		},
		Search: []string{"prmkey", "routmx"}, Sort: bson.D{{Key: "prmkey", Value: 1}},
		Prmkey: func(d bson.M) string { return str(d["airlfl"]) + str(d["flnbfl"]) },
		Derive: func(d bson.M, create bool) {
			if create {
				d["datefl"] = today()
			}
		},
		History: func(old bson.M) string { return str(old["routmx"]) },
	},
	{
		Sub: "CURRENCY", Title: "Currency", Collection: "apndix_currcv",
		Description: "Kurs mata uang.",
		Fields: []modelMaster.Field{
			with(text("crcode", "Code"), isKey, upper, maxLen(3), pattern(`^[A-Z]{3}$`), hint("e.g USD")),
			with(text("crctry", "Country"), edit, req, upper, maxLen(40)),
			with(text("crname", "Currency name"), edit, req, upper, maxLen(40)),
			with(num("crrate", "Rate", kDecimal, modelMaster.TypeDouble), edit, req),
			fDatend,
		},
		Search: []string{"crcode", "crctry", "crname"}, Sort: bson.D{{Key: "crcode", Value: 1}},
		Datend: true,
	},
	{
		Sub: "CLASSLEVEL", Title: "Class Level", Collection: "apndix_clsslv",
		Description: "Level kelas RBD (booking class).",
		Fields: []modelMaster.Field{
			with(text("rbdcls", "RBD class"), isKey, upper, maxLen(1), pattern(`^[A-Z]$`), hint("e.g Y")),
			with(num("lvlcls", "Level", kInt, modelMaster.TypeInt32), edit, req),
			with(text("cbncls", "Cabin"), edit, req, choices("C", "Y")),
			with(num("dscont", "Discount", kDecimal, modelMaster.TypeDouble), edit, req, hint("e.g 0.03")),
		},
		Search: []string{"rbdcls", "cbncls"}, Sort: bson.D{{Key: "lvlcls", Value: 1}},
	},
	{
		Sub: "FREEBAGGAGE", Title: "Free Baggage", Collection: "apndix_hfbalv",
		Description: "Free baggage allowance tertinggi, dicek berurutan dari level terkecil.",
		Fields: []modelMaster.Field{
			with(num("levelr", "Level", kInt, modelMaster.TypeInt32), isKey),
			with(text("airlfl", "Airline"), edit, req, upper, maxLen(40), pattern(`^(ALL|[A-Z0-9]{2}(\|[A-Z0-9]{2})*)$`), hint("e.g JT|IU or ALL")),
			with(text("clssfl", "Class"), edit, req, upper, maxLen(60), pattern(`^(ALL|[A-Z](\|[A-Z])*)$`), hint("e.g C|D or ALL")),
			with(text("routfl", "Route"), edit, req, upper, maxLen(60), pattern(`^(ALL|[A-Z]{3}(\|[A-Z]{3})*)-(ALL|[A-Z]{3}(\|[A-Z]{3})*)$`), hint("e.g ALL-JED")),
			with(text("source", "Source"), edit, req, choices("SEG", "VCR")),
			with(num("hfbabt", "Free baggage (kg)", kInt, modelMaster.TypeInt32), edit, req),
		},
		Search: []string{"airlfl", "clssfl", "routfl"}, Sort: bson.D{{Key: "levelr", Value: 1}},
	},
	{
		Sub: "COSTPERHOUR", Title: "Cost per Hour", Collection: "apndix_costph",
		Description: "Biaya operasional per jam terbang per airline.",
		Fields: []modelMaster.Field{
			fAirline(isKey),
			with(num("costph", "Cost per hour", kMoney, modelMaster.TypeInt64), edit, req),
		},
		Search: []string{"airlfl"}, Sort: bson.D{{Key: "airlfl", Value: 1}},
	},
}

// tableOf mencari tabel berdasarkan sub (huruf besar)
func tableOf(sub string) (modelMaster.Table, bool) {
	sub = strings.ToUpper(sub)
	for _, t := range tables {
		if t.Sub == sub {
			return t, true
		}
	}
	return modelMaster.Table{}, false
}
