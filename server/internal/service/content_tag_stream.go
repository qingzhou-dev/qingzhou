package service

import (
	"bytes"
)

var streamingContentTags = [][]byte{[]byte("<choices>"), []byte("<state_update>")}

// streamTagOverlap is the largest number of bytes a tag can span across two chunks.
const streamTagOverlap = len("<state_update>") - 1

// contentTagStream accumulates model output and finds the first structured tag
// without rescanning text it has already examined.
type contentTagStream struct {
	raw         []byte
	scanned     int
	streamedLen int
	stopped     bool
}

// Write appends a chunk and returns the narrative text that is now safe to show.
func (s *contentTagStream) Write(content string) (string, bool) {
	s.raw = append(s.raw, content...)
	if s.stopped {
		return "", false
	}

	from := s.scanned - streamTagOverlap
	if from < 0 {
		from = 0
	}
	if tagPos := findStreamTag(s.raw, from); tagPos >= 0 {
		s.stopped = true
		text := string(s.raw[s.streamedLen:tagPos])
		s.streamedLen = tagPos
		return text, true
	}

	s.scanned = len(s.raw)
	safeEnd := len(s.raw) - partialTagPrefixLen(s.raw)
	if safeEnd < s.streamedLen {
		safeEnd = s.streamedLen
	}
	text := string(s.raw[s.streamedLen:safeEnd])
	s.streamedLen = safeEnd
	return text, false
}

// partialTagPrefixLen reports how many trailing bytes may be the beginning of a tag
// that arrives in the next chunk.
func partialTagPrefixLen(raw []byte) int {
	maxLen := streamTagOverlap
	if len(raw) < maxLen {
		maxLen = len(raw)
	}
	for length := maxLen; length > 0; length-- {
		suffix := raw[len(raw)-length:]
		for _, tag := range streamingContentTags {
			if length < len(tag) && bytes.Equal(suffix, tag[:length]) {
				return length
			}
		}
	}
	return 0
}

func (s *contentTagStream) Len() int { return len(s.raw) }

func (s *contentTagStream) Text() string { return string(s.raw) }

func (s *contentTagStream) Stopped() bool { return s.stopped }

func findStreamTag(raw []byte, from int) int {
	if from < 0 {
		from = 0
	}
	if from > len(raw) {
		return -1
	}
	window := raw[from:]
	best := -1
	for _, tag := range streamingContentTags {
		if idx := bytes.Index(window, tag); idx >= 0 && (best == -1 || idx < best) {
			best = idx
		}
	}
	if best == -1 {
		return -1
	}
	return from + best
}
