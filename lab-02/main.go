package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type forecastResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		WeatherCode int     `json:"weather_code"`
	} `json:"current"`
}

func main() {
	flag.Parse()
	name := strings.Join(flag.Args(), " ")

	if name == "" {
		fmt.Fprintln(os.Stderr, "error: please provide a city name")
		os.Exit(1)
	}

	if err := run(name); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

type geoResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Country   string  `json:"country"`
		Admin1    string  `json:"admin1"`
	} `json:"results"`
}

func geocode(name string) (float64, float64, string, error) {
	base, _ := url.Parse("https://geocoding-api.open-meteo.com/v1/search")
	q := base.Query()
	q.Set("name", name)
	q.Set("count", "1")
	base.RawQuery = q.Encode()

	resp, err := http.Get(base.String())
	if err != nil {
		return 0, 0, "", fmt.Errorf("geocode request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, "", fmt.Errorf("geocode unexpected status: %s", resp.Status)
	}

	var geo geoResponse
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		return 0, 0, "", fmt.Errorf("geocode decode failed: %w", err)
	}

	if len(geo.Results) == 0 {
		return 0, 0, "", fmt.Errorf("no location found for %q", name)
	}

	r := geo.Results[0]
	label := fmt.Sprintf("%s, %s, %s", r.Name, r.Admin1, r.Country)
	return r.Latitude, r.Longitude, label, nil
}

func fetchWeather(lat, lon float64) (forecastResponse, error) {
	base, _ := url.Parse("https://api.open-meteo.com/v1/forecast")
	q := base.Query()
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("current", "temperature_2m,wind_speed_10m,weather_code")
	base.RawQuery = q.Encode()
	finalURL := base.String()
	resp, err := http.Get(finalURL)
	if err != nil {
		return forecastResponse{}, fmt.Errorf("weather request failed:  %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return forecastResponse{}, fmt.Errorf("weather unexpected status: %s", resp.Status)
	}
	var result forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return forecastResponse{}, fmt.Errorf("decode failed: %w", err)
	}

	return result, nil
}

func run(name string) error {
	lat, lon, label, err := geocode(name)
	if err != nil {
		return err
	}
	weather, err := fetchWeather(lat, lon)
	if err != nil {
		return err
	}
	fmt.Printf("%s (%.2f, %.2f)\n", label, lat, lon)
	fmt.Printf("  Temperature: %.1f°C\n", weather.Current.Temperature)
	fmt.Printf("  Conditions:  %s\n", weatherText(weather.Current.WeatherCode))
	return nil
}

// weatherText maps a WMO weather code to a human description.
// Full table: https://open-meteo.com/en/docs (search "WMO Weather interpretation codes")
func weatherText(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1, 2, 3:
		return "Partly cloudy to overcast"
	case 45, 48:
		return "Fog"
	case 51, 53, 55:
		return "Drizzle"
	case 61, 63, 65:
		return "Rain"
	case 71, 73, 75:
		return "Snow"
	case 80, 81, 82:
		return "Rain showers"
	case 95, 96, 99:
		return "Thunderstorm"
	default:
		return fmt.Sprintf("Unknown (code %d)", code)
	}
}
