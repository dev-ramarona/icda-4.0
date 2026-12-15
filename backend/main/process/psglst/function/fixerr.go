package fncPsglst

// ============================================================
// Perbaikan pending error tanpa proses ulang penuh (halaman Process).
//
//   DbaseRecheck : cek ulang dari master di database, tanpa Sabre
//     blockc  flight hour flight dibandingkan lagi dengan Block Time
//     blockt  Block Time sudah diisi? lalu dibandingkan dengan flight
//             hour flight di rute itu (bisa memunculkan blockc)
//     flhour  flight hour diisi dari Block Time, kalau tidak ada dari
//             Master Flight Hour (urutan sama dengan proses)
//     provnc  region diisi dari Master Region
//   StartFlhour  : flight hour saja diambil dari Sabre (blockc, flhour)
//   StartQueue   : proses ulang penuh beberapa flight (run.go)
//
// Flight hour ditulis ke psgsmr dan psgdtl (dibulatkan 2 desimal, sama
// dengan proses). Aturan error mengikuti worker.go: airline OD/SL tidak
// dibandingkan dengan Block Time; error yang di-Ignore tidak dimunculkan lagi.
// ============================================================

import (
	fncApndix "backend/main/process/apndix/function"
	mdlApndix "backend/main/process/apndix/model"
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlPsglst "backend/main/process/psglst/model"
	fncSbrapi "backend/main/process/sbrapi/function"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Errlog = mdlPsglst.MdlPsglstErrlogDtbase

// Hasil perbaikan satu error
const (
	FixClear   = "Clear"   // error selesai
	FixPending = "Pending" // masih error (lihat Note)
	FixSkip    = "Skip"    // aksi ini tidak berlaku untuk error tsb
)

type FixOutcome struct {
	Prmkey string `json:"prmkey"`
	Status string `json:"status"`
	Note   string `json:"note"`
}

// Jenis error yang bisa dicek ulang dari database / flight hour Sabre
var (
	DbasePart  = map[string]bool{"blockc": true, "blockt": true, "flhour": true, "provnc": true}
	FlhourPart = map[string]bool{"blockc": true, "flhour": true}
)

func table(name string) *mongo.Collection {
	return fncApndix.Client.Database(fncApndix.Dbases).Collection(name)
}

func stampNow() (int32, int64) {
	s := time.Now().Format("0601021504")
	t, _ := strconv.Atoi(s)
	d, _ := strconv.Atoi(s[:6])
	return int32(d), int64(t)
}

// DepartOf: bandara asal error (Depart, atau 3 huruf awal rute)
func DepartOf(e Errlog) string {
	if e.Depart != "" {
		return e.Depart
	}
	if len(e.Routfl) >= 3 {
		return e.Routfl[:3]
	}
	return ""
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round9(v float64) float64 { return math.Round(v*1e9) / 1e9 }

// ------------------------------------------------------------
// Error log
// ------------------------------------------------------------

// writeErr mencatat (pending=true) atau menutup (pending=false) satu error.
// Error yang di-Ignore dibiarkan. Menutup hanya kalau masih Pending.
func writeErr(ctx context.Context, e Errlog, pending bool, by string) error {
	if e.Prmkey == "" { // baris dari database memakai kuncinya sendiri
		errlogKey(&e)
	}
	if e.Prmkey == "" {
		return nil
	}
	col := table("psglst_logerr")
	var cur Errlog
	err := col.FindOne(ctx, bson.M{"prmkey": e.Prmkey}).Decode(&cur)
	exists := err == nil
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}
	e.Dateup, e.Timeup = stampNow()
	e.Worker = 1
	if pending {
		if exists && cur.Erstat == "Ignore" {
			return nil
		}
		e.Erstat = "Pending"
		_, err = col.UpdateOne(ctx, bson.M{"prmkey": e.Prmkey}, bson.M{"$set": e},
			options.UpdateOne().SetUpsert(true))
		return err
	}
	if !exists || cur.Erstat != "Pending" {
		return nil
	}
	_, err = col.UpdateOne(ctx, bson.M{"prmkey": e.Prmkey}, bson.M{"$set": bson.M{
		"erstat": "Clear", "updtby": by, "dateup": e.Dateup, "timeup": e.Timeup}})
	return err
}

// ------------------------------------------------------------
// Data flight & master
// ------------------------------------------------------------

type flightSmr struct {
	Prmkey string  `bson:"prmkey"`
	Airlfl string  `bson:"airlfl"`
	Flnbfl string  `bson:"flnbfl"`
	Depart string  `bson:"depart"`
	Routfl string  `bson:"routfl"`
	Datefl int32   `bson:"datefl"`
	Flhour float64 `bson:"flhour"`
	Seatcn string  `bson:"seatcn"`
}

func loadFlight(ctx context.Context, airl, flnb, dep string, date int32) (flightSmr, bool, error) {
	var f flightSmr
	key := fncApndix.FlightRef{Airlfl: airl, Flnbfl: flnb, Depart: dep, Datefl: date}.Prmkey()
	err := table("psglst_psgsmr").FindOne(ctx, bson.M{"prmkey": key}).Decode(&f)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return f, false, nil
	}
	return f, err == nil, err
}

// blocktOf: block time (jam) rute + kelompok pesawat. plntyp kosong (log
// lama) = kelompok apa saja di rute itu.
func blocktOf(ctx context.Context, route, plntyp string) (float64, bool, error) {
	filter := bson.M{"routfl": route, "blockt": bson.M{"$gt": 0}}
	if plntyp != "" {
		filter = bson.M{"prmkey": route + "-" + plntyp, "blockt": bson.M{"$gt": 0}}
	}
	var b mdlApndix.MdlApndixBlocktDtbase
	err := table("apndix_blockt").FindOne(ctx, filter).Decode(&b)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return round9(float64(b.Blockt) / 60), true, nil
}

// applyFlhour menulis flight hour satu flight ke psgsmr dan psgdtl
func applyFlhour(ctx context.Context, airl, flnb, dep string, date int32, flhour float64) error {
	flhour = round2(flhour)
	key := fncApndix.FlightRef{Airlfl: airl, Flnbfl: flnb, Depart: dep, Datefl: date}.Prmkey()
	if _, err := table("psglst_psgsmr").UpdateOne(ctx, bson.M{"prmkey": key},
		bson.M{"$set": bson.M{"flhour": flhour}}); err != nil {
		return err
	}
	_, err := table("psglst_psgdtl").UpdateMany(ctx,
		bson.M{"flnbfl": flnb, "datefl": date, "depart": dep, "airlfl": airl},
		bson.M{"$set": bson.M{"flhour": flhour}})
	return err
}

// checkBlock membandingkan flight hour (jam, presisi penuh) dengan Block
// Time, sama dengan worker.go. Return status error blockc flight ini.
func checkBlock(ctx context.Context, airl, flnb, route string, date int32, plntyp string,
	floath float64, by string) (string, string, error) {
	blockc := Errlog{Erpart: "blockc", Ersrce: "flhour", Erdvsn: "SLSRPT",
		Datefl: date, Airlfl: airl, Flnbfl: flnb, Routfl: route}
	if airl == "OD" || airl == "SL" {
		return FixClear, "", writeErr(ctx, blockc, false, by)
	}
	bt, ok, err := blocktOf(ctx, route, plntyp)
	if err != nil {
		return FixPending, "", err
	}
	if !ok {
		err := writeErr(ctx, Errlog{Erpart: "blockt", Ersrce: "dtbase", Erdvsn: "SLSRPT",
			Datefl: date, Plntyp: plntyp, Routfl: route}, true, by)
		return FixPending, fmt.Sprintf("block time %s %s is not in master", route, plntyp), err
	}
	if math.Round(bt*100) != math.Round(floath*100) {
		blockc.Flhour, blockc.Blockt = floath, bt
		return FixPending, fmt.Sprintf("flight hour %.2f h vs block time %.2f h", floath, bt),
			writeErr(ctx, blockc, true, by)
	}
	return FixClear, "", writeErr(ctx, blockc, false, by)
}

// ------------------------------------------------------------
// Cek ulang dari database
// ------------------------------------------------------------

// DbaseRecheck memproses error satu per satu; error DB satu baris tidak
// menghentikan yang lain.
func DbaseRecheck(ctx context.Context, rows []Errlog, by string) []FixOutcome {
	out := make([]FixOutcome, 0, len(rows))
	provnc := map[string]string{} // region per rute (cache satu permintaan)
	for _, e := range rows {
		var o FixOutcome
		var err error
		switch e.Erpart {
		case "provnc":
			o, err = recheckProvnc(ctx, e, provnc, by)
		case "flhour":
			o, err = recheckFlhour(ctx, e, by)
		case "blockc":
			o, err = recheckBlockc(ctx, e, by)
		case "blockt":
			o, err = recheckBlockt(ctx, e, by)
		default:
			o = FixOutcome{Status: FixSkip, Note: "needs a full Retry"}
		}
		o.Prmkey = e.Prmkey
		if err != nil {
			log.Printf("psglst: cek ulang %s gagal: %v", e.Prmkey, err)
			o.Status, o.Note = FixPending, "database error, try again"
		}
		out = append(out, o)
	}
	return out
}

func recheckProvnc(ctx context.Context, e Errlog, cache map[string]string, by string) (FixOutcome, error) {
	route := e.Routfl
	region, ok := cache[route]
	if !ok {
		var p mdlApndix.MdlApndixProvncDtbase
		err := table("apndix_provnc").FindOne(ctx, bson.M{"routfl": route}).Decode(&p)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return FixOutcome{}, err
		}
		m := &sync.Map{}
		m.Store(route, p.Provnc)
		region = provinceOf(route, e.Airlfl, m)
		cache[route] = region
	}
	if region == "" {
		return FixOutcome{Status: FixPending, Note: "region of " + route + " is still empty in master"}, nil
	}
	dep := DepartOf(e)
	if _, err := table("psglst_psgdtl").UpdateMany(ctx,
		bson.M{"flnbfl": e.Flnbfl, "datefl": e.Datefl, "depart": dep, "airlfl": e.Airlfl, "routfl": route},
		bson.M{"$set": bson.M{"provnc": region}}); err != nil {
		return FixOutcome{}, err
	}
	key := fncApndix.FlightRef{Airlfl: e.Airlfl, Flnbfl: e.Flnbfl, Depart: dep, Datefl: e.Datefl}.Prmkey()
	if _, err := table("psglst_psgsmr").UpdateOne(ctx, bson.M{"prmkey": key, "routfl": route},
		bson.M{"$set": bson.M{"provnc": region}}); err != nil {
		return FixOutcome{}, err
	}
	if err := writeErr(ctx, e, false, by); err != nil {
		return FixOutcome{}, err
	}
	// Summary manifest memakai region
	fncMnfsmr.QueueRebuild(fncMnfsmr.Scope{Datefl: e.Datefl, Airlfl: []string{e.Airlfl},
		Depart: dep, Flnbfl: e.Flnbfl}, by)
	return FixOutcome{Status: FixClear, Note: "region " + region}, nil
}

func recheckFlhour(ctx context.Context, e Errlog, by string) (FixOutcome, error) {
	dep := DepartOf(e)
	f, ok, err := loadFlight(ctx, e.Airlfl, e.Flnbfl, dep, e.Datefl)
	if err != nil {
		return FixOutcome{}, err
	}
	if !ok {
		return FixOutcome{Status: FixPending, Note: "flight not in the database yet, use Retry"}, nil
	}
	plntyp := fncApndix.PlntypOf(f.Seatcn)
	floath, source := 0.0, ""
	bt, okb, err := blocktOf(ctx, e.Routfl, plntyp)
	if err != nil {
		return FixOutcome{}, err
	}
	if okb {
		floath, source = bt, "block time"
	} else {
		var h mdlApndix.MdlApndixFlhourDtbase
		err := table("apndix_flhour").FindOne(ctx, bson.M{"prmkey": e.Airlfl + e.Flnbfl + e.Routfl}).Decode(&h)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return FixOutcome{}, err
		}
		if h.Flhour > 0 {
			floath, source = h.Flhour, "master flight hour"
			if h.Floath > 0 {
				floath = h.Floath
			}
		}
	}
	if floath <= 0 {
		return FixOutcome{Status: FixPending,
			Note: fmt.Sprintf("no block time (%s %s) or flight hour in master", e.Routfl, plntyp)}, nil
	}
	if err := applyFlhour(ctx, e.Airlfl, e.Flnbfl, dep, e.Datefl, floath); err != nil {
		return FixOutcome{}, err
	}
	if err := writeErr(ctx, e, false, by); err != nil {
		return FixOutcome{}, err
	}
	note := fmt.Sprintf("%.2f h from %s", floath, source)
	if !okb {
		// Sama dengan proses: flight hour master tetap dibandingkan Block Time
		if st, n, err := checkBlock(ctx, e.Airlfl, e.Flnbfl, e.Routfl, e.Datefl, plntyp, floath, by); err != nil {
			return FixOutcome{}, err
		} else if st != FixClear {
			note += "; " + n
		}
	}
	return FixOutcome{Status: FixClear, Note: note}, nil
}

func recheckBlockc(ctx context.Context, e Errlog, by string) (FixOutcome, error) {
	dep := DepartOf(e)
	f, ok, err := loadFlight(ctx, e.Airlfl, e.Flnbfl, dep, e.Datefl)
	if err != nil {
		return FixOutcome{}, err
	}
	floath := e.Flhour
	if ok && f.Flhour > 0 && math.Round(f.Flhour*100) != math.Round(floath*100) {
		floath = f.Flhour // flight hour sudah diperbarui sejak error dicatat
	}
	st, note, err := checkBlock(ctx, e.Airlfl, e.Flnbfl, e.Routfl, e.Datefl, fncApndix.PlntypOf(f.Seatcn), floath, by)
	return FixOutcome{Status: st, Note: note}, err
}

func recheckBlockt(ctx context.Context, e Errlog, by string) (FixOutcome, error) {
	_, ok, err := blocktOf(ctx, e.Routfl, e.Plntyp)
	if err != nil {
		return FixOutcome{}, err
	}
	if !ok {
		return FixOutcome{Status: FixPending,
			Note: fmt.Sprintf("still missing in Master › Block Time (%s %s)", e.Routfl, e.Plntyp)}, nil
	}
	if err := writeErr(ctx, e, false, by); err != nil {
		return FixOutcome{}, err
	}
	// Bandingkan dengan flight hour flight di rute itu pada tanggal error
	cur, err := table("psglst_psgsmr").Find(ctx, bson.M{"datefl": e.Datefl, "routfl": e.Routfl,
		"flhour": bson.M{"$gt": 0}, "airlfl": bson.M{"$nin": []string{"OD", "SL"}}})
	if err != nil {
		return FixOutcome{}, err
	}
	var flights []flightSmr
	if err := cur.All(ctx, &flights); err != nil {
		return FixOutcome{}, err
	}
	checked, differ := 0, 0
	for _, f := range flights {
		plntyp := fncApndix.PlntypOf(f.Seatcn)
		if e.Plntyp != "" && plntyp != e.Plntyp {
			continue
		}
		st, _, err := checkBlock(ctx, f.Airlfl, f.Flnbfl, f.Routfl, f.Datefl, plntyp, f.Flhour, by)
		if err != nil {
			return FixOutcome{}, err
		}
		checked++
		if st != FixClear {
			differ++
		}
	}
	note := fmt.Sprintf("compared with %d flights", checked)
	if differ > 0 {
		note += fmt.Sprintf(", %d differ (see Flight hour ≠ block time)", differ)
	}
	return FixOutcome{Status: FixClear, Note: note}, nil
}

// ------------------------------------------------------------
// Flight hour saja dari Sabre (background, kunci proses yang sama)
// ------------------------------------------------------------

// StartFlhour mengambil flight hour dari Sabre untuk tiap error (satu
// session per airline), lalu menulisnya dan memeriksa error terkait.
func StartFlhour(rows []Errlog, by string) (string, error) {
	if len(rows) == 0 {
		return "", fmt.Errorf("%w: tidak ada error", ErrInput)
	}
	for _, e := range rows {
		if err := SabreDateOK(e.Datefl); err != nil {
			return "", err
		}
	}
	jobid, err := begin(RunParams{Datefl: rows[0].Datefl, Airlfl: rows[0].Airlfl, Worker: 1, Updtby: by},
		"flhour", len(rows))
	if err != nil {
		return "", err
	}
	go func() {
		defer func() { finish(recover()) }()
		byAirline := map[string][]Errlog{}
		order := []string{}
		for _, e := range rows {
			if _, ok := byAirline[e.Airlfl]; !ok {
				order = append(order, e.Airlfl)
			}
			byAirline[e.Airlfl] = append(byAirline[e.Airlfl], e)
		}
		sycFlhour := fncApndix.FncApndixFlhourSycmap() // riwayat (hstory) flight hour
		done, clear := 0, 0
		for _, airl := range order {
			setState(func(s *JobState) { s.Airlfl = airl })
			list := byAirline[airl]
			ssn, err := fncSbrapi.FncSbrapiCrtssnMultpl(airl, 1)
			if err != nil || len(ssn) < 1 || ssn[0].Bsttkn == "" {
				for _, e := range list {
					addNote(e.Prmkey + ": Sabre login failed")
				}
				done += len(list)
				setState(func(s *JobState) { s.Qdone = done })
				continue
			}
			func() {
				defer fncSbrapi.FncSbrapiClsssnMultpl(ssn)
				for _, e := range list {
					st, note := sabreFlhour(ssn[0], sycFlhour, e, by)
					done++
					if st == FixClear {
						clear++
					} else {
						addNote(fmt.Sprintf("%s%s %s %06d: %s", e.Airlfl, e.Flnbfl, e.Routfl, e.Datefl, note))
					}
					setState(func(s *JobState) {
						s.Qdone, s.Qclear = done, clear
						s.Progress = float64(int(float64(done)/float64(len(rows))*1000)) / 10
					})
				}
			}()
		}
		setState(func(s *JobState) {
			s.Progress = 100
			s.Result = "Done"
			if clear < len(rows) {
				s.Result = "Failed"
				s.Errmsg = fmt.Sprintf("%d of %d errors are not clear yet", len(rows)-clear, len(rows))
			}
		})
	}()
	return jobid, nil
}

// sabreFlhour: satu error. Satu flight bisa punya beberapa leg; semua leg
// disimpan ke Master Flight Hour, leg dari bandara asal dipakai flight ini.
func sabreFlhour(tkn mdlSbrapi.MdlSbrapiMsghdrParams, sycFlhour *sync.Map, e Errlog, by string) (string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dep, route := DepartOf(e), e.Routfl
	arr := ""
	if len(route) >= 7 {
		arr = route[4:]
	}
	params := mdlSbrapi.MdlSbrapiMsghdrApndix{Airlfl: e.Airlfl, Datefl: e.Datefl, Depart: dep,
		Arrivl: arr, Flnbfl: e.Flnbfl, Routfl: route}
	rsp, err := fncSbrapi.FncSbrapiFlhourMainob(tkn, sycFlhour, params)
	if err != nil {
		return FixPending, "Sabre did not answer: " + err.Error()
	}
	var leg *mdlApndix.MdlApndixFlhourDtbase
	models := []mongo.WriteModel{}
	for i, h := range rsp {
		if h.Flhour == 0 {
			continue
		}
		h.Updtby = by
		sycFlhour.Store(h.Prmkey, h)
		models = append(models, mongo.NewUpdateOneModel().SetFilter(bson.M{"prmkey": h.Prmkey}).
			SetUpdate(bson.M{"$set": h}).SetUpsert(true))
		if h.Routfl == route || (leg == nil && len(h.Routfl) >= 3 && h.Routfl[:3] == dep) {
			leg = &rsp[i]
		}
	}
	if len(models) > 0 {
		if err := fncApndix.FncApndixBulkdbSingle(models, "apndix_flhour"); err != nil {
			log.Printf("psglst: simpan flight hour %s gagal: %v", e.Prmkey, err)
		}
	}
	if leg == nil {
		return FixPending, "Sabre has no flight hour for this flight yet"
	}
	floath := leg.Floath
	if floath == 0 {
		floath = leg.Flhour
	}
	if err := applyFlhour(ctx, e.Airlfl, e.Flnbfl, dep, e.Datefl, floath); err != nil {
		return FixPending, "database error, try again"
	}
	if err := writeErr(ctx, Errlog{Erpart: "flhour", Ersrce: "sbrapi", Erdvsn: "SLSRPT",
		Datefl: e.Datefl, Airlfl: e.Airlfl, Flnbfl: e.Flnbfl, Routfl: route}, false, by); err != nil {
		return FixPending, "database error, try again"
	}
	plntyp := ""
	if f, ok, err := loadFlight(ctx, e.Airlfl, e.Flnbfl, dep, e.Datefl); err == nil && ok {
		plntyp = fncApndix.PlntypOf(f.Seatcn)
	} else {
		plntyp = fncApndix.PlntypOf("")
	}
	st, note, err := checkBlock(ctx, e.Airlfl, e.Flnbfl, route, e.Datefl, plntyp, floath, by)
	if err != nil {
		return FixPending, "database error, try again"
	}
	if e.Erpart == "flhour" {
		// error flight hour sendiri sudah Clear; selisih block time dicatat terpisah
		return FixClear, note
	}
	return st, note
}
