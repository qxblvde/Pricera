package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/config"
	"github.com/qxblvde/Pricera/internal/domain"
)

type routeCatalog struct {
	application.Catalog
	id, reason string
}

func (c *routeCatalog) GetProduct(_ context.Context, id string) (domain.Product, error) {
	c.id = id
	return domain.Product{ID: id}, nil
}

func (c *routeCatalog) Recalculate(_ context.Context, id, reason string) (domain.Product, error) {
	c.id, c.reason = id, reason
	return domain.Product{ID: id}, nil
}

func TestProductRoutes(t *testing.T) {
	cfg := config.Config{JWTSecret: "local-test"}
	catalog := &routeCatalog{}
	handler := NewServer(catalog, auth.New(cfg))
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"role": "pricing.write", "exp": time.Now().Add(time.Minute).Unix()}).SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, suffix, body, reason string }{
		{"GET", "", "", ""},
		{"POST", "/recalculate", `{"Reason":"sale"}`, "sale"},
	} {
		id := uuid.NewString()
		req := httptest.NewRequest(tc.method, "/api/products/"+id+tc.suffix, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 200 || catalog.id != id || catalog.reason != tc.reason {
			t.Fatalf("%s: status=%d id=%q reason=%q", tc.method, w.Code, catalog.id, catalog.reason)
		}
	}
}
