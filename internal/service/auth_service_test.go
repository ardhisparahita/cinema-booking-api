package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	appjwt "github.com/ardhisparahita/cinema-booking-api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

const (
	authTestSecret = "test-secret-at-least-32-characters-long"
	authTestIssuer = "cinema-booking-api"
	accessTTL      = 15 * time.Minute
	refreshTTL     = 24 * time.Hour
)

func newTestJWTManager() *appjwt.Manager {
	return appjwt.NewManager(authTestSecret, authTestIssuer)
}

func newAuthService(repo *fakeUserRepo) service.AuthService {
	return service.NewAuthService(repo, *newTestJWTManager(), accessTTL, refreshTTL)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func mustHash(t *testing.T, raw string) string {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	return string(hash)
}

func TestRegister_Success(t *testing.T) {
	repo := newFakeUserRepo()
	svc := newAuthService(repo)

	res, err := svc.Register(context.Background(), request.RegisterRequest{
		Name:        "Budi",
		Email:       "budi@example.com",
		Password:    "password123",
		PhoneNumber: "08123456789",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repo.createdUsers) != 1 {
		t.Fatalf("created users = %d, want 1", len(repo.createdUsers))
	}

	user := repo.createdUsers[0]

	// Regression: phone_number sebelumnya tidak ikut disimpan.
	if user.PhoneNumber != "08123456789" {
		t.Errorf("PhoneNumber = %q, want 08123456789", user.PhoneNumber)
	}
	if user.Role != "user" {
		t.Errorf("Role = %q, want user", user.Role)
	}
	if user.Password == "password123" {
		t.Errorf("password must be hashed, got plain text")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("password123")); err != nil {
		t.Errorf("stored hash does not match password: %v", err)
	}

	if res.User.Email != "budi@example.com" || res.User.Role != "user" {
		t.Errorf("unexpected user response: %+v", res.User)
	}

	// Regression: phone_number dulu tersimpan tapi selalu kosong di response.
	if res.User.PhoneNumber != "08123456789" {
		t.Errorf("response PhoneNumber = %q, want 08123456789", res.User.PhoneNumber)
	}

	claims, err := newTestJWTManager().ParseAccessToken(res.Tokens.AccessToken)
	if err != nil {
		t.Fatalf("access token is not valid: %v", err)
	}
	if claims.UserID != res.User.ID || claims.Role != "user" {
		t.Errorf("unexpected claims: %+v", claims)
	}

	if res.Tokens.ExpiresIn != int64(accessTTL.Seconds()) {
		t.Errorf("ExpiresIn = %d, want %d", res.Tokens.ExpiresIn, int64(accessTTL.Seconds()))
	}

	if len(repo.createdRefresh) != 1 {
		t.Fatalf("created refresh tokens = %d, want 1", len(repo.createdRefresh))
	}

	stored := repo.createdRefresh[0]
	if stored.Token == res.Tokens.RefreshToken {
		t.Errorf("refresh token must be stored hashed, not as raw value")
	}
	if stored.Token != sha256Hex(res.Tokens.RefreshToken) {
		t.Errorf("stored refresh token is not the sha256 of the returned token")
	}
	if stored.UserID != res.User.ID {
		t.Errorf("refresh token UserID = %d, want %d", stored.UserID, res.User.ID)
	}

	remaining := time.Until(stored.ExpiresAt)
	if remaining < refreshTTL-time.Minute || remaining > refreshTTL+time.Minute {
		t.Errorf("refresh token expires in %v, want about %v", remaining, refreshTTL)
	}
}

func TestRegister_Errors(t *testing.T) {
	t.Run("email already exists", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.addUser(&models.User{ID: 1, Email: "budi@example.com"})
		svc := newAuthService(repo)

		_, err := svc.Register(context.Background(), request.RegisterRequest{
			Name: "Budi", Email: "budi@example.com", Password: "password123",
		})
		if !errors.Is(err, appErrors.ErrEmailAlreadyExists) {
			t.Fatalf("error = %v, want ErrEmailAlreadyExists", err)
		}

		if len(repo.createdUsers) != 0 {
			t.Errorf("no user should be created")
		}
	})

	t.Run("unexpected lookup error is passed through", func(t *testing.T) {
		dbErr := errors.New("db down")
		repo := newFakeUserRepo()
		repo.findEmailErr = dbErr
		svc := newAuthService(repo)

		_, err := svc.Register(context.Background(), request.RegisterRequest{
			Name: "Budi", Email: "budi@example.com", Password: "password123",
		})
		if !errors.Is(err, dbErr) {
			t.Fatalf("error = %v, want %v", err, dbErr)
		}

		if len(repo.createdUsers) != 0 {
			t.Errorf("no user should be created")
		}
	})
}

func TestLogin_Success(t *testing.T) {
	repo := newFakeUserRepo()
	repo.addUser(&models.User{
		ID:          5,
		Name:        "Admin",
		Email:       "admin@example.com",
		Password:    mustHash(t, "password123"),
		PhoneNumber: "08111222333",
		Role:        "admin",
	})
	svc := newAuthService(repo)

	res, err := svc.Login(context.Background(), request.LoginRequest{
		Email:    "admin@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := newTestJWTManager().ParseAccessToken(res.Tokens.AccessToken)
	if err != nil {
		t.Fatalf("access token is not valid: %v", err)
	}
	if claims.UserID != 5 || claims.Role != "admin" {
		t.Errorf("unexpected claims: %+v", claims)
	}

	if res.User.PhoneNumber != "08111222333" {
		t.Errorf("response PhoneNumber = %q, want 08111222333", res.User.PhoneNumber)
	}

	if len(repo.createdRefresh) != 1 {
		t.Fatalf("created refresh tokens = %d, want 1", len(repo.createdRefresh))
	}
}

func TestLogin_Errors(t *testing.T) {
	newRepo := func(t *testing.T) *fakeUserRepo {
		repo := newFakeUserRepo()
		repo.addUser(&models.User{
			ID:       5,
			Email:    "admin@example.com",
			Password: mustHash(t, "password123"),
			Role:     "admin",
		})
		return repo
	}

	t.Run("wrong password", func(t *testing.T) {
		repo := newRepo(t)
		_, err := newAuthService(repo).Login(context.Background(), request.LoginRequest{
			Email: "admin@example.com", Password: "wrong-password",
		})
		if !errors.Is(err, appErrors.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}

		if len(repo.createdRefresh) != 0 {
			t.Errorf("no refresh token should be issued")
		}
	})

	// Email tidak terdaftar tidak boleh dibedakan dari password salah
	// (mencegah user enumeration).
	t.Run("unknown email maps to invalid credentials", func(t *testing.T) {
		_, err := newAuthService(newRepo(t)).Login(context.Background(), request.LoginRequest{
			Email: "nobody@example.com", Password: "password123",
		})
		if !errors.Is(err, appErrors.ErrInvalidCredentials) {
			t.Fatalf("error = %v, want ErrInvalidCredentials", err)
		}
		if errors.Is(err, appErrors.ErrUserNotFound) {
			t.Errorf("ErrUserNotFound must not leak to the caller")
		}
	})

	t.Run("unexpected lookup error is not hidden as invalid credentials", func(t *testing.T) {
		dbErr := errors.New("db down")
		repo := newRepo(t)
		repo.findEmailErr = dbErr

		_, err := newAuthService(repo).Login(context.Background(), request.LoginRequest{
			Email: "admin@example.com", Password: "password123",
		})
		if !errors.Is(err, dbErr) {
			t.Fatalf("error = %v, want %v", err, dbErr)
		}
		if errors.Is(err, appErrors.ErrInvalidCredentials) {
			t.Errorf("db error must not be reported as invalid credentials")
		}
	})
}

func TestRefresh_Success(t *testing.T) {
	const raw = "old-raw-refresh-token"
	oldHash := sha256Hex(raw)

	repo := newFakeUserRepo()
	repo.addUser(&models.User{ID: 3, Email: "budi@example.com", Role: "user"})
	repo.refreshTokens[oldHash] = &models.RefreshToken{UserID: 3, Token: oldHash}
	svc := newAuthService(repo)

	res, err := svc.Refresh(context.Background(), raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := newTestJWTManager().ParseAccessToken(res.AccessToken)
	if err != nil {
		t.Fatalf("access token is not valid: %v", err)
	}
	if claims.UserID != 3 || claims.Role != "user" {
		t.Errorf("unexpected claims: %+v", claims)
	}

	if res.RefreshToken == raw {
		t.Errorf("refresh token must be rotated")
	}

	if len(repo.revoked) != 1 || repo.revoked[0] != oldHash {
		t.Errorf("revoked = %v, want [%s]", repo.revoked, oldHash)
	}

	if len(repo.createdRefresh) != 1 || repo.createdRefresh[0].Token != sha256Hex(res.RefreshToken) {
		t.Errorf("the new refresh token must be stored hashed: %+v", repo.createdRefresh)
	}
}

func TestRefresh_Errors(t *testing.T) {
	t.Run("empty token", func(t *testing.T) {
		_, err := newAuthService(newFakeUserRepo()).Refresh(context.Background(), "")
		if !errors.Is(err, appErrors.ErrInvalidToken) {
			t.Fatalf("error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		_, err := newAuthService(newFakeUserRepo()).Refresh(context.Background(), "never-issued")
		if !errors.Is(err, appErrors.ErrRefreshNotFound) {
			t.Fatalf("error = %v, want ErrRefreshNotFound", err)
		}
	})

	t.Run("token owner no longer exists", func(t *testing.T) {
		const raw = "orphan-token"
		hash := sha256Hex(raw)

		repo := newFakeUserRepo()
		repo.refreshTokens[hash] = &models.RefreshToken{UserID: 77, Token: hash}

		_, err := newAuthService(repo).Refresh(context.Background(), raw)
		if !errors.Is(err, appErrors.ErrUserNotFound) {
			t.Fatalf("error = %v, want ErrUserNotFound", err)
		}

		if len(repo.revoked) != 0 {
			t.Errorf("token must not be revoked when refresh fails")
		}
	})
}

func TestLogout(t *testing.T) {
	t.Run("empty token", func(t *testing.T) {
		err := newAuthService(newFakeUserRepo()).Logout(context.Background(), "")
		if !errors.Is(err, appErrors.ErrInvalidTokenInput) {
			t.Fatalf("error = %v, want ErrInvalidTokenInput", err)
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		err := newAuthService(newFakeUserRepo()).Logout(context.Background(), "never-issued")
		if !errors.Is(err, appErrors.ErrRefreshNotFound) {
			t.Fatalf("error = %v, want ErrRefreshNotFound", err)
		}
	})

	t.Run("revokes the hashed token", func(t *testing.T) {
		const raw = "logout-token"
		hash := sha256Hex(raw)

		repo := newFakeUserRepo()
		repo.refreshTokens[hash] = &models.RefreshToken{UserID: 1, Token: hash}

		if err := newAuthService(repo).Logout(context.Background(), raw); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(repo.revoked) != 1 || repo.revoked[0] != hash {
			t.Errorf("revoked = %v, want [%s]", repo.revoked, hash)
		}
	})
}
