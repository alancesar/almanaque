package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"almanaque/pkg/apperr"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

var (
	// ErrInvalidParam is what URLUint and QueryUint return for an ID that is
	// not a non-negative integer.
	ErrInvalidParam = errors.New("invalid parameter")
)

type (
	// Responder renders usecase results as JSON and maps their errors to HTTP
	// statuses, logging the ones that are the server's fault.
	Responder struct {
		logger *slog.Logger
	}

	errorBody struct {
		Error string `json:"error"`
	}
)

// NewResponder returns a Responder that logs unexpected errors to logger.
func NewResponder(logger *slog.Logger) *Responder {
	return &Responder{
		logger: logger,
	}
}

// Respond renders value as JSON with status 200, or the error err maps to.
func (rs Responder) Respond(w http.ResponseWriter, r *http.Request, value any, err error) {
	if err != nil {
		rs.Error(w, r, err)
		return
	}

	render.JSON(w, r, value)
}

// RespondStatus renders value as JSON with status, or the error err maps to.
func (rs Responder) RespondStatus(w http.ResponseWriter, r *http.Request, status int, value any, err error) {
	if err != nil {
		rs.Error(w, r, err)
		return
	}

	render.Status(r, status)
	render.JSON(w, r, value)
}

// Error renders err as a JSON body: 400 for an invalid parameter or input,
// 404 for a record that does not exist, 409 for a conflict with the current
// state, 502 for an outside source that did not answer, 500 for anything else.
func (rs Responder) Error(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidParam), errors.Is(err, apperr.ErrInvalidInput):
		rs.write(w, r, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperr.ErrRecordNotFound):
		rs.write(w, r, http.StatusNotFound, "not found")
	case errors.Is(err, apperr.ErrConflict):
		rs.write(w, r, http.StatusConflict, err.Error())
	case errors.Is(err, apperr.ErrUnavailable):
		rs.logger.WarnContext(r.Context(), "source unavailable",
			"method", r.Method, "path", r.URL.Path, "error", err)
		rs.write(w, r, http.StatusBadGateway, apperr.ErrUnavailable.Error())
	default:
		rs.logger.ErrorContext(r.Context(), "request failed",
			"method", r.Method, "path", r.URL.Path, "error", err)
		rs.write(w, r, http.StatusInternalServerError, "internal error")
	}
}

func (rs Responder) write(w http.ResponseWriter, r *http.Request, status int, message string) {
	render.Status(r, status)
	render.JSON(w, r, errorBody{Error: message})
}

// RespondList is Respond for slices: a nil slice renders as [], never null,
// so clients can iterate without a nil check.
func RespondList[T any](rs *Responder, w http.ResponseWriter, r *http.Request, items []T, err error) {
	if items == nil {
		items = []T{}
	}

	rs.Respond(w, r, items, err)
}

// URLUint parses the URL parameter name as an ID.
func URLUint(r *http.Request, name string) (uint, error) {
	return parseUint(name, chi.URLParam(r, name))
}

// QueryUint parses the optional query parameter name as an ID. It returns nil
// when the parameter is absent, since 0 is a real ID.
func QueryUint(r *http.Request, name string) (*uint, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil //nolint:nilnil // absent is a valid answer, distinct from 0
	}

	value, err := parseUint(name, raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

// QueryBool parses the optional query parameter name as a boolean ("true",
// "1", "false", "0"...). An absent parameter is false.
func QueryBool(r *http.Request, name string) (bool, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return false, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%w: %s must be a boolean", ErrInvalidParam, name)
	}

	return value, nil
}

func parseUint(name, raw string) (uint, error) {
	value, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return 0, fmt.Errorf("%w: %s must be a non-negative integer", ErrInvalidParam, name)
	}

	return uint(value), nil
}
