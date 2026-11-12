package storage

import (
	"path/filepath"
	"testing"

	"qingzhou/server/internal/model"
)

func TestHydrateWorldCharactersBatchPreservesExplicitWorldAndFallbackMatching(t *testing.T) {
	store, err := NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.db.Close()

	explicit := &model.Character{ID: "explicit-bound", Name: "显式绑定角色", WorldID: "another-world"}
	byWorldID := &model.Character{ID: "bound-by-world", Name: "按世界关联角色", WorldID: "world-batch"}
	fallback := &model.Character{ID: "preset-fallback", Name: "预设角色", Location: ""}
	for _, character := range []*model.Character{explicit, byWorldID, fallback} {
		if err := store.SaveCharacter(character); err != nil {
			t.Fatal(err)
		}
	}

	world := &model.World{
		ID:           "world-batch",
		Title:        "批量世界",
		CharacterIDs: []string{explicit.ID},
	}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}
	presetWorld := &model.World{
		ID:    "world-preset-fallback",
		Title: "预设回退世界",
		NPCs:  []model.WorldNPC{{ID: "npc-preset", Name: "预设角色", Location: "大厅"}},
	}
	if err := store.SaveWorld(presetWorld); err != nil {
		t.Fatal(err)
	}

	worlds, err := store.ListWorlds()
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]*model.World, len(worlds))
	for _, item := range worlds {
		byID[item.ID] = item
	}

	explicitWorld := byID["world-batch"]
	if explicitWorld == nil {
		t.Fatal("batched world missing from list")
	}
	gotIDs := make(map[string]bool)
	for _, character := range explicitWorld.Characters {
		gotIDs[character.ID] = true
	}
	if !gotIDs[explicit.ID] || !gotIDs[byWorldID.ID] {
		t.Fatalf("explicit and world-id characters were not hydrated: %v", gotIDs)
	}

	fallbackWorld := byID["world-preset-fallback"]
	if fallbackWorld == nil || len(fallbackWorld.Characters) != 1 || fallbackWorld.Characters[0].ID != fallback.ID {
		t.Fatalf("preset name fallback was not preserved: %+v", fallbackWorld)
	}
	if fallbackWorld.Characters[0].Location != "大厅" {
		t.Fatalf("fallback character location=%q, want 大厅", fallbackWorld.Characters[0].Location)
	}

	single, err := store.GetWorld("world-batch")
	if err != nil {
		t.Fatal(err)
	}
	if len(single.Characters) != 2 {
		t.Fatalf("GetWorld hydrated %d characters, want 2", len(single.Characters))
	}
}
