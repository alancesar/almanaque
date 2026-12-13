package auth

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	"github.com/zitadel/oidc/v3/pkg/oidc"
)

type (
	profile struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
)

// Routes returns the login routes, to be mounted at /admin/auth. They are the
// only admin routes that do not go through RequireAdmin.
func (s *Service) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/login", s.login)
	r.Get("/callback", s.callback)
	r.Post("/logout", s.logout)
	r.Get("/me", s.me)

	return r
}

// login sends the browser to the identity provider.
func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Disabled {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	provider, err := s.relyingParty(r.Context())
	if err != nil {
		s.logger.ErrorContext(r.Context(), "login", "error", err)
		writeError(w, r, http.StatusBadGateway, "identity provider unavailable")

		return
	}

	rp.AuthURLHandler(randomState, provider)(w, r)
}

// callback finishes the login: it exchanges the code, checks the admin group
// and opens the session.
func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	provider, err := s.relyingParty(r.Context())
	if err != nil {
		s.logger.ErrorContext(r.Context(), "login callback", "error", err)
		writeError(w, r, http.StatusBadGateway, "identity provider unavailable")

		return
	}

	rp.CodeExchangeHandler(s.onTokens, provider)(w, r)
}

func (s *Service) onTokens(w http.ResponseWriter, r *http.Request, tokens *oidc.Tokens[*oidc.IDTokenClaims], _ string, _ rp.RelyingParty) {
	session := sessionFromClaims(tokens.IDTokenClaims)

	if !session.InGroup(s.cfg.AdminGroup) {
		s.logger.WarnContext(r.Context(), "login refused: not in the admin group", "sub", session.Subject)
		writeError(w, r, http.StatusForbidden, "you are not allowed to use the admin")

		return
	}

	if err := s.sessions.save(w, session); err != nil {
		s.logger.ErrorContext(r.Context(), "open session", "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal error")

		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

// logout ends the session of this browser.
func (s *Service) logout(w http.ResponseWriter, _ *http.Request) {
	if !s.cfg.Disabled {
		s.sessions.clear(w)
	}

	w.WriteHeader(http.StatusNoContent)
}

// me tells who is logged in, so the admin can tell a session from a missing one.
func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	session, err := s.Authenticate(r)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}

	render.JSON(w, r, profile{Email: session.Email, Name: session.Name})
}

func sessionFromClaims(claims *oidc.IDTokenClaims) Session {
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}

	return Session{
		Subject: claims.Subject,
		Email:   claims.Email,
		Name:    name,
		Groups:  groupsClaim(claims.Claims),
	}
}

// groupsClaim reads the "groups" claim, which the provider sends as a list of
// strings; anything else is no groups.
func groupsClaim(claims map[string]any) []string {
	list, ok := claims["groups"].([]any)
	if !ok {
		return nil
	}

	groups := make([]string, 0, len(list))

	for _, item := range list {
		if group, ok := item.(string); ok {
			groups = append(groups, group)
		}
	}

	return groups
}

func randomState() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)

	return hex.EncodeToString(buf)
}
