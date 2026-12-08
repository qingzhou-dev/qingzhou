package service

import (
	"context"
	"fmt"
	"qingzhou/server/internal/model"
	"strings"
)

// memoryChunkTrigger defines how many messages must have slid out of the prompt
// window before a consolidation pass is triggered, and how often.
const (
	memoryChunkTrigger = 10 // dropped messages before first consolidation
	MemoryChunkStep    = 10 // consolidation cadence: every N further dropped messages
	MemoryDigestChars  = 800
	CharMemoryChars    = 500
)

// ConsolidateHistoryDigest asks the LLM to summarize a chunk of history that has
// slid out of the prompt window, and merges the result into the existing digest.
// It is best-effort: callers must tolerate failure (the turn still proceeds).
func ConsolidateHistoryDigest(
	ctx context.Context,
	llm *LLMService,
	settings *model.Settings,
	chunk []LLMMessage,
	existing string,
	maxChars int,
) (string, error) {
	if len(chunk) == 0 {
		return existing, nil
	}

	var sb strings.Builder
	for _, m := range chunk {
		label := "对方"
		if m.Role == "user" {
			label = "玩家"
		} else if m.Role == "assistant" {
			label = "角色"
		}
		sb.WriteString(fmt.Sprintf("[%s] %s\n", label, m.Content))
	}

	digestMessages := []LLMMessage{
		{Role: "system", Content: "你是剧情记忆整理助手。请将下面这段早期对话历史压缩为简洁的中文剧情摘要（3句话以内），保留关键事件、承诺、关系变化与未解决的伏笔。只输出摘要本身，不要任何解释或格式标签。"},
		{Role: "user", Content: sb.String()},
	}

	newPart, err := llm.CompleteSync(ctx, settings, digestMessages)
	if err != nil {
		return existing, err
	}
	newPart = strings.TrimSpace(newPart)
	if newPart == "" {
		return existing, nil
	}

	merged := existing
	if merged != "" {
		merged += "\n"
	}
	merged += newPart
	return trimDigestOldest(merged, maxChars), nil
}

// trimDigestOldest keeps the digest within maxChars by dropping oldest
// sentences first, so the most recent consolidated facts survive.
func trimDigestOldest(digest string, maxChars int) string {
	if len([]rune(digest)) <= maxChars {
		return digest
	}
	sentences := strings.Split(digest, "。")
	var kept []string
	length := 0
	for i := len(sentences) - 1; i >= 0; i-- {
		s := sentences[i]
		if s == "" {
			continue
		}
		seg := s
		if i < len(sentences)-1 || strings.HasSuffix(digest, "。") {
			seg += "。"
		}
		if length+len([]rune(seg)) > maxChars && len(kept) > 0 {
			break
		}
		kept = append([]string{seg}, kept...)
		length += len([]rune(seg))
	}
	return strings.Join(kept, "")
}

// ShouldConsolidate reports whether a consolidation pass should run for the
// given total history length and prompt window size.
func ShouldConsolidate(totalHistory int, windowSize int) bool {
	if totalHistory <= windowSize {
		return false
	}
	dropped := totalHistory - windowSize
	return dropped >= memoryChunkTrigger && dropped%MemoryChunkStep == 0
}

// HistoryChunkFromModelMessages converts the model-message slice just outside
// the window into LLM messages ready for summarization.
func HistoryChunkFromModelMessages(history []*model.Message, windowSize int) []LLMMessage {
	dropped := len(history) - windowSize
	if dropped <= 0 {
		return nil
	}
	start := dropped - MemoryChunkStep
	if start < 0 {
		start = 0
	}
	chunk := make([]LLMMessage, 0, dropped-start)
	for _, m := range history[start:dropped] {
		content := m.Content
		if m.Role == "assistant" && len(m.Swipes) > 0 {
			idx := m.CurrentSwipeIndex
			if idx >= 0 && idx < len(m.Swipes) {
				content = m.Swipes[idx]
			}
		}
		chunk = append(chunk, LLMMessage{Role: m.Role, Content: content})
	}
	return chunk
}

