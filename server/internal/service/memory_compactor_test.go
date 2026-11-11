package service

import (
	"strings"
	"testing"
	"unicode/utf8"

	"qingzhou/server/internal/model"
)

func TestPlanMemoryCompactionUsesUnicodeLengthAndRetainsRecentNotes(t *testing.T) {
	memory := PersonalMemory{Notes: []string{
		strings.Repeat("记", 4000),
		"note-2", "note-3", "note-4", "note-5",
		"recent-1", "recent-2", "recent-3", "recent-4", "recent-5",
	}}
	plan, ok := PlanMemoryCompaction(memory)
	if !ok {
		t.Fatal("expected compaction at the rune threshold")
	}
	if len(plan.ArchiveNotes) != 5 || len(plan.RetainedNotes) != MemoryRecentNotesToKeep {
		t.Fatalf("archive=%d retained=%d", len(plan.ArchiveNotes), len(plan.RetainedNotes))
	}
	if plan.RetainedNotes[0] != "recent-1" || plan.RetainedNotes[4] != "recent-5" {
		t.Fatalf("unexpected retained notes: %v", plan.RetainedNotes)
	}
}

func TestPlanMemoryCompactionDoesNotCompactBelowThresholdOrWithoutOldNotes(t *testing.T) {
	if _, ok := PlanMemoryCompaction(PersonalMemory{Notes: []string{"short"}}); ok {
		t.Fatal("unexpected compaction below threshold")
	}
	if _, ok := PlanMemoryCompaction(PersonalMemory{Notes: []string{strings.Repeat("字", MemoryCompactionThreshold)}}); ok {
		t.Fatal("should keep all notes when there are no older notes to archive")
	}
}

func TestMemoryCompactionApplyArchivesAndRejectsStaleOrInvalidSummary(t *testing.T) {
	memory := PersonalMemory{Notes: []string{
		strings.Repeat("中", 4000), "second", "third", "fourth", "fifth", "recent",
	}}
	plan, ok := PlanMemoryCompaction(memory)
	if !ok {
		t.Fatal("expected a compaction plan")
	}
	updated, ok := plan.Apply(memory, "角色曾立下承诺。")
	if !ok || updated.Summary != "角色曾立下承诺。" || len(updated.Archive) != 1 || len(updated.Notes) != MemoryRecentNotesToKeep {
		t.Fatalf("unexpected compacted memory: %+v, ok=%v", updated, ok)
	}

	changed := memory
	changed.Notes = append(append([]string(nil), memory.Notes...), "new note")
	if _, ok := plan.Apply(changed, "stale summary"); ok {
		t.Fatal("stale summary should not overwrite memory changed during summarization")
	}
	if _, ok := plan.Apply(memory, ""); ok {
		t.Fatal("empty summary should not be accepted")
	}
	if _, ok := plan.Apply(memory, strings.Repeat("长", MemorySummaryMaxRunes+1)); ok {
		t.Fatal("overlong summary should not be accepted")
	}
	if got := utf8.RuneCountInString(updated.Summary); got > MemorySummaryMaxRunes {
		t.Fatalf("summary length=%d, max=%d", got, MemorySummaryMaxRunes)
	}
}

func TestWorldPromptIncludesActiveMemoryAndExcludesArchive(t *testing.T) {
	world := &model.World{
		Title:           "Memory test",
		CurrentLocation: "Tavern",
		Locations:       []model.WorldLocation{{Name: "Tavern"}},
		Characters: []*model.Character{{
			Name:          "NPC",
			Location:      "Tavern",
			MemorySummary: "kept summary",
			MemoryNotes:   []string{"recent promise"},
			MemoryArchive: []string{"old private detail"},
		}},
	}
	messages := NewWorldContextAssembler().AssembleWorldPrompt(world, nil, "", "", "", "player")
	if len(messages) == 0 || !strings.Contains(messages[0].Content, "kept summary") || !strings.Contains(messages[0].Content, "recent promise") {
		t.Fatalf("active memory missing from prompt: %+v", messages)
	}
	if strings.Contains(messages[0].Content, "old private detail") {
		t.Fatal("archived memory must not be injected into the prompt")
	}
}
