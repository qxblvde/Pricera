package auth

import (
	"strings"
	"sync"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/qxblvde/Pricera/internal/config"
)

type Auth struct {
	cfg  config.Config
	jwks *keyfunc.JWKS
	mu   sync.Mutex
}

func New(cfg config.Config) *Auth {
	a := &Auth{cfg: cfg}
	if cfg.OIDCJWKSURL != "" {
		if jwks, err := keyfunc.Get(cfg.OIDCJWKSURL, keyfunc.Options{}); err == nil {
			a.jwks = jwks
		}
	}
	return a
}

func (a *Auth) ensureJWKS() *keyfunc.JWKS {
	if a.cfg.OIDCJWKSURL == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.jwks == nil {
		if jwks, err := keyfunc.Get(a.cfg.OIDCJWKSURL, keyfunc.Options{}); err == nil {
			a.jwks = jwks
		}
	}
	return a.jwks
}

func (a *Auth) Parse(header string) *jwt.Token {
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || raw == "" {
		return nil
	}
	var token *jwt.Token
	var err error
	if a.cfg.OIDCJWKSURL != "" {
		keys := a.ensureJWKS()
		if keys == nil {
			return nil
		}
		token, err = jwt.Parse(raw, keys.Keyfunc, jwt.WithIssuer(a.cfg.OIDCIssuer), jwt.WithAudience(a.cfg.OIDCAudience), jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{"RS256"}))
	} else if a.cfg.JWTSecret != "" {
		token, err = jwt.Parse(raw, func(*jwt.Token) (any, error) { return []byte(a.cfg.JWTSecret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	}
	if err != nil || token == nil || !token.Valid {
		return nil
	}
	return token
}
