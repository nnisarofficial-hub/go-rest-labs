package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

type forecastResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		WeatherCode int     `json:"weather_code"`
	} `json:"current"`
}

func main() {
	lat := flag.Float64("lat", 0, "latitude")
	lon := flag.Float64("lon", 0, "longitude")
	flag.Parse()

	if err := run(*lat, *lon); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(lat, lon float64) error {
	base, _ := url.Parse("https://api.open-meteo.com/v1/forecast")
	q := base.Query()
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("current", "temperature_2m,wind_speed_10m,weather_code")
	base.RawQuery = q.Encode()
	finalURL := base.String()
	resp, err := http.Get(finalURL)
	if err != nil {
		return fmt.Errorf("request failed:  %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	var result forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode failed: %w", err)
	}
	fmt.Printf("Weather at %.2f, %.2f\n", lat, lon)
	fmt.Printf("  Temperature: %.1f°C\n", result.Current.Temperature)
	fmt.Printf("  Wind:        %.1f km/h\n", result.Current.WindSpeed)
	fmt.Printf("  Conditions:  %s\n", weatherText(result.Current.WeatherCode))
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
