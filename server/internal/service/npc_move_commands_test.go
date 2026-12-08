package service

import (
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func testMoveWorld() *model.World {
	return &model.World{
		CurrentLocation: "顶层会所",
		Locations: []model.WorldLocation{
			{Name: "顶层会所"},
			{Name: "大堂与礼宾台"},
			{Name: "地下车库"},
		},
		NPCs: []model.WorldNPC{
			{ID: "npc-1", Name: "西园寺冴子", Location: "大堂与礼宾台"},
			{ID: "npc-2", Name: "长谷川美纪", Location: "大堂与礼宾台"},
		},
		Characters: []*model.Character{
			{ID: "char-1", Name: "西园寺冴子", Location: "大堂与礼宾台"},
		},
	}
}

func TestResolveNPCMoveIntentDispatchSummonFollowAndStop(t *testing.T) {
	te := NewToolEngine()

	world := testMoveWorld()
	intent, ok := te.ResolveNPCMoveIntent(world, "让冴子去地下车库看看", "", "")
	if !ok || intent.NPCName != "西园寺冴子" || intent.Location != "地下车库" || intent.Follow || intent.Stop {
		t.Fatalf("dispatch intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "叫冴子过来", "", "")
	if !ok || intent.Location != "顶层会所" || intent.Follow || intent.Stop {
		t.Fatalf("summon intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "冴子跟着我", "", "")
	if !ok || !intent.Follow || intent.Stop || intent.Location != "" {
		t.Fatalf("follow intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "让冴子别跟着了", "", "")
	if !ok || !intent.Stop {
		t.Fatalf("stop intent=%+v ok=%v", intent, ok)
	}
}

func TestResolveNPCMoveIntentIgnoresUnknownPersonOrLocation(t *testing.T) {
	te := NewToolEngine()
	world := testMoveWorld()

	if _, ok := te.ResolveNPCMoveIntent(world, "让郝师傅去地下车库", "", ""); ok {
		t.Fatal("unknown person should not produce an intent")
	}
	if _, ok := te.ResolveNPCMoveIntent(world, "让冴子去火星基地", "", ""); ok {
		t.Fatal("unknown location should not produce an intent")
	}
	if _, ok := te.ResolveNPCMoveIntent(world, "四处看看", "", ""); ok {
		t.Fatal("unrelated action should not produce an intent")
	}
}

func TestApplyNPCMoveIntentUpdatesPersonAndFollowingState(t *testing.T) {
	world := testMoveWorld()
	changed := ApplyNPCMoveIntent(world, &NPCMoveIntent{NPCName: "西园寺冴子", Location: "地下车库"})

	if len(changed) != 1 || changed[0] != "char-1" {
		t.Fatalf("changed=%v", changed)
	}
	if world.NPCs[0].Location != "地下车库" || world.Characters[0].Location != "地下车库" {
		t.Fatalf("location not applied: %+v %+v", world.NPCs[0], world.Characters[0])
	}

	world = testMoveWorld()
	ApplyNPCMoveIntent(world, &NPCMoveIntent{NPCName: "西园寺冴子", Follow: true})
	if !world.NPCs[0].FollowingPlayer || !world.Characters[0].FollowingPlayer {
		t.Fatal("follow flag not set")
	}
	if world.NPCs[0].Location != "顶层会所" {
		t.Fatalf("follow should bring the person to the player, got %q", world.NPCs[0].Location)
	}

	if names := FollowingNames(world); len(names) != 1 || names[0] != "西园寺冴子" {
		t.Fatalf("following names=%v", names)
	}

	ApplyNPCMoveIntent(world, &NPCMoveIntent{NPCName: "西园寺冴子", Stop: true})
	if world.NPCs[0].FollowingPlayer || world.Characters[0].FollowingPlayer {
		t.Fatal("stop follow did not clear the flag")
	}
}

func TestMoveFollowersToRelocatesOnlyFollowers(t *testing.T) {
	world := testMoveWorld()
	world.NPCs[0].FollowingPlayer = true
	world.Characters[0].FollowingPlayer = true

	changed := MoveFollowersTo(world, "地下车库")

	if len(changed) != 1 || changed[0] != "char-1" {
		t.Fatalf("changed=%v", changed)
	}
	if world.NPCs[0].Location != "地下车库" || world.Characters[0].Location != "地下车库" {
		t.Fatal("follower did not move")
	}
	if world.NPCs[1].Location != "大堂与礼宾台" {
		t.Fatal("non-follower was moved")
	}
}

func TestResolveNPCMoveIntentReceiptIsPromptReady(t *testing.T) {
	te := NewToolEngine()
	intent, ok := te.ResolveNPCMoveIntent(testMoveWorld(), "叫冴子过来", "", "")
	if !ok {
		t.Fatal("expected a summon intent")
	}
	if !strings.Contains(intent.Receipt, "冴子") || !strings.Contains(intent.Receipt, "顶层会所") {
		t.Fatalf("receipt=%q", intent.Receipt)
	}
}

func TestWorldPromptListsFollowers(t *testing.T) {
	world := &model.World{
		Title:           "跟随",
		CurrentLocation: "顶层会所",
		Player:          model.PlayerState{Name: "陆沉"},
		Locations:       []model.WorldLocation{{Name: "顶层会所"}},
		Characters:      []*model.Character{{Name: "西园寺冴子", Location: "顶层会所", FollowingPlayer: true}},
	}
	prompt := NewWorldContextAssembler().AssembleWorldPrompt(world, nil, "四处看看", "", "", "player")[0].Content
	if !strings.Contains(prompt, "持续跟随玩家的人物") || !strings.Contains(prompt, "西园寺冴子") {
		t.Fatalf("follower not surfaced in prompt:\n%s", prompt)
	}
}

func penthouseWorld() *model.World {
	return &model.World{
		CurrentLocation: "幸福小区 · 挑空艺术大堂与管家接待中心",
		Locations: []model.WorldLocation{
			{Name: "幸福小区 · 挑空艺术大堂与管家接待中心"},
			{Name: "幸福小区 · 顶层33F天际奢华复式私邸 (Penthouse)"},
			{Name: "幸福小区 · 701室【长谷川母女雅致和风寓所】"},
		},
		NPCs: []model.WorldNPC{{ID: "npc-saeko", Name: "西园寺冴子", Location: "幸福小区 · 挑空艺术大堂与管家接待中心"}},
		Characters: []*model.Character{
			{ID: "char-saeko", Name: "西园寺冴子", Location: "幸福小区 · 挑空艺术大堂与管家接待中心"},
			{ID: "char-miki", Name: "长谷川美纪", Location: "幸福小区 · 701室【长谷川母女雅致和风寓所】"},
		},
	}
}

func TestResolveNPCMoveIntentResolvesPronounToOnlyPresentPerson(t *testing.T) {
	te := NewToolEngine()
	intent, ok := te.ResolveNPCMoveIntent(penthouseWorld(), "叫冴子过来", "", "")
	if !ok || intent.NPCName != "西园寺冴子" {
		t.Fatalf("explicit name intent=%+v ok=%v", intent, ok)
	}

	// Only 西园寺冴子 is in the hall, so "让她过来" must resolve to her.
	intent, ok = te.ResolveNPCMoveIntent(penthouseWorld(), "让她过来一下", "", "")
	if !ok || intent.NPCName != "西园寺冴子" || intent.Location != "幸福小区 · 挑空艺术大堂与管家接待中心" {
		t.Fatalf("pronoun intent=%+v ok=%v", intent, ok)
	}
}

func TestResolveNPCMoveIntentAccompaniesPlayerToLooseLocationName(t *testing.T) {
	te := NewToolEngine()
	world := penthouseWorld()
	destination := matchWorldLocation(world, "顶层33F私人Penthouse")
	if destination == "" {
		t.Fatal("keyword match failed for 顶层33F私人Penthouse")
	}

	intent, ok := te.ResolveNPCMoveIntent(
		world,
		"笑着调侃她‘想我到什么程度’，并让她陪你立刻前往顶层33F私人Penthouse继续深谈",
		"",
		destination,
	)
	if !ok {
		t.Fatal("companion command was not recognised")
	}
	if intent.NPCName != "西园寺冴子" || intent.Location != destination || intent.Follow {
		t.Fatalf("companion intent=%+v", intent)
	}
}

func TestResolveNPCMoveIntentUsesFocusedNPCWhenNoNameOrPronoun(t *testing.T) {
	te := NewToolEngine()
	intent, ok := te.ResolveNPCMoveIntent(penthouseWorld(), "让她陪我去顶层", "西园寺冴子", "")
	if !ok || intent.NPCName != "西园寺冴子" {
		t.Fatalf("focused npc intent=%+v ok=%v", intent, ok)
	}
}

func TestMatchWorldLocationHandlesLooseFloorReferences(t *testing.T) {
	world := penthouseWorld()
	for _, query := range []string{"顶层33F私人Penthouse", "33F", "penthouse", "顶层"} {
		if got := matchWorldLocation(world, query); got != "幸福小区 · 顶层33F天际奢华复式私邸 (Penthouse)" {
			t.Fatalf("query %q matched %q", query, got)
		}
	}
	if got := matchWorldLocation(world, "701"); got != "幸福小区 · 701室【长谷川母女雅致和风寓所】" {
		t.Fatalf("701 matched %q", got)
	}
	if got := matchWorldLocation(world, "火星基地"); got != "" {
		t.Fatalf("unknown place matched %q", got)
	}
}

func TestResolveNPCMoveIntentPronounWithLooseLocationWithoutPlayerMove(t *testing.T) {
	te := NewToolEngine()
	intent, ok := te.ResolveNPCMoveIntent(
		penthouseWorld(),
		"让她陪你立刻前往顶层33F私人Penthouse继续深谈",
		"",
		"",
	)
	if !ok {
		t.Fatal("expected the pronoun command to resolve even without a player destination")
	}
	if intent.NPCName != "西园寺冴子" || intent.Location != "幸福小区 · 顶层33F天际奢华复式私邸 (Penthouse)" {
		t.Fatalf("intent=%+v", intent)
	}
}

func TestResolveNPCMoveIntentDeparture(t *testing.T) {
	te := NewToolEngine()
	world := testMoveWorld()

	intent, ok := te.ResolveNPCMoveIntent(world, "让冴子离开", "", "")
	if !ok || intent.NPCName != "西园寺冴子" || intent.Location != DepartedLocation || intent.Follow || intent.Stop {
		t.Fatalf("depart intent=%+v ok=%v", intent, ok)
	}

	intent, ok = te.ResolveNPCMoveIntent(world, "请冴子退下吧", "", "")
	if !ok || intent.Location != DepartedLocation {
		t.Fatalf("polite depart intent=%+v ok=%v", intent, ok)
	}

	// Negated phrasing is not a departure.
	if _, ok := te.ResolveNPCMoveIntent(world, "别让冴子离开", "", ""); ok {
		t.Fatal("negated departure must not resolve")
	}

	// Dispatch to a real location wins over the generic departure reading.
	intent, ok = te.ResolveNPCMoveIntent(world, "让冴子离开这里，前往地下车库", "", "")
	if !ok || intent.Location != "地下车库" {
		t.Fatalf("dispatch should win over depart, intent=%+v ok=%v", intent, ok)
	}
}

func TestApplyDepartClearsFollowingState(t *testing.T) {
	world := testMoveWorld()
	char := world.Characters[0]
	char.FollowingPlayer = true
	char.Location = "地下车库"

	changed := ApplyNPCMoveIntent(world, &NPCMoveIntent{NPCName: "西园寺冴子", Location: DepartedLocation})
	if len(changed) != 1 || changed[0] != char.ID {
		t.Fatalf("changed=%v", changed)
	}
	if char.FollowingPlayer {
		t.Fatal("departed character must stop following")
	}
	if char.Location != DepartedLocation {
		t.Fatalf("location=%q", char.Location)
	}
}

func TestDepartedCharacterStaysOutOfPrompt(t *testing.T) {
	world := &model.World{
		Title:           "离场",
		CurrentLocation: "怡红院",
		Player:          model.PlayerState{Name: "宝玉"},
		Locations:       []model.WorldLocation{{Name: "怡红院"}, {Name: "潇湘馆"}},
		Characters: []*model.Character{
			{ID: "char-daiyu", Name: "林黛玉", Location: DepartedLocation},
			{ID: "char-baochai", Name: "薛宝钗", Location: "怡红院"},
		},
	}
	// The action text mentions the departed character by name; she must
	// still not be pulled back into the scene.
	prompt := NewWorldContextAssembler().AssembleWorldPrompt(world, nil, "我对宝钗说：刚才让黛玉先回潇湘馆了", "", "", "player")[0].Content
	sceneStart := strings.Index(prompt, "当前场景中在场")
	sceneEnd := strings.Index(prompt[sceneStart:], "绝对红线")
	scene := prompt[sceneStart : sceneStart+sceneEnd]
	if !strings.Contains(prompt, "已离开当前场景的人物") {
		t.Fatalf("departed hint missing:\n%s", prompt)
	}
	if strings.Contains(scene, "林黛玉") {
		t.Fatalf("departed character was re-pulled into the scene dossier:\n%s", scene)
	}
	if !strings.Contains(scene, "薛宝钗") {
		t.Fatalf("present character dossier missing:\n%s", scene)
	}
}
