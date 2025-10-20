package middleware

import (
	"api-auth/internal/config"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

type JwtVerifier struct {
	jwksURL  string
	kf       keyfunc.Keyfunc
	issuer   string
	clientID string
}

func NewJWTVerifier(cfg config.Config) *JwtVerifier {
	url := cfg.CognitoJWKSURL
	if url == "" {
		// Cognito JWKS: https://cognito-idp.{region}.amazonaws.com/{userPoolId}/.well-known/jwks.json
		url = "https://cognito-idp." + cfg.AWSRegion + ".amazonaws.com/" + cfg.CognitoUserPoolID + "/.well-known/jwks.json"
	}
	ctx := context.Background()
	kf, err := keyfunc.NewDefaultCtx(ctx, []string{url})
	if err != nil {
		panic(err)
	}
	iss := "https://cognito-idp." + cfg.AWSRegion + ".amazonaws.com/" + cfg.CognitoUserPoolID
	return &JwtVerifier{
		jwksURL:  url,
		kf:       kf,
		issuer:   iss,
		clientID: cfg.CognitoClientID,
	}
}

func (v *JwtVerifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := v.UserFromRequest(r)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (v *JwtVerifier) UserFromRequest(r *http.Request) (map[string]any, error) {
	ah := r.Header.Get("Authorization")
	if !strings.HasPrefix(ah, "Bearer ") {
		return nil, errors.New("missing bearer token")
	}
	tok := strings.TrimPrefix(ah, "Bearer ")

	parsed, err := jwt.Parse(tok, v.kf.Keyfunc)
	if err != nil || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	// OIDC validations: iss, aud, exp (with clock skew)
	if iss, _ := claims["iss"].(string); iss != v.issuer {
		return nil, errors.New("invalid issuer")
	}
	// aud may be string or array
	switch aud := claims["aud"].(type) {
	case string:
		if aud != v.clientID {
			return nil, errors.New("invalid audience")
		}
	case []any:
		found := false
		for _, a := range aud {
			if s, _ := a.(string); s == v.clientID {
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("invalid audience")
		}
	case []string:
		found := false
		for _, s := range aud {
			if s == v.clientID {
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("invalid audience")
		}
	}

	if exp, ok := claims["exp"].(float64); ok {
		if time.Unix(int64(exp), 0).Before(time.Now().Add(-30 * time.Second)) { // small skew
			return nil, errors.New("token expired")
		}
	}

	// (Opcional) En APIs que esperan access tokens, valida token_use == "access"
	// if tu, _ := claims["token_use"].(string); tu != "access" { return nil, errors.New("invalid token_use") }
	return claims, nil
}
