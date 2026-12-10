package fncPsglst

import (
	fncApndix "backend/main/process/apndix/function"
	fncSbrapi "backend/main/process/sbrapi/function"
	mdlSbrapi "backend/main/process/sbrapi/model"
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Uji 1 flight ke Sabre + DB sungguhan (menulis ke DB di backend/.env).
//
//	SABRE_LIVE=1 [PSGLST_DEPART=CGK] [PSGLST_FLNB=..|PSGLST_ALL=1] go test ./main/process/psglst/function -run TestLiveOneFlight -v
func TestLiveOneFlight(t *testing.T) {
	if os.Getenv("SABRE_LIVE") != "1" {
		t.Skip("set SABRE_LIVE=1")
	}
	_ = godotenv.Load("../../../../.env")
	client, err := mongo.Connect(options.Client().ApplyURI(os.Getenv("MONGO_DOMAIN")))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	fncApndix.Setup(client, os.Getenv("MONGO_DB_NAME"))

	depart := os.Getenv("PSGLST_DEPART")
	if depart == "" {
		depart = "CGK"
	}
	y, _ := strconv.Atoi(time.Now().AddDate(0, 0, -1).Format("060102"))
	flnb := os.Getenv("PSGLST_FLNB")
	if flnb == "" && os.Getenv("PSGLST_ALL") != "1" {
		ssn, err := fncSbrapi.FncSbrapiCrtssnMainob("JT")
		if err != nil {
			t.Fatal(err)
		}
		fl, err := fncSbrapi.FncSbrapiFllistMainob(ssn, mdlSbrapi.MdlSbrapiMsghdrApndix{Datefl: int32(y), Airlfl: "JT", Depart: depart})
		fncSbrapi.FncSbrapiClsssnMultpl([]mdlSbrapi.MdlSbrapiMsghdrParams{ssn})
		if err != nil || len(fl) == 0 {
			t.Fatalf("flight list kosong: %v", err)
		}
		t.Logf("%d flight JT dari %s, pakai %s %s", len(fl), depart, fl[0].Flnbfl, fl[0].Routfl)
		flnb = fl[0].Flnbfl
	}
	if _, err := Start(RunParams{Datefl: int32(y), Airlfl: "JT", Depart: depart, Flnbfl: flnb, Worker: 0}); err != nil {
		t.Fatal(err)
	}
	for Status().Running {
		time.Sleep(2 * time.Second)
	}
	s := Status()
	t.Logf("hasil: %+v", s)
	if s.Result == "Error" {
		t.Fatal(s.Errmsg)
	}
}
