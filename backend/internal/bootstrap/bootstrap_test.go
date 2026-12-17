package bootstrap

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	redisotelnative "github.com/redis/go-redis/extra/redisotel-native/v9"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

//nolint:paralleltest // inspects process-global redisotel-native singleton.
func TestInitRedisMetrics_DisabledIsNoop(t *testing.T) {
	restoreOTelGlobals(t)

	shutdown, err := initRedisMetrics(false)
	if err != nil {
		t.Fatalf("initRedisMetrics(false) error = %v", err)
	}

	if shutdown != nil {
		t.Error("initRedisMetrics(false) returned non-nil shutdown func")
	}

	if redisotelnative.GetObservabilityInstance().IsEnabled() {
		t.Error("redisotel-native should remain disabled when metrics are disabled")
	}
}

//nolint:paralleltest // mutates global otel MeterProvider and redisotel-native singleton.
func TestInitRedisMetrics_RecordsSelectedGroupsAndShutsDown(t *testing.T) {
	restoreOTelGlobals(t)

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() {
		_ = mp.Shutdown(context.WithoutCancel(t.Context()))
	})

	otel.SetMeterProvider(mp)

	shutdown, err := initRedisMetrics(true)
	if err != nil {
		t.Fatalf("initRedisMetrics(true) error = %v", err)
	}

	t.Cleanup(func() {
		_ = shutdown()
	})

	if !redisotelnative.GetObservabilityInstance().IsEnabled() {
		t.Fatal("redisotel-native should be enabled after initRedisMetrics(true)")
	}

	addr := startStubRedis(t)
	client := redis.NewClient(&redis.Options{
		Addr:            addr,
		Protocol:        2,
		DisableIdentity: true,
		MaxRetries:      -1,
	})
	t.Cleanup(func() {
		_ = client.Close()
	})

	if err := client.Ping(t.Context()).Err(); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	if err := client.Get(t.Context(), "fail").Err(); err == nil {
		t.Fatal("Get(fail) error = nil, want stub Redis error")
	}

	// Collect while the pool is open so observable connection gauges are sampled.
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &rm); err != nil {
		t.Fatalf("Collect() error = %v", err)
	}

	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}

	if err := shutdown(); err != nil {
		t.Fatalf("first shutdown() error = %v", err)
	}

	if err := shutdown(); err != nil {
		t.Fatalf("second shutdown() error = %v", err)
	}

	if redisotelnative.GetObservabilityInstance().IsEnabled() {
		t.Error("redisotel-native should be disabled after shutdown")
	}

	got := collectMetricNames(rm)

	wantPresent := []string{
		redisotelnative.MetricOperationDuration,
		redisotelnative.MetricConnectionCount,
		redisotelnative.MetricConnectionCreateTime,
		redisotelnative.MetricClientErrors,
	}
	for _, name := range wantPresent {
		if !got[name] {
			t.Errorf("metric %q not recorded; got = %v", name, got)
		}
	}

	wantAbsent := []string{
		redisotelnative.MetricConnectionWaitTime,
		redisotelnative.MetricPubSubMessages,
		redisotelnative.MetricStreamLag,
	}
	for _, name := range wantAbsent {
		if got[name] {
			t.Errorf("metric %q should not be recorded for selected groups", name)
		}
	}
}

//nolint:paralleltest // mutates global otel TracerProvider.
func TestInstrumentRedisTracing_OmitsDBStatement(t *testing.T) {
	restoreOTelGlobals(t)

	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	t.Cleanup(func() {
		_ = tp.Shutdown(context.WithoutCancel(t.Context()))
	})

	otel.SetTracerProvider(tp)

	addr := startStubRedis(t)
	client := redis.NewClient(&redis.Options{
		Addr:            addr,
		Protocol:        2,
		DisableIdentity: true,
		MaxRetries:      -1,
	})
	t.Cleanup(func() {
		_ = client.Close()
	})
	t.Cleanup(func() {
		_ = client.Close()
	})

	if err := instrumentRedisTracing(client); err != nil {
		t.Fatalf("instrumentRedisTracing() error = %v", err)
	}

	const payload = `{"secret":"cached-json-blob"}`
	if err := client.Set(t.Context(), "cache:key", payload, 0).Err(); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	spans := exporter.GetSpans()
	if len(spans) == 0 {
		t.Fatal("expected at least one Redis span, got 0")
	}

	var sawSet bool

	for _, span := range spans {
		if span.Name == "set" {
			sawSet = true
		}

		for _, attr := range span.Attributes {
			if string(attr.Key) == "db.statement" {
				t.Errorf("span %q unexpectedly has db.statement=%q", span.Name, attr.Value.String())
			}

			if strings.Contains(attr.Value.String(), "cached-json-blob") {
				t.Errorf("span %q leaked payload in attribute %q=%q", span.Name, attr.Key, attr.Value.String())
			}
		}
	}

	if !sawSet {
		t.Errorf("expected a 'set' span among %d recorded spans", len(spans))
	}
}

func TestDependencies_CloseIdempotentAndJoinsErrors(t *testing.T) {
	t.Parallel()

	var nilDeps *Dependencies
	if err := nilDeps.Close(); err != nil {
		t.Fatalf("(*Dependencies)(nil).Close() = %v, want nil", err)
	}

	var calls atomic.Int32

	wantErr := errors.New("metrics shutdown failed")
	deps := &Dependencies{
		shutdownRedisMetrics: func() error {
			calls.Add(1)

			return wantErr
		},
	}

	if err := deps.Close(); !errors.Is(err, wantErr) {
		t.Fatalf("first Close() error = %v, want %v", err, wantErr)
	}

	if err := deps.Close(); !errors.Is(err, wantErr) {
		t.Fatalf("second Close() error = %v, want %v", err, wantErr)
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("shutdownRedisMetrics called %d times, want 1", got)
	}
}

func TestDependencies_CloseIgnoresAlreadyClosedRedis(t *testing.T) {
	t.Parallel()

	client := redis.NewClient(&redis.Options{
		Addr:            startStubRedis(t),
		Protocol:        2,
		DisableIdentity: true,
		MaxRetries:      -1,
	})
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}

	// Closing Dependencies after the shared Redis client was already closed
	// (e.g. by watermill-redisstream's Publisher.Close) must not error.
	if err := (&Dependencies{Redis: client}).Close(); err != nil {
		t.Fatalf("Close() after client.Close() error = %v, want nil", err)
	}

	// Non-ErrClosed errors from other resources must still surface.
	wantErr := errors.New("metrics shutdown failed")
	deps := &Dependencies{
		Redis: client,
		shutdownRedisMetrics: func() error {
			return wantErr
		},
	}

	if err := deps.Close(); !errors.Is(err, wantErr) {
		t.Fatalf("Close() error = %v, want %v", err, wantErr)
	}
}

func restoreOTelGlobals(t *testing.T) {
	t.Helper()

	prevTP := otel.GetTracerProvider()
	prevMP := otel.GetMeterProvider()

	t.Cleanup(func() {
		_ = redisotelnative.GetObservabilityInstance().Shutdown()

		if otel.GetTracerProvider() != prevTP {
			otel.SetTracerProvider(prevTP)
		}

		if otel.GetMeterProvider() != prevMP {
			otel.SetMeterProvider(prevMP)
		}
	})
}

func collectMetricNames(rm metricdata.ResourceMetrics) map[string]bool {
	names := make(map[string]bool)

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			names[m.Name] = true
		}
	}

	return names
}

// startStubRedis runs a minimal RESP2 TCP server for unit tests. It replies
// +PONG to PING, -ERR boom to GET, and +OK to every other command.
func startStubRedis(t *testing.T) string {
	t.Helper()

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen stub redis: %v", err)
	}

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		closed bool
		conns  = map[net.Conn]struct{}{}
	)

	wg.Go(func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			mu.Lock()
			if closed {
				mu.Unlock()
				_ = conn.Close()

				return
			}

			conns[conn] = struct{}{}
			mu.Unlock()

			wg.Go(func() {
				defer func() {
					mu.Lock()
					delete(conns, conn)
					mu.Unlock()
				}()

				serveStubRedisConn(conn)
			})
		}
	})

	t.Cleanup(func() {
		_ = ln.Close()

		mu.Lock()
		closed = true
		for conn := range conns {
			_ = conn.Close()
		}
		mu.Unlock()

		wg.Wait()
	})

	return ln.Addr().String()
}

func serveStubRedisConn(conn net.Conn) {
	defer func() {
		_ = conn.Close()
	}()

	reader := bufio.NewReader(conn)

	for {
		cmd, err := readRESPCommand(reader)
		if err != nil {
			return
		}

		var reply string

		switch strings.ToUpper(cmd) {
		case "HELLO":
			reply = "*2\r\n$5\r\nproto\r\n:2\r\n"
		case "PING":
			reply = "+PONG\r\n"
		case "GET":
			reply = "-ERR boom\r\n"
		default:
			reply = "+OK\r\n"
		}

		if _, err := io.WriteString(conn, reply); err != nil {
			return
		}
	}
}

func readRESPCommand(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}

	line = strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(line, "*") {
		return "", io.EOF
	}

	argc, err := strconv.Atoi(line[1:])
	if err != nil || argc <= 0 {
		return "", io.EOF
	}

	var cmd string

	for i := range argc {
		sizeLine, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}

		sizeLine = strings.TrimRight(sizeLine, "\r\n")
		if !strings.HasPrefix(sizeLine, "$") {
			return "", io.EOF
		}

		n, err := strconv.Atoi(sizeLine[1:])
		if err != nil || n < 0 {
			return "", io.EOF
		}

		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return "", err
		}

		if i == 0 {
			cmd = string(buf[:n])
		}
	}

	return cmd, nil
}
