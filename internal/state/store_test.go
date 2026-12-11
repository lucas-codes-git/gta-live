package state

import (
	"sync"
	"testing"

	"github.com/lucas-codes-git/gta-live/internal/model"
)

func TestStoreSliceIsolation(t *testing.T) {
	var store Store
	input := []model.Vehicle{{ID: "adsb:first"}}
	store.Replace(input)

	input[0].ID = "changed input"
	snapshot := store.Snapshot()
	if len(snapshot) != 1 || snapshot[0].ID != "adsb:first" {
		t.Fatalf("Snapshot() = %+v, want original vehicle", snapshot)
	}

	snapshot[0].ID = "changed snapshot"
	next := store.Snapshot()
	if len(next) != 1 || next[0].ID != "adsb:first" {
		t.Fatalf("Snapshot() = %+v, want original vehicle", next)
	}

	store.Replace([]model.Vehicle{{ID: "adsb:second"}, {ID: "adsb:third"}})
	updated := store.Snapshot()
	if len(updated) != 2 || updated[0].ID != "adsb:second" || updated[1].ID != "adsb:third" {
		t.Fatalf("Snapshot() = %+v, want replacement vehicles only", updated)
	}
	if snapshot[0].ID != "changed snapshot" {
		t.Fatal("replacing vehicles modified an earlier snapshot")
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	var store Store
	store.Replace([]model.Vehicle{{ID: "adsb:first"}})

	var workers sync.WaitGroup
	for range 4 {
		workers.Add(2)
		go func() {
			defer workers.Done()
			for range 100 {
				store.Replace([]model.Vehicle{{ID: "adsb:first"}})
			}

		}()
		go func() {
			defer workers.Done()
			for range 100 {
				snapshot := store.Snapshot()
				if len(snapshot) != 1 || snapshot[0].ID != "adsb:first" {
					t.Errorf("Snapshot() = %+v, want one complete vehicle", snapshot)
					return
				}
			}
		}()
	}
	workers.Wait()
}

func TestReplaceSourceIsolation(t *testing.T) {
	var store Store
	aircraft := []model.Vehicle{{ID: "adsb:plane", Source: "adsb"}}
	ttc := []model.Vehicle{{ID: "ttc:bus", Source: "ttc"}}
	if err := store.ReplaceSource("adsb", aircraft); err != nil {
		t.Fatal(err)
	}

	if err := store.ReplaceSource("ttc", ttc); err != nil {
		t.Fatal(err)
	}
	ttc[0].ID = "changed"
	if got := store.Snapshot(); len(got) != 2 || got[1].ID != "ttc:bus" {
		t.Fatalf("snapshot = %+v", got)
	}
	if err := store.ReplaceSource("ttc", aircraft); err == nil {
		t.Fatal("accepted vehicles from the wrong source")
	}
	if err := store.ReplaceSource("ttc", nil); err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot(); len(got) != 1 || got[0].ID != "adsb:plane" {
		t.Fatalf("clearing TTC removed aircraft: %+v", got)
	}
}

func TestSubscriptionsCoalesceAndUnsubscribe(t *testing.T) {
	var store Store
	updates, unsubscribe := store.Subscribe()
	for range 10 {
		store.Replace([]model.Vehicle{{ID: "adsb:plane"}})
	}
	select {
	case <-updates:
	default:
		t.Fatal("missing update notification")
	}
	select {
	case <-updates:
		t.Fatal("notifications were not coalesced")
	default:
	}
	unsubscribe()
	store.Replace(nil)
	select {
	case <-updates:
		t.Fatal("received an update after unsubscribing")
	default:
	}
}
