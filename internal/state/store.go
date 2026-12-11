package state

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/lucas-codes-git/gta-live/internal/model"
)

// Store keeps the latest snapshots; published pointer fields must stay immutable.
type Store struct {
	mu          sync.RWMutex
	vehicles    []model.Vehicle
	statuses    map[string]model.SourceStatus
	subscribers map[chan struct{}]struct{}
}

// ReplaceSource leaves the other sources untouched.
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

// Subscribe coalesces updates so slow clients cannot block pollers.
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

func (s *Store) Replace(vehicles []model.Vehicle) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.vehicles = slices.Clone(vehicles)
	s.notify()
}

// Snapshot copies the slice, not the vehicles' pointer fields.
func (s *Store) Snapshot() []model.Vehicle {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.vehicles)
}
