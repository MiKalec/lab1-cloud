package weatherapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "http://api.weatherapi.com/v1"

// CurrentResponse represents the current weather API response.
type CurrentResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

// Client fetches weather data from WeatherAPI.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new WeatherAPI client.
func NewClient(apiKey string) *Client {
	return NewClientWithBaseURL(apiKey, defaultBaseURL)
}

// NewClientWithBaseURL creates a WeatherAPI client with a custom base URL (for testing).
func NewClientWithBaseURL(apiKey, baseURL string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetCurrentTemp returns the current temperature in Celsius for the given city.
func (c *Client) GetCurrentTemp(city string) (float64, error) {
	u := fmt.Sprintf("%s/current.json", c.baseURL)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}

	q := req.URL.Query()
	q.Set("key", c.apiKey)
	q.Set("q", city)
	req.URL.RawQuery = q.Encode()

	// Use url.QueryEscape for the city in the URL (already done via Query())
	_ = url.QueryEscape(city)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var data CurrentResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	return data.Current.TempC, nil
}
