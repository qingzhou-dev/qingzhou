package service

import (
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func TestWorldPromptInjectsDialogueExampleAndPostHistoryInstructions(t *testing.T) {
	world := &model.World{
		Title:           "Prompt fields",
		CurrentLocation: "大堂",
		Player:          model.PlayerState{Name: "陆沉"},
		Locations:       []model.WorldLocation{{Name: "大堂"}},
		Characters: []*model.Character{{
			ID:                     "char-prompt",
			Name:                   "西园寺冴子",
			Location:               "大堂",
			MesExample:             "<START>\n{{user}}: 安排好了吗\n{{char}}: *躬身* 已经安排妥当。",
			PostHistoryInstruction: "保持{{char}}克制的语调，称呼玩家为{{user}}先生。",
		}},
	}

	messages := NewWorldContextAssembler().AssembleWorldPrompt(world, nil, "去大堂看看", "", "", "player")
	if len(messages) == 0 {
		t.Fatal("no prompt messages assembled")
	}
	content := messages[0].Content

	for _, want := range []string{
		"对话风格范例",
		"陆沉: 安排好了吗",
		"*躬身* 已经安排妥当。",
		"历史后指令",
		"保持西园寺冴子克制的语调，称呼玩家为陆沉先生。",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("world prompt missing %q\n----\n%s", want, content)
		}
	}
	if strings.Contains(content, "{{char}}") || strings.Contains(content, "{{user}}") {
		t.Fatal("prompt macros were not expanded")
	}
}

func TestCharacterPromptExpandsMacrosInDialogueExample(t *testing.T) {
	char := &model.Character{
		Name:                   "艾莉亚",
		MesExample:             "{{user}}: 你好\n{{char}}: *点头*",
		PostHistoryInstruction: "以{{char}}的身份回应{{user}}。",
	}
	messages := NewContextAssembler().AssemblePrompt(char, "旅人", "", nil, "在吗")

	var joined strings.Builder
	for _, message := range messages {
		joined.WriteString(message.Content)
		joined.WriteString("\n")
	}
	content := joined.String()
	if !strings.Contains(content, "旅人: 你好") || !strings.Contains(content, "艾莉亚: *点头*") {
		t.Fatalf("dialogue example macros not expanded:\n%s", content)
	}
	if !strings.Contains(content, "以艾莉亚的身份回应旅人。") {
		t.Fatalf("post history macros not expanded:\n%s", content)
	}
}
