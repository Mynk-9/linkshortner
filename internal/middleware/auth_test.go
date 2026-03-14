package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/linkshortner/internal/config"
)

func mustJWT(secret string, exp time.Time) string {
	claims := jwt.MapClaims{"sub": "test", "exp": exp.Unix(), "iat": time.Now().Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		panic(err)
	}
	return signed
}

func TestAuth_NoToken(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_InvalidPrefix(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Basic xyz")
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_InvalidJWT(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer not.a.jwt")
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_WrongSecret(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	token := mustJWT("other-secret", time.Now().Add(time.Hour))
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_Expired(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	token := mustJWT("secret", time.Now().Add(-time.Hour))
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_Ok(t *testing.T) {
	restore := config.SetForTest(&config.Config{Auth: config.AuthConfig{Token: "secret"}})
	defer restore()
	token := mustJWT("secret", time.Now().Add(time.Hour))
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != 200 {
		t.Errorf("got %d", w.Code)
	}
}

func TestAuth_NoSecret(t *testing.T) {
	restore := config.SetForTest(&config.Config{})
	defer restore()
	h := Auth(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer any")
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d", w.Code)
	}
	if body := w.Body.String(); body != "auth not configured\n" {
		t.Errorf("body: %q", body)
	}
}
