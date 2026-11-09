package service

import (
	"testing"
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
