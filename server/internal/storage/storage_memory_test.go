package storage

import (
	"path/filepath"
	"reflect"
	"testing"

	"qingzhou/server/internal/model"
)

func TestCharacterMemorySummaryAndArchivePersistence(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	want := &model.Character{
		ID:            "memory-character",
		Name:          "Memory Character",
		MemoryNotes:   []string{"recent note"},
		MemorySummary: "long-term summary",
		MemoryArchive: []string{"archived note one", "archived note two"},
	}
	if err := store.SaveCharacter(want); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetCharacter(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemorySummary != want.MemorySummary || !reflect.DeepEqual(got.MemoryNotes, want.MemoryNotes) || !reflect.DeepEqual(got.MemoryArchive, want.MemoryArchive) {
		t.Fatalf("memory did not round-trip: got summary=%q notes=%v archive=%v", got.MemorySummary, got.MemoryNotes, got.MemoryArchive)
	}

	updated, err := store.UpdateCharacterMemory(want.ID, want.MemorySummary, want.MemoryNotes, "new summary", []string{"new note"}, []string{"archived note one", "archived note two", "older note"})
	if err != nil || !updated {
		t.Fatalf("expected memory update, updated=%v err=%v", updated, err)
	}
	staleUpdated, err := store.UpdateCharacterMemory(want.ID, want.MemorySummary, want.MemoryNotes, "stale summary", nil, nil)
	if err != nil || staleUpdated {
		t.Fatalf("stale update should be rejected, updated=%v err=%v", staleUpdated, err)
	}
	got, err = store.GetCharacter(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemorySummary != "new summary" || !reflect.DeepEqual(got.MemoryNotes, []string{"new note"}) || len(got.MemoryArchive) != 3 {
		t.Fatalf("updated memory not persisted: summary=%q notes=%v archive=%v", got.MemorySummary, got.MemoryNotes, got.MemoryArchive)
	}

	staleProfile, err := store.GetCharacter(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated, err = store.UpdateCharacterMemory(want.ID, "new summary", []string{"new note"}, "latest summary", []string{"latest note"}, []string{"archive"})
	if err != nil || !updated {
		t.Fatalf("expected concurrent compaction update, updated=%v err=%v", updated, err)
	}
	staleProfile.Name = "Updated profile"
	if err := store.SaveCharacterProfile(staleProfile); err != nil {
		t.Fatal(err)
	}
	got, err = store.GetCharacter(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Updated profile" || got.MemorySummary != "latest summary" || !reflect.DeepEqual(got.MemoryNotes, []string{"latest note"}) || !reflect.DeepEqual(got.MemoryArchive, []string{"archive"}) {
		t.Fatalf("stale profile save overwrote concurrent memory: name=%q summary=%q notes=%v archive=%v", got.Name, got.MemorySummary, got.MemoryNotes, got.MemoryArchive)
	}
}

func TestWorldNPCMemorySummaryAndArchivePersistInWorldJSON(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	world := &model.World{ID: "memory-world", Title: "Memory world", NPCs: []model.WorldNPC{{
		ID: "npc-1", Name: "NPC", MemorySummary: "summary", MemoryNotes: []string{"active"}, MemoryArchive: []string{"archived"},
	}}}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetWorld(world.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.NPCs) != 1 || got.NPCs[0].MemorySummary != "summary" || !reflect.DeepEqual(got.NPCs[0].MemoryNotes, []string{"active"}) || !reflect.DeepEqual(got.NPCs[0].MemoryArchive, []string{"archived"}) {
		t.Fatalf("NPC memory did not round-trip: %+v", got.NPCs)
	}
}

func TestCharacterCurrentLookPersists(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	character := &model.Character{ID: "look-character", Name: "Alice", CurrentLook: "深灰管家裙，黑色长直发，左臂换了义肢"}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetCharacter(character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentLook != character.CurrentLook {
		t.Fatalf("current look=%q, want %q", got.CurrentLook, character.CurrentLook)
	}
	listed, err := store.ListCharacters()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range listed {
		if item.ID == character.ID && item.CurrentLook != character.CurrentLook {
			t.Fatalf("list current look=%q", item.CurrentLook)
		}
	}
}

func TestCharacterFollowingPlayerPersists(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	character := &model.Character{ID: "follow-character", Name: "冴子", FollowingPlayer: true}
	if err := store.SaveCharacter(character); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetCharacter(character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.FollowingPlayer {
		t.Fatal("following flag was not persisted")
	}

	got.FollowingPlayer = false
	if err := store.SaveCharacter(got); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.GetCharacter(character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.FollowingPlayer {
		t.Fatal("following flag was not cleared")
	}
}
