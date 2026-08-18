package httpapi_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"
)

func TestAlertActionRejectsMalformedJSON(t *testing.T) {
	_, _, _, url := newHTTPServer(t)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url+"/api/alerts/missing/accept", bytes.NewBufferString("{"))
	if err != nil { t.Fatalf("request: %v", err) }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Actor-ID", "handler-1")
	req.Header.Set("X-Actor-Role", "handler")
	resp, err := http.DefaultClient.Do(req)
	if err != nil { t.Fatalf("do: %v", err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d want 400 for malformed action body", resp.StatusCode)
	}
}
