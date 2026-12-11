package handlerPublic

import (
	modelUser "backend/main/user/models"
	utlUsrconf "backend/main/user/utils"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var Client *mongo.Client
var MongoDomain string
var MongoDBName string
var PortActive string
var IntApiKey string
var JWTaccess string
var JWTrefresh string

// Gett all env
func GetAllenv() {
	MongoDomain = os.Getenv("MONGO_DOMAIN")
	MongoDBName = os.Getenv("MONGO_DB_NAME")
	// BACKEND_PORT, bukan PORT: PORT sering sudah diset di env sistem server
	// dan godotenv.Load tidak menimpa env yang sudah ada
	PortActive = os.Getenv("BACKEND_PORT")
	IntApiKey = os.Getenv("INTERNAL_API_KEY")
	JWTaccess = os.Getenv("JWT_ACCESS_SECRET")
	JWTrefresh = os.Getenv("JWT_REFRESH_SECRET")

	// Secret wajib ada, kalau kosong semua token bisa dipalsukan
	if IntApiKey == "" || JWTaccess == "" || JWTrefresh == "" {
		log.Fatal("INTERNAL_API_KEY, JWT_ACCESS_SECRET, dan JWT_REFRESH_SECRET wajib diset")
	}
	if JWTaccess == JWTrefresh {
		log.Println("Warning: JWT_ACCESS_SECRET dan JWT_REFRESH_SECRET sebaiknya berbeda")
	}
	if PortActive == "" {
		PortActive = "8083"
	}
}

// Header key compare
func InternalOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		got := c.GetHeader("X-Internal-Api-Key")
		if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(IntApiKey)) != 1 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

// Route ganti password: satu-satunya yang boleh dipakai token akun passive
const PasswordPath = "/icda/v1/user/password"

// JWTAuth memvalidasi access token pada header Authorization: Bearer <token>.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak ada"})
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := utlUsrconf.ParseToken(tokenStr, []byte(JWTaccess))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid atau kadaluarsa"})
			return
		}
		// Akun passive hanya boleh ganti password
		if claims.MustChange && c.FullPath() != PasswordPath {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "password harus diganti dulu", "code": "PASSWORD_CHANGE"})
			return
		}
		c.Set("claims", claims)
		c.Next()
	}
}

// GetClaims mengambil claims JWT dari context dengan aman (tanpa panic)
func GetClaims(c *gin.Context) (*modelUser.UserJWT, bool) {
	claimsRaw, exists := c.Get("claims")
	if !exists {
		return nil, false
	}
	claims, ok := claimsRaw.(*modelUser.UserJWT)
	if !ok || claims == nil {
		return nil, false
	}
	return claims, true
}

// Memastikan user punya permission spesifik
func RequirePermit(required string) gin.HandlerFunc {
	return RequireAnyPermit(required)
}

// RequireAnyPermit: cukup punya salah satu permit (atau SUPER)
func RequireAnyPermit(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		checkPermit(c, required)
	}
}

var paramRe = regexp.MustCompile(`^[A-Z0-9]+$`)

// RequirePermitParam membentuk key permit dari parameter URL,
// mis. ("PMT:USER:%s:DATA:CREATE", "db") + /create/role
// -> PMT:USER:ROLE:DATA:CREATE
func RequirePermitParam(pattern, param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value := strings.ToUpper(c.Param(param))
		if !paramRe.MatchString(value) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "no database found"})
			return
		}
		checkPermit(c, []string{fmt.Sprintf(pattern, value)})
	}
}

func checkPermit(c *gin.Context, required []string) {
	claimFmt, ok := GetClaims(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak"})
		return
	}
	if slices.Contains(claimFmt.PermitKey, "SUPER") {
		c.Next()
		return
	}
	for _, key := range required {
		if slices.Contains(claimFmt.PermitKey, key) {
			c.Next()
			return
		}
	}
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"error": fmt.Sprintf("tidak punya izin: %s", strings.Join(required, " / ")),
	})
}

// RoleFilter mengubah filter role menjadi query mongo.
// Field "all" (case-insensitive) berarti tanpa batasan.
// Field yang boleh dipakai filter role (nama baru, lihat legacyField di
// flight). Filter lain ditolak saat simpan role dan saat query data.
var RoleFilterFields = map[string]bool{
	"region": true, "airline_operating": true, "departure": true, "route_operating": true,
}

// SearchRegex membuat regex case-insensitive yang aman dari input user
// (karakter spesial regex di-escape supaya tidak error / ReDoS)
func SearchRegex(search string) bson.Regex {
	return bson.Regex{Pattern: regexp.QuoteMeta(strings.TrimSpace(search)), Options: "i"}
}
