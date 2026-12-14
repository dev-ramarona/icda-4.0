package modelUser

import "github.com/golang-jwt/jwt/v5"

// ============================================================
// Skema user format icda_7:
//   user_account, user_role, user_permit, user_format, user_menu
// Semua koleksi memakai field `key` sebagai identitas. Key selalu
// 5 segmen dipisah ":" (huruf besar, angka, "-" untuk gabungan):
//   permit : PMT:<MENU>:<SUB>:<MODULE>:<ACTION>
//   format : FMT:<MENU>:<SUB>:<MODULE>:<NAMA>
//   role   : RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>
// "SUPER" di dalam daftar permits/formats role = semua (bukan key).
// Urutan field seragam: key, title, description, <segmen>, <isi>,
// status, created, updated.
// ============================================================

// Status akun:
//
//	active   : normal
//	passive  : wajib ganti password saat login, lalu menjadi active
//	inactive : tidak bisa login
const (
	StatusActive   = "active"
	StatusPassive  = "passive"
	StatusInactive = "inactive"
)

// User accounts
type UserAccounts struct {
	Username     string `bson:"username,omitempty" json:"username,omitempty"`
	HashPassword string `bson:"password,omitempty" json:"password,omitempty"` // bcrypt, jangan plain text
	Email        string `bson:"email,omitempty" json:"email,omitempty"`
	NameFull     string `bson:"namefull,omitempty" json:"namefull,omitempty"`
	Role         string `bson:"role,omitempty" json:"role,omitempty"` // referensi ke UserRoles.Key
	Status       string `bson:"status,omitempty" json:"status,omitempty"`
	Created      int64  `bson:"created,omitempty" json:"created,omitempty"`
	Updated      int64  `bson:"updated,omitempty" json:"updated,omitempty"`
}

// User role. Permits/Formats berisi key, "SUPER" = semua.
// Filters kosong = tanpa batasan data.
type UserRoles struct {
	Key         string            `bson:"key" json:"key"`
	Title       string            `bson:"title" json:"title"`
	Description string            `bson:"description" json:"description"`
	Permits     []string          `bson:"permits" json:"permits"`
	Formats     []string          `bson:"formats" json:"formats"`
	Filters     []UserRolesFilter `bson:"filters" json:"filters"`
	Status      string            `bson:"status,omitempty" json:"status,omitempty"`
	Created     int64             `bson:"created,omitempty" json:"created,omitempty"`
	Updated     int64             `bson:"updated,omitempty" json:"updated,omitempty"`
}
type UserRolesFilter struct {
	Field    string   `bson:"field" json:"field"`
	Operator string   `bson:"operator" json:"operator"`
	Value    []string `bson:"value,omitempty" json:"value,omitempty"`
}

// User format: daftar kolom per menu/sub/module.
// Key = FMT:<MENU>:<SUB>:<MODULE>:<NAMA>
type UserFormats struct {
	Key         string   `bson:"key,omitempty" json:"key,omitempty"`
	Title       string   `bson:"title,omitempty" json:"title,omitempty"`
	Description string   `bson:"description,omitempty" json:"description,omitempty"`
	Menu        string   `bson:"menu,omitempty" json:"menu,omitempty"`
	Sub         string   `bson:"sub,omitempty" json:"sub,omitempty"`
	Module      string   `bson:"module,omitempty" json:"module,omitempty"`
	Fields      []string `bson:"fields,omitempty" json:"fields,omitempty"`
	// Opsional: batasi baris data (mis. hanya infant), operator in/out/regex
	Filters []UserRolesFilter `bson:"filters,omitempty" json:"filters,omitempty"`
	Status  string            `bson:"status,omitempty" json:"status,omitempty"`
	Created int64             `bson:"created,omitempty" json:"created,omitempty"`
	Updated int64             `bson:"updated,omitempty" json:"updated,omitempty"`
}

// User menu (pengganti user_screen)
type UserMenus struct {
	Key         string        `bson:"key" json:"key"`
	Title       string        `bson:"title" json:"title"`
	Detail      string        `bson:"detail" json:"detail"`
	Description string        `bson:"description" json:"description"`
	Path        string        `bson:"path" json:"path"`
	Icon        string        `bson:"icon" json:"icon"`
	Sequence    int32         `bson:"sequence" json:"sequence"`
	Sub         []UserMenuSub `bson:"sub,omitempty" json:"sub,omitempty"`
	Status      string        `bson:"status,omitempty" json:"status,omitempty"`
	Created     int64         `bson:"created,omitempty" json:"created,omitempty"`
	Updated     int64         `bson:"updated,omitempty" json:"updated,omitempty"`
}
type UserMenuSub struct {
	Key         string `bson:"key" json:"key"`
	Title       string `bson:"title" json:"title"`
	Description string `bson:"description" json:"description"`
}

// Menu ringkas yang disimpan di JWT: hanya key sub yang boleh diakses,
// tanpa deskripsi sub, supaya cookie token tetap kecil.
type UserMenuClaim struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Detail      string   `json:"detail"`
	Description string   `json:"description"`
	Path        string   `json:"path"`
	Icon        string   `json:"icon"`
	Subs        []string `json:"subs"`
}

// User permit. Key = PMT:<MENU>:<SUB>:<MODULE>:<ACTION>.
// Method (GET/POST/...) dan endpoint (path route backend) hanya
// keterangan, tidak masuk key.
type UserPermits struct {
	Key         string `bson:"key,omitempty" json:"key,omitempty"`
	Title       string `bson:"title,omitempty" json:"title,omitempty"`
	Description string `bson:"description,omitempty" json:"description,omitempty"`
	Menu        string `bson:"menu,omitempty" json:"menu,omitempty"`
	Sub         string `bson:"sub,omitempty" json:"sub,omitempty"`
	Module      string `bson:"module,omitempty" json:"module,omitempty"`
	Action      string `bson:"action,omitempty" json:"action,omitempty"`
	Method      string `bson:"method,omitempty" json:"method,omitempty"`
	Endpoint    string `bson:"endpoint,omitempty" json:"endpoint,omitempty"`
	Status      string `bson:"status,omitempty" json:"status,omitempty"`
	Created     int64  `bson:"created,omitempty" json:"created,omitempty"`
	Updated     int64  `bson:"updated,omitempty" json:"updated,omitempty"`
}

// PermitKey membentuk key permit dari segmennya
func PermitKey(menu, sub, module, action string) string {
	return "PMT:" + menu + ":" + sub + ":" + module + ":" + action
}

// User to frontend
type UserLogin struct {
	Username string `bson:"username" json:"username"`
	Password string `bson:"password" json:"password"`
}
type UserToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}
type UserRefresh struct {
	RefreshToken string `bson:"refresh_token" json:"refresh_token"`
}

// Ganti password oleh user sendiri
type UserPassword struct {
	PasswordOld string `json:"password_old"`
	PasswordNew string `json:"password_new"`
}

// UserJWT: FormatKey, PermitKey dan Menus TIDAK ditulis langsung ke token,
// melainkan dikompres ke Pack (lihat utilUser.GenerateJWTAccess). Tanpa itu
// token role besar >4 KB: ditolak browser (batas cookie) dan load balancer
// (batas header). ParseToken mengisi kembali ketiga field ini dari Pack.
// MustChange: token akun passive, hanya boleh dipakai untuk ganti password.
type UserJWT struct {
	Username   string          `json:"username"`
	NameFull   string          `json:"namefull"`
	FormatKey  []string        `json:"formatkey,omitempty"`
	PermitKey  []string        `json:"permitkey,omitempty"`
	Menus      []UserMenuClaim `json:"menus,omitempty"`
	Pack       string          `json:"pack,omitempty"`
	Role       string          `json:"role"`
	MustChange bool            `json:"mustchange,omitempty"`
	jwt.RegisteredClaims
}

// UserJWTPack isi Pack sebelum dikompres
type UserJWTPack struct {
	FormatKey []string        `json:"formatkey"`
	PermitKey []string        `json:"permitkey"`
	Menus     []UserMenuClaim `json:"menus"`
}
type UserCaps struct {
	Role    string            `bson:"role" json:"role"`
	Title   string            `bson:"title" json:"title"`
	Permits []UserPermits     `bson:"permits" json:"permits"`
	Formats []UserFormats     `bson:"formats" json:"formats"`
	Filters []UserRolesFilter `bson:"filters" json:"filters"`
}

// User log (koleksi user_log): satu dokumen per aksi user. Disimpan
// selamanya. Time = YYYYMMDDHHmmss (waktu server).
//
//	action: LOGIN, LOGIN_FAILED, PASSWORD, VIEW, DOWNLOAD, CREATE, UPDATE
type UserLog struct {
	Time       int64             `bson:"time" json:"time"`
	Username   string            `bson:"username" json:"username"`
	Role       string            `bson:"role,omitempty" json:"role,omitempty"`
	Action     string            `bson:"action" json:"action"`
	Menu       string            `bson:"menu,omitempty" json:"menu,omitempty"`
	Sub        string            `bson:"sub,omitempty" json:"sub,omitempty"`
	Module     string            `bson:"module,omitempty" json:"module,omitempty"`
	Method     string            `bson:"method" json:"method"`
	Path       string            `bson:"path" json:"path"`
	Params     map[string]string `bson:"params,omitempty" json:"params,omitempty"`
	Target     string            `bson:"target,omitempty" json:"target,omitempty"`
	Changes    []UserLogChange   `bson:"changes,omitempty" json:"changes,omitempty"`
	Result     int               `bson:"result" json:"result"`
	IP         string            `bson:"ip,omitempty" json:"ip,omitempty"`
	DurationMs int64             `bson:"duration_ms" json:"duration_ms"`
}

// Perubahan satu field saat CREATE (old kosong) / UPDATE
type UserLogChange struct {
	Field string `bson:"field" json:"field"`
	Old   any    `bson:"old,omitempty" json:"old,omitempty"`
	New   any    `bson:"new,omitempty" json:"new,omitempty"`
}

// Aksi log yang valid
var LogActions = []string{"LOGIN", "LOGIN_FAILED", "PASSWORD", "VIEW", "DOWNLOAD", "CREATE", "UPDATE", "DELETE"}
