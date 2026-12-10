/*
source.go coordinates one GTFS-Realtime fetch for the shared poller.
It keeps schedule metadata in memory, checks when it needs refreshing, and
retries metadata problems after five minutes. It fetches live vehicle positions,
then passes them and the schedule lookups to Normalize to create model.Vehicle
records. Metadata and validation problems become warnings where possible, so
usable positions can still load. The poller handles timing and storing results;
this file does not run its own polling loop.
*/
package gtfsrt

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/model"
)

type Source struct {
	client            *Client
	schedule          *Schedule
	nextScheduleCheck time.Time
	scheduleWarning   string
	source            string
	cachePath         string
}

func NewSource(client *Client, source, cachePath string) *Source {
	return &Source{client: client, source: source, cachePath: cachePath}
}

func (s *Source) Fetch(ctx context.Context) ([]model.Vehicle, string, error) {
	if time.Now().After(s.nextScheduleCheck) {
		schedule, warning, err := s.client.LoadSchedule(ctx, s.cachePath)
		s.nextScheduleCheck = time.Now().Add(24 * time.Hour)
		if err != nil {
			s.scheduleWarning = fmt.Sprintf("%s route metadata unavailable: %v", s.client.name, err)
			s.nextScheduleCheck = time.Now().Add(5 * time.Minute)
		} else {
			s.schedule = schedule
			s.scheduleWarning = warning
			s.nextScheduleCheck = schedule.refreshAt
			if warning != "" {
				s.nextScheduleCheck = time.Now().Add(5 * time.Minute)
			}
		}
	}
	data, err := s.client.Fetch(ctx)
	if err != nil {
		return nil, s.scheduleWarning, err
	}
	vehicles, stats := Normalize(data, s.schedule, s.source, s.client.name)
	warning := s.scheduleWarning
	if stats.Skipped > 0 {
		warning = strings.TrimSpace(fmt.Sprintf("%s Skipped %d invalid or duplicate %s vehicle records.", warning, stats.Skipped, s.client.name))
	}
	if stats.InvalidFields > 0 {
		warning = strings.TrimSpace(fmt.Sprintf("%s Ignored %d invalid speed, bearing or timestamp values.", warning, stats.InvalidFields))
	}
	if len(data.GetEntity()) > 0 && len(vehicles) == 0 {
		return nil, warning, fmt.Errorf("%s response contains no usable vehicle positions", s.client.name)
	}
	return vehicles, warning, nil
}
