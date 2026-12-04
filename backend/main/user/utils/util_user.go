package utilUser

import (
	mdlUsrconf "backend/main/user/models"
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// RateLimitLogin membatasi percobaan login per-IP untuk mitigasi brute force
func RateLimitLogin() gin.HandlerFunc {

	// Maximal token dan waktu refill tiap 12 detik
	var mute sync.Mutex
	const maxTokens = 5
	const refillRate = 12 * time.Second
	type pool struct {
		tokens   float64
		lastSeen time.Time
	}

	// Manage pool active per IP
	var ippools = make(map[string]*pool)

	// Bersihkan IP yang sudah lama tidak aktif supaya map tidak tumbuh terus
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			mute.Lock()
			for ip, p := range ippools {
				if time.Since(p.lastSeen) > maxTokens*refillRate {
					delete(ippools, ip)
				}
			}
			mute.Unlock()
		}
	}()

	allowfn := func(ip string) bool {
		mute.Lock()
		defer mute.Unlock()
		now := time.Now()
		pip, exists := ippools[ip]
		if !exists {
			pip = &pool{tokens: maxTokens, lastSeen: now}
			ippools[ip] = pip
		}

		// refill token berdasarkan waktu yang berlalu
		diftime := now.Sub(pip.lastSeen)
		pip.tokens += diftime.Seconds() / refillRate.Seconds()
		if pip.tokens > maxTokens {
			pip.tokens = maxTokens
		}
		pip.lastSeen = now

		// Return resopnse if isset token or emtpy
		if pip.tokens < 1 {
			return false
		}
		pip.tokens--
		return true
	}

	// Return json error or next
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !allowfn(ip) {
			ginError := gin.H{"error": "terlalu banyak percobaan, coba lagi nanti"}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, ginError)
			return
		}
		c.Next()
	}
}

// Generate JWT Access
func GenerateJWTAccess(user mdlUsrconf.UserAccounts, role mdlUsrconf.UserRoles, menus []mdlUsrconf.UserMenuClaim, tokenTTL time.Duration, secret string) (string, error) {
	pack, err := packClaims(mdlUsrconf.UserJWTPack{
		FormatKey: role.Formats,
		PermitKey: role.Permits,
		Menus:     menus,
	})
	if err != nil {
		return "", err
	}
	claims := mdlUsrconf.UserJWT{
		Username: user.Username,
		NameFull: user.NameFull,
		Pack:     pack,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now())}}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString([]byte(secret))
}

// Generate JWT akun passive: tanpa permit/format/menu, hanya boleh dipakai
// untuk ganti password (dicek di JWTAuth).
func GenerateJWTPassword(user mdlUsrconf.UserAccounts, tokenTTL time.Duration, secret string) (string, error) {
	claims := mdlUsrconf.UserJWT{
		Username:   user.Username,
		NameFull:   user.NameFull,
		Role:       user.Role,
		MustChange: true,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now())}}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString([]byte(secret))
}

// Generate JWT Refresh (hanya identitas, hak akses dibaca ulang saat refresh)
func GenerateJWTRefresh(user mdlUsrconf.UserAccounts, tokenTTL time.Duration, secret string) (string, error) {
	claims := mdlUsrconf.UserJWT{
		Username: user.Username,
		NameFull: user.NameFull,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now())}}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString([]byte(secret))
}

// Compare hash password
func CompareHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Parse token
func ParseToken(tokenStr string, secret []byte) (*mdlUsrconf.UserJWT, error) {
	claims := &mdlUsrconf.UserJWT{}
	token, err := jwt.ParseWithClaims(tokenStr, claims,
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("metode signing tidak valid")
			}
			return secret, nil
		})
	if err != nil || !token.Valid {
		return nil, errors.New("token tidak valid")
	}
	if claims.Pack != "" {
		pack, err := unpackClaims(claims.Pack)
		if err != nil {
			return nil, errors.New("token tidak valid")
		}
		claims.FormatKey = pack.FormatKey
		claims.PermitKey = pack.PermitKey
		claims.Menus = pack.Menus
		claims.Pack = ""
	}
	return claims, nil
}

// Batas hasil dekompresi (pengaman zip bomb; token asli hanya beberapa KB)
const packMaxSize = 1 << 20

// packClaims: JSON -> deflate -> base64url. Daftar permit sangat berulang
// (PMT:MASTER:...:DATA:VIEW) sehingga turun ~80%. Frontend membuka
// dengan cara yang sama di lib/session.ts (zlib.inflateRawSync).
func packClaims(pack mdlUsrconf.UserJWTPack) (string, error) {
	raw, err := json.Marshal(pack)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	zw, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err = zw.Write(raw); err != nil {
		return "", err
	}
	if err = zw.Close(); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf.Bytes()), nil
}

func unpackClaims(s string) (mdlUsrconf.UserJWTPack, error) {
	var pack mdlUsrconf.UserJWTPack
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return pack, err
	}
	zr := flate.NewReader(bytes.NewReader(data))
	defer zr.Close()
	raw, err := io.ReadAll(io.LimitReader(zr, packMaxSize+1))
	if err != nil {
		return pack, err
	}
	if len(raw) > packMaxSize {
		return pack, errors.New("pack terlalu besar")
	}
	err = json.Unmarshal(raw, &pack)
	return pack, err
}
