package mdlMnfsmr

import "go.mongodb.org/mongo-driver/v2/bson"

// mnfest_mnfchk: pemeriksaan satu kupon kasus manifest. Satu dokumen per
// tab + flight (prmkey summary) + kupon (cpnkey). Kasus tanpa dokumen =
// Not clear dan belum diisi admin.
//
// Alur (tab Surcharge, kasus Suspect):
//  1. Admin mengisi BAGTAG, SIGN, STAFF NAME, COMMENT, REGION, SENT EMAIL.
//     STATION = 3 huruf pertama SIGN; sejak itu station bisa melihat kasus.
//  2. Station mengisi SETTLEMENT + upload bukti -> status P (Proses).
//  3. Admin menetapkan C (Clear) atau mengembalikan ke NC dengan alasan.
//
// Kasus yang sudah tidak ada di summary (data diproses ulang) diabaikan
// saat dihitung, dokumennya tetap disimpan.

const (
	CheckClear    = "C"  // Clear: sudah diputuskan admin, beres
	CheckProcess  = "P"  // Proses: station sudah mengirim settlement + bukti
	CheckNotClear = "NC" // Not clear: belum dijawab / dikembalikan admin
)

// File bukti di GridFS (bucket mnfest_mnffle). Satu file boleh dipakai
// beberapa kupon di flight yang sama.
type MdlMnfchkFileref struct {
	Fileid bson.ObjectID `json:"fileid" bson:"fileid"`
	Filnme string        `json:"filnme" bson:"filnme"`
	Filsze int64         `json:"filsze" bson:"filsze"`
	Filtyp string        `json:"filtyp" bson:"filtyp"` // jpg | png | pdf | txt | eml | msg
	Updtby string        `json:"updtby" bson:"updtby"`
	Updtme int64         `json:"updtme" bson:"updtme"`
}

// Riwayat perubahan (terbaru di akhir, maksimal 50)
type MdlMnfchkHistry struct {
	Statck string `json:"statck" bson:"statck"`
	Actnck string `json:"actnck" bson:"actnck"` // EDIT | UPLOAD | SUBMIT | FILE
	Noteck string `json:"noteck,omitempty" bson:"noteck,omitempty"`
	Updtby string `json:"updtby" bson:"updtby"`
	Updtme int64  `json:"updtme" bson:"updtme"` // YYMMDDhhmm
}

type MdlMnfchkDtbase struct {
	Tabnme string `json:"tabnme" bson:"tabnme"` // tab manifest, mis. SURCHARGE
	Prmkey string `json:"prmkey" bson:"prmkey"` // flight (prmkey mnfest_mnfsmr)
	Cpnkey string `json:"cpnkey" bson:"cpnkey"` // kupon (MdlMnfsmrSuspct.Cpnkey)
	Tktnvc string `json:"tktnvc,omitempty" bson:"tktnvc,omitempty"`
	Cpnbvc int32  `json:"cpnbvc,omitempty" bson:"cpnbvc,omitempty"`
	Pnrcde string `json:"pnrcde,omitempty" bson:"pnrcde,omitempty"`
	Datefl int32  `json:"datefl" bson:"datefl"`
	Airlfl string `json:"airlfl" bson:"airlfl"`
	Flnbfl string `json:"flnbfl" bson:"flnbfl"`
	Depart string `json:"depart" bson:"depart"`

	// Diisi admin
	Bagtag string `json:"bagtag,omitempty" bson:"bagtag,omitempty"`
	Signck string `json:"signck,omitempty" bson:"signck,omitempty"` // SIGN agent
	Stfnme string `json:"stfnme,omitempty" bson:"stfnme,omitempty"` // STAFF NAME
	Coment string `json:"coment,omitempty" bson:"coment,omitempty"`
	Region string `json:"region,omitempty" bson:"region,omitempty"`
	Sentml int32  `json:"sentml,omitempty" bson:"sentml,omitempty"` // SENT EMAIL (YYMMDD)
	Stncde string `json:"stncde,omitempty" bson:"stncde,omitempty"` // STATION = 3 huruf SIGN

	Statck string `json:"statck" bson:"statck"`                     // NC | P | C
	Noteck string `json:"noteck,omitempty" bson:"noteck,omitempty"` // catatan admin (alasan NC)

	// Diisi station
	Settle  string             `json:"settle,omitempty" bson:"settle,omitempty"` // SETTLEMENT
	Filelst []MdlMnfchkFileref `json:"filelst,omitempty" bson:"filelst,omitempty"`
	Sbmtby  string             `json:"sbmtby,omitempty" bson:"sbmtby,omitempty"`
	Sbmtme  int64              `json:"sbmtme,omitempty" bson:"sbmtme,omitempty"`

	Updtby string `json:"updtby" bson:"updtby"`
	Updtme int64  `json:"updtme" bson:"updtme"`

	Histck []MdlMnfchkHistry `json:"histck,omitempty" bson:"histck,omitempty"`
}
