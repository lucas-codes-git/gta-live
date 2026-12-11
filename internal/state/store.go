package state

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/lucas-codes-git/gta-live/internal/model"
)

// Store holds the latest vehicles. Pointer fields in vehicles must remain immutable.
type Store struct {
	mu          sync.RWMutex
	vehicles    []model.Vehicle
	statuses    map[string]model.SourceStatus
	subscribers map[chan struct{}]struct{}
}

// ReplaceSource replaces only this source's vehicles, preserving the other feeds.
func (s *Store) ReplaceSource(source string, vehicles []model.Vehicle) error {
	if source == "" {
		return fmt.Errorf("replacing vehicles: source is empty")
	}
	for _, vehicle := range vehicles {
		if vehicle.Source != source {
			return fmt.Errorf("replacing %s vehicles: %s belongs to %q", source, vehicle.ID, vehicle.Source)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make([]model.Vehicle, 0, len(s.vehicles)+len(vehicles))
	for _, vehicle := range s.vehicles {
		if vehicle.Source != source {
			next = append(next, vehicle)
		}
	}
	s.vehicles = append(next, vehicles...)
	s.notify()
	return nil
}

// Subscribe reports vehicle changes without blocking feed updates.
func (s *Store) Subscribe() (<-chan struct{}, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subscribers == nil {
		s.subscribers = make(map[chan struct{}]struct{})
	}
	updates := make(chan struct{}, 1)
	s.subscribers[updates] = struct{}{}
	return updates, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.subscribers, updates)
	}
}

func (s *Store) notify() {
	for updates := range s.subscribers {
		select {
		case updates <- struct{}{}:
		default:
		}
	}
}

func (s *Store) SetSourceStatus(status model.SourceStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.statuses == nil {
		s.statuses = make(map[string]model.SourceStatus)
	}
	s.statuses[status.Source] = status
}

func (s *Store) SourceStatuses() []model.SourceStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	statuses := make([]model.SourceStatus, 0, len(s.statuses))
	for _, status := range s.statuses {
		statuses = append(statuses, status)
	}
	sort.Slice(statuses, func(i, j int) bool { return statuses[i].Source < statuses[j].Source })
	return statuses
}

// Replace replaces the current vehicles with a copy of the supplied slice.
func (s *Store) Replace(vehicles []model.Vehicle) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.vehicles = slices.Clone(vehicles)
	s.notify()
}

// Snapshot returns a copy of the current vehicle slice.
func (s *Store) Snapshot() []model.Vehicle {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.vehicles)
}
