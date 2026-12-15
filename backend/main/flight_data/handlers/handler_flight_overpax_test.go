package handlerFlight

import (
	handlerPublic "backend/public/handlers"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCabinSeats(t *testing.T) {
	for in, want := range map[string][2]int{"12/144": {12, 144}, "215": {0, 215}, "": {0, 0}, " 8 / 172 ": {8, 172}} {
		c, y := cabinSeats(in)
		if c != want[0] || y != want[1] {
			t.Errorf("cabinSeats(%q) = %d/%d, want %v", in, c, y, want)
		}
	}
}

// Uji nyata (hanya membaca): MANIFEST_LIVE=1 go test ./main/flight_data/handlers -run TestLiveOverpax -v
func TestLiveOverpax(t *testing.T) {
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
	rows, err := overpaxRows(bson.M{"datefl": day})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d rows", len(rows))
	noSeat, over, joined := 0, 0, 0
	for i, r := range rows {
		if i < 3 {
			b, _ := json.Marshal(r)
			t.Logf("%s", b)
		}
		seats := r["cabin_seats"].(int)
		if seats == 0 {
			noSeat++
		} else if r["cbinvc"] == "Y" && r["ckinnb_max"].(int64) > int64(seats) {
			if over < 3 {
				b, _ := json.Marshal(r)
				t.Logf("check-in above seats: %s", b)
			}
			over++
		}
		if f, _ := r["flnbfl"].(string); strings.Contains(f, "(+") {
			if joined == 0 {
				b, _ := json.Marshal(r)
				t.Logf("join: %s", b)
			}
			joined++
		}
	}
	t.Logf("rows without seat config: %d, Y check-in above seats: %d, join rows: %d", noSeat, over, joined)
}
