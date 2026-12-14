package handlerMaster

// ============================================================
// Sinkron Charter -> data penumpang + rebuild summary manifest.
// Logika tanda charter ada di fncApndix (dipakai juga proses psglst).
// ============================================================

import (
	fncApndix "backend/main/process/apndix/function"
	fncMnfsmr "backend/main/process/mnfsmr/function"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"log"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func chrterKey(doc bson.M) fncApndix.ChrterKey {
	d, _ := doc["datefl"].(int32)
	return fncApndix.ChrterKey{Airlfl: str(doc["airlfl"]), Flnbfl: str(doc["flnbfl"]), Routfl: str(doc["routfl"]), Datefl: d}
}

// syncCharter: flight di daftar ditandai charter. Kalau key dikoreksi
// (flight / rute / tanggal diganti), flight lama dikembalikan dulu.
func syncCharter(ctx context.Context, old, doc bson.M) (int64, error) {
	k := chrterKey(doc)
	if old != nil {
		if prev := chrterKey(old); prev != k {
			if _, err := fncApndix.ChrterRevert(ctx, prev); err != nil {
				return 0, err
			}
			queueSummary(prev)
		}
	}
	n, err := fncApndix.ChrterApply(ctx, k)
	if err == nil {
		queueSummary(k)
	}
	return n, err
}

// ------------------------------------------------------------
// Rebuild summary manifest (region & fare ikut dibaca summary) di belakang:
// satu pekerja, scope yang sama digabung, supaya upload banyak baris tidak
// menahan respons atau menjalankan rebuild dobel.
// ------------------------------------------------------------

var (
	smrOnce    sync.Once
	smrMu      sync.Mutex
	smrPending = map[fncApndix.ChrterKey]bool{}
	smrWake    = make(chan struct{}, 1)
)

func queueSummary(k fncApndix.ChrterKey) {
	smrOnce.Do(func() { go summaryWorker() })
	smrMu.Lock()
	smrPending[k] = true
	smrMu.Unlock()
	select {
	case smrWake <- struct{}{}:
	default:
	}
}

func summaryWorker() {
	for range smrWake {
		for {
			smrMu.Lock()
			var k fncApndix.ChrterKey
			found := false
			for key := range smrPending {
				k, found = key, true
				delete(smrPending, key)
				break
			}
			smrMu.Unlock()
			if !found {
				break
			}
			scope := fncMnfsmr.Scope{Datefl: k.Datefl, Airlfl: []string{k.Airlfl}, Flnbfl: k.Flnbfl, Depart: k.Depart()}
			if _, err := fncMnfsmr.AfterProcess(scope, "MASTER"); err != nil {
				log.Printf("summary manifest setelah charter %s gagal: %v", k, err)
			}
		}
	}
}

// removeCharter: flight dikembalikan dari cadangan sebelum baris dihapus
func removeCharter(ctx context.Context, doc bson.M) (int64, error) {
	k := chrterKey(doc)
	n, err := fncApndix.ChrterRevert(ctx, k)
	if err == nil {
		queueSummary(k)
	}
	return n, err
}

// removeJoin: flnbjn flight itu dikosongkan lagi di data penumpang
func removeJoin(ctx context.Context, doc bson.M) (int64, error) {
	db := handlerPublic.Client.Database(handlerPublic.MongoDBName)
	unset := bson.M{"$unset": bson.M{"flnbjn": ""}}
	d, _ := doc["datefl"].(int32)
	res, err := db.Collection("psglst_psgdtl").UpdateMany(ctx, bson.M{
		"airlfl": str(doc["airlfl"]), "flnbfl": str(doc["flnbfl"]),
		"depart": str(doc["depart"]), "datefl": d,
	}, unset)
	if err != nil {
		return 0, err
	}
	if _, err := db.Collection("psglst_psgsmr").UpdateMany(ctx, bson.M{"prmkey": str(doc["prmkey"])}, unset); err != nil {
		return res.ModifiedCount, err
	}
	return res.ModifiedCount, nil
}

// ---------------------------------------------------------------
// POST /master/delete/:sub  (body: id). Data penumpang dikembalikan dulu
// (OnDelete); kalau gagal, record tidak dihapus supaya bisa dicoba lagi.
// ---------------------------------------------------------------
func Delete(c *gin.Context) {
	t, ok := tableOf(c.Param("sub"))
	if !ok || !t.Delete || t.ReadOnly {
		c.JSON(http.StatusNotFound, gin.H{"error": "data in this table cannot be removed"})
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return
	}
	id, err := bson.ObjectIDFromHex(body.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var old bson.M
	if err := collection(t).FindOne(ctx, bson.M{"_id": id}).Decode(&old); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data"})
		return
	}
	handlerPublic.SetLogTarget(c, str(old["prmkey"]))
	changes := []modelUser.UserLogChange{}
	for _, k := range slices.Sorted(maps.Keys(old)) {
		if k != "_id" && k != "hstory" {
			changes = append(changes, modelUser.UserLogChange{Field: k, Old: old[k]})
		}
	}
	handlerPublic.SetLogChanges(c, changes)

	var n int64
	if t.OnDelete != nil {
		if n, err = t.OnDelete(ctx, old); err != nil {
			log.Printf("hapus master %s %v: kembalikan data gagal: %v", t.Sub, old["prmkey"], err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "the passenger data could not be put back, so nothing was removed. Try again"})
			return
		}
	}
	if _, err := collection(t).DeleteOne(ctx, bson.M{"_id": id}); err != nil {
		log.Printf("hapus master %s gagal: %v", t.Sub, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "passenger data was put back, but the row was not removed. Try again"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "data dihapus", "synced": n})
}
