package monitor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendWebhookGeneric(t *testing.T) {
	var received map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if err := SendWebhook(srv.URL, "測試標題", "測試內容", "細節"); err != nil {
		t.Fatalf("SendWebhook failed: %v", err)
	}
	if received["app"] != "LANRadar" || received["title"] != "測試標題" {
		t.Fatalf("unexpected webhook payload: %+v", received)
	}
}
