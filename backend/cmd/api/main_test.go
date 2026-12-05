package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestServerHasReadHeaderTimeout(t *testing.T) {
	server := newServer(":8080")
	if server.ReadHeaderTimeout <= 0 {
		t.Fatal("ReadHeaderTimeout must be positive")
	}
}

const readyDBDriverName = "nocingdash-ready-test"
const failedReadyDBDriverName = "nocingdash-ready-failed-test"
const blockingReadyDBDriverName = "nocingdash-ready-blocking-test"
const secretDSNDriverName = "nocingdash-secret-dsn-test"

var registerReadyDB sync.Once

func registerReadyDBDrivers() {
	registerReadyDB.Do(func() {
		sql.Register(readyDBDriverName, readyDBDriver{})
		sql.Register(failedReadyDBDriverName, readyDBDriver{pingErr: errors.New("database unavailable")})
		sql.Register(blockingReadyDBDriverName, blockingReadyDBDriver{})
		sql.Register(secretDSNDriverName, readyDBDriver{})
	})
}

type readyDBDriver struct{ pingErr error }

type readyDBConn struct{ pingErr error }

type blockingReadyDBDriver struct{}

type blockingReadyDBConn struct{}

func (d readyDBDriver) Open(string) (driver.Conn, error) {
	return readyDBConn{pingErr: d.pingErr}, nil
}
func (c readyDBConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (readyDBConn) Close() error                          { return nil }
func (readyDBConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }
func (c readyDBConn) Ping(context.Context) error          { return c.pingErr }
func (blockingReadyDBDriver) Open(string) (driver.Conn, error) {
	return blockingReadyDBConn{}, nil
}
func (blockingReadyDBConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (blockingReadyDBConn) Close() error                        { return nil }
func (blockingReadyDBConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (blockingReadyDBConn) Ping(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

type readyValkeyServer struct {
	listener net.Listener
	testing  *testing.T
}

func (s readyValkeyServer) serve() {
	conn, err := s.listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	buf := make([]byte, 32)
	if _, err := conn.Read(buf); err != nil {
		s.testing.Errorf("read Valkey ping: %v", err)
		return
	}
	_, _ = conn.Write([]byte("+PONG\r\n"))
}

func TestReadyReturnsUnavailableWhenValkeyDoesNotRespond(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for stalled Valkey: %v", err)
	}
	defer listener.Close()
	accepted := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		close(accepted)
		buf := make([]byte, 32)
		_, _ = conn.Read(buf)
	}()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/ready", nil)
	started := time.Now()
	readyHandler(nil, listener.Addr().String(), 50*time.Millisecond).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if time.Since(started) > time.Second {
		t.Fatalf("GET /ready exceeded timeout: %s", time.Since(started))
	}
	select {
	case <-accepted:
	default:
		t.Fatal("readiness did not connect to Valkey")
	}
}

func TestReadyChecksValkeyAfterPostgresTimeout(t *testing.T) {
	registerReadyDBDrivers()
	db, err := sql.Open(blockingReadyDBDriverName, "")
	if err != nil {
		t.Fatalf("open blocking test database: %v", err)
	}
	defer db.Close()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for test Valkey: %v", err)
	}
	defer listener.Close()
	go readyValkeyServer{listener: listener, testing: t}.serve()

	recorder := httptest.NewRecorder()
	started := time.Now()
	readyHandler(db, listener.Addr().String(), 50*time.Millisecond).ServeHTTP(
		recorder, httptest.NewRequest(http.MethodGet, "/ready", nil),
	)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if time.Since(started) > 500*time.Millisecond {
		t.Fatalf("GET /ready exceeded both bounded checks: %s", time.Since(started))
	}
	var response struct {
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode readiness response: %v", err)
	}
	if response.Checks["postgres"] != "unavailable" || response.Checks["valkey"] != "ok" {
		t.Fatalf("independent readiness checks not reported: %+v", response.Checks)
	}
}

func TestOpenDatabaseErrorDoesNotLogDSN(t *testing.T) {
	registerReadyDBDrivers()
	var logs strings.Builder
	previousOutput := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(previousOutput)

	const dsn = "postgres://user:secret-password@db.example/test"
	db, err := openDatabase("missing-database-driver", dsn)
	if err == nil {
		t.Fatal("openDatabase error = nil, want unknown driver error")
	}
	if db != nil {
		t.Fatal("openDatabase returned non-nil DB on error")
	}
	if strings.Contains(logs.String(), dsn) || strings.Contains(logs.String(), "secret-password") {
		t.Fatalf("database log leaked DSN: %q", logs.String())
	}
}

func TestReadyIsUnavailableWhenDatabasePingFails(t *testing.T) {
	registerReadyDBDrivers()
	db, err := sql.Open(failedReadyDBDriverName, "")
	if err != nil {
		t.Fatalf("open failed test database: %v", err)
	}
	defer db.Close()

	recorder := httptest.NewRecorder()
	readyHandler(db, "", time.Second).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestReadyIsUnavailableWithoutDependencies(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/ready", nil)

	readyHandler(nil, "", time.Second).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	var response struct {
		Status string            `json:"status"`
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode readiness response: %v", err)
	}
	if response.Status != "unavailable" || response.Checks["postgres"] != "unavailable" || response.Checks["valkey"] != "unavailable" {
		t.Fatalf("unexpected readiness response: %+v", response)
	}
}

func TestPgxIsDefaultDatabaseDriver(t *testing.T) {
	if got := defaultDatabaseDriver(""); got != "pgx" {
		t.Fatalf("defaultDatabaseDriver(\"\") = %q, want %q", got, "pgx")
	}
	if got := defaultDatabaseDriver("custom"); got != "custom" {
		t.Fatalf("defaultDatabaseDriver(\"custom\") = %q, want %q", got, "custom")
	}
}

func TestPgxDriverIsRegistered(t *testing.T) {
	for _, name := range sql.Drivers() {
		if name == "pgx" {
			return
		}
	}
	t.Fatal("pgx database/sql driver is not registered")
}

func TestReadyReturnsOKWhenDependenciesRespond(t *testing.T) {
	registerReadyDBDrivers()
	db, err := sql.Open(readyDBDriverName, "")
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer db.Close()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for test Valkey: %v", err)
	}
	defer listener.Close()
	go readyValkeyServer{listener: listener, testing: t}.serve()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/ready", nil)
	readyHandler(db, listener.Addr().String(), time.Second).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /ready status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response struct {
		Status string            `json:"status"`
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode readiness response: %v", err)
	}
	if response.Status != "ok" || response.Checks["postgres"] != "ok" || response.Checks["valkey"] != "ok" {
		t.Fatalf("unexpected readiness response: %+v", response)
	}
}

func TestCombinedHandlerExposesLiveAndReady(t *testing.T) {
	handler := combinedHandler(nil, "")
	for _, path := range []string{"/live", "/ready"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if path == "/live" && recorder.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusOK)
		}
		if path == "/ready" && recorder.Code != http.StatusServiceUnavailable {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusServiceUnavailable)
		}
	}
}

func TestLiveReturnsOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/live", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /live status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Body.String(); got != "ok\n" {
		t.Fatalf("GET /live body = %q, want %q", got, "ok\n")
	}
}

func TestLiveRejectsOtherPath(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/unknown", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("GET /unknown status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestLiveRejectsNonGetMethod(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/live", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /live status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}
