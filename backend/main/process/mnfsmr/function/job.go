package fncMnfsmr

import (
	fncApndix "backend/main/process/apndix/function"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ------------------------------------------------------------
// Lock di Mongo: rebuild tidak boleh jalan dobel, juga kalau backend
// berjalan lebih dari satu instance (load balancer) atau CLI backfill
// dijalankan bersamaan dengan server. Lock punya masa berlaku (lease) dan
// diperpanjang tiap tanggal, jadi proses yang mati tidak mengunci selamanya.
// ------------------------------------------------------------

const lockLease = 15 * time.Minute

var holderID = func() string {
	host, _ := os.Hostname()
	return fmt.Sprintf("%s-%d-%d", host, os.Getpid(), time.Now().UnixNano())
}()

// tryLock mengambil / memperpanjang lock. false = dipegang proses lain.
func tryLock(ctx context.Context) (bool, error) {
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(lckCollection)
	now := time.Now()
	_, err := table.UpdateOne(ctx,
		bson.M{"_id": "rebuild", "$or": bson.A{bson.M{"until": bson.M{"$lt": now}}, bson.M{"holder": holderID}}},
		bson.M{"$set": bson.M{"holder": holderID, "until": now.Add(lockLease)}},
		options.UpdateOne().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

func unlock() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	table := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(lckCollection)
	if _, err := table.DeleteOne(ctx, bson.M{"_id": "rebuild", "holder": holderID}); err != nil {
		log.Printf("mnfsmr: lepas lock gagal: %v", err)
	}
}

// waitLock menunggu lock sampai wait habis
func waitLock(wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ok, err := tryLock(ctx)
		cancel()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrBusy
		}
		time.Sleep(5 * time.Second)
	}
}

// ------------------------------------------------------------
// Job rebuild rentang tanggal (tombol di halaman Process & CLI backfill)
// ------------------------------------------------------------

type JobState struct {
	Running bool   `json:"running"`
	Datefr  int32  `json:"datefr"` // tanggal awal (YYMMDD)
	Dateto  int32  `json:"dateto"` // tanggal akhir
	Datenw  int32  `json:"datenw"` // tanggal yang sedang dibangun
	Mode    string `json:"mode"`   // missing = hanya tanggal yang belum lengkap, full = semua
	Totday  int    `json:"totday"`
	Dayfin  int    `json:"dayfin"`
	Totflt  int64  `json:"totflt"`
	Totrow  int64  `json:"totrow"`
	Outlrs  int64  `json:"outlrs"` // baris angka tidak wajar yang di-0-kan + ditandai
	Startd  string `json:"startd"`
	Finshd  string `json:"finshd"`
	Result  string `json:"result"` // Done | Error | Stopped
	Errmsg  string `json:"errmsg"`
	Updtby  string `json:"updtby"`
}

var (
	running  atomic.Bool
	stateMu  sync.Mutex
	state    JobState
	ErrBusy  = errors.New("rebuild summary manifest sedang berjalan")
	ErrInput = errors.New("input tidak valid")
	// ErrNothing: mode missing dan semua tanggal sudah lengkap
	ErrNothing = errors.New("semua tanggal sudah diproses, tidak ada yang perlu dibangun")
)

func Status() JobState {
	stateMu.Lock()
	defer stateMu.Unlock()
	return state
}

func setState(f func(s *JobState)) {
	stateMu.Lock()
	f(&state)
	stateMu.Unlock()
}

// dateRange memeriksa rentang YYMMDD dan mengembalikan semua tanggalnya
func dateRange(from, to int32) ([]int32, error) {
	ft, tt := DayOf(from), DayOf(to)
	if ft.IsZero() || tt.IsZero() {
		return nil, fmt.Errorf("%w: tanggal harus YYMMDD", ErrInput)
	}
	if tt.Before(ft) {
		ft, tt = tt, ft
	}
	if tt.After(time.Now()) {
		return nil, fmt.Errorf("%w: tanggal akhir tidak boleh setelah hari ini", ErrInput)
	}
	out := []int32{}
	for d := ft; !d.After(tt); d = d.AddDate(0, 0, 1) {
		out = append(out, YmdOf(d))
	}
	return out, nil
}

// AllDates: rentang semua data, dari tanggal flight pertama di psgdtl sampai
// kemarin. Dipakai tombol "Build all dates" (sekali setelah deploy).
func AllDates() (from, to int32, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var first struct {
		Datefl int32 `bson:"datefl"`
	}
	err = handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(dtlCollection).
		FindOne(ctx, bson.M{"datefl": bson.M{"$gt": 0}}, options.FindOne().
			SetSort(bson.D{{Key: "datefl", Value: 1}}).
			SetProjection(bson.M{"_id": 0, "datefl": 1})).Decode(&first)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, 0, fmt.Errorf("%w: psglst_psgdtl masih kosong", ErrInput)
	}
	if err != nil {
		return 0, 0, err
	}
	return first.Datefl, max(first.Datefl, YmdOf(time.Now().AddDate(0, 0, -1))), nil
}

// MissingDays: tanggal yang perlu dibangun. Satu tanggal dianggap lengkap
// kalau jumlah baris psgdtl tanggal itu sama dengan srcrow di log summary
// (writeLog menghitungnya dari summary tanggal itu). Jadi yang terpilih:
// tanggal yang belum pernah dibangun, yang baru sebagian (rebuild satu
// flight setelah proses psglst), dan yang datanya berubah sejak dibangun.
// Tanggal tanpa data penumpang dan tanpa log dilewati.
func MissingDays(days []int32) ([]int32, error) {
	if len(days) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)

	type logRow struct {
		Datefl int32 `bson:"datefl"`
		Srcrow int64 `bson:"srcrow"`
		Olrchk bool  `bson:"olrchk"`
	}
	built := map[int32]logRow{}
	cur, err := db.Collection(LogCollection).Find(ctx,
		bson.M{"datefl": bson.M{"$gte": days[0], "$lte": days[len(days)-1]}},
		options.Find().SetProjection(bson.M{"_id": 0, "datefl": 1, "srcrow": 1, "olrchk": 1}))
	if err != nil {
		return nil, fmt.Errorf("baca log summary: %w", err)
	}
	var logs []logRow
	if err := cur.All(ctx, &logs); err != nil {
		return nil, fmt.Errorf("baca log summary: %w", err)
	}
	for _, l := range logs {
		built[l.Datefl] = l
	}

	// Hitung psgdtl per tanggal (index datefl), beberapa sekaligus
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		missing []int32
		firstEr error
	)
	sem := make(chan struct{}, 8)
	table := db.Collection(dtlCollection)
	for _, day := range days {
		wg.Add(1)
		sem <- struct{}{}
		go func(day int32) {
			defer func() { <-sem; wg.Done() }()
			n, err := table.CountDocuments(ctx, bson.M{"datefl": day})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstEr == nil {
					firstEr = fmt.Errorf("hitung psgdtl %d: %w", day, err)
				}
				return
			}
			// Belum lengkap, atau angka tidak wajarnya belum pernah diperiksa
			if b := built[day]; n != b.Srcrow || (n > 0 && !b.Olrchk) {
				missing = append(missing, day)
			}
		}(day)
	}
	wg.Wait()
	if firstEr != nil {
		return nil, firstEr
	}
	slices.Sort(missing)
	return missing, nil
}

// Start: rebuild rentang tanggal di background (halaman Process).
// missing = hanya tanggal yang belum lengkap (lihat MissingDays).
func Start(from, to int32, missing bool, updtby string) error {
	days, err := dateRange(from, to)
	if err != nil {
		return err
	}
	if running.Load() {
		return ErrBusy
	}
	mode := "full"
	if missing {
		mode = "missing"
		if days, err = MissingDays(days); err != nil {
			return err
		}
		if len(days) == 0 {
			return ErrNothing
		}
	}
	if !running.CompareAndSwap(false, true) {
		return ErrBusy
	}
	setState(func(s *JobState) {
		*s = JobState{Running: true, Datefr: days[0], Dateto: days[len(days)-1], Totday: len(days),
			Mode: mode, Startd: time.Now().Format(time.RFC3339), Updtby: updtby}
	})
	go func() {
		defer func() {
			r := recover()
			setState(func(s *JobState) {
				s.Running = false
				s.Finshd = time.Now().Format(time.RFC3339)
				if r != nil {
					log.Printf("mnfsmr: panic rebuild: %v\n%s", r, debug.Stack())
					s.Result, s.Errmsg = "Error", fmt.Sprint(r)
				}
			})
			running.Store(false)
		}()
		err := runDays(days, updtby, func(day int32, i int, flights int, rows int64, outliers int) {
			setState(func(s *JobState) {
				s.Datenw, s.Dayfin = day, i
				s.Totflt += int64(flights)
				s.Totrow += rows
				s.Outlrs += int64(outliers)
			})
		})
		setState(func(s *JobState) {
			s.Result = "Done"
			if err != nil {
				s.Result, s.Errmsg = "Error", err.Error()
			}
		})
	}()
	return nil
}

// runDays membangun tanggal satu per satu dengan lock. progress dipanggil
// setelah tiap tanggal selesai.
func runDays(days []int32, updtby string, progress func(day int32, done int, flights int, rows int64, outliers int)) error {
	if err := waitLock(0); err != nil {
		if errors.Is(err, ErrBusy) {
			return errors.New("rebuild lain sedang berjalan (server lain / CLI), coba lagi nanti")
		}
		return err
	}
	defer unlock()
	free := SeatFreeSet()
	for i, day := range days {
		// Perpanjang lock sebelum tiap tanggal
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ok, err := tryLock(ctx)
		cancel()
		if err != nil || !ok {
			return fmt.Errorf("lock hilang di tanggal %d: %v", day, err)
		}
		// Angka tidak wajar di-0-kan + ditandai dulu (total psgsmr ikut dihitung
		// ulang), baru summary dibangun dari data yang sudah bersih
		cctx, ccancel := context.WithTimeout(context.Background(), 10*time.Minute)
		outliers, err := fncApndix.OutlierClean(cctx, bson.M{"datefl": day})
		ccancel()
		if err != nil {
			return fmt.Errorf("tanggal %d: periksa angka: %w", day, err)
		}
		flights, rows, err := Rebuild(Scope{Datefl: day}, updtby, free)
		if err != nil {
			return fmt.Errorf("tanggal %d: %w", day, err)
		}
		progress(day, i+1, flights, rows, outliers)
	}
	return nil
}

// Backfill: dipakai CLI (backend.exe mnfsmr -from -to), berjalan di depan
// dan mencetak progres per tanggal.
func Backfill(from, to int32, updtby string) error {
	days, err := dateRange(from, to)
	if err != nil {
		return err
	}
	start := time.Now()
	return runDays(days, updtby, func(day int32, done int, flights int, rows int64, outliers int) {
		log.Printf("mnfsmr: %06d selesai (%d/%d): %d flight, %d baris, %d angka tidak wajar, %s", day, done, len(days),
			flights, rows, outliers, time.Since(start).Round(time.Second))
	})
}

// AfterProcess: dipanggil proses psglst setelah selesai menulis psgdtl.
// Menunggu lock kalau rebuild lain sedang jalan (maks 15 menit).
func AfterProcess(s Scope, updtby string) (flights int, err error) {
	if err := waitLock(lockLease); err != nil {
		return 0, err
	}
	defer unlock()
	flights, _, err = Rebuild(s, updtby, nil)
	return flights, err
}
