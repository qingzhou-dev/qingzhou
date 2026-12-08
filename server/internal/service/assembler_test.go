package service

import (
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func TestParseStateUpdateMarkdownFallback(t *testing.T) {
	raw := `*黛玉的眼泪终究还是掉了下来，一滴一滴落在斑竹榻上。*

**当前心理状态更新**：  
好感度：62 → 48（-14）  
信任度：45 → 32（-13）  
恐惧度：10 → 28（+18）  
当前心境：[惊惧、屈辱、自尊受创、极度敏感]

<choices>["立刻道歉", "静静陪伴"]</choices>`

	up := ParseStateUpdate(raw)
	if up == nil || up.NPCDelta == nil {
		t.Fatalf("expected state update with npc delta, got nil")
	}

	if up.NPCDelta.AffectionDelta != -14 {
		t.Errorf("expected AffectionDelta -14, got %d", up.NPCDelta.AffectionDelta)
	}
	if up.NPCDelta.TrustDelta != -13 {
		t.Errorf("expected TrustDelta -13, got %d", up.NPCDelta.TrustDelta)
	}
	if up.NPCDelta.FearDelta != 18 {
		t.Errorf("expected FearDelta 18, got %d", up.NPCDelta.FearDelta)
	}
	if up.NPCDelta.Mood != "惊惧、屈辱、自尊受创、极度敏感" {
		t.Errorf("expected mood, got %s", up.NPCDelta.Mood)
	}

	cleaned := CleanDisplayNarrative(raw)
	if len(cleaned) == 0 {
		t.Fatalf("expected cleaned narrative, got empty")
	}
	if choices := ParseChoicesFromText(raw); len(choices) != 2 {
		t.Errorf("expected 2 choices, got %d", len(choices))
	}
}

func TestParseChoicesFormats(t *testing.T) {
	// 1. Chinese quotation marks and commas
	rawChinese := `<choices>[“向紫鹃说明实情”， “拿出松子糖安抚紫鹃”， “转身进屋探望黛玉”]</choices>`
	c1 := ParseChoicesFromText(rawChinese)
	if len(c1) != 3 {
		t.Errorf("expected 3 choices for Chinese quotes, got %d: %v", len(c1), c1)
	}

	// 2. Line by line inside <choices>
	rawLines := `<choices>
1. 追问黛玉病情
2. 请王太医开方子
3. 告辞离去
</choices>`
	c2 := ParseChoicesFromText(rawLines)
	if len(c2) != 3 {
		t.Errorf("expected 3 choices for line-by-line, got %d: %v", len(c2), c2)
	}

	// 3. Bullet points inside <choices>
	rawBullets := `<choices>
- 选项一
- 选项二
- 选项三
</choices>`
	c3 := ParseChoicesFromText(rawBullets)
	if len(c3) != 3 {
		t.Errorf("expected 3 choices for bullets, got %d: %v", len(c3), c3)
	}

	// 4. Markdown numbered choices at end of narrative
	rawMD := `正文内容已完结。

当前可行动选项：
1. 观察四周
2. 与紫鹃对话
3. 离开潇湘馆`
	c4 := ParseChoicesFromText(rawMD)
	if len(c4) != 3 {
		t.Errorf("expected 3 choices for markdown numbered, got %d: %v", len(c4), c4)
	}
}

func TestResolveMovementIntent(t *testing.T) {
	te := NewToolEngine()
	w := &model.World{
		CurrentLocation: "潇湘馆",
		Locations: []model.WorldLocation{
			{Name: "大观园正门与曲径通幽", Connected: []string{"潇湘馆", "怡红院"}},
			{Name: "潇湘馆", Connected: []string{"大观园正门与曲径通幽", "沁芳亭闸与滴翠亭"}},
			{Name: "蘅芜苑", Connected: []string{"沁芳亭闸与滴翠亭"}},
			{Name: "秋爽斋", Connected: []string{"凹晶溪馆与芍药裀"}},
			{Name: "沁芳亭闸与滴翠亭", Connected: []string{"潇湘馆", "蘅芜苑"}},
			{Name: "芦雪庵与暖香坞"},
			{Name: "太虚幻境·薄命司石牌坊"},
			{Name: "栊翠庵"},
			{Name: "稻香村与杏帘在望"},
		},
	}

	tests := []struct {
		action   string
		explicit string
		expected string
		isMove   bool
	}{
		{action: "", explicit: "秋爽斋", expected: "秋爽斋", isMove: true},
		{action: "动身前往【蘅芜苑】", explicit: "", expected: "蘅芜苑", isMove: true},
		{action: "前往【大观园正门与曲径通幽】探望门房", explicit: "", expected: "大观园正门与曲径通幽", isMove: true},
		{action: "去秋爽斋找探春", explicit: "", expected: "秋爽斋", isMove: true},
		{action: "前往沁芳闸看落花", explicit: "", expected: "沁芳亭闸与滴翠亭", isMove: true},
		{action: "移动到芦雪庵", explicit: "", expected: "芦雪庵与暖香坞", isMove: true},
		{action: "去太虚幻境查判词", explicit: "", expected: "太虚幻境·薄命司石牌坊", isMove: true},
		{action: "去栊翠庵品茶", explicit: "", expected: "栊翠庵", isMove: true},
		{action: "去稻香村吃酒", explicit: "", expected: "稻香村与杏帘在望", isMove: true},
		{action: "回潇湘馆休息", explicit: "", expected: "潇湘馆", isMove: true},
		{action: "向林妹妹请安问好", explicit: "", expected: "", isMove: false},
	}

	for _, tt := range tests {
		loc, ok := te.ResolveMovementIntent(w, tt.action, tt.explicit)
		if ok != tt.isMove {
			t.Errorf("for action %q explicit %q: expected isMove=%v, got %v", tt.action, tt.explicit, tt.isMove, ok)
		}
		if loc != tt.expected {
			t.Errorf("for action %q explicit %q: expected loc=%q, got %q", tt.action, tt.explicit, tt.expected, loc)
		}
	}
}

func TestFormatCharacterMetricsWithDirectives(t *testing.T) {
	// Case 1: Both obedience and fear >= 70 -> Completely subdued
	m1 := &model.CharacterMetrics{
		HP: 65, MaxHP: 65, Affection: 60, Fear: 85, Obedience: 85, Trust: 50, Mood: "战栗顺从",
	}
	s1 := formatCharacterMetrics(m1)
	if !strings.Contains(s1, "彻底慑服") || !strings.Contains(s1, "严禁傲慢推诿") {
		t.Errorf("expected subdued directive in s1, got: %s", s1)
	}

	// Case 2: Trust >= 80 -> Deep trust and no pretense
	m2 := &model.CharacterMetrics{
		HP: 100, MaxHP: 100, Affection: 80, Fear: 5, Obedience: 20, Trust: 85, Mood: "深情信任",
	}
	s2 := formatCharacterMetrics(m2)
	if !strings.Contains(s2, "推心置腹") || !strings.Contains(s2, "绝无虚伪闪烁或推诿之词") {
		t.Errorf("expected deep trust directive in s2, got: %s", s2)
	}
}

func TestAssembleWorldPromptSelectiveSpeaking(t *testing.T) {
	ca := NewWorldContextAssembler()
	world := &model.World{
		Title:           "测试大世界",
		CurrentLocation: "大厅",
		Player:          model.PlayerState{Name: "主角", HP: 100, MaxHP: 100},
		Locations: []model.WorldLocation{
			{Name: "大厅", Description: "宽敞的大厅"},
		},
		NPCs: []model.WorldNPC{
			{Name: "甲", Location: "大厅"},
			{Name: "乙", Location: "大厅"},
			{Name: "丙", Location: "大厅"},
		},
	}

	// Player mode
	playerMsgs := ca.AssembleWorldPrompt(world, nil, "看向甲问候一声", "甲", "", "player")
	if len(playerMsgs) < 2 {
		t.Fatalf("expected at least 2 messages, got %d", len(playerMsgs))
	}
	sysPrompt := playerMsgs[0].Content
	actPrompt := playerMsgs[len(playerMsgs)-1].Content

	if strings.Contains(sysPrompt, "配角之间必须有真实的彼此交流") {
		t.Errorf("system prompt should not force all characters to talk every turn")
	}
	if !strings.Contains(sysPrompt, "参与角色不一定非要说话") {
		t.Errorf("system prompt should explicitly allow characters to stay silent")
	}
	if !strings.Contains(actPrompt, "不一定非要每轮都说话") {
		t.Errorf("player action prompt should enforce selective speaking")
	}

	// Director mode
	dirMsgs := ca.AssembleWorldPrompt(world, nil, "推演大厅内的暗流", "", "", "director")
	dirActPrompt := dirMsgs[len(dirMsgs)-1].Content
	if !strings.Contains(dirActPrompt, "参与场景的角色不必人人开口说话") {
		t.Errorf("director prompt should allow non-speaking participants")
	}
}
