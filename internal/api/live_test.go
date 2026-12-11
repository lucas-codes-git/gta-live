package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/lucas-codes-git/gta-live/internal/model"
	"github.com/lucas-codes-git/gta-live/internal/state"
)

func TestLiveNotifiesAfterVehicleUpdate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var store state.Store
	server := httptest.NewServer(LiveHandler(ctx, &store, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	read := func() {
		t.Helper()
		readCtx, done := context.WithTimeout(ctx, 2*time.Second)
		defer done()
		_, data, err := conn.Read(readCtx)
		if err != nil || string(data) != "update" {
			t.Fatalf("notification = %q, error = %v", data, err)
		}
	}
	read()
	if err := store.ReplaceSource("adsb", []model.Vehicle{{ID: "adsb:1", Source: "adsb"}}); err != nil {
		t.Fatal(err)
	}
	read()
}

func TestLiveRejectsCrossOrigin(t *testing.T) {
	var store state.Store
	server := httptest.NewServer(LiveHandler(context.Background(), &store, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()
	header := http.Header{"Origin": []string{"https://unrelated.example"}}
	conn, response, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), &websocket.DialOptions{HTTPHeader: header})
	if conn != nil {
		conn.CloseNow()
	}

	if err == nil || response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin connection: response = %v, error = %v", response, err)
	}
}

func TestLiveClosesOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var store state.Store
	server := httptest.NewServer(LiveHandler(ctx, &store, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer conn.CloseNow()
	readCtx, done := context.WithTimeout(context.Background(), 2*time.Second)
	defer done()
	if _, _, err := conn.Read(readCtx); err != nil {
		cancel()
		t.Fatal(err)
	}
	cancel()
	if _, _, err := conn.Read(readCtx); err == nil || readCtx.Err() != nil {
		t.Fatalf("connection did not close promptly on shutdown: %v", err)
	}
}
