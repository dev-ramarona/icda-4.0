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
