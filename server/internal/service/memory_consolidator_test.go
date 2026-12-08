package service

import (
	"context"
	"strings"
	"testing"

	"qingzhou/server/internal/model"
)

func TestShouldConsolidateCadence(t *testing.T) {
	cases := []struct {
		total   int
		window  int
		want    bool
	}{
		{30, 30, false}, // nothing dropped
		{35, 30, false}, // 5 dropped, below trigger
		{40, 30, true},  // exactly 10 dropped
		{45, 30, false}, // 15 dropped, off-cadence
		{50, 30, true},  // 20 dropped, on cadence
		{20, 20, false},
		{33, 20, false},
		{40, 20, true},
	}
	for _, tc := range cases {
		if got := ShouldConsolidate(tc.total, tc.window); got != tc.want {
			t.Errorf("ShouldConsolidate(%d, %d) = %v, want %v", tc.total, tc.window, got, tc.want)
		}
	}
}

func TestHistoryChunkFromModelMessagesSlicingAndSwipe(t *testing.T) {
	history := make([]*model.Message, 45)
	for i := range history {
		history[i] = &model.Message{Role: "user", Content: "msg"}
	}
	// Assistant message with swipes inside the chunk: current swipe must win
	history[10] = &model.Message{
		Role: "assistant", Content: "stale",
		Swipes: []string{"swipeA", "swipeB"}, CurrentSwipeIndex: 1,
	}

	chunk := HistoryChunkFromModelMessages(history, 30)
	if len(chunk) != 10 {
		t.Fatalf("expected 10-message chunk, got %d", len(chunk))
	}
	if chunk[0].Content != "msg" {
		t.Errorf("expected oldest chunk message first, got %q", chunk[0].Content)
	}
	if chunk[5].Content != "swipeB" {
		t.Errorf("expected current swipe content, got %q", chunk[5].Content)
	}

	if got := HistoryChunkFromModelMessages(history[:30], 30); got != nil {
		t.Errorf("expected nil chunk when window holds everything, got %v", got)
	}
}

func TestConsolidateHistoryDigestMockMode(t *testing.T) {
	llm := &LLMService{}
	settings := &model.Settings{MockMode: true}

	chunk := []LLMMessage{
		{Role: "user", Content: "玩家：我答应过她周日回来。"},
		{Role: "assistant", Content: "角色：好的，我记住了。"},
	}

	digest, err := ConsolidateHistoryDigest(context.Background(), llm, settings, chunk, "", CharMemoryChars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(digest, "剧情摘要占位文本") {
		t.Errorf("expected mock summary text in digest, got %q", digest)
	}

	// Merging into an existing digest appends, and caps at maxChars
	existing := strings.Repeat("旧剧情。", 200)
	merged, err := ConsolidateHistoryDigest(context.Background(), llm, settings, chunk, existing, CharMemoryChars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len([]rune(merged)) > CharMemoryChars {
		t.Errorf("merged digest %d runes exceeds cap %d", len([]rune(merged)), CharMemoryChars)
	}
	if !strings.Contains(merged, "剧情摘要占位文本") {
		t.Errorf("expected newest summary to survive trimming, got %q", merged)
	}

	// Empty chunk is a no-op
	if got, err := ConsolidateHistoryDigest(context.Background(), llm, settings, nil, existing, CharMemoryChars); err != nil || got != existing {
		t.Errorf("empty chunk should be no-op, got %q err %v", got, err)
	}
}

func TestCharacterPromptInjectsLongTermMemory(t *testing.T) {
	char := &model.Character{Name: "测试角色", SystemPrompt: "你是测试角色。"}
	char.MemorySummary = "玩家曾救过角色一命，两人结下深厚情谊。"
	char.MemoryNotes = []string{"玩家不喜欢吃苦瓜。"}

	ca := NewContextAssembler()
	msgs := ca.AssemblePrompt(char, "旅行者", "", nil, "你好")
	sys := msgs[0].Content
	if !strings.Contains(sys, "【长期剧情记忆") {
		t.Errorf("character prompt missing long-term memory block:\n%s", sys)
	}
	if !strings.Contains(sys, "玩家曾救过角色一命") || !strings.Contains(sys, "玩家不喜欢吃苦瓜") {
		t.Errorf("character prompt missing memory content:\n%s", sys)
	}
}

func TestWorldPromptTwoTierDossiersAndHistoryDigest(t *testing.T) {
	char1Metrics := model.DefaultCharacterMetrics()
	char2Metrics := model.DefaultCharacterMetrics()
	world := &model.World{
		Title:           "测试世界",
		Worldview:       "世界观",
		CurrentLocation: "大厅",
		Locations: []model.WorldLocation{
			{Name: "大厅", Description: "宽阔的大厅", Connected: []string{"花园"}},
		},
		Characters: []*model.Character{
			{
				Name: "甲小姐", ScenarioTitle: "大小姐", Location: "大厅",
				Personality: "温婉含蓄", Description: "甲小姐的详细身世与家世渊源很长的描述",
				Metrics:     &char1Metrics,
			},
			{
				Name: "乙小姐", ScenarioTitle: "二小姐", Location: "大厅",
				Personality: "活泼直率", Description: "乙小姐的详细身世与家世渊源很长的描述",
				Metrics:     &char2Metrics,
			},
		},
	}
	world.HistoryDigest = "此前玩家在大厅与甲小姐有过一场争执。"

	ca := NewWorldContextAssembler()
	msgs := ca.AssembleWorldPrompt(world, nil, "向甲小姐打招呼", "甲小姐", "", "play")

	sys := msgs[0].Content

	// Featured character gets the full dossier
	if !strings.Contains(sys, "量化心理状态") {
		t.Errorf("featured character missing full dossier metrics")
	}
	if !strings.Contains(sys, "甲小姐的详细身世与家世渊源很长的描述") {
		t.Errorf("featured character missing full description")
	}

	// Non-featured character gets a one-line sketch only
	if !strings.Contains(sys, "性格速览") {
		t.Errorf("non-featured character missing one-line sketch")
	}
	if strings.Contains(sys, "乙小姐的详细身世与家世渊源很长的描述") {
		t.Errorf("non-featured character must not receive full dossier")
	}

	// World digest is injected
	if !strings.Contains(sys, "【既往剧情长期记忆") || !strings.Contains(sys, "玩家在大厅与甲小姐有过一场争执") {
		t.Errorf("world prompt missing history digest:\n%s", sys)
	}
}
