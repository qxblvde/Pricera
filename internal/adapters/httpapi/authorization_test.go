package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/config"
)

func TestProtectedRequests(t *testing.T) {
	cfg := config.Config{JWTSecret: "local-test"}
	handler := NewServer(application.New(nil, nil, nil), auth.New(cfg))
	for _, tc := range []struct {
		name, path, role, body string
		status                 int
	}{
		{"anonymous", "products/batch", "", "{}", 401},
		{"reader", "products/batch", "read", "{}", 403},
		{"empty", "products/batch", "admin", `{"ids":[]}`, 400},
		{"trailing", "products/batch", "pricing.write", `{} {}`, 400},
		{"invalid-id", "products/batch", "admin", `{"ids":["bad"]}`, 400},
		{"bad-rule", "rules", "pricing.write", `{"Name":"Promo","Type":"CampaignDiscount","Percentage":101}`, 400},
		{"invalid-money", "products", "admin", `{"SKU":"abc","Name":"test","BasePrice":1,"MinPrice":0.001}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/"+tc.path, strings.NewReader(tc.body))
			if tc.role != "" {
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"role": tc.role, "exp": time.Now().Add(time.Minute).Unix()}).SignedString([]byte(cfg.JWTSecret))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status %d, body %s", w.Code, w.Body.String())
			}
		})
	}
}
