package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"uptime-app/backend/internal/config"
	"uptime-app/backend/internal/database"
)

var ErrCredentials = errors.New("invalid credentials")
var ErrToken = errors.New("invalid refresh token")
var ErrEmailTaken = errors.New("email already registered")

type Service struct {
	DB     *gorm.DB
	Config config.Config
}

func hashToken(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func (s *Service) access(id uint64) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: fmt.Sprint(id), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.Config.AccessTTL))}).SignedString([]byte(s.Config.JWTSecret))
}
func (s *Service) VerifyAccess(token string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) { return []byte(s.Config.JWTSecret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return claims, err
}
func (s *Service) session(tx *gorm.DB, id uint64) (string, error) {
	t, err := newToken()
	if err != nil {
		return "", err
	}
	err = tx.Create(&database.RefreshSession{UserID: id, TokenHash: hashToken(t), ExpiresAt: time.Now().Add(s.Config.RefreshTTL)}).Error
	return t, err
}
func (s *Service) Register(email, password string) (string, string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", "", err
	}
	var access, refresh string
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		u := database.User{Email: strings.ToLower(email), PasswordHash: string(hashed)}
		if err := tx.Create(&u).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrEmailTaken
			}
			return err
		}
		var err error
		access, err = s.access(u.ID)
		if err != nil {
			return err
		}
		refresh, err = s.session(tx, u.ID)
		return err
	})
	return access, refresh, err
}
func (s *Service) Login(email, password string) (string, string, error) {
	var u database.User
	err := s.DB.Where("lower(email) = ?", strings.ToLower(email)).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", ErrCredentials
	}
	if err != nil {
		return "", "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", "", ErrCredentials
	}
	access, err := s.access(u.ID)
	if err != nil {
		return "", "", err
	}
	refresh, err := s.session(s.DB, u.ID)
	return access, refresh, err
}
func (s *Service) Refresh(token string) (string, string, error) {
	var access, refresh string
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var row struct{ UserID uint64 }
		result := tx.Raw("DELETE FROM refresh_sessions WHERE token_hash = ? AND expires_at > now() RETURNING user_id", hashToken(token)).Scan(&row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrToken
		}
		var err error
		access, err = s.access(row.UserID)
		if err != nil {
			return err
		}
		refresh, err = s.session(tx, row.UserID)
		return err
	})
	return access, refresh, err
}
func (s *Service) Logout(token string) error {
	return s.DB.Where("token_hash = ?", hashToken(token)).Delete(&database.RefreshSession{}).Error
}
