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

type GeoData struct {
	City string `json:"city"`
}

func GetMyLocation(city string) (GeoData, error) {
	trimmed := strings.TrimSpace(city)
	if city != "" && trimmed == "" {
		return GeoData{City: city}, errors.New("city must not contain only whitespace")
	}

	if trimmed != "" {
		return GeoData{City: trimmed}, nil
	}

	client := &http.Client{Timeout: 10 * time.Second}

	req, err := http.NewRequest("GET", "https://ipapi.co/json/", nil)
	if err != nil {
		return GeoData{}, err
	}

	req.Header.Set("User-Agent", "demo-weather/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return GeoData{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return GeoData{}, errors.New(fmt.Sprintf("geo service response status code %s", resp.Status))
	}

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return GeoData{}, err
	}

	result := GeoData{}

	err = json.Unmarshal(data, &result)

	if err != nil {
		return GeoData{}, err
	}

	return result, nil
}
