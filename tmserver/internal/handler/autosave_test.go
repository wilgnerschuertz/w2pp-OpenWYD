package handler

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestAutoSavePersistsPlayingCharacter(t *testing.T) {
	db := newDB()
	db.loadResult = world.CharacterState{Slot: 0, Name: "Hero", Level: 50, HP: 1000, MaxHP: 1000}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	d := New(Config{Log: log, TicksPerSecond: 1, AutoSaveSeconds: 1})
	w := world.New(world.Config{GridDim: 16}, log, db, d.Handle)
	w.SetTickHandler(10*time.Millisecond, d.Tick)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = w.Serve(ctx, ln); close(done) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("server did not stop")
		}
	}()

	c := enterWorld(t, ln.Addr().String())
	defer c.Close()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if save, n := db.lastSavedChar(); n > 0 {
			// Character login is asynchronous; an early no-op save may be from the
			// transition before the player entity is hydrated. The periodic save we
			// care about must contain the fully loaded live state.
			if save.Level != 50 {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			if save.AccountID != 7 || save.Slot != 0 {
				t.Fatalf("autosave = %+v, want tester slot 0 live state", save)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("autosave did not persist the playing character")
}
