package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestListMessagesSupportsCursorPagesAndLegacyArray(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	character := &model.Character{ID: "messages-api-character", Name: "API pagination"}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}
	chat, err := store.GetOrCreateChat(character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if err := store.SaveMessage(&model.Message{
			ID:        string(rune('0' + i)),
			ChatID:    chat.ID,
			Role:      "user",
			Content:   "message",
			CreatedAt: time.Date(2025, 1, 1, 0, 0, i, 0, time.UTC),
		}); err != nil {
			t.Fatal(err)
		}
	}

	router := gin.New()
	router.GET("/chats/:id/messages", NewHandler(store, t.TempDir()).ListMessages)

	pageRequest := httptest.NewRequest(http.MethodGet, "/chats/"+chat.ID+"/messages?limit=2", nil)
	pageResponse := httptest.NewRecorder()
	router.ServeHTTP(pageResponse, pageRequest)
	if pageResponse.Code != http.StatusOK {
		t.Fatalf("page status=%d body=%s", pageResponse.Code, pageResponse.Body.String())
	}
	var page struct {
		Messages   []*model.Message `json:"messages"`
		HasMore    bool             `json:"has_more"`
		NextCursor string           `json:"next_cursor"`
	}
	if err := json.Unmarshal(pageResponse.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 2 || page.Messages[0].ID != "2" || page.Messages[1].ID != "3" || !page.HasMore || page.NextCursor != "2" {
		t.Fatalf("unexpected page: %+v", page)
	}

	legacyRequest := httptest.NewRequest(http.MethodGet, "/chats/"+chat.ID+"/messages", nil)
	legacyResponse := httptest.NewRecorder()
	router.ServeHTTP(legacyResponse, legacyRequest)
	var legacy []*model.Message
	if err := json.Unmarshal(legacyResponse.Body.Bytes(), &legacy); err != nil {
		t.Fatal(err)
	}
	if len(legacy) != 3 {
		t.Fatalf("legacy route returned %d messages, want 3", len(legacy))
	}
}
