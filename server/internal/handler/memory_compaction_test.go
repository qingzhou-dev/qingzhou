package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestCompactWorldMemoriesPersistsCharacterAndStandaloneNPC(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"保留的重要经历与承诺"}}]}`))
	}))
	defer server.Close()

	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}

	longNote := strings.Repeat("过去的重要经历。", 500)
	notes := []string{longNote, "近期1", "近期2", "近期3", "近期4", "近期5"}
	character := &model.Character{ID: "character-memory", Name: "Alice", MemoryNotes: append([]string(nil), notes...)}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}
	world := &model.World{
		ID:           "world-memory",
		Title:        "Memory world",
		CharacterIDs: []string{character.ID},
		Model:        "world-model",
		NPCs: []model.WorldNPC{
			{ID: "npc_" + character.ID, Name: character.Name, MemoryNotes: append([]string(nil), notes...)},
			{ID: "npc-standalone", Name: "Standalone", MemoryNotes: append([]string(nil), notes...)},
		},
	}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}

	h := NewHandler(store, t.TempDir())
	settings := &model.Settings{BaseURL: server.URL, APIKey: "test-key", Model: "global-model"}
	h.compactWorldMemories(world.ID, world.Model, settings)

	gotCharacter, err := store.GetCharacter(character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotCharacter.MemorySummary != "保留的重要经历与承诺" || len(gotCharacter.MemoryNotes) != 5 || len(gotCharacter.MemoryArchive) != 1 {
		t.Fatalf("character memory was not compacted: summary=%q notes=%d archive=%d", gotCharacter.MemorySummary, len(gotCharacter.MemoryNotes), len(gotCharacter.MemoryArchive))
	}

	gotWorld, err := store.GetWorld(world.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotWorld.NPCs[0].MemorySummary != gotCharacter.MemorySummary || len(gotWorld.NPCs[0].MemoryArchive) != 1 {
		t.Fatalf("bound NPC memory was not synchronized: %+v", gotWorld.NPCs[0])
	}
	if gotWorld.NPCs[1].MemorySummary != gotCharacter.MemorySummary || len(gotWorld.NPCs[1].MemoryArchive) != 1 || len(gotWorld.NPCs[1].MemoryNotes) != 5 {
		t.Fatalf("standalone NPC memory was not compacted: %+v", gotWorld.NPCs[1])
	}
}

func TestFailedMemoryCompactionPreservesRawMemory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	original := &model.Character{ID: "failed-compaction", Name: "Alice", MemoryNotes: []string{strings.Repeat("记", 4000), "recent1", "recent2", "recent3", "recent4", "recent5"}}
	if err := store.SaveCharacter(original); err != nil {
		t.Fatal(err)
	}
	world := &model.World{ID: "failed-compaction-world", Title: "World", CharacterIDs: []string{original.ID}}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}

	NewHandler(store, t.TempDir()).compactWorldMemories(world.ID, "", &model.Settings{BaseURL: server.URL, APIKey: "test-key", Model: "model"})
	got, err := store.GetCharacter(original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemorySummary != "" || len(got.MemoryNotes) != len(original.MemoryNotes) || len(got.MemoryArchive) != 0 {
		t.Fatalf("failed summarization altered source memory: summary=%q notes=%d archive=%d", got.MemorySummary, len(got.MemoryNotes), len(got.MemoryArchive))
	}
}

func TestCharacterEditsPreserveCompactedMemory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	original := &model.Character{
		ID:            "edited-character",
		Name:          "Alice",
		MemorySummary: "important promise",
		MemoryNotes:   []string{"recent note"},
		MemoryArchive: []string{"archived note"},
	}
	if err := store.SaveCharacter(original); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/api/v1/characters/:id", NewHandler(store, t.TempDir()).SaveCharacter)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/characters/edited-character", bytes.NewBufferString(`{"name":"Alice updated"}`))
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
	if got.MemorySummary != original.MemorySummary || len(got.MemoryNotes) != 1 || len(got.MemoryArchive) != 1 {
		t.Fatalf("character edit discarded memory: summary=%q notes=%v archive=%v", got.MemorySummary, got.MemoryNotes, got.MemoryArchive)
	}
}
