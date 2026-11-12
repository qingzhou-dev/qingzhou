package service

import (
	"strings"
	"testing"
)

func TestContentTagStreamFindsTagsAcrossEveryChunkBoundary(t *testing.T) {
	for _, tag := range []string{"<choices>", "<state_update>"} {
		for split := 1; split < len(tag); split++ {
			raw := "叙事正文" + tag + "payload"
			chunks := []string{raw[:len("叙事正文")+split], raw[len("叙事正文")+split:]}

			stream := &contentTagStream{}
			var emitted strings.Builder
			for _, chunk := range chunks {
				delta, _ := stream.Write(chunk)
				emitted.WriteString(delta)
			}

			if !stream.Stopped() {
				t.Fatalf("tag %q split at %d was not detected", tag, split)
			}
			if got := emitted.String(); got != "叙事正文" {
				t.Fatalf("tag %q split at %d emitted %q, want only the narrative prefix", tag, split, got)
			}
			if stream.Text() != raw {
				t.Fatalf("tag %q split at %d lost accumulated text", tag, split)
			}
		}
	}
}

func TestContentTagStreamStreamsNarrativeBeforeAnyTag(t *testing.T) {
	stream := &contentTagStream{}
	var emitted strings.Builder
	for _, chunk := range []string{"第一段", "，第二段。", "\n\n继续叙事"} {
		delta, stopped := stream.Write(chunk)
		if stopped {
			t.Fatal("unexpected early tag detection")
		}
		emitted.WriteString(delta)
	}

	if emitted.String() != "第一段，第二段。\n\n继续叙事" {
		t.Fatalf("emitted=%q", emitted.String())
	}
	if stream.Stopped() || stream.Len() != len(emitted.String()) {
		t.Fatalf("stopped=%v len=%d", stream.Stopped(), stream.Len())
	}
}

func TestContentTagStreamStopsAtEarliestTagAndIgnoresLaterChunks(t *testing.T) {
	raw := "正文<choices>[\"一\"]</choices><state_update>{}</state_update>"
	stream := &contentTagStream{}
	var emitted strings.Builder
	for _, chunk := range []string{"正文", "<choices>[\"一\"]</choices>", "<state_update>{}</state_update>"} {
		delta, _ := stream.Write(chunk)
		emitted.WriteString(delta)
	}

	if !stream.Stopped() {
		t.Fatal("expected streaming to stop at the first tag")
	}
	if emitted.String() != "正文" {
		t.Fatalf("emitted=%q, want 正文", emitted.String())
	}
	if stream.Text() != raw {
		t.Fatalf("accumulated text=%q, want %q", stream.Text(), raw)
	}
}
