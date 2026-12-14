package fncMnfsmr

import (
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Scope = bagian data yang dibangun ulang: satu tanggal, opsional dibatasi
// airline / depart / flight (mis. setelah proses psglst satu bandara).
type Scope struct {
	Datefl int32
	Airlfl []string
	Depart string
	Flnbfl string
}

// filter berlaku untuk psgdtl dan summary (nama field sama)
func (s Scope) filter() bson.M {
	f := bson.M{"datefl": s.Datefl}
	if len(s.Airlfl) == 1 {
		f["airlfl"] = s.Airlfl[0]
	} else if len(s.Airlfl) > 1 {
		f["airlfl"] = bson.M{"$in": s.Airlfl}
	}
	if s.Depart != "" {
		f["depart"] = s.Depart
	}
	if s.Flnbfl != "" {
		f["flnbfl"] = s.Flnbfl
	}
	return f
}

// Field psgdtl yang dibaca (proyeksi)
var srcFields = []string{
	"airlfl", "airtyp", "depart", "flnbfl", "ndayfl", "datefl", "mnthfl", "timefl",
	"provnc", "routfl", "seatcn", "bookdc", "bookdy", "isitfl",
	"isitif", "tktnif", "statif", "paxsif", "codels", "hmeloc", "agtdie",
	"isitwc", "arrivl", "isitir", "codeir", "isitnr",
	"pnrcde", "qtotbt", "wtotbt", "ftotbt", "ptotbt", "gpcdae", "wgbgae",
	"mnfest", "noterr", "tktnvc", "statvc", "isitiv", "isittx",
	"isitct", "seatpx", "nmefst", "nmelst", "agtdcr", "routvf", "tourcd",
	// Suspect (per kupon)
	"qntybt", "wghtbt", "cpnbvc", "clssvc", "pnritl", "groupc", "totpax", "timeis",
}

// Batas isi daftar per flight (agen bisa banyak)
const maxKeys = 50

type pnrAcc struct {
	pax                       int64
	bags                      float64
	weight, free, paid, ebtKg float64
	ebt                       int64
}

type flightAcc struct {
	doc  mdlMnfsmr.MdlMnfsmrDtbase
	keys map[string]map[string]int64 // nama daftar -> kunci -> jumlah
	pnrs map[string]*pnrAcc
	susp map[string]mdlMnfsmr.MdlMnfsmrSuspct // kupon Suspect per cpnkey
}

func (a *flightAcc) count(list, key string) {
	if key == "" {
		key = "-"
	}
	m := a.keys[list]
	if m == nil {
		m = map[string]int64{}
		a.keys[list] = m
	}
	m[key]++
}

func (a *flightAcc) list(name string) []mdlMnfsmr.MdlMnfsmrKeycnt {
	m := a.keys[name]
	if len(m) == 0 {
		return nil
	}
	out := make([]mdlMnfsmr.MdlMnfsmrKeycnt, 0, len(m))
	for k, v := range m {
		out = append(out, mdlMnfsmr.MdlMnfsmrKeycnt{Keystr: k, Totcnt: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Totcnt != out[j].Totcnt {
			return out[i].Totcnt > out[j].Totcnt
		}
		return out[i].Keystr < out[j].Keystr
	})
	if len(out) > maxKeys {
		out = out[:maxKeys]
	}
	return out
}

// setFirst: isi field teks flight dari baris pertama yang punya nilai
func setFirst(dst *string, v string) {
	if *dst == "" {
		*dst = v
	}
}

// add: satu baris psgdtl
func (a *flightAcc) add(r bson.M, free map[string]bool) {
	d := &a.doc
	setFirst(&d.Airtyp, Str(r, "airtyp"))
	setFirst(&d.Ndayfl, Str(r, "ndayfl"))
	setFirst(&d.Provnc, Str(r, "provnc"))
	setFirst(&d.Routfl, Str(r, "routfl"))
	setFirst(&d.Seatcn, Str(r, "seatcn"))
	if d.Mnthfl == 0 {
		d.Mnthfl = toInt32(r["mnthfl"])
	}
	if d.Timefl == 0 {
		d.Timefl = int64(Number(r, "timefl"))
	}
	d.Bookdc = max(d.Bookdc, int64(Number(r, "bookdc")))
	d.Bookdy = max(d.Bookdy, int64(Number(r, "bookdy")))

	d.Srcrow++
	d.Totpsg++
	// Data check: semua baris
	if Str(r, "mnfest") == "NOT CLEAR" {
		d.Totntc++
		for _, reason := range Reasons(Str(r, "noterr")) {
			a.count("notrsn", reason)
		}
	}
	if Str(r, "isitfl") != "F" {
		d.Totnfl++
		return
	}
	d.Totfln++

	// Infant
	if Str(r, "isitif") == "INF" {
		d.Totinf++
		a.count("infstt", Str(r, "statif"))
		age, hasAge, flags := InfantFlags(r)
		if hasAge && age >= 2 {
			d.Infage++
		}
		if Str(r, "tktnif") == "" {
			d.Infntk++
		}
		if len(flags) > 0 {
			d.Infflg++
		}
	}
	// Paper ticket
	if IsPaper(r) {
		d.Totppr++
		a.count("pprofc", Str(r, "hmeloc"))
		a.count("pptagt", Str(r, "agtdie"))
	}
	// Wheelchair
	if Str(r, "isitwc") == "WCHR" {
		d.Totwch++
		a.count("wcharv", Str(r, "arrivl"))
	}
	// Irregularity
	if Str(r, "isitir") == "IR" {
		d.Totirr++
		a.count("codeir", Str(r, "codeir"))
	}
	// Staff / non-rev
	switch Str(r, "isitnr") {
	case "STAFF":
		d.Totstf++
	case "NONREV":
		d.Totnrv++
	}
	// Ticket
	stat := Str(r, "statvc")
	a.count("vcrstt", stat)
	if Str(r, "tktnvc") == "" {
		d.Vcrnil++
	} else if stat != "USED" {
		d.Vcrunu++
	}
	switch Str(r, "isitiv") {
	case "INVL":
		d.Totinv++
	case "EXCH":
		d.Totexc++
	}
	if Str(r, "isittx") == "TX" {
		d.Tottrx++
	}
	// Seat assignment
	status, note := SeatAssign(r, free)
	if status == "CLEAR" {
		d.Sasclr++
	} else {
		d.Sasunc++
	}
	a.count("sasnte", note)
	// Jeddah
	if IsJeddah(r) {
		d.Totjed++
		tour := Str(r, "tourcd")
		if tour == "" {
			d.Jedntr++
		}
		a.count("jedtur", tour)
		if Str(r, "isitif") == "INF" {
			d.Jedinf++
		}
	}
	// Bagasi per PNR
	pk := Str(r, "pnrcde")
	p := a.pnrs[pk]
	if p == nil {
		p = &pnrAcc{}
		a.pnrs[pk] = p
	}
	p.pax++
	p.bags = max(p.bags, Number(r, "qtotbt"))
	p.weight = max(p.weight, Number(r, "wtotbt"))
	p.free = max(p.free, Number(r, "ftotbt"))
	p.paid = max(p.paid, Number(r, "ptotbt"))
	if Str(r, "gpcdae") == "BG" {
		p.ebt++
		p.ebtKg += Number(r, "wgbgae")
	}
	// Suspect: berat bagasi penumpang > koli x 32 kg
	if IsSuspect(r) {
		k := CouponKey(r)
		if _, dup := a.susp[k]; !dup {
			a.susp[k] = mdlMnfsmr.MdlMnfsmrSuspct{Cpnkey: k, Tktnvc: Str(r, "tktnvc"),
				Cpnbvc: toInt32(r["cpnbvc"]), Clssvc: Str(r, "clssvc"), Pnrcde: pk, Pnritl: Str(r, "pnritl"),
				Nmelst: Str(r, "nmelst"), Nmefst: Str(r, "nmefst"), Groupc: Str(r, "groupc"),
				Totpax: toInt32(r["totpax"]), Seatpx: Str(r, "seatpx"), Arrivl: Str(r, "arrivl"),
				Qtotbt: toInt32(r["qtotbt"]), Wtotbt: toInt32(r["wtotbt"]),
				Qntybt: toInt32(r["qntybt"]), Wghtbt: toInt32(r["wghtbt"]), Timeis: int64(Number(r, "timeis"))}
		}
	}
}

// BaggageOf: angka bagasi satu PNR (dipakai summary & drill-down)
func BaggageOf(weight, free, paid float64) (excess, unpaid float64) {
	excess = max(0, weight-free)
	unpaid = max(0, weight-(free+paid))
	return excess, unpaid
}

func (a *flightAcc) finish(stamp int64) mdlMnfsmr.MdlMnfsmrDtbase {
	d := a.doc
	pks := make([]string, 0, len(a.pnrs))
	for pk := range a.pnrs {
		pks = append(pks, pk)
	}
	sort.Strings(pks)
	for _, pk := range pks {
		p := a.pnrs[pk]
		d.Totebt += p.ebt
		d.Ebtwgt += p.ebtKg
		if p.weight <= 0 {
			continue
		}
		excess, unpaid := BaggageOf(p.weight, p.free, p.paid)
		d.Totbpn++
		d.Bagpax += p.pax
		d.Totbqt += int64(p.bags)
		d.Totbwt += p.weight
		d.Totfwt += p.free
		d.Totpwt += p.paid
		if excess > 0 {
			d.Excpnr++
			d.Excwgt += excess
		}
		if unpaid > 0 {
			d.Unppnr++
			d.Unpwgt += unpaid
		}
	}
	for _, k := range a.susp {
		d.Suslst = append(d.Suslst, k)
	}
	sort.Slice(d.Suslst, func(i, j int) bool {
		x, y := d.Suslst[i], d.Suslst[j]
		if x.Pnrcde != y.Pnrcde {
			return x.Pnrcde < y.Pnrcde
		}
		return x.Cpnkey < y.Cpnkey
	})
	d.Totsus = int64(len(d.Suslst))
	d.Infstt, d.Pprofc, d.Pptagt = a.list("infstt"), a.list("pprofc"), a.list("pptagt")
	d.Wcharv, d.Codeir, d.Notrsn = a.list("wcharv"), a.list("codeir"), a.list("notrsn")
	d.Vcrstt, d.Sasnte, d.Jedtur = a.list("vcrstt"), a.list("sasnte"), a.list("jedtur")
	d.Updtme = stamp
	return d
}

// Rebuild membangun ulang summary satu scope: baca psgdtl, hitung per
// flight, upsert per prmkey, lalu hapus flight di scope yang sudah tidak
// ada. Dokumen lama tetap terbaca selama rebuild (tidak dikosongkan dulu).
// Pemanggil harus memegang lock (lihat job.go).
func Rebuild(s Scope, updtby string, free map[string]bool) (flights int, rows int64, err error) {
	if s.Datefl == 0 {
		return 0, 0, fmt.Errorf("datefl kosong")
	}
	if free == nil {
		free = SeatFreeSet()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)

	project := bson.M{"_id": 0}
	for _, f := range srcFields {
		project[f] = 1
	}
	cursor, err := db.Collection(dtlCollection).Find(ctx, s.filter(),
		options.Find().SetProjection(project).SetBatchSize(5000))
	if err != nil {
		return 0, 0, fmt.Errorf("baca psgdtl: %w", err)
	}
	defer cursor.Close(ctx)

	accs := map[string]*flightAcc{}
	for cursor.Next(ctx) {
		var r bson.M
		if err := cursor.Decode(&r); err != nil {
			return 0, rows, fmt.Errorf("decode psgdtl: %w", err)
		}
		rows++
		airlfl, flnbfl, depart := Str(r, "airlfl"), Str(r, "flnbfl"), Str(r, "depart")
		key := FlightKey(airlfl, flnbfl, depart, s.Datefl)
		a := accs[key]
		if a == nil {
			a = &flightAcc{keys: map[string]map[string]int64{}, pnrs: map[string]*pnrAcc{},
				susp: map[string]mdlMnfsmr.MdlMnfsmrSuspct{}}
			a.doc.Prmkey, a.doc.Airlfl, a.doc.Flnbfl, a.doc.Depart, a.doc.Datefl = key, airlfl, flnbfl, depart, s.Datefl
			accs[key] = a
		}
		a.add(r, free)
	}
	if err := cursor.Err(); err != nil {
		return 0, rows, fmt.Errorf("baca psgdtl: %w", err)
	}

	stamp := nowStamp()
	table := db.Collection(SmrCollection)
	keys := make([]string, 0, len(accs))
	models := make([]mongo.WriteModel, 0, 500)
	flush := func() error {
		if len(models) == 0 {
			return nil
		}
		_, err := table.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
		models = models[:0]
		return err
	}
	for key, a := range accs {
		keys = append(keys, key)
		models = append(models, mongo.NewReplaceOneModel().
			SetFilter(bson.M{"prmkey": key}).SetReplacement(a.finish(stamp)).SetUpsert(true))
		if len(models) >= 500 {
			if err := flush(); err != nil {
				return 0, rows, fmt.Errorf("simpan summary: %w", err)
			}
		}
	}
	if err := flush(); err != nil {
		return 0, rows, fmt.Errorf("simpan summary: %w", err)
	}
	stale := s.filter()
	stale["prmkey"] = bson.M{"$nin": keys}
	if _, err := table.DeleteMany(ctx, stale); err != nil {
		return len(keys), rows, fmt.Errorf("hapus flight lama: %w", err)
	}
	if err := writeLog(ctx, s.Datefl, updtby, stamp); err != nil {
		log.Printf("mnfsmr: log tanggal %d gagal: %v", s.Datefl, err)
	}
	return len(keys), rows, nil
}

// writeLog: catatan per tanggal (jumlah flight & baris dihitung dari summary
// tanggal itu, jadi benar juga setelah rebuild sebagian)
func writeLog(ctx context.Context, datefl int32, updtby string, stamp int64) error {
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	var sum []struct {
		Flights int64 `bson:"flights"`
		Rows    int64 `bson:"rows"`
	}
	cur, err := db.Collection(SmrCollection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"datefl": datefl}}},
		{{Key: "$group", Value: bson.M{"_id": nil, "flights": bson.M{"$sum": 1}, "rows": bson.M{"$sum": "$srcrow"}}}},
	})
	if err != nil {
		return err
	}
	if err := cur.All(ctx, &sum); err != nil {
		return err
	}
	// Semua jalur yang menulis angka dari Sabre memeriksa angka tidak wajar
	// sebelum summary dibangun (proses psglst, job mnfsmr), jadi true
	entry := mdlMnfsmr.MdlMnfsmrLogdte{Datefl: datefl, Updtme: stamp, Updtby: updtby, Olrchk: true}
	if len(sum) > 0 {
		entry.Totflt, entry.Srcrow = sum[0].Flights, sum[0].Rows
	}
	_, err = db.Collection(LogCollection).ReplaceOne(ctx, bson.M{"datefl": datefl}, entry, options.Replace().SetUpsert(true))
	return err
}

// EnsureIndexes: index koleksi summary (koleksi baru, web lama tidak memakai)
func EnsureIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	unique := options.Index().SetUnique(true)
	if _, err := db.Collection(SmrCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "prmkey", Value: 1}}, Options: unique},
		{Keys: bson.D{{Key: "datefl", Value: 1}, {Key: "airlfl", Value: 1}}},
		{Keys: bson.D{{Key: "datefl", Value: 1}, {Key: "provnc", Value: 1}}},
		{Keys: bson.D{{Key: "datefl", Value: 1}, {Key: "depart", Value: 1}}},
	}); err != nil {
		log.Printf("index %s gagal dibuat: %v", SmrCollection, err)
	}
	if _, err := db.Collection(LogCollection).Indexes().CreateOne(ctx,
		mongo.IndexModel{Keys: bson.D{{Key: "datefl", Value: 1}}, Options: unique}); err != nil {
		log.Printf("index %s gagal dibuat: %v", LogCollection, err)
	}
	chk := db.Collection(ChkCollection)
	// Versi awal (status per PNR, belum pernah dipakai di server) diganti
	// per kupon: index lama yang memakai pnrcde dihapus
	if cur, err := chk.Indexes().List(ctx); err == nil {
		var list []bson.M
		if cur.All(ctx, &list) == nil {
			for _, ix := range list {
				if strings.Contains(fmt.Sprint(ix["key"]), "pnrcde") {
					_ = chk.Indexes().DropOne(ctx, fmt.Sprint(ix["name"]))
				}
			}
		}
	}
	named := func(name string) *options.IndexOptionsBuilder { return options.Index().SetName(name) }
	for _, m := range []mongo.IndexModel{
		{Keys: bson.D{{Key: "tabnme", Value: 1}, {Key: "prmkey", Value: 1}, {Key: "cpnkey", Value: 1}},
			Options: named("tabnme_prmkey_cpnkey").SetUnique(true)},
		{Keys: bson.D{{Key: "tabnme", Value: 1}, {Key: "datefl", Value: 1}}, Options: named("tabnme_datefl")},
		{Keys: bson.D{{Key: "tabnme", Value: 1}, {Key: "statck", Value: 1}, {Key: "stncde", Value: 1}}, Options: named("tabnme_statck_stncde")},
		{Keys: bson.D{{Key: "filelst.fileid", Value: 1}}, Options: named("filelst_fileid")},
	} {
		// Index yang sama dengan nama lain (code 85) sudah cukup
		var ce mongo.CommandError
		if _, err := chk.Indexes().CreateOne(ctx, m); err != nil && !(errors.As(err, &ce) && ce.Code == 85) {
			log.Printf("index %s gagal dibuat: %v", ChkCollection, err)
		}
	}
	// Index GridFS (files: filename+uploadDate, chunks: files_id+n) dibuat
	// driver saat upload pertama.
}
