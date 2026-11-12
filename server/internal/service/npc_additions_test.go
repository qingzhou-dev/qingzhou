package service

import (
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func TestAppendNewNPCsCreatesValidatedNPCs(t *testing.T) {
	world := &model.World{
		CurrentLocation: "顶层会所",
		NPCs:            []model.WorldNPC{{ID: "npc-existing", Name: "西园寺冴子"}},
		Characters:      []*model.Character{{ID: "char-1", Name: "陆沉"}},
	}

	added := AppendNewNPCs(world, []NPCAdd{
		{Name: "白峰澪", Title: "首席管家", Personality: "恭顺"},
		{Name: "  ", Title: "空名字"},
		{Name: "西园寺冴子", Title: "重复"},
		{Name: "陆沉", Title: "玩家"},
		{Name: "黑川纱夜", Location: "顶层水疗区"},
		{Name: "第三名管家"},
	}, "顶层会所")

	if len(added) != 2 {
		t.Fatalf("added %d NPCs, want 2 (per-turn cap)", len(added))
	}
	if len(world.NPCs) != 3 {
		t.Fatalf("world has %d NPCs, want 3", len(world.NPCs))
	}
	first := world.NPCs[1]
	if first.Name != "白峰澪" || first.Title != "首席管家" || first.Location != "顶层会所" {
		t.Fatalf("unexpected first addition: %+v", first)
	}
	if !strings.HasPrefix(first.ID, "npc_") || first.Metrics == nil {
		t.Fatalf("addition missing id or default metrics: %+v", first)
	}
	second := world.NPCs[2]
	if second.Name != "黑川纱夜" || second.Location != "顶层水疗区" {
		t.Fatalf("unexpected second addition: %+v", second)
	}
	for _, npc := range world.NPCs {
		if npc.Name == "第三名管家" {
			t.Fatal("third addition exceeded the per-turn cap")
		}
	}
}

func TestAppendNewNPCsStopsAtWorldRosterLimit(t *testing.T) {
	world := &model.World{}
	for i := 0; i < MaxWorldNPCs; i++ {
		world.NPCs = append(world.NPCs, model.WorldNPC{ID: "npc", Name: "在场角色" + strings.Repeat("·", i)})
	}

	added := AppendNewNPCs(world, []NPCAdd{{Name: "新来的管家"}}, "大厅")

	if len(added) != 0 || len(world.NPCs) != MaxWorldNPCs {
		t.Fatalf("added=%d total=%d, want 0 and %d", len(added), len(world.NPCs), MaxWorldNPCs)
	}
}

func TestAppendNewNPCsPrefersExistingLocationWhenAdditionHasNone(t *testing.T) {
	world := &model.World{CurrentLocation: "大厅"}
	added := AppendNewNPCs(world, []NPCAdd{{Name: "无名管家"}}, "大厅")
	if len(added) != 1 || added[0].Location != "大厅" {
		t.Fatalf("unexpected additions: %+v", added)
	}
}

func TestStripEchoedActionRemovesTrailingPlayerLine(t *testing.T) {
	content := "你走进顶层会所，冴子安静地跟在身后。\n\n先去顶层私人会所小憩,稍后再处理租约事宜"
	if got := StripEchoedAction(content, "先去顶层私人会所小憩,稍后再处理租约事宜"); got != "你走进顶层会所，冴子安静地跟在身后。" {
		t.Fatalf("strip result=%q", got)
	}

	kept := "她低声复述：先去顶层私人会所小憩,稍后再处理租约事宜"
	if got := StripEchoedAction(kept, "先去顶层私人会所小憩,稍后再处理租约事宜"); got != kept {
		t.Fatalf("inline quote should be kept, got %q", got)
	}

	if got := StripEchoedAction("只有正文。", "无关行动"); got != "只有正文。" {
		t.Fatalf("unrelated action changed content: %q", got)
	}

	toolAction := "向管家询问入住率\n\n【系统结算】好感 +1"
	if got := StripEchoedAction("她抬手按下电梯键。\n\n向管家询问入住率", toolAction); got != "她抬手按下电梯键。" {
		t.Fatalf("tool receipt action not stripped: %q", got)
	}
}
