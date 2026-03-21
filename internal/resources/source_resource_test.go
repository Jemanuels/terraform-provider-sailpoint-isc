package resources_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jemanuels/terraform-provider-sailpoint-isc/internal/client"
)

func newMockISCServer(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()

	// Token endpoint
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "mock-token-123",
			"expires_in":   3600,
			"token_type":   "Bearer",
		})
	})

	// Sources endpoint
	mux.HandleFunc("/v2024/sources", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          "source-abc-123",
				"name":        "Test AD Source",
				"description": "A test source",
				"type":        "Active Directory - Direct",
				"connector":   "active-directory",
				"cluster":     map[string]string{"id": "cluster-xyz"},
			})
		}
	})

	mux.HandleFunc("/v2024/sources/source-abc-123", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          "source-abc-123",
				"name":        "Test AD Source",
				"description": "A test source",
				"type":        "Active Directory - Direct",
				"connector":   "active-directory",
				"cluster":     map[string]string{"id": "cluster-xyz"},
			})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	})

	return httptest.NewServer(mux)
}

func TestISCClientGetSource(t *testing.T) {
	server := newMockISCServer(t)
	defer server.Close()

	c := client.NewISCClient(server.URL, "test-client-id", "test-secret")

	var result map[string]interface{}
	err := c.Get(t.Context(), "/sources/source-abc-123", &result)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result["id"] != "source-abc-123" {
		t.Errorf("expected id 'source-abc-123', got: %v", result["id"])
	}
}