package places

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

const WeatherTorontoURL = "https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-143?f=json"
const WeatherIslandURL = "https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-128?f=json"

type Weather struct {
	Station     string     `json:"station"`
	Condition   string     `json:"condition"`
	Temperature *float64   `json:"temperature"`
	WindKmh     *float64   `json:"windKmh"`
	ObservedAt  *time.Time `json:"observedAt"`
}

type weatherResponse struct {
	Properties struct {
		Conditions struct {
			Station struct {
				Value struct {
					En string `json:"en"`
				} `json:"value"`
			} `json:"station"`
			Condition struct {
				En string `json:"en"`
			} `json:"condition"`
			Timestamp struct {
				En *time.Time `json:"en"`
			} `json:"timestamp"`
			Temperature struct {
				Value struct {
					En *float64 `json:"en"`
				} `json:"value"`
			} `json:"temperature"`
			Wind struct {
				Speed struct {
					Value struct {
						En *float64 `json:"en"`
					} `json:"value"`
				} `json:"speed"`
			} `json:"wind"`
		} `json:"currentConditions"`
	} `json:"properties"`
}

func FetchWeather(ctx context.Context, client *http.Client, urls []string) ([]Weather, string, error) {
	weather := make([]Weather, 0, len(urls))
	for _, url := range urls {
		var response weatherResponse
		if err := getJSON(ctx, client, url, &response); err != nil {
			return nil, "", fmt.Errorf("weather conditions: %w", err)
		}
		conditions := response.Properties.Conditions
		item := Weather{
			Station:     strings.TrimSpace(conditions.Station.Value.En),
			Condition:   strings.TrimSpace(conditions.Condition.En),
			Temperature: conditions.Temperature.Value.En,
			WindKmh:     conditions.Wind.Speed.Value.En,
			ObservedAt:  conditions.Timestamp.En,
		}
		if item.Station == "" || item.ObservedAt == nil ||
			(item.Temperature != nil && (math.IsNaN(*item.Temperature) || math.IsInf(*item.Temperature, 0))) ||
			(item.WindKmh != nil && (math.IsNaN(*item.WindKmh) || math.IsInf(*item.WindKmh, 0) || *item.WindKmh < 0)) {
			return nil, "", fmt.Errorf("weather conditions contain invalid station, time or measurements")
		}
		weather = append(weather, item)
	}
	return weather, "", nil
}
