package openmeteo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SearchResult struct {
	Name        string  `json:"name"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Admin1      string  `json:"admin1"`
	Admin2      string  `json:"admin2"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type searchResponse struct {
	Results []SearchResult `json:"results"`
}

// Search cerca una città utilizzando Open-Meteo Geocoding API.
func Search(city string) (*SearchResult, error) {

	city = strings.TrimSpace(city)

	if city == "" {
		return nil, fmt.Errorf("missing city")
	}

	if len([]rune(city)) < 2 {
		return nil, fmt.Errorf("city name must contain at least 2 characters")
	}

	baseURL := "https://geocoding-api.open-meteo.com/v1/search"

	params := url.Values{}
	params.Set("name", city)
	params.Set("count", "1")
	params.Set("language", "it")
	params.Set("format", "json")

	endpoint := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo API returned status: %d", resp.StatusCode)
	}

	var response searchResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	if len(response.Results) == 0 {
		return nil, nil
	}

	return &response.Results[0], nil
}
