package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lucas-codes-git/gta-live/internal/state"
)

func TestLiveResponsesAreUncachedJSONArrays(t *testing.T) {
	var store state.Store
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tt := range []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/api/vehicles", VehiclesHandler(&store, logger)},
		{"/api/sources", SourcesHandler(&store, logger)},
	} {
		t.Run(tt.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tt.handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.path, nil))
			var data []json.RawMessage
			if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" ||
				recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: %d %v", recorder.Code, recorder.Header())
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &data); err != nil || data == nil {
				t.Fatalf("response is not an array: %s", recorder.Body)
			}
		})
	}
}
