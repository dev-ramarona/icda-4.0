package modelMaster

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ============================================================
// Master data = collection appendix lama (apndix_*) di DB icda.
// Struktur dokumen lama TIDAK diubah: field, tipe dan cara
// menyimpan riwayat (hstory) mengikuti sistem ICDA lama.
// ============================================================

// Tipe penyimpanan di MongoDB (harus sama dengan data lama)
const (
	TypeString = "string"
	TypeInt32  = "int32"
	TypeInt64  = "int64"
	TypeDouble = "double"
	TypeDate   = "date" // int32 YYMMDD
)

// Field satu kolom tabel master
type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"` // cara tampil di frontend (text/int/decimal/money/yymmdd/yymmddhhmm)
	Type     string   `json:"type"` // tipe simpan di DB
	IsKey    bool     `json:"is_key"`
	Edit     bool     `json:"edit"`
	Required bool     `json:"required"`
	Max      int      `json:"max,omitempty"` // panjang maksimal teks
	Upper    bool     `json:"upper,omitempty"`
	Options  []string `json:"options,omitempty"`
	Hint     string   `json:"hint,omitempty"`
	// Virtual = hanya ada di form create, tidak disimpan & tidak tampil di tabel
	Virtual bool `json:"virtual,omitempty"`
	// Pattern regex validasi teks (opsional)
	Pattern string `json:"-"`
	// OptionsFrom = isi Options dari nilai distinct field ini di collection
	OptionsFrom bool `json:"-"`
	// NoZero = nomor flight tanpa nol di depan (0940 -> 940), sama dengan psgdtl
	NoZero bool `json:"-"`
}

// Table definisi satu sub menu MASTER
type Table struct {
	Sub         string   `json:"sub"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Collection  string   `json:"-"`
	Fields      []Field  `json:"fields"`
	DateField   string   `json:"date_field,omitempty"` // filter rentang tanggal
	KeyEdit     bool     `json:"key_edit"`             // field key boleh diubah saat update
	ReadOnly    bool     `json:"read_only"`            // tidak ada create/update
	Search      []string `json:"search"`
	Sort        bson.D   `json:"-"`
	// Prmkey membentuk prmkey dari dokumen (nil = collection tanpa prmkey)
	Prmkey func(doc bson.M) string `json:"-"`
	// Derive mengisi field turunan (mis. depart dari route). create = true saat create.
	Derive func(doc bson.M, create bool) `json:"-"`
	// History membentuk isi riwayat dari dokumen lama -> "YYMMDD@<isi>" di hstory
	History func(old bson.M) string `json:"-"`
	Datend  bool                    `json:"-"` // isi datend = hari ini saat create/update
	Updtby  bool                    `json:"-"` // isi updtby = username
	// Upload = boleh upload CSV (butuh permit CREATE dan UPDATE)
	Upload bool `json:"upload"`
	// AfterSave dipanggil setelah satu record dibuat/diubah (mis. Join Flight
	// mengisi flnbjn di data penumpang). old = dokumen sebelum diubah (nil =
	// baru). Return jumlah baris data penumpang yang ikut berubah.
	AfterSave func(ctx context.Context, old, doc bson.M) (int64, error) `json:"-"`
	// Delete = record boleh dihapus (permit UPDATE). OnDelete dijalankan dulu
	// untuk mengembalikan data penumpang; kalau gagal, record tidak dihapus.
	Delete   bool                                                 `json:"delete"`
	OnDelete func(ctx context.Context, doc bson.M) (int64, error) `json:"-"`
	// SyncNote menjelaskan apa yang ikut berubah setelah simpan (tampil di UI)
	SyncNote string `json:"sync_note,omitempty"`
	// Blank = field yang kalau kosong berarti baris perlu dilengkapi (mis.
	// region route baru dari proses). Baris kosong tampil paling atas.
	Blank string `json:"blank,omitempty"`
	// Missing = data yang dicari proses tapi belum ada di tabel ini, dari
	// Pending errors (mis. block time route + plane type).
	Missing *Missing `json:"missing,omitempty"`
}

// Missing: error psglst_logerr (erpart, Pending) yang menunjuk ke tabel ini.
// Keys = field error yang sama dengan field key tabel; Value = field tabel
// yang harus terisi (> 0 / tidak kosong) supaya dianggap sudah lengkap.
type Missing struct {
	Erpart string   `json:"erpart"`
	Keys   []string `json:"keys"`
	Value  string   `json:"-"`
}

// Tabel untuk frontend + hak akses user
type TableMeta struct {
	Table
	CanCreate bool `json:"can_create"`
	CanUpdate bool `json:"can_update"`
	// Boleh download CSV (permit PMT:MASTER:<SUB>:DATA:DOWNLOAD)
	CanDownload bool `json:"can_download"`
	// Boleh upload CSV: tabel Upload + permit CREATE dan UPDATE
	CanUpload bool `json:"can_upload"`
	// Boleh hapus: tabel Delete + permit UPDATE
	CanDelete bool `json:"can_delete"`
}

// Body create/update dari frontend: nilai mentah berupa teks
type Body struct {
	ID     string            `json:"id"`
	Values map[string]string `json:"values"`
}
