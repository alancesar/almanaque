// Package auth protects the admin API: an OIDC login against the identity
// provider (Pocket ID), a signed and encrypted session cookie, and the
// middleware that lets only members of the admin group through. It fails closed:
// without a complete configuration the API refuses to start, unless the
// explicit development bypass is on.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
)

const (
	minSecretLength = 32
	stateCookieTTL  = 10 * time.Minute

	devEmail = "dev@localhost"
	devName  = "Desenvolvimento"
)

var (
	// ErrUnauthenticated is what Authenticate returns for a request without a
	// valid session.
	ErrUnauthenticated = errors.New("not authenticated")

	// ErrForbidden is what Authenticate returns for a valid session of someone
	// outside the admin group.
	ErrForbidden = errors.New("not in the admin group")

	// ErrInvalidConfig is what Config.Validate returns for a missing or weak
	// setting.
	ErrInvalidConfig = errors.New("invalid auth config")

	scopes = []string{"openid", "email", "profile", "groups"}
)

type (
	// Config is the authentication setup, read from the environment.
	Config struct {
		// Issuer is the identity provider's URL (Pocket ID).
		Issuer string
		// ClientID and ClientSecret identify this API as a confidential client.
		ClientID     string
		ClientSecret string
		// RedirectURL is the callback the provider sends the browser back to:
		// the admin's origin plus /api/admin/auth/callback.
		RedirectURL string
		// AdminGroup is the group whose members may use the admin.
		AdminGroup string
		// SessionSecret derives the keys that sign and encrypt the cookies.
		SessionSecret string
		// Disabled turns the whole check off, for local development only.
		Disabled bool
	}

	// Service is the admin authentication: the login routes and the middleware.
	Service struct {
		cfg      Config
		logger   *slog.Logger
		sessions *sessionStore
		state    *httphelper.CookieHandler

		mu       sync.Mutex
		provider rp.RelyingParty
	}
)

// NewService validates cfg and returns the Service. It does not contact the
// identity provider: that happens on the first login, so the API starts (and
// the public routes keep working) while the provider is down.
func NewService(cfg Config, logger *slog.Logger) (*Service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	if cfg.Disabled {
		logger.Warn("ADMIN AUTH DISABLED: /api/admin is open to anyone; never use this outside local development")

		return &Service{cfg: cfg, logger: logger}, nil
	}

	secure := strings.HasPrefix(cfg.RedirectURL, "https://")

	return &Service{
		cfg:      cfg,
		logger:   logger,
		sessions: newSessionStore(cfg.SessionSecret, secure, time.Now),
		state:    newCookieHandler(cfg.SessionSecret, secure, stateCookieTTL),
	}, nil
}

// Validate reports the first setting that is missing or too weak. A disabled
// configuration needs nothing.
func (c Config) Validate() error {
	if c.Disabled {
		return nil
	}

	required := []struct{ name, value string }{
		{"OIDC_ISSUER", c.Issuer},
		{"OIDC_CLIENT_ID", c.ClientID},
		{"OIDC_CLIENT_SECRET", c.ClientSecret},
		{"OIDC_REDIRECT_URL", c.RedirectURL},
		{"OIDC_ADMIN_GROUP", c.AdminGroup},
	}

	for _, field := range required {
		if field.value == "" {
			return fmt.Errorf("%w: %s is required (or set ADMIN_AUTH_DISABLED=true for local development)",
				ErrInvalidConfig, field.name)
		}
	}

	if len(c.SessionSecret) < minSecretLength {
		return fmt.Errorf("%w: SESSION_SECRET must have at least %d characters", ErrInvalidConfig, minSecretLength)
	}

	return nil
}

// Authenticate returns the session behind r: ErrUnauthenticated without a valid
// one, ErrForbidden when its owner is not in the admin group. With the
// development bypass it returns a fixed admin.
func (s *Service) Authenticate(r *http.Request) (Session, error) {
	if s.cfg.Disabled {
		return Session{Email: devEmail, Name: devName, Groups: []string{s.cfg.AdminGroup}}, nil
	}

	session, err := s.sessions.load(r)
	if err != nil {
		return Session{}, ErrUnauthenticated
	}

	if !session.InGroup(s.cfg.AdminGroup) {
		return session, ErrForbidden
	}

	return session, nil
}

// relyingParty returns the OIDC client, running the provider's discovery on the
// first call that succeeds.
func (s *Service) relyingParty(ctx context.Context) (rp.RelyingParty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.provider != nil {
		return s.provider, nil
	}

	provider, err := rp.NewRelyingPartyOIDC(ctx,
		s.cfg.Issuer, s.cfg.ClientID, s.cfg.ClientSecret, s.cfg.RedirectURL, scopes,
		rp.WithPKCE(s.state),
	)
	if err != nil {
		return nil, fmt.Errorf("discover identity provider: %w", err)
	}

	s.provider = provider

	return provider, nil
}

// ConfigFromEnv reads the configuration through getenv (os.Getenv in main).
// ADMIN_AUTH_DISABLED is the development bypass and is off unless it is "true".
func ConfigFromEnv(getenv func(string) string) Config {
	return Config{
		Issuer:        getenv("OIDC_ISSUER"),
		ClientID:      getenv("OIDC_CLIENT_ID"),
		ClientSecret:  getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:   getenv("OIDC_REDIRECT_URL"),
		AdminGroup:    getenv("OIDC_ADMIN_GROUP"),
		SessionSecret: getenv("SESSION_SECRET"),
		Disabled:      getenv("ADMIN_AUTH_DISABLED") == "true",
	}
}

// deriveKey turns the session secret into a key for one purpose.
func deriveKey(secret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(purpose))

	return mac.Sum(nil)
}
