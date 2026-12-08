package handler

import (
	"testing"
	"time"
)

func TestValidateImageBytes(t *testing.T) {
	// PNG magic: 89 50 4E 47
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if !validateImageBytes(png, ".png") {
		t.Fatal("valid PNG rejected")
	}

	// JPG magic: FF D8 FF
	jpg := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	if !validateImageBytes(jpg, ".jpg") {
		t.Fatal("valid JPG rejected")
	}

	// WebP magic: RIFF
	webp := []byte{0x52, 0x49, 0x46, 0x46, 0x00, 0x00, 0x00, 0x00}
	if !validateImageBytes(webp, ".webp") {
		t.Fatal("valid WebP rejected")
	}

	// Not an image
	script := []byte{0x3C, 0x73, 0x63, 0x72, 0x69, 0x70, 0x74}
	if validateImageBytes(script, ".png") {
		t.Fatal("script renamed as PNG should be rejected")
	}

	// Too short
	if validateImageBytes([]byte{0x89, 0x50}, ".png") {
		t.Fatal("truncated file should be rejected")
	}

	// Non-image extension passes through
	if !validateImageBytes([]byte("anything"), ".txt") {
		t.Fatal("non-image should pass through")
	}
}

func TestLoginRateLimiter(t *testing.T) {
	rl := newLoginRateLimiter()
	// 5 attempts allowed
	for i := 0; i < 5; i++ {
		if !rl.allow("1.2.3.4") {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	// 6th attempt blocked
	if rl.allow("1.2.3.4") {
		t.Fatal("6th attempt should be blocked")
	}

	// Different IP not affected
	if !rl.allow("5.6.7.8") {
		t.Fatal("different IP should not be blocked")
	}

	// After 15 minutes, old attempts expire
	rl2 := newLoginRateLimiter()
	for i := 0; i < 5; i++ {
		rl2.allow("9.9.9.9")
	}
	// simulate time passing by manipulating the map
	rl2.mu.Lock()
	rl2.attempts["9.9.9.9"] = []time.Time{time.Now().Add(-16 * time.Minute)}
	rl2.mu.Unlock()
	if !rl2.allow("9.9.9.9") {
		t.Fatal("after 15 minutes, old attempts should expire")
	}
}
