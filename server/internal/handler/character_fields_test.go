package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestSaveCharacterClearsOmittedButProvidedEmptyFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	original := &model.Character{
		ID:                     "clearing-character",
		Name:                   "Alice",
		Personality:            "冷静",
		MesExample:             "<START>\n{{user}}: 你好\n{{char}}: *点头*",
		PostHistoryInstruction: "保持简短",
		CreatorNotes:           "来源：手写",
		AlternateGreetings:     []string{"备用开场一"},
	}
	if err := store.SaveCharacter(original); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/api/v1/characters/:id", NewHandler(store, t.TempDir()).SaveCharacter)

	// mes_example is explicitly emptied; creator_notes is omitted and must be preserved.
	payload := `{"name":"Alice","mes_example":"","post_history_instructions":"","alternate_greetings":[]}`
	request := httptest.NewRequest(http.MethodPut, "/api/v1/characters/clearing-character", bytes.NewBufferString(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", response.Code, response.Body.String())
	}

	got, err := store.GetCharacter(original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MesExample != "" || got.PostHistoryInstruction != "" {
		t.Fatalf("explicitly cleared fields were restored: mes_example=%q post_history=%q", got.MesExample, got.PostHistoryInstruction)
	}
	if len(got.AlternateGreetings) != 0 {
		t.Fatalf("alternate greetings were restored: %v", got.AlternateGreetings)
	}
	if got.CreatorNotes != "来源：手写" {
		t.Fatalf("omitted creator_notes should be preserved, got %q", got.CreatorNotes)
	}
	if got.Personality != "冷静" {
		t.Fatalf("omitted personality should be preserved, got %q", got.Personality)
	}
}

func TestSaveCharacterPersistsEditorPromptFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveCharacter(&model.Character{ID: "prompt-fields", Name: "Alice"}); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/api/v1/characters/:id", NewHandler(store, t.TempDir()).SaveCharacter)
	payload := `{"name":"Alice","mes_example":"<START>\n{{user}}: 在吗\n{{char}}: 在。","post_history_instructions":"每次只回一句","alternate_greetings":["另一段开场"],"creator_notes":"备注"}`
	request := httptest.NewRequest(http.MethodPut, "/api/v1/characters/prompt-fields", bytes.NewBufferString(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", response.Code, response.Body.String())
	}

	got, err := store.GetCharacter("prompt-fields")
	if err != nil {
		t.Fatal(err)
	}
	if got.MesExample == "" || got.PostHistoryInstruction != "每次只回一句" || got.CreatorNotes != "备注" {
		t.Fatalf("prompt fields not persisted: %+v", got)
	}
	if !reflect.DeepEqual(got.AlternateGreetings, []string{"另一段开场"}) {
		t.Fatalf("alternate greetings=%v", got.AlternateGreetings)
	}
}
