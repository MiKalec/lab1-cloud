package weatherapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_GetCurrentTemp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "São Paulo" {
			t.Errorf("unexpected city: %s", r.URL.Query().Get("q"))
		}
		json.NewEncoder(w).Encode(CurrentResponse{
			Current: struct {
				TempC float64 `json:"temp_c"`
			}{TempC: 28.5},
		})
	}))
	defer server.Close()

	client := &Client{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	temp, err := client.GetCurrentTemp("São Paulo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if temp != 28.5 {
		t.Errorf("got temp %v, want 28.5", temp)
	}
}
