package modelMaster

import "go.mongodb.org/mongo-driver/v2/bson"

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
}

// Tabel untuk frontend + hak akses user
type TableMeta struct {
	Table
	CanCreate bool `json:"can_create"`
	CanUpdate bool `json:"can_update"`
	// Boleh download CSV (permit PMT_MASTER_GET_<SUB>_DATA_DOWNLOAD)
	CanDownload bool `json:"can_download"`
}

// Body create/update dari frontend: nilai mentah berupa teks
type Body struct {
	ID     string            `json:"id"`
	Values map[string]string `json:"values"`
}
