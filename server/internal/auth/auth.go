// Package auth provides password hashing and stateless signed tokens for the
// platform's single-password access gate.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

const (
	pbkdf2Iterations = 210_000
	pbkdf2KeyLen     = 32
	tokenValidity    = 7 * 24 * time.Hour
)

// HashPassword returns "pbkdf2$<iterations>$<salt hex>$<hash hex>".
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	dk := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, pbkdf2KeyLen)
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt), hex.EncodeToString(dk)), nil
}

// VerifyPassword reports whether password matches the stored pbkdf2 hash.
func VerifyPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	var iterations int
	if _, err := fmt.Sscanf(parts[1], "%d", &iterations); err != nil || iterations == 0 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	dk := pbkdf2SHA256([]byte(password), salt, iterations, pbkdf2KeyLen)
	want, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(dk, want) == 1
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	var dk []byte
	for block := 1; block <= numBlocks; block++ {
		prf := hmac.New(sha256.New, password)
		prf.Write(salt)
		var blockNum [4]byte
		binary.BigEndian.PutUint32(blockNum[:], uint32(block))
		prf.Write(blockNum[:])
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iterations; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// NewSecret returns a URL-safe random 32-byte secret for token signing.
func NewSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// IssueToken returns "payloadB64.sigB64" where payload is {"exp": unix}.
func IssueToken(secret string, now time.Time) (string, error) {
	var payload [8]byte
	binary.BigEndian.PutUint32(payload[0:4], uint32(0))
	binary.BigEndian.PutUint32(payload[4:8], uint32(now.Add(tokenValidity).Unix()))
	sig := tokenSig(secret, payload[:])
	return base64.RawURLEncoding.EncodeToString(payload[:]) + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// VerifyToken reports whether token is a valid, unexpired token signed with secret.
func VerifyToken(secret, token string, now time.Time) bool {
	dot := strings.Index(token, ".")
	if dot < 0 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(token[:dot])
	if err != nil || len(payload) != 8 {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(token[dot+1:])
	if err != nil {
		return false
	}
	if subtle.ConstantTimeCompare(tokenSig(secret, payload), sig) != 1 {
		return false
	}
	exp := int64(binary.BigEndian.Uint32(payload[4:8]))
	return now.Unix() < exp}

func tokenSig(secret string, payload []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return mac.Sum(nil)
}

// MaskAPIKey returns the key with all but the last 4 characters hidden.
func MaskAPIKey(key string) string {
	if len(key) <= 4 {
		return strings.Repeat("*", len(key))
	}
	return "****" + key[len(key)-4:]
}

// IsMaskedAPIKey reports whether a submitted api_key looks like a masked echo
// (i.e. the client sent back the masked form instead of a fresh key).
func IsMaskedAPIKey(key string) bool {
	return strings.HasPrefix(key, "****")
}
