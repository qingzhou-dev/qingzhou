package storage

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"qingzhou/server/internal/model"
)

func TestListMessagePageUsesStableChronologicalCursor(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	character := &model.Character{ID: "pagination-character", Name: "Pagination test"}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}
	chat, err := store.GetOrCreateChat(character.ID)
	if err != nil {
		t.Fatal(err)
	}

	const total = 105
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < total; i++ {
		message := &model.Message{
			ID:        fmt.Sprintf("message-%03d", i),
			ChatID:    chat.ID,
			Role:      "user",
			Content:   fmt.Sprintf("body-%03d", i),
			CreatedAt: base.Add(time.Duration(i/2) * time.Second),
		}
		if err := store.SaveMessage(message); err != nil {
			t.Fatal(err)
		}
	}

	var gotIDs []string
	before := ""
	for pageNumber := 0; pageNumber < 3; pageNumber++ {
		page, hasMore, err := store.ListMessagePage(chat.ID, 50, before)
		if err != nil {
			t.Fatal(err)
		}
		pageIDs := make([]string, 0, len(page))
		for _, message := range page {
			pageIDs = append(pageIDs, message.ID)
		}
		gotIDs = append(pageIDs, gotIDs...)
		if pageNumber < 2 && !hasMore {
			t.Fatalf("page %d unexpectedly reported no older messages", pageNumber+1)
		}
		if pageNumber == 2 && hasMore {
			t.Fatal("last page unexpectedly reported more messages")
		}
		if hasMore {
			before = page[0].ID
		}
	}

	if len(gotIDs) != total {
		t.Fatalf("loaded %d messages, want %d", len(gotIDs), total)
	}
	for i, id := range gotIDs {
		want := fmt.Sprintf("message-%03d", i)
		if id != want {
			t.Fatalf("message %d = %q, want %q", i, id, want)
		}
	}
}

func TestListMessagePageReturnsEmptyPageForMissingCursor(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	messages, hasMore, err := store.ListMessagePage("missing-chat", 50, "deleted-message")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 0 || hasMore {
		t.Fatalf("messages=%d hasMore=%v for missing cursor", len(messages), hasMore)
	}
}
