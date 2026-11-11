package handler

import (
	"testing"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/service"
)

func TestPreservePlayerChangesSkipsConflictingGeneratedFields(t *testing.T) {
	snapshot := &model.World{
		CurrentLocation: "Tavern",
		Player: model.PlayerState{
			Gold:           100,
			HP:             80,
			Inventory:      []string{"key"},
			InventoryItems: []model.InventoryItem{{Name: "key", Count: 1}},
		},
	}
	latest := &model.World{
		CurrentLocation: "Market",
		Player: model.PlayerState{
			Gold:           90,
			HP:             70,
			Inventory:      []string{"key", "potion"},
			InventoryItems: []model.InventoryItem{{Name: "key", Count: 1}, {Name: "potion", Count: 1}},
		},
	}
	update := &service.StateUpdate{
		Location:   "Dungeon",
		GoldDelta:  5,
		HPDelta:    -10,
		ItemAdd:    "torch",
		ItemRemove: "key",
	}

	merged := preservePlayerChanges(snapshot, latest, update)
	if merged.Location != "" || merged.GoldDelta != 0 || merged.HPDelta != 0 || merged.ItemAdd != "" || merged.ItemRemove != "" {
		t.Fatalf("conflicting generated player changes were not suppressed: %+v", merged)
	}
	if latest.CurrentLocation != "Market" || latest.Player.Gold != 90 || latest.Player.HP != 70 {
		t.Fatalf("latest player state was mutated: %+v", latest)
	}
}

func TestPreservePlayerChangesKeepsNonConflictingGeneratedFields(t *testing.T) {
	snapshot := &model.World{CurrentLocation: "Tavern", Player: model.PlayerState{Gold: 100, HP: 80}}
	latest := &model.World{CurrentLocation: "Tavern", Player: model.PlayerState{Gold: 100, HP: 80}}
	update := &service.StateUpdate{Location: "Dungeon", GoldDelta: 5, HPDelta: -10, ItemAdd: "torch"}

	merged := preservePlayerChanges(snapshot, latest, update)
	if merged.Location != "Dungeon" || merged.GoldDelta != 5 || merged.HPDelta != -10 || merged.ItemAdd != "torch" {
		t.Fatalf("non-conflicting generated changes were suppressed: %+v", merged)
	}
}
