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
