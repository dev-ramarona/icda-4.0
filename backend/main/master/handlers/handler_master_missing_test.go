package handlerMaster

import (
	handlerPublic "backend/public/handlers"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// Uji nyata (hanya membaca): MASTER_LIVE=1 go test ./main/master/handlers -run TestLiveMaster -v
func TestLiveMaster(t *testing.T) {
	if os.Getenv("MASTER_LIVE") != "1" {
		t.Skip("set MASTER_LIVE=1")
	}
	_ = godotenv.Load("../../../.env")
	handlerPublic.GetAllenv()
	handlerPublic.ConnectDB()
	gin.SetMode(gin.TestMode)
	get := func(h gin.HandlerFunc, sub, query string) string {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/x?"+query, nil)
		c.Params = gin.Params{{Key: "sub", Value: sub}}
		h(c)
		body := w.Body.String()
		if len(body) > 700 {
			body = body[:700] + "…"
		}
		return w.Result().Status + " " + body
	}
	t.Log("missing blocktime:", get(Missing, "blocktime", ""))
	t.Log("missing flighthour:", get(Missing, "flighthour", ""))
	t.Log("region page 1:", get(Data, "region", "limit=3"))
	t.Log("region blank only:", get(Data, "region", "limit=3&blank=1"))
	t.Log("region eq:", get(Data, "region", "eq_routfl=CGK-DPS"))
}
