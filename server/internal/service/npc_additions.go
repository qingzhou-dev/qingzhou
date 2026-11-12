package service

import (
	"sort"
	"strings"

	"qingzhou/server/internal/model"

	"github.com/google/uuid"
)

const (
	// MaxNewNPCsPerTurn bounds how many NPCs one world turn may add.
	MaxNewNPCsPerTurn = 2
	// MaxWorldNPCs bounds the total NPC roster of a single world.
	MaxWorldNPCs = 30
)

// NPCAdd is a structured request from the world model to create a persistent NPC.
// The model may only emit it when the player explicitly asks for new people.
type NPCAdd struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Personality string `json:"personality,omitempty"`
	Description string `json:"description,omitempty"`
	Location    string `json:"location,omitempty"`
}

// AppendNewNPCs applies validated world-model NPC additions to a world in place and
// returns the NPCs that were actually created. Additions are deterministic:
// blank names, duplicates of existing NPCs or bound characters, and additions beyond
// the per-turn or per-world limits are dropped.
func AppendNewNPCs(world *model.World, additions []NPCAdd, defaultLocation string) []model.WorldNPC {
	if world == nil || len(additions) == 0 {
		return nil
	}

	knownNames := make(map[string]bool, len(world.NPCs)+len(world.Characters))
	for _, npc := range world.NPCs {
		knownNames[strings.ToLower(strings.TrimSpace(npc.Name))] = true
	}
	for _, character := range world.Characters {
		if character != nil {
			knownNames[strings.ToLower(strings.TrimSpace(character.Name))] = true
		}
	}

	added := make([]model.WorldNPC, 0, len(additions))
	for _, addition := range additions {
		if len(added) >= MaxNewNPCsPerTurn || len(world.NPCs) >= MaxWorldNPCs {
			break
		}
		name := strings.TrimSpace(addition.Name)
		if name == "" || knownNames[strings.ToLower(name)] {
			continue
		}

		location := strings.TrimSpace(addition.Location)
		if location == "" {
			location = defaultLocation
		}
		metrics := model.DefaultCharacterMetrics()
		npc := model.WorldNPC{
			ID:          "npc_" + uuid.New().String(),
			Name:        name,
			Title:       strings.TrimSpace(addition.Title),
			Personality: strings.TrimSpace(addition.Personality),
			Description: strings.TrimSpace(addition.Description),
			Location:    location,
			Metrics:     &metrics,
		}
		knownNames[strings.ToLower(name)] = true
		world.NPCs = append(world.NPCs, npc)
		added = append(added, npc)
	}
	return added
}

// StripEchoedAction removes a trailing line of the narrative that repeats the player's
// action verbatim, which some models append as a prefix or suffix of the story text.
func StripEchoedAction(content, action string) string {
	action = strings.TrimSpace(action)
	if action == "" || strings.TrimSpace(content) == "" {
		return content
	}

	candidates := map[string]bool{action: true}
	if first := strings.TrimSpace(strings.SplitN(action, "\n\n", 2)[0]); first != "" {
		candidates[first] = true
	}

	lines := strings.Split(strings.TrimRight(content, " \t\n\r"), "\n")
	lastIndex := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			lastIndex = i
			break
		}
	}
	if lastIndex < 0 || !candidates[strings.TrimSpace(lines[lastIndex])] {
		return content
	}

	remaining := lines[:lastIndex]
	for len(remaining) > 0 && strings.TrimSpace(remaining[len(remaining)-1]) == "" {
		remaining = remaining[:len(remaining)-1]
	}
	if len(remaining) == 0 {
		return content
	}
	return strings.Join(remaining, "\n")
}

// SortedNPCNames is a small helper used by tests and diagnostics to compare rosters.
func SortedNPCNames(npcs []model.WorldNPC) []string {
	names := make([]string, 0, len(npcs))
	for _, npc := range npcs {
		names = append(names, npc.Name)
	}
	sort.Strings(names)
	return names
}
