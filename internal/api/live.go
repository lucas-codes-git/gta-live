package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/lucas-codes-git/gta-live/internal/state"
)

// LiveHandler notifies clients when a vehicle snapshot changes.
func LiveHandler(ctx context.Context, store *state.Store, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			logger.Warn("WebSocket connection rejected", "error", err)
			return
		}
		defer conn.CloseNow()
		updates, unsubscribe := store.Subscribe()
		defer unsubscribe()
		readCtx := conn.CloseRead(ctx)
		send := func() bool {
			writeCtx, cancel := context.WithTimeout(readCtx, 5*time.Second)
			defer cancel()
			if err := conn.Write(writeCtx, websocket.MessageText, []byte("update")); err != nil {
				if readCtx.Err() == nil {
					logger.Warn("WebSocket notification failed", "error", err)
				}
				return false
			}
			return true
		}
		if !send() {
			return
		}
		for {
			select {
			case <-readCtx.Done():
				return
			case <-updates:
				if !send() {
					return
				}
			}
		}
	}
}
