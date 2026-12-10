package handlerFlight

// Uji nyata ke DB (backend/.env). Hanya jalan dengan MANIFEST_LIVE=1:
//   MANIFEST_LIVE=1 go test ./main/flight_data/handlers -run TestLiveManifest -v
// Opsional MANIFEST_DATE=YYMMDD (default 261208). Hanya membaca data.

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestLiveManifest(t *testing.T) {
	if os.Getenv("MANIFEST_LIVE") != "1" {
		t.Skip("set MANIFEST_LIVE=1")
	}
	_ = godotenv.Load("../../../.env")
	handlerPublic.GetAllenv()
	handlerPublic.ConnectDB()
	day := int32(261208)
	if v, err := strconv.Atoi(os.Getenv("MANIFEST_DATE")); err == nil {
		day = int32(v)
	}
	for _, tab := range manifestTabs {
		if tab.Key == "OVERVIEW" {
			continue
		}
		s := mfScope{tab: tab, format: modelUser.UserFormats{}, pre: bson.M{"airlfl": bson.M{"$in": bson.A{"JT"}}},
			from: day, to: day, fromT: dayOf(day), toT: dayOf(day)}
		res, err := manifestBuild(s, 5)
		if err != nil {
			t.Fatalf("%s: %v", tab.Key, err)
		}
		kpis := map[string]float64{}
		for _, k := range res.Kpis {
			kpis[k.Key] = k.Value
		}
		t.Logf("%-10s kpi=%v cases=%d flagged=%d updated=%d missing=%v", tab.Key, kpis, res.Cases.Total, res.Cases.Flagged, res.Updated, res.Missing)
		if len(res.Cases.Rows) == 0 {
			continue
		}
		first := res.Cases.Rows[0]
		b, _ := json.Marshal(first)
		t.Logf("           first row %s", b)
		fl, err := manifestFlight(s, first["key"].(string))
		if err != nil {
			t.Fatalf("%s flight: %v", tab.Key, err)
		}
		t.Logf("           drill %q: %s", fl.Title, fl.Note)
		if len(fl.Rows) > 0 {
			b, _ := json.Marshal(fl.Rows[0])
			t.Logf("           drill row %s", b)
		}
		// Jumlah baris drill-down harus sesuai angka summary flight itu
		want := map[string]string{"INFANT": "infants", "WCHR": "wchr", "IR": "ir", "PAPER": "paper",
			"DATACHECK": "notclear", "JEDDAH": "pax", "SURCHARGE": "over"}
		if k, ok := want[tab.Key]; ok {
			if n := toFloat(first[k]); int(n) != fl.Total {
				t.Errorf("%s: summary %v, drill-down %d", tab.Key, n, fl.Total)
			}
		}
	}
	// Filter role pada field yang tidak ada di summary harus ditolak
	s := mfScope{tab: manifestTabs[2], pre: bson.M{"totnta": bson.M{"$gt": 0}}, from: day, to: day, fromT: dayOf(day), toT: dayOf(day)}
	if _, err := manifestBuild(s, 5); err == nil {
		t.Errorf("filter totnta harus ditolak")
	}
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case float64:
		return x
	case int:
		return float64(x)
	}
	return -1
}
