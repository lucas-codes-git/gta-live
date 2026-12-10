package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/lucas-codes-git/gta-live/internal/state"
)

func SourcesHandler(store *state.Store, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := json.Marshal(store.SourceStatuses())
		if err != nil {
			logger.Error("Failed to encode source status", "error", err)
			http.Error(w, "Failed to encode source status", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := w.Write(data); err != nil {
			logger.Error("Failed to write source status", "error", err)
		}
	}
}
