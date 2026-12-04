package handlerPublic

import (
	modelUser "backend/main/user/models"
	utlUsrconf "backend/main/user/utils"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestAuditRecordsRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	JWTaccess = "test-access"
	var got []modelUser.UserLog
	logSink = func(e modelUser.UserLog) { got = append(got, e) }
	defer func() { logSink = nil }()

	r := gin.New()
	g := r.Group("/icda/v1/master", JWTAuth())
	g.PATCH("/update/:sub", Audit("UPDATE", "MASTER", ":sub", "DATA"),
		RequirePermitParam("PMT:MASTER:%s:DATA:UPDATE", "sub"),
		func(c *gin.Context) {
			SetLogTarget(c, "CGK-DPS")
			SetLogChanges(c, LogDiff(bson.M{"fare": 100, "curr": "IDR"}, bson.M{"fare": 120, "curr": "IDR"}))
			c.Status(http.StatusOK)
		})

	user := modelUser.UserAccounts{Username: "budi", Role: "RLE:MASTER:ALL:VIEW:ALL"}
	allowed, _ := utlUsrconf.GenerateJWTAccess(user,
		modelUser.UserRoles{Permits: []string{"PMT:MASTER:FAREBASE:DATA:UPDATE"}}, nil, time.Minute, JWTaccess)
	call := func(path string) {
		req := httptest.NewRequest("PATCH", path+"?x=1", nil)
		req.Header.Set("Authorization", "Bearer "+allowed)
		r.ServeHTTP(httptest.NewRecorder(), req)
	}
	call("/icda/v1/master/update/farebase")
	call("/icda/v1/master/update/taxes") // tidak punya permit -> 403 tetap tercatat

	if len(got) != 2 {
		t.Fatalf("log %d, mau 2", len(got))
	}
	ok := got[0]
	if ok.Username != "budi" || ok.Sub != "FAREBASE" || ok.Action != "UPDATE" || ok.Result != 200 ||
		ok.Target != "CGK-DPS" || ok.Params["x"] != "1" || ok.Time < 20260000000000 {
		t.Errorf("log salah: %+v", ok)
	}
	if len(ok.Changes) != 1 || ok.Changes[0].Field != "fare" || ok.Changes[0].Old != 100 || ok.Changes[0].New != 120 {
		t.Errorf("changes salah: %+v", ok.Changes)
	}
	if got[1].Result != http.StatusForbidden || got[1].Sub != "TAXES" {
		t.Errorf("akses ditolak tidak tercatat benar: %+v", got[1])
	}
}

func TestLogDiffCreateSkips(t *testing.T) {
	ch := LogDiff(nil, bson.M{"b": 2, "a": 1, "created": 1, "password": "x"}, "password")
	if len(ch) != 2 || ch[0].Field != "a" || ch[1].Field != "b" || ch[0].Old != nil {
		t.Errorf("diff create salah: %+v", ch)
	}
}
