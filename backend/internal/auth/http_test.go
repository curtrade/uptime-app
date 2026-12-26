package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uptime-app/backend/internal/config"
)

type stub struct{}

func (stub) Register(string, string) (string, string, error) { return "access", "refresh", nil }
func (stub) Login(string, string) (string, string, error)    { return "access", "refresh", nil }
func (stub) Refresh(string) (string, string, error)          { return "new-access", "new-refresh", nil }
func (stub) Logout(string) error                             { return nil }
func TestBrowserSecurityAndValidation(t *testing.T) {
	c := config.Config{Origins: map[string]bool{"https://app.example": true}, CookieSecure: true, RefreshTTL: time.Hour}
	h := newHandler(stub{}, c)
	request := func(method, path, origin, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		if method == http.MethodOptions {
			r.Header.Set("Access-Control-Request-Method", "POST")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := request("OPTIONS", "/auth/login", "https://app.example", "")
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatal(w.Code, w.Header())
	}
	for _, origin := range []string{"", "https://evil.example"} {
		w = request("POST", "/auth/login", origin, `{"email":"test@example.com","password":"password"}`)
		if w.Code != 403 || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal(w.Code, w.Header())
		}
	}
	w = request("POST", "/auth/register", "https://app.example", `{"email":"test@example.com","password":"password"}`)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteNoneMode {
		t.Fatal(cookies)
	}
	for _, body := range []string{`{"email":"bad","password":"password"}`, `{"email":"test@example.com","password":"short"}`, `{"email":"test@example.com","password":"password","extra":1}`, `{"email":"test@example.com","password":"password"}{}`} {
		w = request("POST", "/auth/login", "https://app.example", body)
		if w.Code != 400 {
			t.Fatal(body, w.Code)
		}
	}
}

func TestAccessTokenExpirationAndSignature(t *testing.T) {
	c := config.Config{JWTSecret: "01234567890123456789012345678901", AccessTTL: time.Hour}
	s := &Service{Config: c}
	token, err := s.access(7)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifyAccess(token); err != nil {
		t.Fatal(err)
	}
	other := &Service{Config: config.Config{JWTSecret: "different-secret-0123456789012345"}}
	if _, err = other.VerifyAccess(token); err == nil {
		t.Fatal("accepted token with wrong key")
	}
	s.Config.AccessTTL = -time.Hour
	expired, err := s.access(7)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifyAccess(expired); err == nil {
		t.Fatal("accepted expired token")
	}
}
