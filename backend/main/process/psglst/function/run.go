package fncPsglst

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
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// RunParams = parameter satu kali proses (body POST). Field sama dengan body
// proses lama (datefl/airlfl/depart/flnbfl/worker/prmkey/erignr).
type RunParams struct {
	Datefl int32  `json:"datefl"`
	Airlfl string `json:"airlfl"`
	Depart string `json:"depart"`
	Flnbfl string `json:"flnbfl"`
	Worker int    `json:"worker"`
	Prmkey string `json:"prmkey"`
	Erignr string `json:"erignr"`
	Updtby string `json:"updtby"`
}

// JobState = status proses yang sedang / terakhir berjalan. Menggantikan
// global Status.Sbrapi lama (temuan K-2 / T-8).
type JobState struct {
	Running  bool      `json:"running"`
	Jobid    string    `json:"jobid"`
	Params   RunParams `json:"params"`
	Airlfl   string    `json:"airlfl"`
	Progress float64   `json:"progress"`
	Flndone  int64     `json:"flndone"`
	Flntotl  int64     `json:"flntotl"`
	Flnfail  []string  `json:"flnfail"`
	Startd   string    `json:"startd"`
	Finshd   string    `json:"finshd"`
	Result   string    `json:"result"` // Done | Failed | Error
	Errmsg   string    `json:"errmsg"`
	Pending  int       `json:"pending"`
	Dbfail   int64     `json:"dbfail"`
	Smrsts   string    `json:"smrsts"` // hasil update summary manifest

	// Perbaikan pending error dari halaman Process:
	// "" = proses biasa, "queue" = antrean retry penuh beberapa flight,
	// "flhour" = ambil flight hour saja dari Sabre
	Mode   string   `json:"mode"`
	Qtotal int      `json:"qtotal"` // jumlah item antrean
	Qdone  int      `json:"qdone"`  // item selesai
	Qclear int      `json:"qclear"` // error yang menjadi Clear
	Qnotes []string `json:"qnotes"` // catatan item yang belum beres (maks 30)
}

var (
	running  atomic.Bool
	stateMu  sync.Mutex
	state    JobState
	ErrBusy  = errors.New("proses psglst sedang berjalan")
	ErrInput = errors.New("input tidak valid")
)

// Status mengembalikan salinan status job
func Status() JobState {
	stateMu.Lock()
	defer stateMu.Unlock()
	s := state
	s.Flnfail = slices.Clone(state.Flnfail)
	if s.Running {
		s.Dbfail = fncApndix.DBFail.Load()
	}
	return s
}

func setState(f func(s *JobState)) {
	stateMu.Lock()
	f(&state)
	stateMu.Unlock()
}

// progress menghitung flight selesai per airline (atomic, T-8)
type progress struct {
	done, total atomic.Int64
	airIdx      int
	airTot      int
}

func (p *progress) publish() {
	done, total := p.done.Load(), p.total.Load()
	pct := 0.0
	if p.airTot > 0 {
		frac := 0.0
		if total > 0 {
			frac = float64(done) / float64(total)
			if frac > 1 {
				frac = 1
			}
		}
		pct = (float64(p.airIdx) + frac) / float64(p.airTot) * 100
	}
	setState(func(s *JobState) {
		s.Progress = float64(int(pct*10)) / 10
		s.Flndone = done
		s.Flntotl = total
	})
}

func (p *progress) flightDone() {
	p.done.Add(1)
	p.publish()
}

func (p *progress) flightFailed(name string) {
	setState(func(s *JobState) { s.Flnfail = append(s.Flnfail, name) })
	p.flightDone()
}

// Validate merapikan dan memeriksa parameter. Airline dibatasi ke daftar
// PSGLST_AIRLINES, worker ke 1..PSGLST_MAX_SESSION (T-7).
func (p *RunParams) Validate() error {
	now := time.Now()
	if p.Datefl == 0 {
		v, _ := strconv.Atoi(now.AddDate(0, 0, -1).Format("060102"))
		p.Datefl = int32(v)
	}
	d, err := time.ParseInLocation("060102", fmt.Sprintf("%06d", p.Datefl), time.Local)
	if err != nil {
		return fmt.Errorf("%w: datefl harus YYMMDD", ErrInput)
	}
	if d.After(now) {
		return fmt.Errorf("%w: datefl tidak boleh setelah hari ini", ErrInput)
	}
	if err := SabreDateOK(p.Datefl); err != nil {
		return err
	}
	if p.Airlfl != "" && !slices.Contains(fncApndix.Airlns, p.Airlfl) {
		return fmt.Errorf("%w: airline %s belum diizinkan (PSGLST_AIRLINES)", ErrInput, p.Airlfl)
	}
	if p.Depart != "" && len(p.Depart) != 3 {
		return fmt.Errorf("%w: depart harus 3 huruf", ErrInput)
	}
	if p.Flnbfl != "" {
		if _, err := strconv.Atoi(p.Flnbfl); err != nil {
			return fmt.Errorf("%w: flnbfl harus angka", ErrInput)
		}
	}
	if p.Worker == 0 {
		// default seperti UI lama: 1 flight=1, 1 bandara=3, sisanya maksimal
		switch {
		case p.Flnbfl != "":
			p.Worker = 1
		case p.Depart != "":
			p.Worker = 3
		default:
			p.Worker = fncApndix.Mxsssn
		}
	}
	p.Worker = max(1, min(p.Worker, fncApndix.Mxsssn))
	return nil
}

// SabreDateOK: data Sabre hanya bisa diambil sampai H-<Mxdays> (aturan
// proses lama). Dipakai juga oleh retry flight hour saja.
func SabreDateOK(datefl int32) error {
	d, err := time.ParseInLocation("060102", fmt.Sprintf("%06d", datefl), time.Local)
	if err != nil {
		return fmt.Errorf("%w: datefl harus YYMMDD", ErrInput)
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	if d.Before(today.AddDate(0, 0, -fncApndix.Mxdays)) {
		return fmt.Errorf("%w: datefl paling lama H-%d (%s)", ErrInput, fncApndix.Mxdays,
			today.AddDate(0, 0, -fncApndix.Mxdays).Format("02 Jan 2006"))
	}
	return nil
}

// begin mengambil kunci proses (satu job Sabre sekaligus, T-8) dan
// mengosongkan status. ErrBusy kalau masih ada job yang berjalan.
func begin(p RunParams, mode string, total int) (string, error) {
	if !fncApndix.SabreReady() {
		return "", errors.New("kredensial Sabre belum diisi di env")
	}
	if !running.CompareAndSwap(false, true) {
		return "", ErrBusy
	}
	jobid := fncApndix.FncApndixCreateCduuid()
	fncApndix.DBFail.Store(0)
	setState(func(s *JobState) {
		*s = JobState{Running: true, Jobid: jobid, Params: p, Flnfail: []string{},
			Startd: time.Now().Format(time.RFC3339), Mode: mode, Qtotal: total,
			Qnotes: []string{}}
	})
	return jobid, nil
}

// finish melepas kunci. r = hasil recover(): panic tidak mematikan server (K-2)
func finish(r any) {
	setState(func(s *JobState) {
		s.Running = false
		s.Finshd = time.Now().Format(time.RFC3339)
		s.Dbfail = fncApndix.DBFail.Load()
		if r != nil {
			log.Printf("psglst: panic proses: %v\n%s", r, debug.Stack())
			s.Result = "Error"
			s.Errmsg = fmt.Sprint(r)
		}
	})
	running.Store(false)
}

// addNote mencatat item antrean yang belum beres (dibatasi 30)
func addNote(note string) {
	setState(func(s *JobState) {
		if len(s.Qnotes) < 30 {
			s.Qnotes = append(s.Qnotes, note)
		}
	})
}

// Start menjalankan proses di background. Mengembalikan ErrBusy kalau
// masih ada proses yang berjalan (kunci atomic, T-8).
func Start(p RunParams) (string, error) {
	if !fncApndix.SabreReady() {
		return "", errors.New("kredensial Sabre belum diisi di env")
	}
	if err := p.Validate(); err != nil {
		return "", err
	}
	jobid, err := begin(p, "", 0)
	if err != nil {
		return "", err
	}
	go run(p)
	return jobid, nil
}

// StartQueue: retry penuh beberapa flight berurutan (satu kunci proses).
// Item yang gagal tidak menghentikan antrean.
func StartQueue(list []RunParams) (string, error) {
	if len(list) == 0 {
		return "", fmt.Errorf("%w: tidak ada flight", ErrInput)
	}
	for i := range list {
		if err := list[i].Validate(); err != nil {
			return "", err
		}
	}
	jobid, err := begin(list[0], "queue", len(list))
	if err != nil {
		return "", err
	}
	go func() {
		defer func() { finish(recover()) }()
		failed := 0
		for i, p := range list {
			setState(func(s *JobState) {
				s.Params, s.Qdone, s.Progress, s.Flndone, s.Flntotl = p, i, 0, 0, 0
				s.Airlfl = p.Airlfl
			})
			result, msg := runQueued(p)
			if result != "Done" {
				failed++
				addNote(fmt.Sprintf("%s%s %s %06d: %s", p.Airlfl, p.Flnbfl, p.Depart, p.Datefl,
					strings.TrimSpace(result+" "+msg)))
			} else {
				setState(func(s *JobState) { s.Qclear++ })
			}
			setState(func(s *JobState) { s.Qdone = i + 1 })
		}
		setState(func(s *JobState) {
			s.Progress = 100
			s.Result = "Done"
			s.Errmsg = ""
			if failed > 0 {
				s.Result = "Failed"
				s.Errmsg = fmt.Sprintf("%d of %d flights are not clear yet", failed, len(list))
			}
		})
	}()
	return jobid, nil
}

// runQueued: satu item antrean; panic hanya menggagalkan item ini
func runQueued(p RunParams) (result, msg string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("psglst: panic antrean %+v: %v\n%s", p, r, debug.Stack())
			result, msg = "Error", fmt.Sprint(r)
		}
	}()
	result, _, msg = runPsglst(p)
	if result != "Error" {
		updateSummary(p)
	}
	return result, msg
}

func run(p RunParams) {
	// Kunci selalu dilepas, juga saat panic (K-2)
	defer func() { finish(recover()) }()

	result, pending, msg := runPsglst(p)
	setState(func(s *JobState) {
		s.Result, s.Pending, s.Errmsg = result, pending, msg
		if result != "Error" {
			s.Progress = 100
		}
	})
	if result != "Error" {
		updateSummary(p)
	}
}

// updateSummary: summary manifest (mnfest_mnfsmr) dibangun ulang untuk
// bagian data yang baru diproses, supaya insight Manifest langsung terbaru.
func updateSummary(p RunParams) {
	scope := fncMnfsmr.Scope{Datefl: p.Datefl, Depart: p.Depart, Flnbfl: p.Flnbfl}
	if p.Airlfl != "" {
		scope.Airlfl = []string{p.Airlfl}
	} else {
		scope.Airlfl = slices.Clone(fncApndix.Airlns)
	}
	// Proses menulis ulang region & fare dari Sabre: perbaikan manual dipasang
	// lagi, lalu flight di daftar Charter ditandai lagi sebelum summary dibangun
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	// Perbaikan manual (upload error) menang atas nilai Sabre: dipasang lagi,
	// cadangan diperbarui dengan nilai Sabre terbaru, total psgsmr dihitung ulang
	if refs, err := fncApndix.ManualApplyDate(ctx, p.Datefl, scope.Airlfl); err != nil {
		log.Printf("psglst: perbaikan manual %d gagal dipasang lagi: %v", p.Datefl, err)
	} else if len(refs) > 0 {
		if err := fncApndix.RecalcSmr(ctx, refs); err != nil {
			log.Printf("psglst: total psgsmr %d gagal dihitung ulang: %v", p.Datefl, err)
		}
	}
	// Angka tidak wajar dari Sabre: di-0-kan + ditandai Revenue Error
	if n, err := fncApndix.OutlierClean(ctx, bson.M{"datefl": p.Datefl, "airlfl": bson.M{"$in": scope.Airlfl}}); err != nil {
		log.Printf("psglst: periksa angka tidak wajar %d gagal: %v", p.Datefl, err)
	} else if n > 0 {
		log.Printf("psglst: %d baris angka tidak wajar di-0-kan (%d)", n, p.Datefl)
	}
	if n, err := fncApndix.ChrterApplyDate(ctx, p.Datefl, scope.Airlfl); err != nil {
		log.Printf("psglst: tanda charter %d gagal: %v", p.Datefl, err)
	} else if n > 0 {
		log.Printf("psglst: %d flight charter ditandai lagi (%d)", n, p.Datefl)
	}
	cancel()
	setState(func(s *JobState) { s.Smrsts = "Updating manifest summary" })
	flights, err := fncMnfsmr.AfterProcess(scope, p.Updtby)
	msg := fmt.Sprintf("Manifest summary updated: %d flights", flights)
	if err != nil {
		log.Printf("psglst: update summary manifest gagal: %v", err)
		msg = "Manifest summary not updated: " + err.Error() + ". Rebuild it on this page"
	}
	setState(func(s *JobState) { s.Smrsts = msg })
}

// runPsglst = FncPsglstPrcessMainpg lama tanpa gin.
func runPsglst(inp RunParams) (result string, pending int, errmsg string) {
	errErignr := inp.Erignr
	errPrmkey := inp.Prmkey
	reqPrmkey := inp.Prmkey

	// Declare date format
	strTimenw := time.Now().Format("0601021504")
	intTimenw, _ := strconv.Atoi(strTimenw)
	intDatenw, _ := strconv.Atoi(strTimenw[0:6])
	intDatefl := int(inp.Datefl)

	// Declare airline / depart / flight number
	slcAirlfl := []string{inp.Airlfl}
	if inp.Airlfl == "" {
		slcAirlfl = slices.Clone(fncApndix.Airlns)
	}
	slcDepart := []string{inp.Depart}
	if inp.Depart == "" {
		slcDepart = fncApndix.FncApndixDstrctGetslc()
	}
	slcFlnbfl := []string{inp.Flnbfl}
	if inp.Flnbfl == "" {
		slcFlnbfl = []string{"All"}
	}

	// Muat cache master
	var totWorker = inp.Worker
	var mapClslvl = fncApndix.FncApndixClssvlMapobj()
	var mapCostph = fncApndix.FncApndixCostphMapobj()
	var sycDstrct = fncApndix.FncApndixDstrctMapobj()
	var slcHfbalv = fncApndix.FncApndixHfbalvMapobj()
	var sycProvnc = fncApndix.FncApndixProvncSycmap()
	var sycFlhour = fncApndix.FncApndixFlhourSycmap()
	var mapBlockt = fncApndix.FncApndixBlocktMapobj()
	var sycFlnbfl = fncApndix.FncApndixFlnbflSycmap()
	var sycMilege = fncApndix.FncApndixMilegeSycmap()
	var sycFrtaxs = fncApndix.FncApndixFrtaxsSycmap()
	var sycFrbase = fncApndix.FncApndixFrbaseSycmap()
	var sycFljoin = fncApndix.FncApndixFljoinSycmap(int32(intDatefl))
	sycErrlog, err := FncPsglstErrlogSycmap(int32(intDatefl))
	if err != nil {
		return "Error", 0, err.Error()
	}
	var sycCurrcv = &sync.Map{}
	var sycChrter = &sync.Map{}
	var sycPnrcde = &sync.Map{}
	prog := &progress{airTot: len(slcAirlfl)}

	// Looping slice airlines
	for idxAir, airlfl := range slcAirlfl {
		log.Printf("psglst: airline %s, %d session, datefl %d", airlfl, totWorker, intDatefl)
		prog.airIdx = idxAir
		prog.done.Store(0)
		prog.total.Store(0)
		setState(func(s *JobState) { s.Airlfl = airlfl })
		prog.publish()

		var idcFlhour = &sync.Map{}
		var idcFrbase = &sync.Map{}
		var idcFrtaxs = &sync.Map{}
		var idcViehst = &sync.Map{}
		var idcFlnbfl = &sync.Map{}
		var sycAlltxs = fncApndix.FncApndixFrtaxsSycall(airlfl)
		var sycWgroup sync.WaitGroup

		// Get Multiple API sessions/tokens (T-7: cek panjang dulu)
		slcRspssn, err := fncSbrapi.FncSbrapiCrtssnMultpl(airlfl, totWorker)
		lgcRspssn := err != nil || len(slcRspssn) < 1 || slcRspssn[0].Bsttkn == ""
		FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
			Erpart: "sssion", Ersrce: "sbrapi", Erdvsn: "MNFEST",
			Dateup: int32(intDatenw), Timeup: int64(intTimenw),
			Datefl: int32(intDatefl), Airlfl: airlfl, Worker: 1,
		}, lgcRspssn, sycErrlog, &errErignr, &errPrmkey)
		if lgcRspssn {
			if err != nil {
				errmsg = err.Error()
			}
			continue
		}

		// Session selalu ditutup, juga kalau ada panic (S-3)
		func() {
			defer fncSbrapi.FncSbrapiClsssnMultpl(slcRspssn)

			// Worker per session
			var mgoFllist []mongo.WriteModel
			jobFllist := make(chan mdlApndix.MdlApndixFllistDtbase, 1500)
			for i := range slcRspssn {
				sycWgroup.Add(1)
				go FncPsglstPrcessWorker(slcRspssn[i],
					&sycWgroup,
					jobFllist,
					mapClslvl, slcHfbalv, mapCostph, mapBlockt,
					sycDstrct, sycFlhour, sycFrbase, sycFrtaxs, sycErrlog, sycFlnbfl,
					sycChrter, sycCurrcv, sycPnrcde, sycMilege, sycProvnc,
					sycFljoin, sycAlltxs,
					idcFlhour, idcFrbase, idcFrtaxs, idcViehst, idcFlnbfl,
					strTimenw, &errErignr, &errPrmkey, reqPrmkey, prog)
			}

			// Producer: flight list per bandara. Channel selalu ditutup
			// supaya worker tidak menunggu selamanya.
			func() {
				defer close(jobFllist)
				for _, depart := range slcDepart {
					rawFllist, err := fncSbrapi.FncSbrapiFllistMainob(slcRspssn[0],
						mdlSbrapi.MdlSbrapiMsghdrApndix{Datefl: int32(intDatefl),
							Airlfl: airlfl, Depart: depart})
					FncPsglstErrlogManage(mdlPsglst.MdlPsglstErrlogDtbase{
						Erpart: "fllstl", Ersrce: "sbrapi", Erdvsn: "MNFEST",
						Dateup: int32(intDatenw), Timeup: int64(intTimenw),
						Datefl: int32(intDatefl), Airlfl: airlfl, Worker: 1,
						Depart: depart,
					}, err != nil, sycErrlog, &errErignr, &errPrmkey)
					if err != nil {
						continue
					}

					// Jadwal H+1 dan H+2 (hanya insert kalau belum ada)
					nowDatefl, _ := time.Parse("060102", strconv.Itoa(intDatefl))
					tdyDatefl, _ := strconv.Atoi(nowDatefl.AddDate(0, 0, +1).Format("060102"))
					tmrDatefl, _ := strconv.Atoi(nowDatefl.AddDate(0, 0, +2).Format("060102"))
					for _, datefl := range []int{tdyDatefl, tmrDatefl} {
						slcFllist, _ := fncSbrapi.FncSbrapiFllistMainob(slcRspssn[0],
							mdlSbrapi.MdlSbrapiMsghdrApndix{Datefl: int32(datefl),
								Airlfl: airlfl, Depart: depart})
						for _, fllist := range slcFllist {
							mgoFllist = append(mgoFllist, mongo.NewUpdateOneModel().
								SetFilter(bson.M{"prmkey": fllist.Prmkey}).
								SetUpdate(bson.M{"$setOnInsert": fllist}).SetUpsert(true))
							fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
								"apndix_fllist": &mgoFllist}, 200)
						}
					}

					// Kirim flight yang cocok filter ke worker
					for _, fllist := range rawFllist {
						if slices.Contains(slcFlnbfl, fllist.Flnbfl) ||
							slices.Contains(slcFlnbfl, "All") {
							prog.total.Add(1)
							prog.publish()
							jobFllist <- fllist
						}
					}
				}
			}()
			sycWgroup.Wait()

			// Fase pajak: refresh rute yang tidak terbang hari ini (hanya run
			// penuh). K-3: slice dilindungi mutex dan di-flush setelah Wait.
			if inp.Depart == "" && inp.Flnbfl == "" {
				var mgoMu sync.Mutex
				mgoFrtaxs := []mongo.WriteModel{}
				jobFrtaxs := make(chan mdlApndix.MdlApndixFrtaxsDtbase, 1500)
				for i := range slcRspssn {
					sycWgroup.Add(1)
					go func(nowObjtkn mdlSbrapi.MdlSbrapiMsghdrParams) {
						defer sycWgroup.Done()
						defer func() {
							if r := recover(); r != nil {
								log.Printf("psglst: panic fase pajak: %v\n%s", r, debug.Stack())
							}
						}()
						for frtaxs := range jobFrtaxs {
							if len(frtaxs.Routfl) < 7 {
								continue
							}
							objParams := mdlSbrapi.MdlSbrapiMsghdrApndix{
								Airlfl: frtaxs.Airlfl, Depart: frtaxs.Depart, Arrivl: frtaxs.Routfl[4:], Routfl: frtaxs.Routfl}
							nowmgo, err := fncSbrapi.FncSbrapiFrtaxsMainob(nowObjtkn, objParams, sycFrtaxs, frtaxs.Cbinfl)
							if err == nil {
								mgoMu.Lock()
								mgoFrtaxs = append(mgoFrtaxs, nowmgo...)
								fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{"apndix_frtaxs": &mgoFrtaxs}, 200)
								mgoMu.Unlock()
							}
						}
					}(slcRspssn[i])
				}
				sycAlltxs.Range(func(key, val any) bool {
					if frtaxs, mtc := val.(mdlApndix.MdlApndixFrtaxsDtbase); mtc {
						jobFrtaxs <- frtaxs
					}
					return true
				})
				close(jobFrtaxs)
				sycWgroup.Wait()
				fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{"apndix_frtaxs": &mgoFrtaxs}, 0)
			}

			fncApndix.FncApndixBulkdbBatchs(map[string]*[]mongo.WriteModel{
				"apndix_fllist": &mgoFllist}, 0)
		}()
		log.Printf("psglst: selesai airline %s", airlfl)
	}

	// Hitung error yang masih Pending
	sycErrlog.Range(func(key, value any) bool {
		pending++
		return true
	})
	statdt := "Clear"
	if pending > 0 {
		statdt = "Pending"
	}

	// Final put log action
	if err := fncApndix.FncApndixBulkdbSingle(
		[]mongo.WriteModel{mongo.NewUpdateOneModel().
			SetFilter(bson.M{"datefl": intDatefl}).
			SetUpdate(bson.M{"$set": mdlPsglst.MdlPsglstActlogDtbase{
				Dateup: int32(intDatenw),
				Datefl: int32(intDatefl),
				Timeup: int64(intTimenw),
				Statdt: statdt,
			}}).
			SetUpsert(true)}, "psglst_logact"); err != nil {
		return "Error", pending, "gagal simpan psglst_logact: " + err.Error()
	}

	// Error yang di-retry / di-ignore belum clear
	if readKey(&errErignr) != "" || readKey(&errPrmkey) != "" {
		if errmsg == "" {
			errmsg = "error yang di-retry/ignore belum clear"
		}
		return "Failed", pending, errmsg
	}
	return "Done", pending, errmsg
}
