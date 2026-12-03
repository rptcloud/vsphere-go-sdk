package common

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/raynaluzier/vsphere-go-sdk/util"
)

func TestInsecureSkipTLSVerificationRequiresExplicitTrue(t *testing.T) {
	t.Setenv("VSPHERE_INSECURE_SKIP_TLS_VERIFY", "")
	if InsecureSkipTLSVerification() {
		t.Fatal("TLS verification should remain enabled when the compatibility switch is unset")
	}

	t.Setenv("VSPHERE_INSECURE_SKIP_TLS_VERIFY", "true")
	if !InsecureSkipTLSVerification() {
		t.Fatal("expected explicit true to enable the compatibility switch")
	}
}

func TestVcenterAuthReturnsEmptyTokenForInvalidServerURL(t *testing.T) {
	if got := VcenterAuth("user", "password", ":"); got != "" {
		t.Fatalf("token = %q, want empty token for invalid server URL", got)
	}
}

func TestVcenterAuthDoesNotRetryOverPlainHTTP(t *testing.T) {
	t.Setenv("VSPHERE_INSECURE_SKIP_TLS_VERIFY", "true")
	requests := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error_type":"UNAUTHENTICATED","messages":[{"default_message":"Authentication required."}]}`)
	}))
	defer server.Close()

	if got := VcenterAuth("user", "wrong-password", server.URL); got != "" {
		t.Fatalf("token = %q, want empty token for rejected login", got)
	}
	if requests != 1 {
		t.Fatalf("server received %d login requests, want exactly 1 (no plain-http retry)", requests)
	}
}

func TestVcenterAuthReturnsTokenOnSuccess(t *testing.T) {
	t.Setenv("VSPHERE_INSECURE_SKIP_TLS_VERIFY", "true")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `"session-token"`)
	}))
	defer server.Close()

	if got := VcenterAuth("user", "password", server.URL); got != `"session-token"` {
		t.Fatalf("token = %q, want session token body", got)
	}
}

func TestSetLoggingLevelFallsBackToEnvironment(t *testing.T) {
	previous := util.Logging
	t.Cleanup(func() { util.Logging = previous })

	util.Logging = ""
	t.Setenv("LOGGING", "debug")
	if got := SetLoggingLevel(); got != slog.LevelDebug {
		t.Fatalf("level = %v, want DEBUG from LOGGING env var", got)
	}

	util.Logging = "ERROR"
	if got := SetLoggingLevel(); got != slog.LevelError {
		t.Fatalf("level = %v, want util.Logging to take precedence", got)
	}
}

func TestCheckDirAndCreateReturnsFailureForFilePath(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(filePath, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}

	if got := CheckDirAndCreate(filePath); got != "Failed directory check" {
		t.Fatalf("result = %q, want failed directory check", got)
	}
}
