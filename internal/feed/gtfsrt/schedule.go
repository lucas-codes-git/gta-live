/*
schedule.go loads static GTFS route and trip reference data, not live positions.
It downloads and caches the official GTFS ZIP for 24 hours, parsing routes.txt
and trips.txt into lookup maps for route names, scheduled vehicle types and
destination headsigns. Downloads are validated before replacing the disk cache.
If a refresh fails, a readable older cache can still be used with a warning.
*/
package gtfsrt

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxScheduleBytes = 128 << 20

type Route struct {
	Name string
	Kind string
}

type Trip struct {
	RouteID  string
	Headsign string
}

type Schedule struct {
	Routes    map[string]Route
	Trips     map[string]Trip
	refreshAt time.Time
}

// LoadSchedule refreshes the disk cache daily. A stale cache is used only with an explicit warning.
func (c *Client) LoadSchedule(ctx context.Context, path string) (*Schedule, string, error) {
	cached, cacheErr := readSchedule(ctx, path)
	if cacheErr == nil {
		info, err := os.Stat(path)
		if err != nil {
			return nil, "", fmt.Errorf("checking %s schedule cache: %w", c.name, err)
		}
		cached.refreshAt = info.ModTime().Add(24 * time.Hour)
		if time.Since(info.ModTime()) < 24*time.Hour {
			return cached, "", nil
		}
	}
	if ctx.Err() != nil {
		return nil, "", ctx.Err()
	}
	schedule, err := c.downloadSchedule(ctx, path)
	if err != nil {
		if cached != nil {
			return cached, fmt.Sprintf("%s schedule refresh failed; using cached route metadata: %v", c.name, err), nil
		}
		if cacheErr != nil && !errors.Is(cacheErr, os.ErrNotExist) {
			err = errors.Join(err, cacheErr)
		}
		return nil, "", err
	}
	if cacheErr != nil && !errors.Is(cacheErr, os.ErrNotExist) {
		return schedule, fmt.Sprintf("Replaced an unreadable %s schedule cache: %v", c.name, cacheErr), nil
	}
	return schedule, "", nil
}

func (c *Client) downloadSchedule(ctx context.Context, path string) (*Schedule, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("creating %s schedule cache: %w", c.name, err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".surface-*.zip")
	if err != nil {
		return nil, fmt.Errorf("creating %s schedule download: %w", c.name, err)
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.scheduleURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building %s schedule request: %w", c.name, err)
	}
	req.Header.Set("User-Agent", "gta-live-hackathon/0.1")
	resp, err := c.scheduleClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting %s schedule: %w", c.name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("requesting %s schedule: HTTP %s", c.name, resp.Status)
	}
	n, err := io.Copy(file, io.LimitReader(resp.Body, maxScheduleBytes+1))
	if err != nil {
		return nil, fmt.Errorf("downloading %s schedule: %w", c.name, err)
	}
	if n > maxScheduleBytes {
		return nil, fmt.Errorf("downloading %s schedule: exceeded 128 MiB limit", c.name)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("closing %s schedule download: %w", c.name, err)
	}
	schedule, err := readSchedule(ctx, file.Name())
	if err != nil {
		return nil, err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return nil, fmt.Errorf("saving %s schedule cache: %w", c.name, err)
	}
	schedule.refreshAt = time.Now().Add(24 * time.Hour)
	return schedule, nil
}

func readSchedule(ctx context.Context, path string) (*Schedule, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("opening GTFS schedule: %w", err)
	}
	defer archive.Close()
	schedule := &Schedule{Routes: make(map[string]Route), Trips: make(map[string]Trip)}
	err = readCSV(ctx, &archive.Reader, "routes.txt", []string{"route_id", "route_short_name", "route_long_name", "route_type"}, func(row map[string]string) error {
		id := row["route_id"]
		if id == "" {
			return fmt.Errorf("empty route_id")
		}
		kind := "transit"
		switch row["route_type"] {
		case "0":
			kind = "streetcar"
		case "3":
			kind = "bus"
		}
		schedule.Routes[id] = Route{Name: cleanText(strings.TrimSpace(row["route_short_name"] + " " + row["route_long_name"])), Kind: kind}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = readCSV(ctx, &archive.Reader, "trips.txt", []string{"trip_id", "route_id", "trip_headsign"}, func(row map[string]string) error {
		if row["trip_id"] == "" || row["route_id"] == "" {
			return fmt.Errorf("empty trip_id or route_id")
		}
		schedule.Trips[row["trip_id"]] = Trip{RouteID: row["route_id"], Headsign: cleanText(row["trip_headsign"])}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(schedule.Routes) == 0 || len(schedule.Trips) == 0 {
		return nil, fmt.Errorf("GTFS schedule contains no routes or trips")
	}
	return schedule, nil
}

func readCSV(ctx context.Context, archive *zip.Reader, name string, columns []string, visit func(map[string]string) error) error {
	for _, file := range archive.File {
		if file.Name != name {
			continue
		}
		const maxCSVBytes = 32 << 20
		if file.UncompressedSize64 > maxCSVBytes {
			return fmt.Errorf("reading GTFS %s: exceeds 32 MiB limit", name)
		}
		body, err := file.Open()
		if err != nil {
			return fmt.Errorf("opening GTFS %s: %w", name, err)
		}
		defer body.Close()
		limited := &io.LimitedReader{R: body, N: maxCSVBytes + 1}
		reader := csv.NewReader(limited)
		header, err := reader.Read()
		if err != nil {
			return fmt.Errorf("reading GTFS %s header: %w", name, err)
		}
		index := make(map[string]int)
		for i, field := range header {
			index[strings.TrimPrefix(strings.TrimSpace(field), "\ufeff")] = i
		}
		for _, column := range columns {
			if _, ok := index[column]; !ok {
				return fmt.Errorf("GTFS %s is missing column %s", name, column)
			}
		}
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			record, err := reader.Read()
			if limited.N == 0 {
				return fmt.Errorf("reading GTFS %s: exceeds 32 MiB limit", name)
			}
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return fmt.Errorf("reading GTFS %s: %w", name, err)
			}
			row := make(map[string]string, len(columns))
			for _, column := range columns {
				row[column] = strings.TrimSpace(record[index[column]])
			}
			if err := visit(row); err != nil {
				return fmt.Errorf("reading GTFS %s: %w", name, err)
			}
		}
	}
	return fmt.Errorf("GTFS schedule is missing %s", name)
}

func cleanText(value string) string {
	runes := []rune(strings.TrimSpace(value))
	return string(runes[:min(len(runes), 256)])
}
