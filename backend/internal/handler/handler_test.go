package handler_test

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/pkg/apperr"

	"github.com/go-chi/chi/v5"
)

func TestResponder_Respond(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		value      any
		err        error
		wantStatus int
		wantBody   string
	}{
		{"value", map[string]int{"a": 1}, nil, http.StatusOK, `{"a":1}`},
		{"not found", nil, apperr.ErrRecordNotFound, http.StatusNotFound, `{"error":"not found"}`},
		{"wrapped not found", nil, errors.Join(errors.New("ctx"), apperr.ErrRecordNotFound), http.StatusNotFound, `{"error":"not found"}`},
		{"invalid param", nil, handler.ErrInvalidParam, http.StatusBadRequest, `{"error":"invalid parameter"}`},
		{"invalid input", nil, apperr.ErrInvalidInput, http.StatusBadRequest, `{"error":"invalid input"}`},
		{"unavailable source", nil, fmt.Errorf("%w: GET https://source", apperr.ErrUnavailable), http.StatusBadGateway, `{"error":"source unavailable"}`},
		{"unexpected", nil, errors.New("db down"), http.StatusInternalServerError, `{"error":"internal error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))).Respond(rec, req, tt.value, tt.err)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestRespondList_NilIsEmptyArray(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	var items []string

	handler.RespondList(handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))), rec, req, items, nil)

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestURLUint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw     string
		want    uint
		wantErr bool
	}{
		{"255711", 255711, false},
		{"0", 0, false},
		{"abc", 0, true},
		{"-1", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()

			var (
				got uint
				err error
			)

			router := chi.NewRouter()
			router.Get("/{id}", func(_ http.ResponseWriter, r *http.Request) {
				got, err = handler.URLUint(r, "id")
			})
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+tt.raw, nil))

			if tt.wantErr {
				if !errors.Is(err, handler.ErrInvalidParam) {
					t.Fatalf("err = %v, want ErrInvalidParam", err)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Errorf("got (%d, %v), want (%d, nil)", got, err, tt.want)
			}
		})
	}
}

func TestQueryUint(t *testing.T) {
	t.Parallel()

	t.Run("absent is nil", func(t *testing.T) {
		t.Parallel()

		got, err := handler.QueryUint(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?other=1", nil), "id")
		if err != nil || got != nil {
			t.Errorf("got (%v, %v), want (nil, nil)", got, err)
		}
	})

	t.Run("zero is a value", func(t *testing.T) {
		t.Parallel()

		got, err := handler.QueryUint(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?id=0", nil), "id")
		if err != nil || got == nil || *got != 0 {
			t.Errorf("got (%v, %v), want (&0, nil)", got, err)
		}
	})

	t.Run("garbage is invalid", func(t *testing.T) {
		t.Parallel()

		_, err := handler.QueryUint(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?id=x", nil), "id")
		if !errors.Is(err, handler.ErrInvalidParam) {
			t.Errorf("err = %v, want ErrInvalidParam", err)
		}
	})
}
