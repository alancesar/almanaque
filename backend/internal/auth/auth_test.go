package auth

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testSecret = "0123456789abcdef0123456789abcdef"
	testGroup  = "fifa-admin"
)

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"complete", func(*Config) {}, false},
		{"missing issuer", func(c *Config) { c.Issuer = "" }, true},
		{"missing client secret", func(c *Config) { c.ClientSecret = "" }, true},
		{"missing group", func(c *Config) { c.AdminGroup = "" }, true},
		{"short session secret", func(c *Config) { c.SessionSecret = "short" }, true},
		{"disabled needs nothing", func(c *Config) { *c = Config{Disabled: true} }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := testConfig()
			tt.mutate(&cfg)

			err := cfg.Validate()
			if tt.wantErr != (err != nil) || (err != nil && !errors.Is(err, ErrInvalidConfig)) {
				t.Errorf("Validate() = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigFromEnvBypassIsOffByDefault(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]bool{"": false, "1": false, "false": false, "true": true} {
		cfg := ConfigFromEnv(func(key string) string {
			if key == "ADMIN_AUTH_DISABLED" {
				return value
			}

			return ""
		})

		if cfg.Disabled != want {
			t.Errorf("ADMIN_AUTH_DISABLED=%q: Disabled = %v, want %v", value, cfg.Disabled, want)
		}
	}
}

func TestSessionRoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	store := newSessionStore(testSecret, true, func() time.Time { return now })

	rec := httptest.NewRecorder()
	if err := store.save(rec, Session{Subject: "u1", Email: "a@b.c", Groups: []string{testGroup}}); err != nil {
		t.Fatal(err)
	}

	cookie := rec.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie flags = HttpOnly %v Secure %v SameSite %v", cookie.HttpOnly, cookie.Secure, cookie.SameSite)
	}

	load := func(c *http.Cookie, at time.Time) (Session, error) {
		store.now = func() time.Time { return at }
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.AddCookie(c)

		return store.load(req)
	}

	got, err := load(cookie, now.Add(time.Hour))
	if err != nil || got.Subject != "u1" || !got.InGroup(testGroup) {
		t.Errorf("load = %+v, %v", got, err)
	}

	if _, err := load(cookie, now.Add(sessionTTL+time.Second)); err == nil {
		t.Error("an expired session loaded")
	}

	tamperedVal := []byte(cookie.Value)
	mid := len(tamperedVal) / 2
	if tamperedVal[mid] == 'a' {
		tamperedVal[mid] = 'b'
	} else {
		tamperedVal[mid] = 'a'
	}

	tampered := &http.Cookie{Name: cookie.Name, Value: string(tamperedVal), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
	if _, err := load(tampered, now); err == nil {
		t.Error("a tampered session loaded")
	}

	other := newSessionStore("another-secret-another-secret-12345", true, func() time.Time { return now })

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.AddCookie(cookie)

	if _, err := other.load(req); err == nil {
		t.Error("a session sealed with another secret loaded")
	}
}

func TestRequireAdmin(t *testing.T) {
	t.Parallel()

	svc := testService(t, testConfig())
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := Identity(r.Context()); !ok {
			t.Error("no identity in the context")
		}

		w.WriteHeader(http.StatusOK)
	})
	guarded := svc.RequireAdmin(next)

	admin := loginCookie(t, svc, testGroup)
	outsider := loginCookie(t, svc, "other")
	forged := &http.Cookie{Name: admin.Name, Value: "garbage", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}

	tests := []struct {
		name   string
		method string
		cookie *http.Cookie
		header bool
		want   int
	}{
		{"no credentials", http.MethodGet, nil, false, http.StatusUnauthorized},
		{"forged cookie", http.MethodGet, forged, false, http.StatusUnauthorized},
		{"outside the group", http.MethodGet, outsider, false, http.StatusForbidden},
		{"in the group", http.MethodGet, admin, false, http.StatusOK},
		{"write without the csrf header", http.MethodPost, admin, false, http.StatusForbidden},
		{"write with the csrf header", http.MethodPost, admin, true, http.StatusOK},
		{"write without a session", http.MethodPut, nil, true, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tt.method, "/competitions", nil)
			if tt.cookie != nil {
				req.AddCookie(tt.cookie)
			}

			if tt.header {
				req.Header.Set(CSRFHeader, "1")
			}

			rec := httptest.NewRecorder()
			guarded.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestRequireAdminDisabled(t *testing.T) {
	t.Parallel()

	svc := testService(t, Config{Disabled: true, AdminGroup: testGroup})
	guarded := svc.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	guarded.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 with the bypass on", rec.Code)
	}
}

func TestMe(t *testing.T) {
	t.Parallel()

	svc := testService(t, testConfig())
	routes := svc.Routes()

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("without a session: status = %d, want 401", rec.Code)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me", nil)
	req.AddCookie(loginCookie(t, svc, testGroup))

	rec = httptest.NewRecorder()
	routes.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"email":"a@b.c"`) {
		t.Errorf("with a session: status = %d, body = %q", rec.Code, rec.Body.String())
	}
}

func TestGroupsClaim(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims map[string]any
		want   int
	}{
		{"list of strings", map[string]any{"groups": []any{"a", "b"}}, 2},
		{"ignores non strings", map[string]any{"groups": []any{"a", 3}}, 1},
		{"absent", map[string]any{}, 0},
		{"wrong type", map[string]any{"groups": "a"}, 0},
		{"nil map", nil, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := groupsClaim(tt.claims); len(got) != tt.want {
				t.Errorf("groupsClaim = %v, want %d groups", got, tt.want)
			}
		})
	}
}

func testConfig() Config {
	return Config{
		Issuer:        "https://id.example.com",
		ClientID:      "client",
		ClientSecret:  "secret",
		RedirectURL:   "https://admin.example.com/api/admin/auth/callback",
		AdminGroup:    testGroup,
		SessionSecret: testSecret,
	}
}

func testService(t *testing.T, cfg Config) *Service {
	t.Helper()

	svc, err := NewService(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	return svc
}

// loginCookie logs in the given groups and returns the cookie the browser
// would store.
func loginCookie(t *testing.T, svc *Service, groups ...string) *http.Cookie {
	t.Helper()

	rec := httptest.NewRecorder()
	if err := svc.sessions.save(rec, Session{Subject: "u1", Email: "a@b.c", Name: "A", Groups: groups}); err != nil {
		t.Fatalf("save session: %v", err)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}

	return cookies[0]
}
