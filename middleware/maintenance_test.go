package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func maintenanceRouter(msg string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Maintenance(msg))
	ok := func(c *gin.Context) { c.String(http.StatusOK, "ok") }
	r.GET("/", ok)
	r.GET("/readyz", ok)
	r.GET("/assets/app.css", ok)
	r.GET("/api/menu", ok)
	return r
}

func TestMaintenance(t *testing.T) {
	cases := []struct {
		msg, path string
		code      int
		contains  string
	}{
		{"", "/", http.StatusOK, "ok"},
		{"", "/api/menu", http.StatusOK, "ok"},
		{"Kembali jam <b>01.00</b>", "/", http.StatusServiceUnavailable, "Kembali jam &lt;b&gt;01.00&lt;/b&gt;"},
		{"Kembali jam 01.00", "/api/menu", http.StatusServiceUnavailable, `"error":"Kembali jam 01.00"`},
		{"Kembali jam 01.00", "/readyz", http.StatusOK, "ok"},
		{"Kembali jam 01.00", "/assets/app.css", http.StatusOK, "ok"},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		maintenanceRouter(tc.msg).ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%q %s: dapat %d %q", tc.msg, tc.path, w.Code, w.Body.String())
		}
	}
}
