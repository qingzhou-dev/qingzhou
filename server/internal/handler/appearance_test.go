package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestCharacterCurrentLookSavedThroughAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	character := &model.Character{ID: "look-chat", Name: "Alice", Description: "长发"}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/api/v1/characters/:id", NewHandler(store, t.TempDir()).SaveCharacter)
	// Covers only the HTTP field round-trip; the apply logic is unit-tested in
	// service.ApplyAppearanceUpdates / ApplyAppearanceToCharacter.
	payload := `{"name":"Alice","current_look":"黑色短发，左臂义肢"}`
	request := httptest.NewRequest(http.MethodPut, "/api/v1/characters/look-chat", bytes.NewBufferString(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}

	got, err := store.GetCharacter("look-chat")
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentLook != "黑色短发，左臂义肢" {
		t.Fatalf("current_look=%q", got.CurrentLook)
	}
}
