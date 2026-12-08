package service

import (
	"fmt"
	"sort"
	"strings"

	"qingzhou/server/internal/model"
)

// NPCMoveIntent is the deterministic result of a player command that repositions an NPC.
type NPCMoveIntent struct {
	NPCName  string
	Location string // resolved world location; empty together with Follow=false means "stop following"
	Follow   bool
	Stop     bool
	Receipt  string
}

var (
	followMarkers     = []string{"跟着我", "跟随我", "跟上我", "随我", "跟我走", "跟我来", "一起走", "同行"}
	companionMarkers  = []string{"陪我", "带我", "随我", "跟我", "带上", "一起", "同行", "陪同"}
	followStopMarkers = []string{
		"别跟着", "不要跟着", "不用跟着", "别跟了", "不用跟了", "留下", "留在原地", "别来了", "不用来了", "在这里等",
	}
	summonMarkers = []string{"过来", "来见我", "到我这里", "到我这儿", "来一趟", "来一趟见我", "召见", "传唤", "请来"}

	// DepartedLocation is the sentinel location assigned to a person the player
	// ordered to leave the current scene. It is never a real location, so the
	// person stops counting as present until a summon/dispatch command moves
	// them back to a real place.
	DepartedLocation = "已离开现场"
	departMarkers    = []string{"离开", "退下", "走开", "回避", "出去", "回去"}
	departNegations  = []string{"别", "不要", "勿", "不准", "希望"}
)

// ResolveNPCMoveIntent recognises player commands that move an NPC: dispatch to a known
// location, summon to the player, accompany the player's move, start or stop following.
// The target may be an explicit name, the focused NPC from an @mention, or a pronoun that
// resolves to the only person in the current scene.
func (te *ToolEngine) ResolveNPCMoveIntent(world *model.World, actionText, targetNPC, playerDestination string) (*NPCMoveIntent, bool) {
	if world == nil {
		return nil, false
	}
	action := strings.TrimSpace(actionText)
	if action == "" {
		return nil, false
	}

	name, ok := findMoveTarget(world, action, targetNPC)
	if !ok {
		return nil, false
	}
	rest := strings.Replace(action, name, "", 1)

	// Stop following: "别跟着了", "留在原地".
	for _, marker := range followStopMarkers {
		if strings.Contains(rest, marker) {
			return &NPCMoveIntent{
				NPCName: name,
				Stop:    true,
				Receipt: fmt.Sprintf("【系统裁决】%s 不再跟随你。", name),
			}, true
		}
	}

	// Persistent follow.
	for _, marker := range followMarkers {
		if strings.Contains(rest, marker) {
			return &NPCMoveIntent{
				NPCName: name,
				Follow:  true,
				Receipt: fmt.Sprintf("【系统裁决】%s 已开始跟随你，你移动到新地点时会同行。", name),
			}, true
		}
	}

	// Accompany the player's own move: "让她陪我前往…", "带上她一起去…".
	if playerDestination != "" && containsAny(rest, companionMarkers) {
		return &NPCMoveIntent{
			NPCName:  name,
			Location: playerDestination,
			Receipt:  fmt.Sprintf("【系统裁决】%s 已随你一同前往【%s】。", name, playerDestination),
		}, true
	}

	// Dispatch to a named location: "让 X 去 Y".
	if location := matchWorldLocation(world, rest); location != "" {
		return &NPCMoveIntent{
			NPCName:  name,
			Location: location,
			Receipt:  fmt.Sprintf("【系统裁决】%s 已奉命前往【%s】。", name, location),
		}, true
	}

	// Leave the current scene: "让 X 离开", "请 X 退下". Negated phrasing
	// ("别让 X 离开") is not a departure.
	if !containsAny(rest, departNegations) && containsAny(rest, departMarkers) {
		return &NPCMoveIntent{
			NPCName:  name,
			Location: DepartedLocation,
			Receipt:  fmt.Sprintf("【系统裁决】%s 已离开当前场景，除非你重新召唤，否则不会自行返回。", name),
		}, true
	}

	// Summon to the player's current location.
	for _, marker := range summonMarkers {
		if strings.Contains(rest, marker) {
			return &NPCMoveIntent{
				NPCName:  name,
				Location: world.CurrentLocation,
				Receipt:  fmt.Sprintf("【系统裁决】%s 已奉命来到【%s】。", name, world.CurrentLocation),
			}, true
		}
	}

	return nil, false
}

// ApplyNPCMoveIntent applies a resolved command in place and returns the IDs of character
// cards that changed so the caller can persist them.
func ApplyNPCMoveIntent(world *model.World, intent *NPCMoveIntent) []string {
	if world == nil || intent == nil {
		return nil
	}

	var changed []string
	applyToNPC := func(npc *model.WorldNPC) {
		if intent.Stop {
			npc.FollowingPlayer = false
			return
		}
		npc.FollowingPlayer = intent.Follow
		if intent.Location != "" {
			npc.Location = intent.Location
			if intent.Location == DepartedLocation {
				npc.FollowingPlayer = false
			}
		} else if intent.Follow {
			npc.Location = world.CurrentLocation
		}
	}

	for i := range world.NPCs {
		if matchesPersonName(world.NPCs[i].Name, intent.NPCName) {
			applyToNPC(&world.NPCs[i])
		}
	}
	for _, character := range world.Characters {
		if character == nil || !matchesPersonName(character.Name, intent.NPCName) {
			continue
		}
		if intent.Stop {
			character.FollowingPlayer = false
			continue
		}
		character.FollowingPlayer = intent.Follow
		if intent.Location != "" {
			character.Location = intent.Location
			if intent.Location == DepartedLocation {
				character.FollowingPlayer = false
			}
		} else if intent.Follow {
			character.Location = world.CurrentLocation
		}
		changed = append(changed, character.ID)
	}
	return changed
}

// MoveFollowersTo relocates everyone marked as following the player and returns the changed
// character card IDs so the caller can persist them.
func MoveFollowersTo(world *model.World, location string) []string {
	if world == nil || location == "" {
		return nil
	}
	var changed []string
	for i := range world.NPCs {
		if world.NPCs[i].FollowingPlayer {
			world.NPCs[i].Location = location
		}
	}
	for _, character := range world.Characters {
		if character != nil && character.FollowingPlayer {
			character.Location = location
			changed = append(changed, character.ID)
		}
	}
	return changed
}

// FollowingNames lists people currently following the player, for prompt context.
func FollowingNames(world *model.World) []string {
	if world == nil {
		return nil
	}
	seen := make(map[string]bool)
	var names []string
	for _, npc := range world.NPCs {
		if npc.FollowingPlayer && !seen[npc.Name] {
			seen[npc.Name] = true
			names = append(names, npc.Name)
		}
	}
	for _, character := range world.Characters {
		if character != nil && character.FollowingPlayer && !seen[character.Name] {
			seen[character.Name] = true
			names = append(names, character.Name)
		}
	}
	sort.Strings(names)
	return names
}

func containsAny(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

// findMoveTarget resolves who the command refers to: an explicit name, the focused @NPC,
// or a pronoun pointing at the only person in the current scene.
func findMoveTarget(world *model.World, action, targetNPC string) (string, bool) {
	if name, ok := findPersonName(world, action); ok {
		return name, true
	}
	if targetNPC != "" {
		for _, npc := range world.NPCs {
			if matchesPersonName(npc.Name, targetNPC) {
				return npc.Name, true
			}
		}
		for _, character := range world.Characters {
			if character != nil && matchesPersonName(character.Name, targetNPC) {
				return character.Name, true
			}
		}
	}
	if !containsAny(action, []string{"她", "他", "TA", "ta", "对方"}) {
		return "", false
	}
	present := presentPeople(world)
	if len(present) == 1 {
		return present[0], true
	}
	return "", false
}

// presentPeople lists names currently in the player's scene, including followers.
func presentPeople(world *model.World) []string {
	seen := make(map[string]bool)
	var names []string
	add := func(name, location string, following bool) {
		if name == "" || seen[name] {
			return
		}
		if location == world.CurrentLocation || following {
			seen[name] = true
			names = append(names, name)
		}
	}
	for _, npc := range world.NPCs {
		add(npc.Name, npc.Location, npc.FollowingPlayer)
	}
	for _, character := range world.Characters {
		if character != nil {
			add(character.Name, character.Location, character.FollowingPlayer)
		}
	}
	return names
}

// findPersonName finds the longest known NPC or character name contained in the text.
func findPersonName(world *model.World, text string) (string, bool) {
	best := ""
	consider := func(name string) {
		if name == "" || len([]rune(name)) < 2 || len([]rune(name)) <= len([]rune(best)) {
			return
		}
		if strings.Contains(text, name) {
			best = name
			return
		}
		// Players usually shorten a name to its given name (西园寺冴子 -> 冴子).
		runes := []rune(name)
		for _, size := range []int{3, 2} {
			if len(runes) > size && strings.Contains(text, string(runes[len(runes)-size:])) {
				best = name
				return
			}
		}
	}
	for _, npc := range world.NPCs {
		consider(npc.Name)
	}
	for _, character := range world.Characters {
		if character != nil {
			consider(character.Name)
		}
	}
	return best, best != ""
}
