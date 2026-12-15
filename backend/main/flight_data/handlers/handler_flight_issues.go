package handlerFlight

// ============================================================
// Data issues di halaman Flight untuk penanggung jawab error:
//   GET  /flight/issues/summary : pending error proses per jenis (erpart)
//   POST /flight/issues/run     : Retry / Ignore satu pending error (dipakai
//        halaman Process untuk penanggung jawab error tanpa permit proses)
// Divisi yang boleh: SUPER / permit proses = semua; permit upload Revenue
// = SLSRPT; permit upload Manifest = MNFEST (RUSTAM, MIDAR hanya manifest).
// ============================================================

import (
	fncApndix "backend/main/process/apndix/function"
	fncPsglst "backend/main/process/psglst/function"
	mdlPsglst "backend/main/process/psglst/model"
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	divRevenue  = "SLSRPT"
	divManifest = "MNFEST"
	errlogTable = "psglst_logerr"
)

// issueDivisions: divisi error yang ditangani user ini
func issueDivisions(claims *modelUser.UserJWT) []string {
	has := func(k string) bool { return slices.Contains(claims.PermitKey, k) }
	if has("SUPER") || has("PMT:PROCESS:PSGLST:DATA:CREATE") {
		return []string{divRevenue, divManifest}
	}
	out := []string{}
	if canFixUpload(claims, revenueSub) {
		out = append(out, divRevenue)
	}
	if canFixUpload(claims, "MANIFEST") {
		out = append(out, divManifest)
	}
	return out
}

// issueScope: divisi yang diminta (kosong = semua yang boleh) + filter role
func issueScope(c *gin.Context) (*modelUser.UserJWT, []string, bson.M, bool) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return nil, nil, nil, false
	}
	divs := issueDivisions(claims)
	if len(divs) == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "your role does not handle data errors"})
		return nil, nil, nil, false
	}
	if want := c.Query("division"); want != "" {
		if !slices.Contains(divs, want) {
			c.JSON(http.StatusForbidden, gin.H{"error": "your role does not handle this division"})
			return nil, nil, nil, false
		}
		divs = []string{want}
	}
	findRole, ok := roleFilter(c)
	if !ok {
		return nil, nil, nil, false
	}
	pre, post := splitFilter(findRole)
	if len(post) > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "role filter cannot be applied to detail data, ask the admin to update the role"})
		return nil, nil, nil, false
	}
	return claims, divs, pre, true
}

func statusField(div string) string {
	if div == divRevenue {
		return "slsrpt"
	}
	return "mnfest"
}

// GET /flight/issues/summary: jumlah pending error proses per jenis
// (erpart) untuk divisi yang ditangani user. Ringkasan di bawah halaman
// Flight; klik satu jenis -> halaman Process terfilter jenis itu.
func IssueSummary(c *gin.Context) {
	_, divs, _, ok := issueScope(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cur, err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(errlogTable).
		Aggregate(ctx, mongo.Pipeline{
			{{Key: "$match", Value: bson.M{"erstat": "Pending", "erdvsn": bson.M{"$in": divs}}}},
			{{Key: "$group", Value: bson.M{"_id": bson.M{"part": "$erpart", "div": "$erdvsn"},
				"count": bson.M{"$sum": 1}, "latest": bson.M{"$max": "$datefl"}}}},
			{{Key: "$sort", Value: bson.M{"count": -1}}},
		})
	if err != nil {
		log.Printf("issues summary gagal: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "summary not available"})
		return
	}
	var rows []struct {
		ID struct {
			Part string `bson:"part"`
			Div  string `bson:"div"`
		} `bson:"_id"`
		Count  int64 `bson:"count"`
		Latest int32 `bson:"latest"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "summary not available"})
		return
	}
	type part struct {
		Part     string `json:"part"`
		Division string `json:"division"`
		Count    int64  `json:"count"`
		Latest   int32  `json:"latest"`
	}
	parts := []part{}
	for _, r := range rows {
		parts = append(parts, part{r.ID.Part, r.ID.Div, r.Count, r.Latest})
	}
	c.JSON(http.StatusOK, gin.H{"divisions": divs, "parts": parts})
}

// Batas satu permintaan perbaikan error
const (
	fixMaxRows  = 1000 // error yang dipilih sekaligus
	fixMaxSabre = 100  // error / flight yang dikirim ke Sabre sekaligus
)

// POST /flight/issues/fix {prmkeys, action}: perbaiki beberapa pending error
// sekaligus (halaman Process, ceklis atau tombol per baris).
//
//	retry  : proses ulang penuh lewat Sabre, satu run per flight (antrean)
//	flhour : flight hour saja dari Sabre (Flight hour missing / ≠ block time)
//	dtbase : cek ulang dari master di database, tanpa Sabre, semua tanggal
//	         (block time, flight hour, region)
//	ignore : tandai diabaikan
//
// Error yang tidak cocok dengan aksinya dilewati (Skip) dengan alasan.
func IssueFix(c *gin.Context) {
	claims, ok := handlerPublic.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	divs := issueDivisions(claims)
	if len(divs) == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "your role does not handle data errors"})
		return
	}
	var body struct {
		Prmkeys []string `json:"prmkeys"`
		Action  string   `json:"action"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Prmkeys) == 0 ||
		!slices.Contains([]string{"retry", "flhour", "dtbase", "ignore"}, body.Action) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return
	}
	slices.Sort(body.Prmkeys)
	body.Prmkeys = slices.Compact(body.Prmkeys)
	if len(body.Prmkeys) > fixMaxRows {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("select at most %d errors at once", fixMaxRows)})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	col := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(errlogTable)
	cur, err := col.Find(ctx, bson.M{"prmkey": bson.M{"$in": body.Prmkeys}, "erstat": "Pending"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error log not available"})
		return
	}
	var found []fncPsglst.Errlog
	if err := cur.All(ctx, &found); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error log not available"})
		return
	}

	// Pilah: tidak pending lagi / bukan divisinya / tidak cocok aksi
	results := []fncPsglst.FixOutcome{}
	skip := func(key, note string) {
		results = append(results, fncPsglst.FixOutcome{Prmkey: key, Status: fncPsglst.FixSkip, Note: note})
	}
	seen := map[string]bool{}
	rows := []fncPsglst.Errlog{}
	for _, r := range found {
		if seen[r.Prmkey] {
			continue // prmkey ganda di data lama
		}
		seen[r.Prmkey] = true
		switch {
		case !slices.Contains(divs, r.Erdvsn):
			skip(r.Prmkey, "your role does not handle this division")
		case body.Action == "dtbase" && !fncPsglst.DbasePart[r.Erpart]:
			skip(r.Prmkey, "cannot be fixed from the database, use Retry")
		case body.Action == "flhour" && !fncPsglst.FlhourPart[r.Erpart]:
			skip(r.Prmkey, "not a flight hour problem")
		case body.Action == "retry" && (r.Erpart == "blockt" || r.Airlfl == ""):
			skip(r.Prmkey, "fix it in Master › Block Time, then Recheck")
		case (body.Action == "retry" || body.Action == "flhour") && fncPsglst.SabreDateOK(r.Datefl) != nil:
			skip(r.Prmkey, fmt.Sprintf("older than H-%d, Sabre no longer has the data", fncApndix.Mxdays))
		case (body.Action == "retry" || body.Action == "flhour") && !slices.Contains(fncApndix.Airlns, r.Airlfl):
			skip(r.Prmkey, "airline "+r.Airlfl+" is not processed here")
		default:
			rows = append(rows, r)
		}
	}
	for _, k := range body.Prmkeys {
		if !seen[k] {
			skip(k, "no longer pending")
		}
	}
	handlerPublic.SetLogTarget(c, fmt.Sprintf("%s %d errors", body.Action, len(rows)))
	reply := func(status int, extra gin.H) {
		count := map[string]int{}
		for _, r := range results {
			count[r.Status]++
		}
		h := gin.H{"action": body.Action, "results": results, "count": count}
		for k, v := range extra {
			h[k] = v
		}
		c.JSON(status, h)
	}
	if len(rows) == 0 {
		reply(http.StatusOK, gin.H{"message": "nothing to do for the selected errors"})
		return
	}

	switch body.Action {
	case "ignore":
		keys := make([]string, len(rows))
		for i, r := range rows {
			keys[i] = r.Prmkey
		}
		if _, err := col.UpdateMany(ctx, bson.M{"prmkey": bson.M{"$in": keys}, "erstat": "Pending"},
			bson.M{"$set": bson.M{"erstat": "Ignore", "erignr": claims.Username, "updtby": claims.Username}}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ignore failed"})
			return
		}
		for _, k := range keys {
			results = append(results, fncPsglst.FixOutcome{Prmkey: k, Status: "Ignore"})
		}
		reply(http.StatusOK, nil)

	case "dtbase":
		results = append(results, fncPsglst.DbaseRecheck(ctx, rows, claims.Username)...)
		reply(http.StatusOK, nil)

	case "flhour":
		if len(rows) > fixMaxSabre {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("send at most %d errors to Sabre at once", fixMaxSabre)})
			return
		}
		jobid, err := fncPsglst.StartFlhour(rows, claims.Username)
		if !fixStarted(c, err) {
			return
		}
		reply(http.StatusAccepted, gin.H{"jobid": jobid, "started": len(rows)})

	case "retry":
		list := retryList(rows, claims.Username)
		if len(list) > fixMaxSabre {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("send at most %d flights to Sabre at once", fixMaxSabre)})
			return
		}
		var jobid string
		if len(list) == 1 {
			jobid, err = fncPsglst.Start(list[0])
		} else {
			jobid, err = fncPsglst.StartQueue(list)
		}
		if !fixStarted(c, err) {
			return
		}
		reply(http.StatusAccepted, gin.H{"jobid": jobid, "started": len(list)})
	}
}

// fixStarted menulis respons gagal mulai job Sabre; true = berhasil
func fixStarted(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, fncPsglst.ErrBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "another process is running, try again when it finishes"})
	case errors.Is(err, fncPsglst.ErrInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	}
	return false
}

// retryList: satu run per cakupan (tanggal, airline, bandara, flight).
// Beberapa error di flight yang sama cukup satu run; prmkey yang dibawa
// diutamakan fllist/psglst karena worker memperlakukannya khusus.
func retryList(rows []fncPsglst.Errlog, by string) []fncPsglst.RunParams {
	rank := func(part string) int {
		switch part {
		case "fllist", "psglst":
			return 0
		case "psgdtl", "fldtil":
			return 1
		}
		return 2
	}
	index := map[string]int{}
	list := []fncPsglst.RunParams{}
	ranks := []int{}
	for _, r := range rows {
		depart := fncPsglst.DepartOf(r)
		key := fmt.Sprintf("%d|%s|%s|%s", r.Datefl, r.Airlfl, depart, r.Flnbfl)
		if i, ok := index[key]; ok {
			if rank(r.Erpart) < ranks[i] {
				list[i].Prmkey, ranks[i] = r.Prmkey, rank(r.Erpart)
			}
			continue
		}
		worker := fncApndix.Mxsssn
		switch {
		case r.Flnbfl != "":
			worker = 1
		case depart != "":
			worker = min(3, fncApndix.Mxsssn)
		}
		index[key] = len(list)
		ranks = append(ranks, rank(r.Erpart))
		list = append(list, fncPsglst.RunParams{Datefl: r.Datefl, Airlfl: r.Airlfl, Depart: depart,
			Flnbfl: r.Flnbfl, Worker: worker, Prmkey: r.Prmkey, Updtby: by})
	}
	return list
}

// POST /flight/issues/run {prmkey, ignore}: proses ulang cakupan satu error
// (Retry) atau tandai diabaikan (Ignore), sama dengan tombol di halaman Process.
func IssueRun(c *gin.Context) {
	claims, divs, _, ok := issueScope(c)
	if !ok {
		return
	}
	var body struct {
		Prmkey string `json:"prmkey"`
		Ignore bool   `json:"ignore"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Prmkey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var row mdlPsglst.MdlPsglstErrlogDtbase
	err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection(errlogTable).
		FindOne(ctx, bson.M{"prmkey": body.Prmkey, "erstat": "Pending"}).Decode(&row)
	if errors.Is(err, mongo.ErrNoDocuments) {
		c.JSON(http.StatusNotFound, gin.H{"error": "this error is no longer pending"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error log not available"})
		return
	}
	if !slices.Contains(divs, row.Erdvsn) {
		c.JSON(http.StatusForbidden, gin.H{"error": "your role does not handle this division"})
		return
	}
	if row.Erpart == "blockt" || row.Airlfl == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fix this one in Master › Block Time, it cannot be retried"})
		return
	}
	depart := row.Depart
	if depart == "" && len(row.Routfl) >= 3 {
		depart = row.Routfl[:3]
	}
	worker := fncApndix.Mxsssn
	switch {
	case row.Flnbfl != "":
		worker = 1
	case depart != "":
		worker = min(3, fncApndix.Mxsssn)
	}
	p := fncPsglst.RunParams{Datefl: row.Datefl, Airlfl: row.Airlfl, Depart: depart, Flnbfl: row.Flnbfl,
		Worker: worker, Updtby: claims.Username}
	if body.Ignore {
		p.Erignr = row.Prmkey
	} else {
		p.Prmkey = row.Prmkey
	}
	handlerPublic.SetLogTarget(c, row.Prmkey)
	jobid, err := fncPsglst.Start(p)
	switch {
	case errors.Is(err, fncPsglst.ErrBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "another process is running, try again when it finishes"})
		return
	case errors.Is(err, fncPsglst.ErrInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	case err != nil:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"jobid": jobid, "message": "started"})
}
