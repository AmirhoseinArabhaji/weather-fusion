package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type testValidatable struct {
	City  string `form:"city"`
	Units string `form:"units"`
	Days  int    `form:"days" binding:"omitempty,min=1,max=14"`
}

func (r *testValidatable) Normalize() {
	if r.Units == "" {
		r.Units = "metric"
	}
}

func (r *testValidatable) Validate() map[string]string {
	errs := map[string]string{}
	if r.City == "" {
		errs["City"] = "city or lat/lon is required"
	}
	return errs
}

func TestBindQueryAndValidate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantField  string
	}{
		{"valid", "city=London", http.StatusOK, ""},
		{"custom validation", "units=metric", http.StatusBadRequest, "City"},
		{"binding max", "city=London&days=99", http.StatusBadRequest, "Days"},
		{"binding parse error", "city=London&days=abc", http.StatusBadRequest, "_"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/", func(c *gin.Context) {
				var req testValidatable
				if !BindQueryAndValidate(c, &req) {
					return
				}
				c.JSON(http.StatusOK, gin.H{"units": req.Units})
			})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil))
			if w.Code != tc.wantStatus {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if tc.wantField != "" && !containsString(w.Body.String(), `"`+tc.wantField+`"`) {
				t.Errorf("expected details field %q in body: %s", tc.wantField, w.Body.String())
			}
		})
	}
}

func containsString(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
