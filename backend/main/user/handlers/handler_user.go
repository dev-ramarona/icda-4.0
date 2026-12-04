package handlerUser

import (
	mdlUsrconf "backend/main/user/models"
	utlUsrconf "backend/main/user/utils"
	handler "backend/public/handlers"
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

const accessTokenTTL = 15 * time.Minute
const refreshTokenTTL = 7 * 24 * time.Hour

// Cost bcrypt untuk hash baru. Hash lama (cost 10 dari sistem lama)
// di-upgrade otomatis saat user berhasil login.
const passwordCost = 12

// Status yang valid untuk semua koleksi user
var validStatus = []string{"active", "passive", "inactive"}

// Method HTTP yang boleh dipakai di permit
var validMethod = []string{"GET", "POST", "PATCH", "PUT", "DELETE"}

// Segmen menu/sub/module/action: huruf besar & angka saja
var segmentRe = regexp.MustCompile(`^[A-Z0-9]+$`)

// Segmen bebas di key role & nama format: boleh gabungan dengan "-"
// (mis. REVENUE-MANIFEST, FAREBASE-TAXES)
var nameRe = regexp.MustCompile(`^[A-Z0-9]+(-[A-Z0-9]+)*$`)

// Key role selalu 5 segmen: RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>
var roleKeyRe = regexp.MustCompile(`^RLE(:[A-Z0-9]+(-[A-Z0-9]+)*){4}$`)

// Endpoint permit = path route backend (boleh :param)
var endpointRe = regexp.MustCompile(`^/icda/v1/[a-z0-9/_:-]+$`)

// Panjang password baru (bcrypt maksimal 72 byte)
const passwordMin, passwordMax = 8, 72

// Hanya data yang tidak inactive yang dipakai untuk hak akses
var notInactive = bson.M{"$ne": "inactive"}

// Dummy hash dibuat sekali saja (bcrypt mahal), dipakai untuk menyamakan
// waktu respon ketika username tidak ditemukan (mitigasi user enumeration)
var dummyHash = sync.OnceValue(func() []byte {
	hash, _ := bcrypt.GenerateFromPassword([]byte("dummy-password"), passwordCost)
	return hash
})

// Waktu sekarang dalam format yyyymmddhhmm
func nowInt() int64 {
	intTime, _ := strconv.ParseInt(time.Now().Format("200601021504"), 10, 64)
	return intTime
}

// Ambil page & limit dari query dengan batas aman
func pageLimit(c *gin.Context) (int, int) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}
	return page, min(limit, 100)
}

// notFoundOK: data kosong bukan error untuk daftar referensi
func notFoundOK(err error) error {
	if errors.Is(err, handler.ErrNotFound) {
		return nil
	}
	return err
}

// roleAccess menghitung hak akses efektif sebuah role:
//   - permits: key permit yang ada & aktif ("SUPER" dibiarkan apa adanya)
//   - formats: key format yang ada & aktif
//   - menus  : menu (dan sub) yang punya minimal satu permit
func roleAccess(role mdlUsrconf.UserRoles) (permits, formats []string, menus []mdlUsrconf.UserMenuClaim, err error) {
	super := slices.Contains(role.Permits, "SUPER")

	// Permit -> menu/sub yang boleh dibuka
	allowed := map[string][]string{}
	if super {
		permits = []string{"SUPER"}
	} else {
		rows, errPermit := GetPermits(bson.M{"key": bson.M{"$in": role.Permits}, "status": notInactive}, nil, 0, 0)
		if errPermit = notFoundOK(errPermit); errPermit != nil {
			return nil, nil, nil, errPermit
		}
		permits = []string{}
		for _, p := range rows.Data {
			permits = append(permits, p.Key)
			if !slices.Contains(allowed[p.Menu], p.Sub) {
				allowed[p.Menu] = append(allowed[p.Menu], p.Sub)
			}
		}
	}

	// Format
	if slices.Contains(role.Formats, "SUPER") {
		formats = []string{"SUPER"}
	} else {
		formats, err = GetKeyFormats(bson.M{"key": bson.M{"$in": role.Formats}, "status": notInactive})
		if err = notFoundOK(err); err != nil {
			return nil, nil, nil, err
		}
	}

	// Menu urut sesuai sequence
	rows, err := GetMenus(bson.M{"status": notInactive}, bson.D{{Key: "sequence", Value: 1}}, 0, 0)
	if err = notFoundOK(err); err != nil {
		return nil, nil, nil, err
	}
	menus = []mdlUsrconf.UserMenuClaim{}
	for _, m := range rows.Data {
		subs, has := allowed[m.Key]
		if !super && !has {
			continue
		}
		claim := mdlUsrconf.UserMenuClaim{Key: m.Key, Title: m.Title, Detail: m.Detail,
			Description: m.Description, Path: m.Path, Icon: m.Icon, Subs: []string{}}
		for _, s := range m.Sub {
			if super || slices.Contains(subs, s.Key) {
				claim.Subs = append(claim.Subs, s.Key)
			}
		}
		menus = append(menus, claim)
	}
	return permits, formats, menus, nil
}

// Buat token access & refresh untuk user, dipakai login dan refresh
func issueTokens(c *gin.Context, user mdlUsrconf.UserAccounts) {

	// Akun passive: token khusus ganti password, tanpa hak akses
	if user.Status == mdlUsrconf.StatusPassive {
		accessToken, err := utlUsrconf.GenerateJWTPassword(user, accessTokenTTL, handler.JWTaccess)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat token"})
			return
		}
		refreshToken, err := utlUsrconf.GenerateJWTRefresh(user, refreshTokenTTL, handler.JWTrefresh)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat token"})
			return
		}
		c.JSON(http.StatusOK, mdlUsrconf.UserToken{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    int(accessTokenTTL.Seconds()),
		})
		return
	}

	// Get spesific database role
	roles, err := GetRoles(bson.M{"key": user.Role}, nil, 1, 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return
	}
	role := roles.Data[0]
	if role.Status == "inactive" {
		c.JSON(http.StatusForbidden, gin.H{"error": "role tidak aktif"})
		return
	}

	// Hak akses efektif
	permits, formats, menus, err := roleAccess(role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "access not available"})
		return
	}
	role.Permits = permits
	role.Formats = formats

	// Generate Access Token
	accessToken, err := utlUsrconf.GenerateJWTAccess(user, role, menus, accessTokenTTL, handler.JWTaccess)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat token"})
		return
	}

	// Generate Refresh Token
	refreshToken, err := utlUsrconf.GenerateJWTRefresh(user, refreshTokenTTL, handler.JWTrefresh)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat token"})
		return
	}

	// Return final token
	c.JSON(http.StatusOK, mdlUsrconf.UserToken{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(accessTokenTTL.Seconds()),
	})
}

// Login
func Login(c *gin.Context) {
	start := time.Now()
	var input mdlUsrconf.UserLogin
	if err := c.ShouldBindJSON(&input); err != nil || input.Username == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input tidak valid"})
		return
	}

	// Get Accounts
	findAccount := bson.M{"username": input.Username, "status": bson.M{"$in": []string{"active", "passive"}}}
	accounts, errAccounts := GetAccounts(findAccount, nil, 1, 1)
	if errAccounts != nil {
		if errors.Is(errAccounts, handler.ErrNotFound) {
			utlUsrconf.CompareHash(input.Password, string(dummyHash()))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "username atau password salah"})
			handler.LogLogin(c, "LOGIN_FAILED", input.Username, "", start)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server not available"})
		return
	}

	// Compare hash password
	user := accounts.Data[0]
	if !utlUsrconf.CompareHash(input.Password, user.HashPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "username atau password salah"})
		handler.LogLogin(c, "LOGIN_FAILED", user.Username, user.Role, start)
		return
	}
	upgradeHash(user.Username, user.HashPassword, input.Password)
	issueTokens(c, user)
	action := "LOGIN"
	if c.Writer.Status() != http.StatusOK {
		action = "LOGIN_FAILED" // mis. role tidak aktif
	}
	handler.LogLogin(c, action, user.Username, user.Role, start)
}

// Refresh
func Refresh(c *gin.Context) {
	var input mdlUsrconf.UserRefresh
	if err := c.ShouldBindJSON(&input); err != nil || input.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input tidak valid"})
		return
	}

	// Claim token
	claim, err := utlUsrconf.ParseToken(input.RefreshToken, []byte(handler.JWTrefresh))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token tidak valid"})
		return
	}

	// Cek Accounts (user yang sudah di-nonaktifkan tidak bisa refresh lagi)
	findAccount := bson.M{"username": claim.Username, "status": bson.M{"$in": []string{"active", "passive"}}}
	accounts, err := GetAccounts(findAccount, nil, 1, 1)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not available"})
		return
	}
	issueTokens(c, accounts.Data[0])
}

// User information: detail permit, format, dan filter milik user login
func Info(c *gin.Context) {
	claimFmt, ok := handler.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses token ditolak"})
		return
	}
	finalResp := mdlUsrconf.UserCaps{Role: claimFmt.Role}

	// Get permits
	findPermits := bson.M{"key": bson.M{"$in": claimFmt.PermitKey}}
	if slices.Contains(claimFmt.PermitKey, "SUPER") {
		findPermits = bson.M{}
	}
	permits, err := GetPermits(findPermits, bson.D{{Key: "menu", Value: 1}, {Key: "sub", Value: 1}, {Key: "key", Value: 1}}, 0, 0)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "permit not available"})
		return
	}
	finalResp.Permits = permits.Data

	// Get Formats
	findFormats := bson.M{"key": bson.M{"$in": claimFmt.FormatKey}}
	if slices.Contains(claimFmt.FormatKey, "SUPER") {
		findFormats = bson.M{}
	}
	formats, err := GetFormats(findFormats, bson.D{{Key: "key", Value: 1}}, 0, 0)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	finalResp.Formats = formats.Data

	// Get Filters
	roles, err := GetRoles(bson.M{"key": claimFmt.Role}, nil, 1, 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return
	}
	role := roles.Data[0]
	finalResp.Title = role.Title
	finalResp.Filters = role.Filters
	if len(role.Filters) == 0 {
		finalResp.Filters = []mdlUsrconf.UserRolesFilter{{Field: "All", Operator: "", Value: []string{""}}}
	}

	// Return success response
	c.JSON(http.StatusOK, gin.H{"caps": finalResp})
}

// Bangun filter $or regex untuk beberapa field
func searchOr(search string, fields ...string) bson.M {
	if strings.TrimSpace(search) == "" {
		return bson.M{}
	}
	regex := handler.SearchRegex(search)
	or := make([]bson.M, 0, len(fields))
	for _, f := range fields {
		or = append(or, bson.M{f: regex})
	}
	return bson.M{"$or": or}
}

// Get users
func Accounts(c *gin.Context) {
	page, limit := pageLimit(c)
	find, ok := withIssue(c, "ACCOUNT", searchOr(c.Query("search"), "username", "email", "namefull", "role", "status"))
	if !ok {
		return
	}
	slcAccounts, err := GetAccounts(find, bson.D{{Key: "username", Value: 1}}, page, limit)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "account not available"})
		return
	}

	// Jangan pernah kirim hash password ke client
	for i := range slcAccounts.Data {
		slcAccounts.Data[i].HashPassword = ""
	}
	c.JSON(http.StatusOK, gin.H{"accounts": slcAccounts})
}

// Get roles
func Roles(c *gin.Context) {
	page, limit := pageLimit(c)
	find, ok := withIssue(c, "ROLE", searchOr(c.Query("search"), "key", "title", "description", "status"))
	if !ok {
		return
	}
	slcRoles, err := GetRoles(find, bson.D{{Key: "key", Value: 1}}, page, limit)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": slcRoles})
}

// Get key roles
func KeyRoles(c *gin.Context) {
	slcKeyRoles, err := GetKeyRoles(bson.M{})
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "role not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"keyroles": slcKeyRoles})
}

// Get formats
func Formats(c *gin.Context) {
	page, limit := pageLimit(c)
	find, ok := withIssue(c, "FORMAT", searchOr(c.Query("search"), "key", "title", "description", "menu", "sub", "module", "status"))
	if !ok {
		return
	}
	slcFormats, err := GetFormats(find, bson.D{{Key: "key", Value: 1}}, page, limit)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"formats": slcFormats})
}

// Get key formats
func KeyFormats(c *gin.Context) {
	slcKeyFormats, err := GetKeyFormats(bson.M{})
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "format not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"keyformats": slcKeyFormats})
}

// Get permits
func Permits(c *gin.Context) {
	page, limit := pageLimit(c)
	find, ok := withIssue(c, "PERMIT", searchOr(c.Query("search"), "key", "title", "description", "menu", "sub", "module", "action", "endpoint", "status"))
	if !ok {
		return
	}
	slcPermits, err := GetPermits(find, bson.D{{Key: "menu", Value: 1}, {Key: "sub", Value: 1}, {Key: "key", Value: 1}}, page, limit)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "permit not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permits": slcPermits})
}

// Get key permits
func KeyPermits(c *gin.Context) {
	slcKeyPermits, err := GetKeyPermits(bson.M{})
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "permit not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"keypermits": slcKeyPermits})
}

// Get menus (untuk pilihan menu/sub di form permit & format)
func Menus(c *gin.Context) {
	slcMenus, err := GetMenus(bson.M{}, bson.D{{Key: "sequence", Value: 1}}, 0, 0)
	if err = notFoundOK(err); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "menu not available"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"menus": slcMenus.Data})
}

// Validasi status, kosong diperbolehkan (pakai default)
func statusValid(status string) bool {
	return status == "" || slices.Contains(validStatus, status)
}

// Cek apakah data sudah ada. Return (exist, error database)
func exists[T any](getter func(bson.M, bson.D, int, int) (T, error), find bson.M) (bool, error) {
	_, err := getter(find, nil, 1, 1)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, handler.ErrNotFound) {
		return false, nil
	}
	return false, err
}

// Semua key (selain "SUPER") harus ada di koleksi. Return key yang tidak ada.
func missingKeys(getKeys func(bson.M) ([]string, error), keys []string) ([]string, error) {
	want := []string{}
	for _, k := range keys {
		if k != "SUPER" && !slices.Contains(want, k) {
			want = append(want, k)
		}
	}
	if len(want) == 0 {
		return nil, nil
	}
	found, err := getKeys(bson.M{"key": bson.M{"$in": want}})
	if err = notFoundOK(err); err != nil {
		return nil, err
	}
	missing := []string{}
	for _, k := range want {
		if !slices.Contains(found, k) {
			missing = append(missing, k)
		}
	}
	return missing, nil
}

// Rapikan & validasi role. Return pesan error untuk client ("" = valid).
func checkRole(role *mdlUsrconf.UserRoles) (string, error) {
	role.Key = strings.ToUpper(strings.TrimSpace(role.Key))
	role.Title = strings.TrimSpace(role.Title)
	role.Description = strings.TrimSpace(role.Description)
	if role.Key == "" || role.Title == "" || len(role.Permits) == 0 || !statusValid(role.Status) {
		return "key, title, dan permits wajib diisi", nil
	}
	if !roleKeyRe.MatchString(role.Key) {
		return "key role harus 5 segmen: RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>", nil
	}
	if role.Formats == nil {
		role.Formats = []string{}
	}
	if role.Filters == nil {
		role.Filters = []mdlUsrconf.UserRolesFilter{}
	}
	for _, f := range role.Filters {
		if strings.TrimSpace(f.Field) == "" || !slices.Contains([]string{"in", "out"}, f.Operator) || len(f.Value) == 0 {
			return "filter tidak valid (field, operator in/out, value wajib)", nil
		}
		// Filter baris khusus (infant, wchr, ...) ada di format, bukan role
		if !handler.RoleFilterFields[f.Field] {
			return "field filter role hanya boleh: region, airline_operating, departure, route_operating", nil
		}
	}
	missing, err := missingKeys(GetKeyPermits, role.Permits)
	if err != nil {
		return "", err
	}
	if len(missing) > 0 {
		return "permit tidak ada: " + strings.Join(missing, ", "), nil
	}
	missing, err = missingKeys(GetKeyFormats, role.Formats)
	if err != nil {
		return "", err
	}
	if len(missing) > 0 {
		return "format tidak ada: " + strings.Join(missing, ", "), nil
	}
	return "", nil
}

// Menu & sub harus terdaftar di user_menu
func menuSubExists(menu, sub string) (bool, error) {
	return exists(GetMenus, bson.M{"key": menu, "sub.key": sub})
}

// Endpoint permit: path route backend, wajib diisi
func checkEndpoint(endpoint string) (string, bool) {
	endpoint = strings.TrimSpace(endpoint)
	return endpoint, endpointRe.MatchString(endpoint)
}

// Rapikan & validasi permit, key dibentuk dari segmennya.
func checkPermit(permit *mdlUsrconf.UserPermits) (string, error) {
	up := func(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
	permit.Menu, permit.Sub, permit.Module, permit.Action, permit.Method =
		up(permit.Menu), up(permit.Sub), up(permit.Module), up(permit.Action), up(permit.Method)
	permit.Title = strings.TrimSpace(permit.Title)
	permit.Description = strings.TrimSpace(permit.Description)
	for _, seg := range []string{permit.Menu, permit.Sub, permit.Module, permit.Action} {
		if !segmentRe.MatchString(seg) {
			return "menu, sub, module, action wajib diisi (huruf besar/angka)", nil
		}
	}
	if !slices.Contains(validMethod, permit.Method) || permit.Title == "" || !statusValid(permit.Status) {
		return "method dan title wajib diisi", nil
	}
	endpoint, ok := checkEndpoint(permit.Endpoint)
	if !ok {
		return "endpoint wajib diisi, contoh /icda/v1/flight/revenue-insight", nil
	}
	permit.Endpoint = endpoint
	ok, err := menuSubExists(permit.Menu, permit.Sub)
	if err != nil {
		return "", err
	}
	if !ok {
		return "menu/sub tidak terdaftar", nil
	}
	permit.Key = mdlUsrconf.PermitKey(permit.Menu, permit.Sub, permit.Module, permit.Action)
	return "", nil
}

// Rapikan & validasi format
func checkFormat(format *mdlUsrconf.UserFormats) (string, error) {
	up := func(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
	format.Key = up(format.Key)
	format.Title = strings.TrimSpace(format.Title)
	format.Description = strings.TrimSpace(format.Description)
	format.Menu, format.Sub, format.Module = up(format.Menu), up(format.Sub), up(format.Module)
	fields := []string{}
	for _, f := range format.Fields {
		if f = strings.TrimSpace(f); f != "" && !slices.Contains(fields, f) {
			fields = append(fields, f)
		}
	}
	format.Fields = fields
	if format.Key == "" || format.Title == "" || len(format.Fields) == 0 ||
		!segmentRe.MatchString(format.Module) || !statusValid(format.Status) {
		return "key, title, menu, sub, module, dan fields wajib diisi", nil
	}
	// Key = FMT:<MENU>:<SUB>:<MODULE>:<NAMA>, segmen harus sama dengan field
	prefix := "FMT:" + format.Menu + ":" + format.Sub + ":" + format.Module + ":"
	if !strings.HasPrefix(format.Key, prefix) || !nameRe.MatchString(strings.TrimPrefix(format.Key, prefix)) {
		return "key format harus " + prefix + "<NAMA>", nil
	}
	ok, err := menuSubExists(format.Menu, format.Sub)
	if err != nil {
		return "", err
	}
	if !ok {
		return "menu/sub tidak terdaftar", nil
	}
	return "", nil
}

// Post Create user
func Create(c *gin.Context) {
	db := c.Param("db")
	intTime := nowInt()
	invalid := gin.H{"error": "invalid payload"}
	dbError := gin.H{"error": "server not available"}

	// Get database from URL parameter
	switch db {
	case "account":

		// Bind JSON input
		var jsonInput mdlUsrconf.UserAccounts
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		jsonInput.Username = strings.TrimSpace(jsonInput.Username)
		jsonInput.Email = strings.ToLower(strings.TrimSpace(jsonInput.Email))
		if jsonInput.Username == "" || jsonInput.HashPassword == "" || jsonInput.Role == "" || !statusValid(jsonInput.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username, password, role wajib diisi"})
			return
		}
		if jsonInput.Status == "" {
			jsonInput.Status = "passive"
		}

		// Cek duplikat
		isExist, err := exists(GetAccounts, bson.M{"username": jsonInput.Username})
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if isExist {
			c.JSON(http.StatusConflict, gin.H{"error": "username exist"})
			return
		}

		// Role harus ada
		roleExist, err := exists(GetRoles, bson.M{"key": jsonInput.Role})
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if !roleExist {
			c.JSON(http.StatusBadRequest, gin.H{"error": "role not exist"})
			return
		}

		// hash password
		hashed, err := bcrypt.GenerateFromPassword([]byte(jsonInput.HashPassword), passwordCost)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password tidak valid (maks 72 byte)"})
			return
		}
		jsonInput.HashPassword = string(hashed)
		jsonInput.Created = intTime
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Username, nil, jsonInput)
		if err := handler.PushDB(jsonInput, "user_account", bson.M{"username": jsonInput.Username}); err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}

	case "role":
		var jsonInput mdlUsrconf.UserRoles
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		msg, err := checkRole(&jsonInput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if msg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
		if jsonInput.Status == "" {
			jsonInput.Status = "active"
		}

		// Cek duplikat
		isExist, err := exists(GetRoles, bson.M{"key": jsonInput.Key})
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if isExist {
			c.JSON(http.StatusConflict, gin.H{"error": "role exist"})
			return
		}
		jsonInput.Created = intTime
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Key, nil, jsonInput)
		if err := handler.PushDB(jsonInput, "user_role", bson.M{"key": jsonInput.Key}); err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}

	case "format":
		var jsonInput mdlUsrconf.UserFormats
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		msg, err := checkFormat(&jsonInput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if msg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
		if jsonInput.Status == "" {
			jsonInput.Status = "active"
		}

		// Cek duplikat
		isExist, err := exists(GetFormats, bson.M{"key": jsonInput.Key})
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if isExist {
			c.JSON(http.StatusConflict, gin.H{"error": "format exist"})
			return
		}
		jsonInput.Created = intTime
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Key, nil, jsonInput)
		if err := handler.PushDB(jsonInput, "user_format", bson.M{"key": jsonInput.Key}); err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}

	case "permit":
		var jsonInput mdlUsrconf.UserPermits
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		msg, err := checkPermit(&jsonInput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if msg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
		if jsonInput.Status == "" {
			jsonInput.Status = "active"
		}

		// Cek duplikat
		isExist, err := exists(GetPermits, bson.M{"key": jsonInput.Key})
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if isExist {
			c.JSON(http.StatusConflict, gin.H{"error": "permit exist: " + jsonInput.Key})
			return
		}
		jsonInput.Created = intTime
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Key, nil, jsonInput)
		if err := handler.PushDB(jsonInput, "user_permit", bson.M{"key": jsonInput.Key}); err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}

	default:
		c.JSON(http.StatusNotFound, gin.H{"error": "no database found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": "Success"})
}

// Respon standar hasil UpdateDB
func updateResult(c *gin.Context, err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, handler.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "data not found"})
		return false
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "server not available"})
	return false
}

// Patch update user. Key setiap data tidak bisa diubah.
func Update(c *gin.Context) {
	intTime := nowInt()
	invalid := gin.H{"error": "invalid payload"}
	dbError := gin.H{"error": "server not available"}

	// Get database from URL parameter
	db := c.Param("db")
	switch db {
	case "account":

		// Bind JSON input
		var jsonInput mdlUsrconf.UserAccounts
		if err := c.ShouldBindJSON(&jsonInput); err != nil || jsonInput.Username == "" || !statusValid(jsonInput.Status) {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		jsonInput.Email = strings.ToLower(strings.TrimSpace(jsonInput.Email))

		// Role harus ada kalau diubah
		if jsonInput.Role != "" {
			roleExist, err := exists(GetRoles, bson.M{"key": jsonInput.Role})
			if err != nil || !roleExist {
				c.JSON(http.StatusBadRequest, gin.H{"error": "role not exist"})
				return
			}
		}

		// hash password (kosong = tidak diubah). Password direset admin =
		// akun kembali passive: user wajib ganti password saat login.
		if jsonInput.HashPassword != "" {
			hashed, err := bcrypt.GenerateFromPassword([]byte(jsonInput.HashPassword), passwordCost)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "password tidak valid (maks 72 byte)"})
				return
			}
			jsonInput.HashPassword = string(hashed)
			if jsonInput.Status != mdlUsrconf.StatusInactive {
				jsonInput.Status = mdlUsrconf.StatusPassive
			}
		}
		jsonInput.Created = 0
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Username, oldDoc("user_account", bson.M{"username": jsonInput.Username}), jsonInput)
		if !updateResult(c, handler.UpdateDB(jsonInput, "user_account", bson.M{"username": jsonInput.Username})) {
			return
		}

	case "role":
		var jsonInput mdlUsrconf.UserRoles
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		msg, err := checkRole(&jsonInput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if msg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
		jsonInput.Created = 0
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Key, oldDoc("user_role", bson.M{"key": jsonInput.Key}), jsonInput)
		if !updateResult(c, handler.UpdateDB(jsonInput, "user_role", bson.M{"key": jsonInput.Key})) {
			return
		}

	case "format":
		var jsonInput mdlUsrconf.UserFormats
		if err := c.ShouldBindJSON(&jsonInput); err != nil {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		msg, err := checkFormat(&jsonInput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dbError)
			return
		}
		if msg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
		jsonInput.Created = 0
		jsonInput.Updated = intTime
		logWrite(c, jsonInput.Key, oldDoc("user_format", bson.M{"key": jsonInput.Key}), jsonInput)
		if !updateResult(c, handler.UpdateDB(jsonInput, "user_format", bson.M{"key": jsonInput.Key})) {
			return
		}

	case "permit":
		// Segmen permit membentuk key-nya, jadi yang bisa diubah hanya
		// title, description, endpoint, dan status.
		var jsonInput mdlUsrconf.UserPermits
		if err := c.ShouldBindJSON(&jsonInput); err != nil || jsonInput.Key == "" || !statusValid(jsonInput.Status) {
			c.JSON(http.StatusBadRequest, invalid)
			return
		}
		endpoint, ok := checkEndpoint(jsonInput.Endpoint)
		if !ok || strings.TrimSpace(jsonInput.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title dan endpoint wajib diisi, contoh endpoint /icda/v1/flight/revenue-insight"})
			return
		}
		update := mdlUsrconf.UserPermits{
			Title:       strings.TrimSpace(jsonInput.Title),
			Description: strings.TrimSpace(jsonInput.Description),
			Endpoint:    endpoint,
			Status:      jsonInput.Status,
			Updated:     intTime,
		}
		logWrite(c, jsonInput.Key, oldDoc("user_permit", bson.M{"key": jsonInput.Key}), update)
		if !updateResult(c, handler.UpdateDB(update, "user_permit", bson.M{"key": jsonInput.Key})) {
			return
		}

	default:
		c.JSON(http.StatusNotFound, gin.H{"error": "no database found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": "Success"})
}

// upgradeHash mengganti hash dengan cost lebih rendah dari passwordCost
// (mis. hasil migrasi sistem lama). Gagal di sini tidak menggagalkan login.
func upgradeHash(username, hash, password string) {
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil || cost >= passwordCost {
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return
	}
	update := bson.M{"password": string(hashed), "updated": nowInt()}
	if err := handler.UpdateDB(update, "user_account", bson.M{"username": username}); err != nil {
		log.Printf("upgrade hash %s gagal: %v", username, err)
	}
}

// ChangePassword: user mengganti password sendiri (POST /user/password).
// Dipakai akun passive (wajib ganti password) dan akun active. Setelah
// berhasil akun menjadi active dan token baru dikirim.
func ChangePassword(c *gin.Context) {
	claims, ok := handler.GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses token ditolak"})
		return
	}
	var input mdlUsrconf.UserPassword
	if err := c.ShouldBindJSON(&input); err != nil || input.PasswordOld == "" || input.PasswordNew == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password lama dan baru wajib diisi"})
		return
	}
	if len(input.PasswordNew) < passwordMin || len(input.PasswordNew) > passwordMax {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password baru 8 - 72 karakter"})
		return
	}
	if input.PasswordNew == input.PasswordOld {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password baru harus berbeda dari password lama"})
		return
	}

	// Akun harus masih active/passive dan password lama benar
	findAccount := bson.M{"username": claims.Username,
		"status": bson.M{"$in": []string{mdlUsrconf.StatusActive, mdlUsrconf.StatusPassive}}}
	accounts, err := GetAccounts(findAccount, nil, 1, 1)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not available"})
		return
	}
	user := accounts.Data[0]
	handler.SetLogTarget(c, user.Username)
	if !utlUsrconf.CompareHash(input.PasswordOld, user.HashPassword) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password lama salah"})
		return
	}

	// Simpan password baru, akun menjadi active
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.PasswordNew), passwordCost)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password tidak valid"})
		return
	}
	update := bson.M{"password": string(hashed), "status": mdlUsrconf.StatusActive, "updated": nowInt()}
	if !updateResult(c, handler.UpdateDB(update, "user_account", bson.M{"username": user.Username})) {
		return
	}
	user.HashPassword = string(hashed)
	user.Status = mdlUsrconf.StatusActive
	issueTokens(c, user)
}

// oldDoc: dokumen sebelum diubah (untuk log perubahan). nil kalau tidak ada.
func oldDoc(collection string, find bson.M) bson.M {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var doc bson.M
	if err := handler.Client.Database(handler.MongoDBName).Collection(collection).FindOne(ctx, find).Decode(&doc); err != nil {
		return nil
	}
	return doc
}

// logWrite: isi target & perubahan untuk user log. old nil = create.
// Hash password tidak pernah dicatat, hanya keterangan bahwa diganti.
func logWrite(c *gin.Context, target string, old bson.M, doc any) {
	handler.SetLogTarget(c, target)
	changes := handler.LogDiff(old, handler.ToBsonM(doc), "password")
	if pw, _ := handler.ToBsonM(doc)["password"].(string); pw != "" {
		changes = append(changes, mdlUsrconf.UserLogChange{Field: "password", New: "(changed)"})
	}
	handler.SetLogChanges(c, changes)
}
