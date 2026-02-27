package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MiKalec/lab1-cloud/internal/viacep"
	"github.com/MiKalec/lab1-cloud/internal/weatherapi"
)

func TestWeatherHandler_InvalidCEP(t *testing.T) {
	viaCEPClient := viacep.NewClient()
	weatherClient := weatherapi.NewClient("test-key")
	h := NewWeatherHandler(viaCEPClient, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/123", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("got status %d, want 422", w.Code)
	}
	var msg string
	if err := json.NewDecoder(w.Body).Decode(&msg); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if msg != "invalid zipcode" {
		t.Errorf("got message %q, want invalid zipcode", msg)
	}
}

func TestWeatherHandler_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(viacep.Response{Erro: true})
	}))
	defer server.Close()

	viaCEPClient := viacep.NewClientWithBaseURL(server.URL)
	weatherClient := weatherapi.NewClient("test-key")
	h := NewWeatherHandler(viaCEPClient, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/99999999", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404", w.Code)
	}
	var msg string
	if err := json.NewDecoder(w.Body).Decode(&msg); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if msg != "can not find zipcode" {
		t.Errorf("got message %q, want can not find zipcode", msg)
	}
}

func TestWeatherHandler_Success(t *testing.T) {
	viaCEPServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(viacep.Response{
			Localidade: "São Paulo",
			Erro:       false,
		})
	}))
	defer viaCEPServer.Close()

	weatherServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(weatherapi.CurrentResponse{
			Current: struct {
				TempC float64 `json:"temp_c"`
			}{TempC: 28.5},
		})
	}))
	defer weatherServer.Close()

	viaCEPClient := viacep.NewClientWithBaseURL(viaCEPServer.URL)
	// Use custom HTTP client for viacep to hit our test server
	weatherClient := weatherapi.NewClientWithBaseURL("test-key", weatherServer.URL)
	h := NewWeatherHandler(viaCEPClient, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/01310100", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", w.Code)
	}
	var resp WeatherResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.TempC != 28.5 {
		t.Errorf("got temp_C %v, want 28.5", resp.TempC)
	}
	// 28.5 * 1.8 + 32 = 83.3
	if resp.TempF < 83.2 || resp.TempF > 83.4 {
		t.Errorf("got temp_F %v, want ~83.3", resp.TempF)
	}
	// 28.5 + 273 = 301.5
	if resp.TempK != 301.5 {
		t.Errorf("got temp_K %v, want 301.5", resp.TempK)
	}
}
