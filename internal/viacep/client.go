package viacep

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const defaultBaseURL = "https://viacep.com.br/ws"

type BoolOrString bool

func (b *BoolOrString) UnmarshalJSON(data []byte) error {
	var asBool bool
	if err := json.Unmarshal(data, &asBool); err == nil {
		*b = BoolOrString(asBool)
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		parsed, err := strconv.ParseBool(asString)
		if err != nil {
			*b = BoolOrString(false)
			return nil
		}
		*b = BoolOrString(parsed)
		return nil
	}

	*b = BoolOrString(false)
	return nil
}

type Response struct {
	CEP        string       `json:"cep"`
	Logradouro string       `json:"logradouro"`
	Localidade string       `json:"localidade"`
	UF         string       `json:"uf"`
	Erro       BoolOrString `json:"erro"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	return NewClientWithBaseURL(defaultBaseURL)
}

func NewClientWithBaseURL(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Lookup(cep string) (city string, err error) {
	url := fmt.Sprintf("%s/%s/json/", c.baseURL, cep)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest {
		return "", ErrInvalidFormat
	}

	var data Response
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	if data.Erro {
		return "", ErrNotFound
	}

	return data.Localidade, nil
}
