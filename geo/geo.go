package geo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultBaseURL = "https://ipapi.co/json/"

var ErrInvalidCity = errors.New("city must not contain only whitespace")

type Client struct {
	httpClient *http.Client
	baseUrl    string
}

func NewClient(httpClient *http.Client, baseUrl string) *Client {
	client := Client{httpClient: httpClient, baseUrl: baseUrl}

	if httpClient == nil {
		client.httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	if baseUrl == "" {
		client.baseUrl = defaultBaseURL
	}
	return &client
}

type GeoData struct {
	City string `json:"city"`
}

func (client *Client) GetMyLocation(city string) (GeoData, error) {
	trimmed := strings.TrimSpace(city)
	if city != "" && trimmed == "" {
		return GeoData{}, ErrInvalidCity
	}

	if trimmed != "" {
		return GeoData{City: trimmed}, nil
	}

	req, err := http.NewRequest(http.MethodGet, client.baseUrl, nil)
	if err != nil {
		return GeoData{}, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("User-Agent", "demo-weather/1.0")
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return GeoData{}, fmt.Errorf("geo service network: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeoData{}, fmt.Errorf("geo service response status code %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return GeoData{}, fmt.Errorf("geo service response: %w", err)
	}

	var result GeoData

	err = json.Unmarshal(data, &result)
	if err != nil {
		return GeoData{}, fmt.Errorf("geo service serialization: %w", err)
	}

	if strings.TrimSpace(result.City) == "" {
		return GeoData{}, errors.New("geo data is empty")
	}

	return result, nil
}
