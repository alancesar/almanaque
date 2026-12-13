package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	httphelper "github.com/zitadel/oidc/v3/pkg/http"
)

const (
	sessionCookie = "admin_session"
	sessionTTL    = 8 * time.Hour
)

type (
	// Session is who is logged in, kept in the cookie. It has no refresh token:
	// when it expires the user logs in again.
	Session struct {
		Subject   string    `json:"sub"`
		Email     string    `json:"email"`
		Name      string    `json:"name"`
		Groups    []string  `json:"groups"`
		ExpiresAt time.Time `json:"exp"`
	}

	sessionStore struct {
		cookies *httphelper.CookieHandler
		now     func() time.Time
	}
)

func newSessionStore(secret string, secure bool, now func() time.Time) *sessionStore {
	return &sessionStore{
		cookies: newCookieHandler(secret, secure, sessionTTL),
		now:     now,
	}
}

// InGroup tells whether the session's owner belongs to group.
func (s Session) InGroup(group string) bool {
	return slices.Contains(s.Groups, group)
}

// save writes the session cookie, valid for sessionTTL from now.
func (s *sessionStore) save(w http.ResponseWriter, session Session) error {
	session.ExpiresAt = s.now().Add(sessionTTL)

	raw, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode session: %w", err)
	}

	if err := s.cookies.SetCookie(w, sessionCookie, string(raw)); err != nil {
		return fmt.Errorf("set session cookie: %w", err)
	}

	return nil
}

// load reads the session of r; any cookie that is missing, forged, tampered
// with or past its expiry is an error.
func (s *sessionStore) load(r *http.Request) (Session, error) {
	raw, err := s.cookies.CheckCookie(r, sessionCookie)
	if err != nil {
		return Session{}, fmt.Errorf("read session cookie: %w", err)
	}

	var session Session
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return Session{}, fmt.Errorf("decode session: %w", err)
	}

	if !s.now().Before(session.ExpiresAt) {
		return Session{}, ErrUnauthenticated
	}

	return session, nil
}

func (s *sessionStore) clear(w http.ResponseWriter) {
	s.cookies.DeleteCookie(w, sessionCookie)
}

// newCookieHandler seals cookies (signed and encrypted) that live for ttl.
func newCookieHandler(secret string, secure bool, ttl time.Duration) *httphelper.CookieHandler {
	opts := []httphelper.CookieHandlerOpt{
		httphelper.WithMaxAge(int(ttl.Seconds())),
		httphelper.WithSameSite(http.SameSiteLaxMode),
	}
	if !secure {
		opts = append(opts, httphelper.WithUnsecure())
	}

	return httphelper.NewCookieHandler(deriveKey(secret, "hash"), deriveKey(secret, "encrypt"), opts...)
}
