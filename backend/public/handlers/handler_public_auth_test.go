package handlerPublic

import (
	modelUser "backend/main/user/models"
	utlUsrconf "backend/main/user/utils"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// Token akun passive hanya boleh ke route ganti password
func TestJWTAuthMustChange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	JWTaccess = "test-access"
	r := gin.New()
	g := r.Group("/icda/v1/user", JWTAuth())
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	g.POST("/password", ok)
	g.GET("/info", ok)

	user := modelUser.UserAccounts{Username: "u", Role: "RLE:INFANT:ALL:DOWNLOAD:NONE"}
	passive, _ := utlUsrconf.GenerateJWTPassword(user, time.Minute, JWTaccess)
	active, _ := utlUsrconf.GenerateJWTAccess(user, modelUser.UserRoles{}, nil, time.Minute, JWTaccess)

	cases := []struct {
		token, method, path string
		want                int
	}{
		{passive, "POST", "/icda/v1/user/password", http.StatusOK},
		{passive, "GET", "/icda/v1/user/info", http.StatusForbidden},
		{active, "GET", "/icda/v1/user/info", http.StatusOK},
		{active, "POST", "/icda/v1/user/password", http.StatusOK},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: status %d, mau %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}
