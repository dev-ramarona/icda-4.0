package handlerFlight

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestWeekMonthStart(t *testing.T) {
	d := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC) // Rabu
	if got := weekStart(d); got.Format("060102") != "261214" {
		t.Errorf("weekStart = %s", got.Format("060102"))
	}
	if got := weekStart(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)); got.Format("060102") != "261214" {
		t.Errorf("weekStart(Sunday) = %s", got.Format("060102"))
	}
	if got := monthStart(d); got.Format("060102") != "261201" {
		t.Errorf("monthStart = %s", got.Format("060102"))
	}
}

// Uji nyata (hanya membaca): TREND_LIVE=1 go test ./main/flight_data/handlers -run TestLiveTrend -v
func TestLiveTrend(t *testing.T) {
	if os.Getenv("TREND_LIVE") != "1" {
		t.Skip("set TREND_LIVE=1")
	}
	_ = godotenv.Load("../../../.env")
	handlerPublic.GetAllenv()
	handlerPublic.ConnectDB()
	gin.SetMode(gin.TestMode)
	var role bson.M
	if err := handlerPublic.Client.Database(handlerPublic.MongoDBName).Collection("user_role").
		FindOne(context.Background(), bson.M{}).Decode(&role); err != nil {
		t.Fatal(err)
	}
	t.Logf("role %v filters %v", role["key"], role["filters"])
	get := func(h gin.HandlerFunc, query string) map[string]any {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/x?"+query, nil)
		c.Set("claims", &modelUser.UserJWT{Role: role["key"].(string)})
		h(c)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	o := get(RevenueOptions, "")
	t.Logf("options min=%v max=%v ready=%v", o["min"], o["max"], o["ready"])
	ins := get(RevenueInsight, "")
	t.Logf("insight date=%v joined=%v baseline_days=%v", ins["date"], ins["date_joined"], ins["baseline_days"])
	if h, ok := ins["history"].([]any); ok {
		for _, x := range h {
			m := x.(map[string]any)
			t.Logf("  hist %v flights=%v joined=%v", m["key"], m["flights"], m["joined"])
		}
	}
	for _, q := range []string{"period=week", "period=month"} {
		r := get(RevenueTrend, q)
		b, _ := r["buckets"].([]any)
		t.Logf("revenue %s: %d buckets", q, len(b))
		for _, x := range b {
			m := x.(map[string]any)
			t.Logf("  %v %v-%v days=%v ready=%v partial=%v flights=%v", m["key"], m["from"], m["to"], m["days"], m["ready"], m["partial"], m["flights"])
		}
	}
	r := get(CargoTrend, "period=month")
	b, _ := r["buckets"].([]any)
	t.Logf("cargo month: %d buckets err=%v", len(b), r["error"])
}
