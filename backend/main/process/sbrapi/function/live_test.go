package fncSbrapi

import (
	fncApndix "backend/main/process/apndix/function"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

// Uji koneksi ke Sabre sungguhan. Hanya jalan dengan SABRE_LIVE=1:
//
//	SABRE_LIVE=1 go test ./main/process/sbrapi/function -run TestLiveSession -v
func TestLiveSession(t *testing.T) {
	if os.Getenv("SABRE_LIVE") != "1" {
		t.Skip("set SABRE_LIVE=1 untuk uji ke Sabre")
	}
	_ = godotenv.Load("../../../../.env")
	fncApndix.Setup(nil, "")
	if !fncApndix.SabreReady() {
		t.Fatal("kredensial Sabre belum diisi")
	}
	ssn, err := FncSbrapiCrtssnMainob("JT")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	t.Logf("login OK, token %d karakter", len(ssn.Bsttkn))
	if err := FncSbrapiClsssnMainob(ssn); err != nil {
		t.Fatalf("logout: %v", err)
	}
	t.Log("logout OK")
}
