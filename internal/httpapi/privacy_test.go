package httpapi

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivacyAccessLogExcludesBodyQueryAndCredentials(t *testing.T) {
	var logs strings.Builder
	cfg := testConfig(t)
	cfg.AuthToken = "synthetic-runtime-token"
	server := New(cfg, &fakeUpstream{}, testBuild(), slog.New(slog.NewTextHandler(&logs, nil)))

	req := httptest.NewRequest(http.MethodPost, "/api/chat?probe=synthetic-private-query", strings.NewReader("{\"prompt\":\"synthetic-private-prompt\"}"))
	req.Header.Set("Authorization", "Bearer synthetic-runtime-token")
	req.Header.Set("Cookie", "session=synthetic-private-cookie")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	server.Handler().ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.Code)
	}
	output := logs.String()
	for _, expected := range []string{"http request", "path=/api/chat", "status=200", "request_id="} {
		if !strings.Contains(output, expected) {
			t.Fatalf("missing access log field %q", expected)
		}
	}
	for _, secret := range []string{"synthetic-runtime-token", "synthetic-private-query", "synthetic-private-prompt", "synthetic-private-cookie"} {
		if strings.Contains(output, secret) {
			t.Fatalf("unexpected sensitive marker in access log: %s", secret)
		}
	}
}
