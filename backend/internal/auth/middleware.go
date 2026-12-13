package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/render"
)

const (
	// CSRFHeader must be on every request that changes state. A browser sends a
	// custom header cross-site only after a CORS preflight, which the API never
	// approves, so a forged form or image cannot carry it.
	CSRFHeader = "X-Admin-Request"
)

type (
	identityKey struct{}

	errorBody struct {
		Error string `json:"error"`
	}
)

// RequireAdmin lets a request through only with the session of a member of the
// admin group: 401 without a session, 403 outside the group, and 403 for a
// request that changes state without CSRFHeader.
func (s *Service) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := s.Authenticate(r)
		if err != nil {
			writeAuthError(w, r, err)
			return
		}

		if !safeMethod(r.Method) && r.Header.Get(CSRFHeader) == "" {
			writeError(w, r, http.StatusForbidden, "missing "+CSRFHeader+" header")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, session)))
	})
}

// Identity returns the session of the admin that RequireAdmin let through.
func Identity(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(identityKey{}).(Session)

	return session, ok
}

func safeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrForbidden) {
		writeError(w, r, http.StatusForbidden, "you are not allowed to use the admin")
		return
	}

	writeError(w, r, http.StatusUnauthorized, "authentication required")
}

func writeError(w http.ResponseWriter, r *http.Request, status int, message string) {
	render.Status(r, status)
	render.JSON(w, r, errorBody{Error: message})
}
