package places

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

const BikeInformationURL = "https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_information"
const BikeStatusURL = "https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_status"

type Station struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Lat        float64    `json:"lat"`
	Lon        float64    `json:"lon"`
	Bikes      *int       `json:"bikes"`
	Docks      *int       `json:"docks"`
	ReportedAt *time.Time `json:"reportedAt"`
	Renting    *bool      `json:"renting"`
	Returning  *bool      `json:"returning"`
}

type stationInformation struct {
	Data struct {
		Stations []struct {
			ID   string `json:"station_id"`
			Name []struct {
				Text     string `json:"text"`
				Language string `json:"language"`
			} `json:"name"`
			Lat *float64 `json:"lat"`
			Lon *float64 `json:"lon"`
		} `json:"stations"`
	} `json:"data"`
}

type stationStatuses struct {
	Data struct {
		Stations []struct {
			ID         string     `json:"station_id"`
			Bikes      *int       `json:"num_vehicles_available"`
			Docks      *int       `json:"num_docks_available"`
			ReportedAt *time.Time `json:"last_reported"`
			Installed  *bool      `json:"is_installed"`
			Renting    *bool      `json:"is_renting"`
			Returning  *bool      `json:"is_returning"`
		} `json:"stations"`
	} `json:"data"`
}

func FetchBikes(ctx context.Context, client *http.Client, informationURL, statusURL string) ([]Station, string, error) {
	var info stationInformation
	if err := getJSON(ctx, client, informationURL, &info); err != nil {
		return nil, "", fmt.Errorf("bike station information: %w", err)
	}
	var status stationStatuses
	if err := getJSON(ctx, client, statusURL, &status); err != nil {
		return nil, "", fmt.Errorf("bike station status: %w", err)
	}
	if info.Data.Stations == nil || status.Data.Stations == nil {
		return nil, "", fmt.Errorf("bike station feed missing stations")
	}
	byID := make(map[string]int, len(status.Data.Stations))
	for i, entry := range status.Data.Stations {
		if _, exists := byID[entry.ID]; exists || entry.ID == "" {
			return nil, "", fmt.Errorf("bike status contains duplicate or empty station ID")
		}
		byID[entry.ID] = i
	}
	seen := make(map[string]bool)
	stations := make([]Station, 0, len(info.Data.Stations))
	skipped := 0
	for _, entry := range info.Data.Stations {
		name := ""
		for _, candidate := range entry.Name {
			if candidate.Language == "en" {
				name = strings.TrimSpace(candidate.Text)
				break
			}
		}
		if entry.ID == "" || len(entry.ID) > 128 || seen[entry.ID] || name == "" || entry.Lat == nil || entry.Lon == nil ||
			math.IsNaN(*entry.Lat) || math.IsInf(*entry.Lat, 0) || *entry.Lat < -90 || *entry.Lat > 90 ||
			math.IsNaN(*entry.Lon) || math.IsInf(*entry.Lon, 0) || *entry.Lon < -180 || *entry.Lon > 180 {
			skipped++
			continue
		}
		seen[entry.ID] = true
		station := Station{ID: entry.ID, Name: name, Lat: *entry.Lat, Lon: *entry.Lon}
		if i, ok := byID[entry.ID]; ok {
			entryStatus := status.Data.Stations[i]
			if entryStatus.Installed != nil && !*entryStatus.Installed {
				continue
			}
			if entryStatus.Bikes == nil || *entryStatus.Bikes < 0 || entryStatus.Docks == nil || *entryStatus.Docks < 0 {
				skipped++
				continue
			}
			station.Bikes, station.Docks = entryStatus.Bikes, entryStatus.Docks
			station.ReportedAt, station.Renting, station.Returning = entryStatus.ReportedAt, entryStatus.Renting, entryStatus.Returning
		} else {
			skipped++
			continue
		}
		stations = append(stations, station)
	}
	if len(info.Data.Stations) > 0 && len(stations) == 0 {
		return nil, "", fmt.Errorf("bike station feed contains no usable stations")
	}
	warning := ""
	if skipped > 0 {
		warning = fmt.Sprintf("Skipped %d invalid or unavailable bike stations.", skipped)
	}
	return stations, warning, nil
}
