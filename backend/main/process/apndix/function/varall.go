package fncApndix

import (
	"os"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Konfigurasi proses (diisi Setup dari main.go). Nama variabel dipertahankan
// dari kode lama supaya logika yang di-port tidak perlu diubah.
var Client *mongo.Client
var Dbases, Pcckey, Usrnme, Psswrd, Sbrurl string

// Sbrtmo = timeout satu request Sabre
var Sbrtmo = 60 * time.Second

// Airlns = airline yang diproses saat body tidak mengisi airlfl
var Airlns = []string{"JT"}

// Mxsssn = batas atas jumlah session Sabre (worker) per airline
var Mxsssn = 5

// Mxdays = tanggal terbang paling lama yang bisa diproses (H-Mxdays).
// Data passenger list Sabre sudah tidak tersedia setelah itu.
const Mxdays = 4

// Grpair = airline grup (dipakai untuk PNR interline)
var Grpair = []string{"JT", "ID", "IW", "IU", "OD", "SL"}

// Setup mengisi konfigurasi dari env dan memakai koneksi Mongo yang sama
// dengan web utama.
func Setup(client *mongo.Client, dbname string) {
	Client = client
	Dbases = dbname
	Pcckey = os.Getenv("SABRE_PCC")
	Usrnme = os.Getenv("SABRE_USERNAME")
	Psswrd = os.Getenv("SABRE_PASSWORD")
	Sbrurl = os.Getenv("SABRE_URL")
	if Sbrurl == "" {
		Sbrurl = "https://webservices.platform.sabre.com"
	}
	if v, err := strconv.Atoi(os.Getenv("SABRE_TIMEOUT_SEC")); err == nil && v > 0 {
		Sbrtmo = time.Duration(v) * time.Second
	}
	if v, err := strconv.Atoi(os.Getenv("PSGLST_MAX_SESSION")); err == nil && v > 0 {
		Mxsssn = v
	}
	if v := strings.TrimSpace(os.Getenv("PSGLST_AIRLINES")); v != "" {
		Airlns = []string{}
		for _, a := range strings.Split(v, ",") {
			if a = strings.ToUpper(strings.TrimSpace(a)); a != "" {
				Airlns = append(Airlns, a)
			}
		}
	}
}

// SabreReady true kalau kredensial Sabre sudah diisi
func SabreReady() bool {
	return Pcckey != "" && Usrnme != "" && Psswrd != ""
}
