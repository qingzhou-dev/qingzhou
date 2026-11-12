package service

import (
	"strings"

	"qingzhou/server/internal/model"
)

// ApplyAppearanceUpdates writes new looks onto every matching character and NPC in the
// world. It returns the IDs of character cards that changed so the caller can persist them.
func ApplyAppearanceUpdates(world *model.World, updates []model.AppearanceUpdate) []string {
	if world == nil || len(updates) == 0 {
		return nil
	}

	var changedCharacterIDs []string
	for _, update := range updates {
		look := strings.TrimSpace(update.Appearance)
		if look == "" {
			continue
		}
		name := strings.TrimSpace(update.NPCName)

		for i := range world.NPCs {
			if name == "" || matchesPersonName(world.NPCs[i].Name, name) {
				world.NPCs[i].CurrentLook = look
			}
		}
		for _, character := range world.Characters {
			if character == nil {
				continue
			}
			if name == "" || matchesPersonName(character.Name, name) {
				character.CurrentLook = look
				changedCharacterIDs = append(changedCharacterIDs, character.ID)
			}
		}
	}
	return changedCharacterIDs
}

// ApplyAppearanceToCharacter applies the latest update to a single-character chat.
func ApplyAppearanceToCharacter(character *model.Character, updates []model.AppearanceUpdate) bool {
	if character == nil {
		return false
	}
	for _, update := range updates {
		look := strings.TrimSpace(update.Appearance)
		if look == "" {
			continue
		}
		if update.NPCName != "" && !matchesPersonName(character.Name, update.NPCName) {
			continue
		}
		character.CurrentLook = look
	}
	return character.CurrentLook != ""
}

func matchesPersonName(candidate, target string) bool {
	if candidate == target {
		return true
	}
	return candidate != "" && target != "" &&
		(strings.Contains(candidate, target) || strings.Contains(target, candidate))
}
