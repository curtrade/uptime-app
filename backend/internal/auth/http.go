package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"uptime-app/backend/internal/config"
)

type authService interface {
	Register(string, string) (string, string, error)
	Login(string, string) (string, string, error)
	Refresh(string) (string, string, error)
	Logout(string) error
}
type Handler struct {
	service authService
	config  config.Config
}

func NewHandler(s *Service, c config.Config) http.Handler { return newHandler(s, c) }
func newHandler(s authService, c config.Config) http.Handler {
	h := &Handler{s, c}
	return http.HandlerFunc(h.serve)
}
func (h *Handler) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Origin")
	origin := r.Header.Get("Origin")
	if h.config.Origins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if r.Method == http.MethodOptions {
		w.Header().Add("Vary", "Access-Control-Request-Method")
		w.Header().Add("Vary", "Access-Control-Request-Headers")
		if !h.config.Origins[origin] || r.Header.Get("Access-Control-Request-Method") != "POST" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !h.config.Origins[origin] {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	switch r.URL.Path {
	case "/auth/register", "/auth/login":
		h.credentials(w, r)
	case "/auth/refresh":
		h.refresh(w, r)
	case "/auth/logout":
		h.logout(w, r)
	default:
		http.NotFound(w, r)
	}
}
func (h *Handler) cookie(w http.ResponseWriter, token string, clear bool) {
	same := http.SameSiteLaxMode
	if h.config.CookieSecure {
		same = http.SameSiteNoneMode
	}
	c := &http.Cookie{Name: "refresh_token", Value: token, Path: "/auth", HttpOnly: true, Secure: h.config.CookieSecure, SameSite: same, MaxAge: int(h.config.RefreshTTL.Seconds())}
	if clear {
		c.Value = ""
		c.MaxAge = -1
		c.Expires = time.Unix(1, 0)
	}
	http.SetCookie(w, c)
}
func (h *Handler) credentials(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		http.Error(w, "application/json required", http.StatusUnsupportedMediaType)
		return
	}
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	body.Email = strings.TrimSpace(body.Email)
	parsed, err := mail.ParseAddress(body.Email)
	if err != nil || parsed.Address != body.Email || len(body.Email) > 254 || len(body.Password) < 8 || len(body.Password) > 72 {
		http.Error(w, "invalid email or password", http.StatusBadRequest)
		return
	}
	var access, refresh string
	if r.URL.Path == "/auth/register" {
		access, refresh, err = h.service.Register(body.Email, body.Password)
	} else {
		access, refresh, err = h.service.Login(body.Email, body.Password)
	}
	if err != nil {
		h.error(w, err)
		return
	}
	h.cookie(w, refresh, false)
	status := http.StatusOK
	if r.URL.Path == "/auth/register" {
		status = http.StatusCreated
	}
	writeAccess(w, status, access)
}
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("refresh_token")
	if err != nil || c.Value == "" {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}
	access, refresh, err := h.service.Refresh(c.Value)
	if err != nil {
		if errors.Is(err, ErrToken) {
			h.cookie(w, "", true)
		}
		h.error(w, err)
		return
	}
	h.cookie(w, refresh, false)
	writeAccess(w, http.StatusOK, access)
}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("refresh_token"); err == nil && c.Value != "" {
		if err := h.service.Logout(c.Value); err != nil {
			h.error(w, err)
			return
		}
	}
	h.cookie(w, "", true)
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrCredentials), errors.Is(err, ErrToken):
		http.Error(w, "invalid credentials or session", http.StatusUnauthorized)
	case errors.Is(err, ErrEmailTaken):
		http.Error(w, "email already registered", http.StatusConflict)
	default:
		log.Printf("auth operation failed: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
func writeAccess(w http.ResponseWriter, status int, token string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"access_token": token})
}
