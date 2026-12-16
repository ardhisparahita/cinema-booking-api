package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/gofiber/fiber/v3"
)

// stubAuthService memungkinkan tiap test menentukan hasil service-nya sendiri.
type stubAuthService struct {
	registerFn func(ctx context.Context, req request.RegisterRequest) (*response.AuthResponse, error)
	loginFn    func(ctx context.Context, req request.LoginRequest) (*response.AuthResponse, error)
	refreshFn  func(ctx context.Context, raw string) (*response.TokenResponse, error)
	logoutFn   func(ctx context.Context, raw string) error

	calls int
}

func (s *stubAuthService) Register(ctx context.Context, req request.RegisterRequest) (*response.AuthResponse, error) {
	s.calls++
	return s.registerFn(ctx, req)
}

func (s *stubAuthService) Login(ctx context.Context, req request.LoginRequest) (*response.AuthResponse, error) {
	s.calls++
	return s.loginFn(ctx, req)
}

func (s *stubAuthService) Refresh(ctx context.Context, raw string) (*response.TokenResponse, error) {
	s.calls++
	return s.refreshFn(ctx, raw)
}

func (s *stubAuthService) Logout(ctx context.Context, raw string) error {
	s.calls++
	return s.logoutFn(ctx, raw)
}

func newAuthApp(svc *stubAuthService) *fiber.App {
	// ResponseError menulis log; jangan tampilkan di output test.
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewAuthHandler(svc)

	app := fiber.New()
	app.Post("/register", h.Register)
	app.Post("/login", h.Login)
	app.Post("/refresh", h.Refresh)
	app.Post("/logout", h.Logout)

	return app
}

func postJSON(t *testing.T, app *fiber.App, path, body string) (int, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	return resp.StatusCode, decoded
}

var errUnexpected = errors.New("db down")

const (
	validRegisterBody = `{"name":"Budi","email":"budi@example.com","password":"password123","phone_number":"08123456789"}`
	validLoginBody    = `{"email":"budi@example.com","password":"password123"}`
	validRefreshBody  = `{"refresh_token":"some-token"}`
)

func TestRegisterHandler(t *testing.T) {
	okResponse := &response.AuthResponse{User: response.UserResponse{ID: 1, Email: "budi@example.com", Role: "user"}}

	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"success", validRegisterBody, nil, http.StatusCreated, true},
		{"email already exists", validRegisterBody, appErrors.ErrEmailAlreadyExists, http.StatusConflict, true},
		{"wrapped email already exists", validRegisterBody, fmt.Errorf("register: %w", appErrors.ErrEmailAlreadyExists), http.StatusConflict, true},
		{"unexpected error", validRegisterBody, errUnexpected, http.StatusInternalServerError, true},
		{"invalid json", `{`, nil, http.StatusBadRequest, false},
		{"empty body fails validation", `{}`, nil, http.StatusBadRequest, false},
		{"password too long for bcrypt", fmt.Sprintf(`{"name":"Budi","email":"budi@example.com","password":%q}`, strings.Repeat("a", 73)), nil, http.StatusBadRequest, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubAuthService{
				registerFn: func(_ context.Context, _ request.RegisterRequest) (*response.AuthResponse, error) {
					if tt.svcErr != nil {
						return nil, tt.svcErr
					}
					return okResponse, nil
				},
			}

			status, _ := postJSON(t, newAuthApp(svc), "/register", tt.body)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}

func TestRegisterHandler_PassesFieldsToService(t *testing.T) {
	var got request.RegisterRequest

	svc := &stubAuthService{
		registerFn: func(_ context.Context, req request.RegisterRequest) (*response.AuthResponse, error) {
			got = req
			return &response.AuthResponse{}, nil
		},
	}

	status, _ := postJSON(t, newAuthApp(svc), "/register", validRegisterBody)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201", status)
	}

	if got.Name != "Budi" || got.Email != "budi@example.com" || got.Password != "password123" || got.PhoneNumber != "08123456789" {
		t.Errorf("service received %+v", got)
	}
}

func TestRegisterHandler_ValidationErrorsUseJSONFieldNames(t *testing.T) {
	svc := &stubAuthService{}

	status, body := postJSON(t, newAuthApp(svc), "/register", `{}`)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}

	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data = %#v, want map of field errors", body["data"])
	}

	for _, field := range []string{"name", "email", "password"} {
		if _, ok := data[field]; !ok {
			t.Errorf("missing validation error for %q in %v", field, data)
		}
	}
}

// Regression: sebelumnya semua error login dipetakan ke 401, termasuk error database.
func TestLoginHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"success", validLoginBody, nil, http.StatusOK, true},
		{"invalid credentials", validLoginBody, appErrors.ErrInvalidCredentials, http.StatusUnauthorized, true},
		{"wrapped invalid credentials", validLoginBody, fmt.Errorf("login: %w", appErrors.ErrInvalidCredentials), http.StatusUnauthorized, true},
		{"unexpected error is a 500, not a 401", validLoginBody, errUnexpected, http.StatusInternalServerError, true},
		{"invalid json", `{`, nil, http.StatusBadRequest, false},
		{"invalid email format", `{"email":"nope","password":"x"}`, nil, http.StatusBadRequest, false},
		{"missing password", `{"email":"budi@example.com"}`, nil, http.StatusBadRequest, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubAuthService{
				loginFn: func(_ context.Context, _ request.LoginRequest) (*response.AuthResponse, error) {
					if tt.svcErr != nil {
						return nil, tt.svcErr
					}
					return &response.AuthResponse{}, nil
				},
			}

			status, _ := postJSON(t, newAuthApp(svc), "/login", tt.body)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}

func TestRefreshHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"success", validRefreshBody, nil, http.StatusOK, true},
		{"invalid token", validRefreshBody, appErrors.ErrInvalidToken, http.StatusUnauthorized, true},
		{"refresh token not found", validRefreshBody, appErrors.ErrRefreshNotFound, http.StatusUnauthorized, true},
		{"refresh token expired", validRefreshBody, appErrors.ErrRefreshExpired, http.StatusUnauthorized, true},
		{"refresh token revoked", validRefreshBody, appErrors.ErrRefreshRevoked, http.StatusUnauthorized, true},
		{"token owner not found", validRefreshBody, appErrors.ErrUserNotFound, http.StatusUnauthorized, true},
		{"unexpected error is a 500, not a 401", validRefreshBody, errUnexpected, http.StatusInternalServerError, true},
		{"invalid json", `{`, nil, http.StatusBadRequest, false},
		{"empty refresh token fails validation", `{"refresh_token":""}`, nil, http.StatusBadRequest, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubAuthService{
				refreshFn: func(_ context.Context, _ string) (*response.TokenResponse, error) {
					if tt.svcErr != nil {
						return nil, tt.svcErr
					}
					return &response.TokenResponse{AccessToken: "a", RefreshToken: "r", ExpiresIn: 900}, nil
				},
			}

			status, _ := postJSON(t, newAuthApp(svc), "/refresh", tt.body)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}

func TestLogoutHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"success", validRefreshBody, nil, http.StatusOK, true},
		{"invalid token input", validRefreshBody, appErrors.ErrInvalidTokenInput, http.StatusBadRequest, true},
		{"refresh token not found", validRefreshBody, appErrors.ErrRefreshNotFound, http.StatusBadRequest, true},
		{"unexpected error is a 500", validRefreshBody, errUnexpected, http.StatusInternalServerError, true},
		{"invalid json", `{`, nil, http.StatusBadRequest, false},
		{"empty refresh token fails validation", `{"refresh_token":""}`, nil, http.StatusBadRequest, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubAuthService{
				logoutFn: func(_ context.Context, _ string) error {
					return tt.svcErr
				},
			}

			status, _ := postJSON(t, newAuthApp(svc), "/logout", tt.body)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}
