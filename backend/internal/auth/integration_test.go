package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"uptime-app/backend/internal/config"
	"uptime-app/backend/internal/database"
)

func TestPostgresAuthFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	s := &Service{DB: db, Config: config.Config{JWTSecret: "01234567890123456789012345678901", AccessTTL: 24 * time.Hour, RefreshTTL: time.Hour}}
	email := fmt.Sprintf("auth-%d@example.com", time.Now().UnixNano())
	defer db.Where("email = ?", email).Delete(&database.User{})
	access, refresh, err := s.Register(email, "password123")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.VerifyAccess(access)
	if err != nil || claims.ExpiresAt == nil {
		t.Fatal(claims, err)
	}
	if _, _, err = s.Register(strings.ToUpper(email), "password123"); !errors.Is(err, ErrEmailTaken) {
		t.Fatal(err)
	}
	if _, _, err = s.Login(email, "incorrect"); !errors.Is(err, ErrCredentials) {
		t.Fatal(err)
	}
	_, other, err := s.Login(email, "password123")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	var rotated string
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, r, e := s.Refresh(refresh)
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				success++
				rotated = r
			} else if !errors.Is(e, ErrToken) {
				t.Errorf("refresh: %v", e)
			}
		}()
	}
	wg.Wait()
	if success != 1 {
		t.Fatalf("successful rotations: %d", success)
	}
	if _, _, err = s.Refresh(refresh); !errors.Is(err, ErrToken) {
		t.Fatal(err)
	}
	if err = s.Logout(rotated); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Refresh(rotated); !errors.Is(err, ErrToken) {
		t.Fatal(err)
	}
	if err = db.Model(&database.RefreshSession{}).Where("token_hash = ?", hashToken(other)).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Refresh(other); !errors.Is(err, ErrToken) {
		t.Fatal(err)
	}
}
