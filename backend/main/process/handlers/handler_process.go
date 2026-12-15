// Package handlerProcess = endpoint proses batch: psglst dan rebuild
// summary manifest (mnfest_mnfsmr).
//
// Permit:
//
//	PMT:PROCESS:PSGLST:DATA:VIEW    lihat status, error log, riwayat
//	PMT:PROCESS:PSGLST:DATA:CREATE  jalankan proses (termasuk retry/ignore)
//	                                dan rebuild summary manifest
package handlerProcess

import (
	"slices"

	fncApndix "backend/main/process/apndix/function"
	fncMnfsmr "backend/main/process/mnfsmr/function"
	mdlMnfsmr "backend/main/process/mnfsmr/model"
	fncPsglst "backend/main/process/psglst/function"
	mdlPsglst "backend/main/process/psglst/model"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Setup dipanggil sekali dari main.go setelah koneksi DB siap
func Setup() {
	fncApndix.Setup(handlerPublic.Client, handlerPublic.MongoDBName)
	go fncMnfsmr.EnsureIndexes() // koleksi baru, tidak menunda start server
}

// PsglstConfig: batas yang dipakai form (airline yang diizinkan, session)
func PsglstConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"airlines":   fncApndix.Airlns,
		"maxsession": fncApndix.Mxsssn,
		"maxdays":    fncApndix.Mxdays,
		"ready":      fncApndix.SabreReady(),
	})
}

// PsglstStatus: status proses yang berjalan / terakhir
func PsglstStatus(c *gin.Context) {
	c.JSON(http.StatusOK, fncPsglst.Status())
}

// PsglstRun: mulai proses di background. 202 + jobid, 409 kalau masih
// berjalan, 400 kalau input salah.
func PsglstRun(c *gin.Context) {
	var p fncPsglst.RunParams
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return
	}
	if claims, ok := handlerPublic.GetClaims(c); ok {
		p.Updtby = claims.Username
	}
	jobid, err := fncPsglst.Start(p)
	switch {
	case errors.Is(err, fncPsglst.ErrBusy):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "status": fncPsglst.Status()})
		return
	case errors.Is(err, fncPsglst.ErrInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	case err != nil:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	handlerPublic.SetLogTarget(c, jobid)
	c.JSON(http.StatusAccepted, gin.H{"jobid": jobid, "status": fncPsglst.Status()})
}

// PsglstErrlog: error log psglst. Query: datefl (YYMMDD, opsional),
// erstat (default Pending), erdvsn (MNFEST/SLSRPT), airlfl.
func PsglstErrlog(c *gin.Context) {
	filter, ok := errlogFilter(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	col := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("psglst_logerr")
	cur, err := col.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "datefl", Value: -1}, {Key: "timeup", Value: -1}}).
		SetLimit(1000))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca error log"})
		return
	}
	rows := []mdlPsglst.MdlPsglstErrlogDtbase{}
	if err := cur.All(ctx, &rows); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca error log"})
		return
	}
	total, _ := col.CountDocuments(ctx, filter)

	// Jumlah per jenis error dengan filter yang sama tanpa jenis (pilihan filter)
	partFilter := bson.M{}
	for k, v := range filter {
		if k != "erpart" {
			partFilter[k] = v
		}
	}
	parts := []bson.M{}
	if pc, err := col.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: partFilter}},
		{{Key: "$group", Value: bson.M{"_id": "$erpart", "count": bson.M{"$sum": 1}}}},
		{{Key: "$sort", Value: bson.M{"count": -1}}},
	}); err == nil {
		_ = pc.All(ctx, &parts)
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": total, "parts": parts, "divisions": errlogDivisions(c)})
}

// Label jenis error untuk file download (sama dengan lib/psglst.ts)
var errlogPart = map[string]string{
	"sssion": "Sabre login failed",
	"fllstl": "Flight list failed",
	"fldtil": "Flight detail failed",
	"flhour": "Flight hour missing",
	"blockt": "Block time missing in master",
	"blockc": "Flight hour ≠ block time",
	"fllist": "Flight not closed yet",
	"psglst": "Passenger list failed",
	"psgdtl": "Passengers incomplete",
	"provnc": "Region missing in master",
}

var errlogDivision = map[string]string{"MNFEST": "Manifest", "SLSRPT": "Sales report"}

// GET /process/psglst/errlog/download: semua error sesuai filter halaman
// (tanpa batas 1000 baris), CSV
func PsglstErrlogDownload(c *gin.Context) {
	filter, ok := errlogFilter(c)
	if !ok {
		return
	}
	cols := []handlerPublic.CSVColumn{
		{Key: "erpart", Label: "Problem"},
		{Key: "erdvsn", Label: "Division"},
		{Key: "erstat", Label: "Status"},
		{Key: "datefl", Label: "Flight date", Kind: handlerPublic.CSVDate},
		{Key: "airlfl", Label: "Airline"},
		{Key: "flnbfl", Label: "Flight"},
		{Key: "depart", Label: "Departure"},
		{Key: "routfl", Label: "Route"},
		{Key: "plntyp", Label: "Aircraft group"},
		{Key: "flhour", Label: "Flight hour", Kind: handlerPublic.CSVMoney},
		{Key: "blockt", Label: "Block time", Kind: handlerPublic.CSVMoney},
		{Key: "paxdif", Label: "Pax difference"},
		{Key: "flstat", Label: "Flight status"},
		{Key: "timeup", Label: "Logged", Kind: handlerPublic.CSVDateTime},
		{Key: "prmkey", Label: "Key"},
	}
	name := "pending-errors"
	if v := c.Query("datefl"); v != "" {
		name += "-" + v
	} else {
		name += "-all-dates"
	}
	handlerPublic.StreamCSV(c, name, cols, "psglst_logerr", mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$sort", Value: bson.D{{Key: "datefl", Value: -1}, {Key: "timeup", Value: -1}}}},
	}, func(doc bson.M) []string {
		row := handlerPublic.CSVRow(doc, cols)
		if v, ok := errlogPart[row[0]]; ok {
			row[0] = v
		}
		if v, ok := errlogDivision[row[1]]; ok {
			row[1] = v
		}
		return row
	})
}

// errlogFilter: filter error log dari query (dipakai daftar & download).
// datefl (YYMMDD, kosong = semua tanggal), erstat (default Pending, ALL =
// semua), erdvsn, erpart, airlfl. Divisi dibatasi sesuai role.
func errlogFilter(c *gin.Context) (bson.M, bool) {
	filter := bson.M{"erstat": "Pending"}
	if v := c.Query("erstat"); v != "" && v != "ALL" {
		filter["erstat"] = v
	} else if v == "ALL" {
		delete(filter, "erstat")
	}
	if v, err := strconv.Atoi(c.Query("datefl")); err == nil && v > 0 {
		filter["datefl"] = int32(v)
	}
	if v := c.Query("erdvsn"); v != "" {
		filter["erdvsn"] = v
	}
	// Penanggung jawab error tanpa permit proses (mis. RUSTAM, MIDAR): hanya
	// divisi yang ditangani (upload Manifest -> MNFEST, Revenue -> SLSRPT)
	if divs := errlogDivisions(c); divs != nil {
		if v, ok := filter["erdvsn"].(string); ok && !slices.Contains(divs, v) {
			c.JSON(http.StatusForbidden, gin.H{"error": "your role does not handle this division"})
			return nil, false
		}
		if _, ok := filter["erdvsn"]; !ok {
			filter["erdvsn"] = bson.M{"$in": divs}
		}
	}
	if v := c.Query("erpart"); v != "" {
		filter["erpart"] = v
	}
	if v := c.Query("airlfl"); v != "" {
		filter["airlfl"] = v
	}
	return filter, true
}

// errlogDivisions: divisi error yang boleh dilihat user di halaman Process.
// nil = semua (SUPER, permit menjalankan proses, atau hanya permit lihat).
func errlogDivisions(c *gin.Context) []string {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		return []string{}
	}
	has := func(k string) bool { return slices.Contains(claims.PermitKey, k) }
	if has("SUPER") || has("PMT:PROCESS:PSGLST:DATA:CREATE") {
		return nil
	}
	divs := []string{}
	if has("PMT:FLIGHT:REVENUE:DETAIL:UPLOAD") {
		divs = append(divs, "SLSRPT")
	}
	if has("PMT:FLIGHT:MANIFEST:DETAIL:UPLOAD") {
		divs = append(divs, "MNFEST")
	}
	if len(divs) == 0 {
		return nil
	}
	return divs
}

// PsglstActlog: riwayat proses per tanggal terbang (psglst_logact)
func PsglstActlog(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	col := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("psglst_logact")
	cur, err := col.Find(ctx, bson.M{}, options.Find().
		SetSort(bson.D{{Key: "datefl", Value: -1}}).SetLimit(31))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca riwayat"})
		return
	}
	rows := []mdlPsglst.MdlPsglstActlogDtbase{}
	if err := cur.All(ctx, &rows); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca riwayat"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": len(rows)})
}

// MnfsmrStatus: status rebuild summary manifest + tanggal yang sudah
// dibangun (terbaru dulu, maks 62)
func MnfsmrStatus(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	col := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(fncMnfsmr.LogCollection)
	cur, err := col.Find(ctx, bson.M{}, options.Find().
		SetSort(bson.D{{Key: "datefl", Value: -1}}).SetLimit(62))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca log summary"})
		return
	}
	rows := []mdlMnfsmr.MdlMnfsmrLogdte{}
	if err := cur.All(ctx, &rows); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca log summary"})
		return
	}
	total, _ := col.CountDocuments(ctx, bson.M{})
	var oldest mdlMnfsmr.MdlMnfsmrLogdte
	_ = col.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "datefl", Value: 1}})).Decode(&oldest)
	c.JSON(http.StatusOK, gin.H{"status": fncMnfsmr.Status(), "logs": rows, "totday": total, "oldest": oldest.Datefl})
}

// MnfsmrRun: rebuild summary manifest untuk rentang tanggal (YYMMDD).
// Body {"all": true} = semua tanggal (psgdtl pertama s/d kemarin).
// {"missing": true} = hanya tanggal yang belum lengkap; tanpa itu semua
// tanggal di rentang dibangun ulang.
// 202 = mulai, 200 + nothing = semua sudah lengkap, 409 = masih berjalan,
// 400 = input salah.
func MnfsmrRun(c *gin.Context) {
	var body struct {
		Datefr  int32 `json:"datefr"`
		Dateto  int32 `json:"dateto"`
		All     bool  `json:"all"`
		Missing bool  `json:"missing"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return
	}
	by := ""
	if claims, ok := handlerPublic.GetClaims(c); ok {
		by = claims.Username
	}
	var err error
	if body.All {
		body.Datefr, body.Dateto, err = fncMnfsmr.AllDates()
	}
	if err == nil {
		err = fncMnfsmr.Start(body.Datefr, body.Dateto, body.Missing, by)
	}
	switch {
	case errors.Is(err, fncMnfsmr.ErrNothing):
		c.JSON(http.StatusOK, gin.H{"nothing": true, "message": err.Error(), "status": fncMnfsmr.Status()})
		return
	case errors.Is(err, fncMnfsmr.ErrBusy):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "status": fncMnfsmr.Status()})
		return
	case errors.Is(err, fncMnfsmr.ErrInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	case err != nil:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	handlerPublic.SetLogTarget(c, fmt.Sprintf("%06d-%06d", body.Datefr, body.Dateto))
	c.JSON(http.StatusAccepted, gin.H{"status": fncMnfsmr.Status()})
}
