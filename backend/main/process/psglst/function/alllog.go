package fncPsglst

import (
	fncApndix "backend/main/process/apndix/function"
	mdlPsglst "backend/main/process/psglst/model"
	"context"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Get Sync map data errlog yang masih Pending untuk tanggal ini
func FncPsglstErrlogSycmap(intDatefl int32) (*sync.Map, error) {
	fnldta := &sync.Map{}
	tablex := fncApndix.Client.Database(fncApndix.Dbases).Collection("psglst_logerr")
	contxt, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	datarw, err := tablex.Find(contxt, bson.M{"erstat": "Pending", "datefl": intDatefl})
	if err != nil {
		return nil, fmt.Errorf("load psglst_logerr: %w", err)
	}
	defer datarw.Close(contxt)
	for datarw.Next(contxt) {
		var object mdlPsglst.MdlPsglstErrlogDtbase
		if err := datarw.Decode(&object); err != nil {
			continue
		}
		fnldta.Store(object.Prmkey, object)
	}
	return fnldta, datarw.Err()
}

// errlogMu melindungi nowErignr/nowPrmkey yang dipakai bersama semua
// worker (temuan T-8).
var errlogMu sync.Mutex

// Catat / clear / ignore error log. Perbaikan dari kode lama:
//   - T-2: prmkey "fllstl" memakai bandara dari pemanggil, dan Depart
//     pemanggil tidak ditimpa kosong.
//   - K-1: indexing Routfl dicek panjangnya, gagal tulis DB tidak panic.
//   - nowPrmkey hanya dikosongkan kalau error yang di-retry itu sendiri yang
//     clear (dulu: error apa pun yang clear ikut mengosongkannya).
func FncPsglstErrlogManage(errlog mdlPsglst.MdlPsglstErrlogDtbase,
	isterr bool, sycErrlog *sync.Map, nowErignr, nowPrmkey *string) {

	errlogKey(&errlog)

	errlogMu.Lock()
	var istclr = false
	errlog.Erstat = "Pending"
	if errsyc, ist := sycErrlog.Load(errlog.Prmkey); ist && !isterr {
		if _, mtc := errsyc.(mdlPsglst.MdlPsglstErrlogDtbase); mtc {
			if *nowPrmkey == errlog.Prmkey {
				*nowPrmkey = ""
			}
			errlog.Erstat = "Clear"
			istclr = true
			sycErrlog.Delete(errlog.Prmkey)
		}
	}

	// Cek if data ignore error
	if *nowErignr != "" && *nowErignr == errlog.Prmkey {
		*nowErignr = ""
		if *nowPrmkey == errlog.Prmkey {
			*nowPrmkey = ""
		}
		errlog.Erstat = "Ignore"
		istclr = true
		sycErrlog.Delete(errlog.Prmkey)
	}
	if !istclr && isterr {
		sycErrlog.Store(errlog.Prmkey, errlog)
	}
	errlogMu.Unlock()

	// Final put log action
	if isterr || istclr {
		rsupdt := fncApndix.FncApndixBulkdbSingle(
			[]mongo.WriteModel{mongo.NewUpdateOneModel().
				SetFilter(bson.M{"prmkey": errlog.Prmkey}).
				SetUpdate(bson.M{"$set": errlog}).
				SetUpsert(true)}, "psglst_logerr")
		if rsupdt != nil {
			log.Printf("psglst errlog %s gagal disimpan: %v", errlog.Prmkey, rsupdt)
		}
	}
}

// errlogKey mengisi prmkey error log (aturan proses lama) dan Depart dari
// rute kalau kosong
func errlogKey(errlog *mdlPsglst.MdlPsglstErrlogDtbase) {
	var datefl = strconv.Itoa(int(errlog.Datefl))
	var airlfl, flnbfl = errlog.Airlfl, errlog.Flnbfl
	var routfl, erpart = errlog.Routfl, errlog.Erpart
	switch erpart {
	case "sssion":
		errlog.Prmkey = erpart + airlfl + datefl
	case "fllstl":
		errlog.Prmkey = erpart + airlfl + errlog.Depart + datefl + flnbfl
	case "blockt":
		errlog.Prmkey = erpart + routfl + errlog.Plntyp
	case "fldtil", "flhour", "psglst", "psgdtl", "fllist", "provnc", "blockc":
		errlog.Prmkey = erpart + airlfl + flnbfl + routfl + datefl
		if errlog.Depart == "" && len(routfl) >= 3 {
			errlog.Depart = routfl[:3]
		}
	}
}

// Ambil nilai prmkey retry dengan aman (dibaca worker)
func readKey(p *string) string {
	errlogMu.Lock()
	defer errlogMu.Unlock()
	return *p
}
