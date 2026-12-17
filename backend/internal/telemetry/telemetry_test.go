package telemetry

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestConfigFromEnv(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantEnabled bool
		wantAuth    string
	}{
		{name: "empty", env: map[string]string{}},
		{
			name: "endpoint without credentials",
			env:  map[string]string{EnvEndpoint: "https://otel.example.org"},
		},
		{
			name: "user and password",
			env: map[string]string{
				EnvEndpoint: "https://otel.example.org/",
				EnvUser:     "u",
				EnvPassword: "p",
			},
			wantEnabled: true,
			wantAuth:    "Basic dTpw",
		},
		{
			name: "standard headers win",
			env: map[string]string{
				EnvEndpoint: "https://otel.example.org",
				EnvHeaders:  "Authorization=Bearer x",
				EnvUser:     "u",
				EnvPassword: "p",
			},
			wantEnabled: true,
			wantAuth:    "Bearer x",
		},
		{
			name: "credentials without endpoint",
			env:  map[string]string{EnvUser: "u", EnvPassword: "p"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{EnvEndpoint, EnvHeaders, EnvUser, EnvPassword} {
				t.Setenv(key, tt.env[key])
			}

			cfg, enabled := ConfigFromEnv()
			if enabled != tt.wantEnabled {
				t.Fatalf("enabled = %v, want %v", enabled, tt.wantEnabled)
			}

			if tt.wantEnabled {
				if cfg.Headers["Authorization"] != tt.wantAuth {
					t.Errorf("Authorization = %q, want %q", cfg.Headers["Authorization"], tt.wantAuth)
				}

				if cfg.Endpoint != "https://otel.example.org" {
					t.Errorf("Endpoint = %q", cfg.Endpoint)
				}
			}
		})
	}
}

//nolint:paralleltest // t.Setenv forbids t.Parallel.
func TestSetup_DisabledIsNoop(t *testing.T) {
	for _, key := range []string{EnvEndpoint, EnvHeaders, EnvUser, EnvPassword} {
		t.Setenv(key, "")
	}

	telem, err := Setup(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}

	if telem.Enabled() {
		t.Error("Enabled() should be false when disabled")
	}

	if telem.LogHandler() != nil {
		t.Error("LogHandler should be nil when disabled")
	}

	telem.Shutdown()
}

//nolint:paralleltest // mutates global otel TracerProvider and MeterProvider.
func TestNew_ExportsLogsMetricsAndTracesWithAuth(t *testing.T) {
	restoreGlobals(t)

	var (
		mu    sync.Mutex
		paths = map[string]string{}
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	registry := prometheus.NewRegistry()
	counter := prometheus.NewCounter(prometheus.CounterOpts{Name: "test_total", Help: "test"})
	registry.MustRegister(counter)
	counter.Inc()

	telem, err := New(t.Context(), "test", Config{
		Endpoint: server.URL,
		Headers:  map[string]string{"Authorization": "Basic abc"},
	}, WithGatherer(registry))
	if err != nil {
		t.Fatal(err)
	}

	if !telem.Enabled() {
		t.Error("Enabled() = false, want true")
	}

	if _, ok := otel.GetMeterProvider().(*sdkmetric.MeterProvider); !ok {
		t.Errorf("global MeterProvider = %T, want *sdkmetric.MeterProvider", otel.GetMeterProvider())
	}

	slog.New(telem.LogHandler()).Info("hello")

	_, span := otel.Tracer("test").Start(t.Context(), "work")
	span.End()

	otelCounter, err := otel.Meter("test").Int64Counter("otel_test_total")
	if err != nil {
		t.Fatal(err)
	}

	otelCounter.Add(t.Context(), 1)

	telem.Shutdown()

	mu.Lock()
	defer mu.Unlock()

	for _, path := range []string{"/v1/logs", "/v1/metrics", "/v1/traces"} {
		if got := paths[path]; got != "Basic abc" {
			t.Errorf("%s Authorization = %q, want %q", path, got, "Basic abc")
		}
	}
}

//nolint:paralleltest // mutates global otel TracerProvider and MeterProvider.
func TestNew_RegistersGlobalMeterProviderWithoutGatherer(t *testing.T) {
	restoreGlobals(t)

	var (
		mu    sync.Mutex
		paths = map[string]string{}
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	telem, err := New(t.Context(), "api", Config{
		Endpoint: server.URL,
		Headers:  map[string]string{"Authorization": "Basic xyz"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if !telem.Enabled() {
		t.Error("Enabled() = false, want true")
	}

	if _, ok := otel.GetMeterProvider().(*sdkmetric.MeterProvider); !ok {
		t.Errorf("global MeterProvider = %T, want *sdkmetric.MeterProvider", otel.GetMeterProvider())
	}

	counter, err := otel.Meter("test").Int64Counter("api_requests_total")
	if err != nil {
		t.Fatal(err)
	}

	counter.Add(t.Context(), 1)

	telem.Shutdown()

	mu.Lock()
	defer mu.Unlock()

	if got := paths["/v1/metrics"]; got != "Basic xyz" {
		t.Errorf("/v1/metrics Authorization = %q, want %q", got, "Basic xyz")
	}
}

func TestSamplerRatio(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want float64
	}{
		{name: "unset", env: "", want: 1},
		{name: "valid", env: "0.25", want: 0.25},
		{name: "zero", env: "0", want: 0},
		{name: "above one", env: "2", want: 1},
		{name: "negative", env: "-1", want: 1},
		{name: "not a number", env: "abc", want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(EnvTracesSamplerArg, tt.env)

			if got := samplerRatio(); got != tt.want {
				t.Errorf("samplerRatio() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewHTTPTransport(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	transport := NewHTTPTransport()
	if transport == nil {
		t.Fatal("NewHTTPTransport() = nil")
	}

	if transport == http.DefaultTransport {
		t.Fatal("NewHTTPTransport() returned unwrapped http.DefaultTransport")
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := (&http.Client{Transport: transport}).Do(req)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
}

func restoreGlobals(t *testing.T) {
	t.Helper()

	prevTP := otel.GetTracerProvider()
	prevMP := otel.GetMeterProvider()
	prevProp := otel.GetTextMapPropagator()

	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetMeterProvider(prevMP)
		otel.SetTextMapPropagator(prevProp)
	})
}
