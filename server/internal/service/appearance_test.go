package service

import (
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func TestApplyAppearanceUpdatesMatchesNamesAndReportsChangedCharacters(t *testing.T) {
	world := &model.World{
		NPCs: []model.WorldNPC{
			{ID: "npc-1", Name: "西园寺冴子"},
			{ID: "npc-2", Name: "长谷川美纪"},
		},
		Characters: []*model.Character{
			{ID: "char-1", Name: "西园寺冴子"},
			{ID: "char-2", Name: "林黛玉"},
		},
	}

	changed := ApplyAppearanceUpdates(world, []model.AppearanceUpdate{
		{NPCName: "西园寺冴子", Appearance: " 深灰管家裙，左臂义肢 "},
		{NPCName: "不存在的角色", Appearance: "黑裙"},
		{NPCName: "林黛玉", Appearance: ""},
	})

	if len(changed) != 1 || changed[0] != "char-1" {
		t.Fatalf("changed=%v, want [char-1]", changed)
	}
	if world.NPCs[0].CurrentLook != "深灰管家裙，左臂义肢" || world.Characters[0].CurrentLook != "深灰管家裙，左臂义肢" {
		t.Fatalf("look not applied to npc/character: %+v %+v", world.NPCs[0], world.Characters[0])
	}
	if world.NPCs[1].CurrentLook != "" || world.Characters[1].CurrentLook != "" {
		t.Fatal("unrelated people should keep an empty look")
	}
}

func TestApplyAppearanceToCharacterIgnoresOtherNames(t *testing.T) {
	character := &model.Character{Name: "林黛玉"}
	if !ApplyAppearanceToCharacter(character, []model.AppearanceUpdate{{Appearance: "月白素缎对襟褙子"}}) {
		t.Fatal("appearance should be applied when npc_name is omitted")
	}
	if character.CurrentLook != "月白素缎对襟褙子" {
		t.Fatalf("look=%q", character.CurrentLook)
	}

	other := &model.Character{Name: "林黛玉", CurrentLook: "旧装"}
	ApplyAppearanceToCharacter(other, []model.AppearanceUpdate{{NPCName: "薛宝钗", Appearance: "蜜合色棉袄"}})
	if other.CurrentLook != "旧装" {
		t.Fatalf("unrelated update overwrote look: %q", other.CurrentLook)
	}
}

func TestPromptsExposeCurrentLookAndAskForAppearanceUpdates(t *testing.T) {
	world := &model.World{
		Title:           "外观",
		CurrentLocation: "大堂",
		Player:          model.PlayerState{Name: "陆沉"},
		Locations:       []model.WorldLocation{{Name: "大堂"}},
		Characters: []*model.Character{{
			Name:        "西园寺冴子",
			Location:    "大堂",
			CurrentLook: "深灰管家裙，黑色长直发",
		}},
	}

	worldPrompt := NewWorldContextAssembler().AssembleWorldPrompt(world, nil, "看看她", "", "", "player")[0].Content
	if !strings.Contains(worldPrompt, "当前外貌与着装") || !strings.Contains(worldPrompt, "深灰管家裙，黑色长直发") {
		t.Fatal("world prompt missing current look")
	}
	if !strings.Contains(worldPrompt, "appearance_updates") {
		t.Fatal("world prompt missing appearance update instruction")
	}

	char := &model.Character{Name: "艾莉亚", CurrentLook: "星纹斗篷"}
	messages := NewContextAssembler().AssemblePrompt(char, "旅人", "", nil, "你好")
	var joined strings.Builder
	for _, message := range messages {
		joined.WriteString(message.Content)
		joined.WriteString("\n")
	}
	content := joined.String()
	if !strings.Contains(content, "星纹斗篷") || !strings.Contains(content, "appearance_updates") {
		t.Fatalf("single-character prompt missing look or instruction:\n%s", content)
	}
}
