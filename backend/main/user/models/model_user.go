package modelUser

import "github.com/golang-jwt/jwt/v5"

// ============================================================
// Skema user format icda_7:
//   user_account, user_role, user_permit, user_format, user_menu
// Semua koleksi memakai field `key` sebagai identitas.
// ============================================================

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

// User format: daftar kolom per menu/sub/module
type UserFormats struct {
	Key    string   `bson:"key,omitempty" json:"key,omitempty"`
	Title  string   `bson:"title,omitempty" json:"title,omitempty"`
	Menu   string   `bson:"menu,omitempty" json:"menu,omitempty"`
	Sub    string   `bson:"sub,omitempty" json:"sub,omitempty"`
	Module string   `bson:"module,omitempty" json:"module,omitempty"`
	Fields []string `bson:"fields,omitempty" json:"fields,omitempty"`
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

// User permit. Key = PMT_<MENU>_<METHOD>_<SUB>_<MODULE>_<ACTION>
type UserPermits struct {
	Key      string `bson:"key,omitempty" json:"key,omitempty"`
	Title    string `bson:"title,omitempty" json:"title,omitempty"`
	Menu     string `bson:"menu,omitempty" json:"menu,omitempty"`
	Method   string `bson:"method,omitempty" json:"method,omitempty"`
	Sub      string `bson:"sub,omitempty" json:"sub,omitempty"`
	Module   string `bson:"module,omitempty" json:"module,omitempty"`
	Action   string `bson:"action,omitempty" json:"action,omitempty"`
	Endpoint string `bson:"endpoint,omitempty" json:"endpoint,omitempty"`
	Status   string `bson:"status,omitempty" json:"status,omitempty"`
	Created  int64  `bson:"created,omitempty" json:"created,omitempty"`
	Updated  int64  `bson:"updated,omitempty" json:"updated,omitempty"`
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
type UserJWT struct {
	Username  string          `json:"username"`
	NameFull  string          `json:"namefull"`
	FormatKey []string        `json:"formatkey"`
	PermitKey []string        `json:"permitkey"`
	Menus     []UserMenuClaim `json:"menus"`
	Role      string          `json:"role"`
	jwt.RegisteredClaims
}
type UserCaps struct {
	Role    string            `bson:"role" json:"role"`
	Title   string            `bson:"title" json:"title"`
	Permits []UserPermits     `bson:"permits" json:"permits"`
	Formats []UserFormats     `bson:"formats" json:"formats"`
	Filters []UserRolesFilter `bson:"filters" json:"filters"`
}
