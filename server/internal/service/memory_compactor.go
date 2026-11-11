package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"qingzhou/server/internal/model"
)

const (
	MemoryCompactionThreshold = 4000
	MemorySummaryMaxRunes     = 1000
	MemoryRecentNotesToKeep   = 5
)

type PersonalMemory struct {
	Summary string
	Notes   []string
	Archive []string
}

type MemoryCompactionPlan struct {
	PreviousSummary string
	PreviousNotes   []string
	ArchiveNotes    []string
	RetainedNotes   []string
}

func PlanMemoryCompaction(memory PersonalMemory) (MemoryCompactionPlan, bool) {
	runes := utf8.RuneCountInString(memory.Summary)
	for _, note := range memory.Notes {
		runes += utf8.RuneCountInString(note)
	}
	if runes < MemoryCompactionThreshold || len(memory.Notes) <= MemoryRecentNotesToKeep {
		return MemoryCompactionPlan{}, false
	}

	cut := len(memory.Notes) - MemoryRecentNotesToKeep
	return MemoryCompactionPlan{
		PreviousSummary: memory.Summary,
		PreviousNotes:   append([]string(nil), memory.Notes...),
		ArchiveNotes:    append([]string(nil), memory.Notes[:cut]...),
		RetainedNotes:   append([]string(nil), memory.Notes[cut:]...),
	}, true
}

func (p MemoryCompactionPlan) Apply(memory PersonalMemory, summary string) (PersonalMemory, bool) {
	if memory.Summary != p.PreviousSummary || !equalStrings(memory.Notes, p.PreviousNotes) {
		return memory, false
	}
	summary = strings.TrimSpace(summary)
	if summary == "" || utf8.RuneCountInString(summary) > MemorySummaryMaxRunes {
		return memory, false
	}
	memory.Summary = summary
	memory.Notes = append([]string(nil), p.RetainedNotes...)
	memory.Archive = append(append([]string(nil), memory.Archive...), p.ArchiveNotes...)
	return memory, true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SummarizeMemory asks the configured OpenAI-compatible model for a concise memory summary.
func (s *LLMService) SummarizeMemory(ctx context.Context, settings *model.Settings, modelName, priorSummary string, notes []string) (string, error) {
	if settings == nil || settings.MockMode || strings.TrimSpace(settings.APIKey) == "" {
		return "", fmt.Errorf("memory summarization requires a configured model API")
	}

	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		return "", fmt.Errorf("model base URL is not configured")
	}
	if !strings.HasSuffix(baseURL, "/v1") && !strings.Contains(baseURL, "/v1/") {
		baseURL += "/v1"
	}

	memoryInput, err := json.Marshal(struct {
		Summary string   `json:"existing_summary,omitempty"`
		Notes   []string `json:"older_notes"`
	}{Summary: priorSummary, Notes: notes})
	if err != nil {
		return "", fmt.Errorf("encode memory input: %w", err)
	}

	if strings.TrimSpace(modelName) == "" {
		modelName = settings.Model
	}
	if strings.TrimSpace(modelName) == "" {
		return "", fmt.Errorf("model is not configured")
	}
	body, err := json.Marshal(map[string]interface{}{
		"model": modelName,
		"messages": []LLMMessage{
			{Role: "system", Content: "你负责压缩角色长期记忆。只保留可验证的事实、人物关系、承诺、重要经历和未解决事项；不能编造或改变含义。输出纯文本中文摘要，最多1000个Unicode字符，不要标题或解释。"},
			{Role: "user", Content: string(memoryInput)},
		},
		"stream":      false,
		"temperature": 0.2,
		"max_tokens":  2048,
	})
	if err != nil {
		return "", fmt.Errorf("encode summary request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", strings.NewReader(string(body)))
	if err != nil {
		return "", fmt.Errorf("create summary request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request memory summary: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("summary model returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&response); err != nil {
		return "", fmt.Errorf("decode memory summary: %w", err)
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("summary model returned no choices")
	}
	return strings.TrimSpace(response.Choices[0].Message.Content), nil
}
