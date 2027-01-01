package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/observability"
)

func TestSecurityHeadersAndCORS(t *testing.T) {
	handler := SecureHeaders(CORS([]string{"http://localhost:5173"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing X-Frame-Options header")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatal("allowed origin missing")
	}

	reqEvil := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	reqEvil.Header.Set("Origin", "https://evil.example")
	recEvil := httptest.NewRecorder()
	handler.ServeHTTP(recEvil, reqEvil)
	if recEvil.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("disallowed origin must not receive CORS allow header")
	}
}

func TestRateLimiterReturns429(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "127.0.0.1:50000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if i < 2 && rec.Code != 200 {
			t.Fatalf("expected 200 on request %d, got %d", i+1, rec.Code)
		}
		if i == 2 && rec.Code != 429 {
			t.Fatalf("expected 429 on request 3, got %d", rec.Code)
		}
	}
}

func TestRecoverHidesPanicStack(t *testing.T) {
	logger := observability.NewLogger("error", "test", "testing")
	h := RequestID(Recover(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret-db-password-boom")
	})))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret-db-password-boom") || strings.Contains(rec.Body.String(), "goroutine") {
		t.Fatalf("panic recovery leaked internal details: %s", rec.Body.String())
	}
}

func TestDevIdentityFailsClosedOutsideDev(t *testing.T) {
	cfg := &configuration.Config{AppEnv: "production", EnableDevIdentityHeader: false}
	h := DevIdentity(cfg, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("X-Dev-User-Id", "22222222-2222-4222-8222-222222222201")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("expected 401 in production, got %d", rec.Code)
	}
}

func TestDualRateLimitOfficeNATAndAuthSeparation(t *testing.T) {
	h := DualRateLimit(2, 2, 10, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Two authenticated users sharing the SAME office NAT IP get independent business API quotas.
	for i := 0; i < 2; i++ {
		r1 := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
		r1.RemoteAddr = "203.0.113.10:1234"
		r1.AddCookie(&http.Cookie{Name: "projectos_session", Value: "session-user-alpha-1111"})
		w1 := httptest.NewRecorder()
		h.ServeHTTP(w1, r1)
		if w1.Code != 200 {
			t.Fatalf("user A req %d expected 200, got %d", i+1, w1.Code)
		}
	}
	// User A 3rd request hits 429 with Retry-After header.
	rA3 := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	rA3.RemoteAddr = "203.0.113.10:1234"
	rA3.AddCookie(&http.Cookie{Name: "projectos_session", Value: "session-user-alpha-1111"})
	wA3 := httptest.NewRecorder()
	h.ServeHTTP(wA3, rA3)
	if wA3.Code != 429 || wA3.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 + Retry-After for user A, got %d (Retry-After=%q)", wA3.Code, wA3.Header().Get("Retry-After"))
	}
	// User B on the exact same office IP still gets 200!
	rB := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	rB.RemoteAddr = "203.0.113.10:5678"
	rB.AddCookie(&http.Cookie{Name: "projectos_session", Value: "session-user-beta-2222"})
	wB := httptest.NewRecorder()
	h.ServeHTTP(wB, rB)
	if wB.Code != 200 {
		t.Fatalf("user B on shared office IP expected 200, got %d", wB.Code)
	}

	// Auth-sensitive endpoint still enforces strict per-IP limit independently.
	for i := 0; i < 3; i++ {
		ra := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		ra.RemoteAddr = "198.51.100.77:9999"
		wa := httptest.NewRecorder()
		h.ServeHTTP(wa, ra)
		if i < 2 && wa.Code != 200 {
			t.Fatalf("auth req %d expected 200, got %d", i+1, wa.Code)
		}
		if i == 2 && (wa.Code != 429 || wa.Header().Get("Retry-After") == "") {
			t.Fatalf("auth req 3 expected 429 + Retry-After, got %d", wa.Code)
		}
	}

	// Health endpoint bypasses throttling.
	rh := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rh.RemoteAddr = "203.0.113.10:1234"
	wh := httptest.NewRecorder()
	h.ServeHTTP(wh, rh)
	if wh.Code != 200 {
		t.Fatalf("health check expected 200, got %d", wh.Code)
	}
}
