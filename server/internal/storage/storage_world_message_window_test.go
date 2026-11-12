package storage

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"qingzhou/server/internal/model"
)

func TestListRecentWorldMessagesReturnsChronologicalWindow(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	world := &model.World{ID: "recent-world", Title: "Recent messages"}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ {
		if err := store.SaveWorldMessage(&model.WorldMessage{
			ID:        fmt.Sprintf("world-message-%02d", i),
			WorldID:   world.ID,
			Role:      "user",
			Content:   fmt.Sprintf("message-%02d", i),
			CreatedAt: base.Add(time.Duration(i/2) * time.Second),
		}); err != nil {
			t.Fatal(err)
		}
	}

	messages, err := store.ListRecentWorldMessages(world.ID, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 6 {
		t.Fatalf("got %d messages, want 6", len(messages))
	}
	for i, message := range messages {
		want := fmt.Sprintf("world-message-%02d", i+14)
		if message.ID != want {
			t.Fatalf("message %d = %q, want %q", i, message.ID, want)
		}
	}

	latest, err := store.GetLatestWorldMessage(world.ID, "user")
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != "world-message-19" {
		t.Fatalf("latest user message=%q, want world-message-19", latest.ID)
	}
}
