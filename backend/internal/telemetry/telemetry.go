package telemetry

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	otelprometheus "go.opentelemetry.io/contrib/bridges/prometheus"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

const (
	// EnvEndpoint is the standard OTLP/HTTP base URL variable.
	EnvEndpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"
	// EnvHeaders is the standard OTLP headers variable ("k=v,k2=v2").
	EnvHeaders = "OTEL_EXPORTER_OTLP_HEADERS"
	// EnvUser is the basic auth user, used when EnvHeaders has no Authorization.
	EnvUser = "OTEL_USER"
	// EnvPassword is the basic auth password paired with EnvUser.
	EnvPassword = "OTEL_PASSWORD"

	// EnvTracesSamplerArg is the standard fraction of root traces to keep, from
	// 0 to 1 (default 1: the traffic is low enough to keep every trace).
	EnvTracesSamplerArg = "OTEL_TRACES_SAMPLER_ARG"

	metricsPath    = "/v1/metrics"
	logsPath       = "/v1/logs"
	tracesPath     = "/v1/traces"
	metricsPeriod  = 15 * time.Second
	shutdownBudget = 10 * time.Second
)

type (
	// Config holds the OTLP destination.
	Config struct {
		Endpoint string
		Headers  map[string]string
	}

	// Telemetry owns the exporters. The zero value (and the one returned when
	// disabled) is a no-op.
	Telemetry struct {
		logHandler slog.Handler
		shutdown   func(context.Context) error
	}

	// Option customizes Setup.
	Option func(*options)

	options struct {
		gatherer prometheus.Gatherer
	}
)

// New starts the exporters for service against cfg.
func New(ctx context.Context, service string, cfg Config, opts ...Option) (*Telemetry, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	res, err := resource.Merge(resource.Default(), resource.NewSchemaless(semconv.ServiceName(service)))
	if err != nil {
		return nil, err
	}

	logExporter, err := otlploghttp.New(ctx,
		otlploghttp.WithEndpointURL(cfg.Endpoint+logsPath),
		otlploghttp.WithHeaders(cfg.Headers),
	)
	if err != nil {
		return nil, err
	}

	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(cfg.Endpoint+tracesPath),
		otlptracehttp.WithHeaders(cfg.Headers),
	)
	if err != nil {
		return nil, errors.Join(err, logExporter.Shutdown(ctx))
	}

	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpointURL(cfg.Endpoint+metricsPath),
		otlpmetrichttp.WithHeaders(cfg.Headers),
	)
	if err != nil {
		return nil, errors.Join(err, traceExporter.Shutdown(ctx), logExporter.Shutdown(ctx))
	}

	loggerProvider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
	)

	// ParentBased keeps a trace whole: a span follows its parent's decision,
	// including across the Redis Streams hop.
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(samplerRatio()))),
	)

	readerOpts := []sdkmetric.PeriodicReaderOption{
		sdkmetric.WithInterval(metricsPeriod),
	}
	if o.gatherer != nil {
		readerOpts = append(readerOpts, sdkmetric.WithProducer(otelprometheus.NewMetricProducer(otelprometheus.WithGatherer(o.gatherer))))
	}

	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter, readerOpts...)),
	)

	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	shutdowns := []func(context.Context) error{
		tracerProvider.Shutdown,
		meterProvider.Shutdown,
		loggerProvider.Shutdown,
	}

	return &Telemetry{
		logHandler: otelslog.NewHandler(service, otelslog.WithLoggerProvider(loggerProvider)),
		shutdown: func(ctx context.Context) error {
			var errs []error
			for _, fn := range shutdowns {
				errs = append(errs, fn(ctx))
			}

			return errors.Join(errs...)
		},
	}, nil
}

// Enabled reports whether telemetry exporters are active.
func (t *Telemetry) Enabled() bool {
	return t != nil && t.shutdown != nil
}

// LogHandler returns the slog handler shipping records over OTLP, or nil when
// telemetry is disabled.
func (t *Telemetry) LogHandler() slog.Handler {
	return t.logHandler
}

// Shutdown flushes pending logs and metrics, bounded by a timeout, and is safe
// to call on a disabled Telemetry.
func (t *Telemetry) Shutdown() {
	if t == nil || t.shutdown == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownBudget)
	defer cancel()

	_ = t.shutdown(ctx)
}

// WithGatherer exports every metric of g, so the existing Prometheus
// collectors keep working unchanged.
func WithGatherer(g prometheus.Gatherer) Option {
	return func(o *options) { o.gatherer = g }
}

// ConfigFromEnv reads the OTEL_* variables. enabled is false unless an
// endpoint and credentials are both present, which keeps local runs silent.
func ConfigFromEnv() (cfg Config, enabled bool) {
	cfg.Endpoint = strings.TrimRight(strings.TrimSpace(os.Getenv(EnvEndpoint)), "/")
	cfg.Headers = parseHeaders(os.Getenv(EnvHeaders))

	if user, password := os.Getenv(EnvUser), os.Getenv(EnvPassword); user != "" && password != "" {
		if _, ok := cfg.Headers["Authorization"]; !ok {
			token := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
			cfg.Headers["Authorization"] = "Basic " + token
		}
	}

	_, hasAuth := cfg.Headers["Authorization"]

	return cfg, cfg.Endpoint != "" && hasAuth
}

// Setup starts the exporters for service when the environment enables them.
func Setup(ctx context.Context, service string, opts ...Option) (*Telemetry, error) {
	cfg, enabled := ConfigFromEnv()
	if !enabled {
		return &Telemetry{}, nil
	}

	t, err := New(ctx, service, cfg, opts...)
	if err != nil {
		return &Telemetry{}, err
	}

	return t, nil
}

// NewHTTPTransport returns an http.RoundTripper that wraps http.DefaultTransport
// with OpenTelemetry HTTP client instrumentation.
func NewHTTPTransport() http.RoundTripper {
	return otelhttp.NewTransport(http.DefaultTransport)
}

// samplerRatio reads EnvTracesSamplerArg, falling back to 1 when it is unset
// or not a number from 0 to 1.
func samplerRatio() float64 {
	ratio, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv(EnvTracesSamplerArg)), 64)
	if err != nil || ratio < 0 || ratio > 1 {
		return 1
	}

	return ratio
}

func parseHeaders(raw string) map[string]string {
	headers := map[string]string{}

	for pair := range strings.SplitSeq(raw, ",") {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}

		headers[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	return headers
}
