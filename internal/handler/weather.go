package handler

import (
	"encoding/json"
	"net/http"

	"github.com/MiKalec/lab1-cloud/internal/cep"
	"github.com/MiKalec/lab1-cloud/internal/viacep"
	"github.com/MiKalec/lab1-cloud/internal/weather"
	"github.com/MiKalec/lab1-cloud/internal/weatherapi"
)

// WeatherResponse is the API response for successful temperature lookup.
type WeatherResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

// WeatherHandler handles GET /{cep} requests.
type WeatherHandler struct {
	viaCEPClient  *viacep.Client
	weatherClient *weatherapi.Client
}

// NewWeatherHandler creates a new WeatherHandler.
func NewWeatherHandler(viaCEP *viacep.Client, weatherAPI *weatherapi.Client) *WeatherHandler {
	return &WeatherHandler{
		viaCEPClient:  viaCEP,
		weatherClient: weatherAPI,
	}
}

// ServeHTTP handles the request.
func (h *WeatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cepStr := r.URL.Path
	if len(cepStr) > 0 && cepStr[0] == '/' {
		cepStr = cepStr[1:]
	}

	if !cep.Validate(cepStr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode("invalid zipcode")
		return
	}

	normalizedCEP := cep.Normalize(cepStr)
	city, err := h.viaCEPClient.Lookup(normalizedCEP)
	if err != nil {
		if err == viacep.ErrNotFound {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode("can not find zipcode")
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tempC, err := h.weatherClient.GetCurrentTemp(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tempF, tempK := weather.ConvertCelsiusToAll(tempC)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(WeatherResponse{
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	})
}
