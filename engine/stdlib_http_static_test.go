package engine

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticHTTPServerDebugModeInjectionAndLogRouting(t *testing.T) {
	root := t.TempDir()
	html := filepath.Join(root, "index.html")
	if err := os.WriteFile(html, []byte("<html><body>ok</body></html>"), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	logger := &staticServerLogger{stdout: &stdout, stderr: &stderr}
	handler := staticFileHandler(root, true, logger)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "navigator.sendBeacon") {
		t.Fatalf("debug HTML response = (%d, %q), want injected browser instrumentation", response.Code, response.Body.String())
	}
	if response.Header().Get("Content-Length") != "" {
		t.Fatalf("debug HTML retained stale Content-Length %q", response.Header().Get("Content-Length"))
	}

	consoleEvent := httptest.NewRequest(http.MethodPost, "/__geats_debug",
		strings.NewReader(`{"type":"console.log","message":"ready"}`))
	consoleEvent.Header.Set("Content-Type", "application/json")
	consoleResponse := httptest.NewRecorder()
	handler.ServeHTTP(consoleResponse, consoleEvent)
	if consoleResponse.Code != http.StatusNoContent || !strings.Contains(stdout.String(), "[browser console.log] ready") {
		t.Fatalf("console event response/log = (%d, %q)", consoleResponse.Code, stdout.String())
	}

	errorEvent := httptest.NewRequest(http.MethodPost, "/__geats_debug",
		strings.NewReader(`{"type":"network.error","url":"/api?token=secret","method":"GET","status":0,"message":"offline"}`))
	errorEvent.Header.Set("Content-Type", "application/json")
	errorResponse := httptest.NewRecorder()
	handler.ServeHTTP(errorResponse, errorEvent)
	if errorResponse.Code != http.StatusNoContent || !strings.Contains(stderr.String(), "[browser network.error]") ||
		!strings.Contains(stderr.String(), "/api -> 0") || strings.Contains(stderr.String(), "secret") {
		t.Fatalf("network error was not safely routed to stderr: status=%d stderr=%q", errorResponse.Code, stderr.String())
	}
}

func TestStaticHTTPServerWithoutDebugDoesNotInject(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<html><body>plain</body></html>"), 0600); err != nil {
		t.Fatal(err)
	}
	handler := staticFileHandler(root, false, &staticServerLogger{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "__geats_debug") {
		t.Fatalf("non-debug HTML response = (%d, %q), want no instrumentation", response.Code, response.Body.String())
	}
}
