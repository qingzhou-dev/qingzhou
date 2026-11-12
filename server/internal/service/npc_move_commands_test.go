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
	intent, ok := te.ResolveNPCMoveIntent(world, "让冴子去地下车库看看")
	if !ok || intent.NPCName != "西园寺冴子" || intent.Location != "地下车库" || intent.Follow || intent.Stop {
		t.Fatalf("dispatch intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "叫冴子过来")
	if !ok || intent.Location != "顶层会所" || intent.Follow || intent.Stop {
		t.Fatalf("summon intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "冴子跟着我")
	if !ok || !intent.Follow || intent.Stop || intent.Location != "" {
		t.Fatalf("follow intent=%+v ok=%v", intent, ok)
	}

	world = testMoveWorld()
	intent, ok = te.ResolveNPCMoveIntent(world, "让冴子别跟着了")
	if !ok || !intent.Stop {
		t.Fatalf("stop intent=%+v ok=%v", intent, ok)
	}
}

func TestResolveNPCMoveIntentIgnoresUnknownPersonOrLocation(t *testing.T) {
	te := NewToolEngine()
	world := testMoveWorld()

	if _, ok := te.ResolveNPCMoveIntent(world, "让郝师傅去地下车库"); ok {
		t.Fatal("unknown person should not produce an intent")
	}
	if _, ok := te.ResolveNPCMoveIntent(world, "让冴子去火星基地"); ok {
		t.Fatal("unknown location should not produce an intent")
	}
	if _, ok := te.ResolveNPCMoveIntent(world, "四处看看"); ok {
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
	intent, ok := te.ResolveNPCMoveIntent(testMoveWorld(), "叫冴子过来")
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
