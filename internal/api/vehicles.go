package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/lucas-codes-git/gta-live/internal/model"
	"github.com/lucas-codes-git/gta-live/internal/state"
)

func VehiclesHandler(store *state.Store, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vehicles := store.Snapshot()
		if vehicles == nil {
			vehicles = []model.Vehicle{}
		}

		data, err := json.Marshal(vehicles)
		if err != nil {
			logger.Error("Failed to encode vehicles", "error", err)
			http.Error(w, "Failed to encode vehicles", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, err = w.Write(data)

		if err != nil {
			logger.Error("Failed to write vehicles response", "error", err)
		}
	}
}
