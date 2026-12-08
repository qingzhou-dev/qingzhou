package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

func newAuthTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store, t.TempDir())
	r := gin.New()
	h.RegisterRoutes(r)
	return r
}

func doAuthJSON(t *testing.T, r *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthGateForcesSetupThenLogin(t *testing.T) {
	r := newAuthTestEngine(t)

	// No password configured: everything except auth endpoints is gated.
	w := doAuthJSON(t, r, "GET", "/api/v1/worlds", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 before setup, got %d", w.Code)
	}
	var errBody struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &errBody)
	if errBody.Code != "auth_not_configured" {
		t.Fatalf("expected auth_not_configured code, got %s", w.Body.String())
	}

	// Setup with a short password is rejected.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/setup", "", `{"password":"123"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d", w.Code)
	}

	// Setup succeeds and returns a token.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/setup", "", `{"password":"passw0rd-ok"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("setup failed: %d %s", w.Code, w.Body.String())
	}
	var setupRes struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &setupRes); err != nil || setupRes.Token == "" {
		t.Fatalf("expected token from setup, got %s", w.Body.String())
	}
	token := setupRes.Token

	// Setup is closed once a password exists.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/setup", "", `{"password":"another-pass"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on second setup, got %d", w.Code)
	}

	// Authenticated requests now pass.
	w = doAuthJSON(t, r, "GET", "/api/v1/worlds", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with token, got %d %s", w.Code, w.Body.String())
	}

	// Missing/invalid token is rejected.
	w = doAuthJSON(t, r, "GET", "/api/v1/worlds", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}
	w = doAuthJSON(t, r, "GET", "/api/v1/worlds", "garbage.token", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with garbage token, got %d", w.Code)
	}

	// Wrong password fails; right password logs in.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/login", "", `{"password":"wrong-pass"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", w.Code)
	}
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/login", "", `{"password":"passw0rd-ok"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
	}
}

func TestSettingsMasksAPIKey(t *testing.T) {
	r := newAuthTestEngine(t)

	// Seed settings with a real key via the setup flow first.
	w := doAuthJSON(t, r, "POST", "/api/v1/auth/setup", "", `{"password":"passw0rd-ok"}`)
	token := gjsonToken(t, w.Body.String())

	// Save settings with a real API key.
	w = doAuthJSON(t, r, "PUT", "/api/v1/settings", token, `{"api_key":"sk-secret-key-1234","provider":"openai"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("save settings failed: %d %s", w.Code, w.Body.String())
	}

	// GET masks the key.
	w = doAuthJSON(t, r, "GET", "/api/v1/settings", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("get settings failed: %d", w.Code)
	}
	body := w.Body.String()
	if bytesContains(body, []byte("sk-secret")) {
		t.Fatalf("api_key leaked in plaintext: %s", body)
	}
	if !bytesContains(body, []byte("****1234")) {
		t.Fatalf("expected masked key ****1234, got %s", body)
	}
	// Secrets must never be exposed.
	if bytesContains(body, []byte("pbkdf2$")) || bytesContains(body, []byte("\"auth_secret\"")) {
		t.Fatalf("auth secrets leaked in settings response: %s", body)
	}

	// Re-saving the masked value must not overwrite the real key.
	w = doAuthJSON(t, r, "PUT", "/api/v1/settings", token, `{"api_key":"****1234"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("masked save failed: %d", w.Code)
	}
	w = doAuthJSON(t, r, "GET", "/api/v1/settings", token, "")
	if bytesContains(w.Body.String(), []byte("****1234****")) {
		t.Fatalf("masked key was treated as a real key: %s", w.Body.String())
	}
}

func TestChangePasswordFlow(t *testing.T) {
	r := newAuthTestEngine(t)
	w := doAuthJSON(t, r, "POST", "/api/v1/auth/setup", "", `{"password":"passw0rd-ok"}`)
	token := gjsonToken(t, w.Body.String())

	// Change requires the old password.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/password", token, `{"old":"wrong","new":"new-pass-123"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong old password, got %d", w.Code)
	}
	// Old tokens survive a password change (same signing secret).
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/password", token, `{"old":"passw0rd-ok","new":"new-pass-123"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("change failed: %d %s", w.Code, w.Body.String())
	}
	w = doAuthJSON(t, r, "GET", "/api/v1/worlds", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("old token invalid after password change: %d", w.Code)
	}
	// New password logs in; old one no longer does.
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/login", "", `{"password":"passw0rd-ok"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("old password still works: %d", w.Code)
	}
	w = doAuthJSON(t, r, "POST", "/api/v1/auth/login", "", `{"password":"new-pass-123"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("new password login failed: %d", w.Code)
	}
}

func gjsonToken(t *testing.T, body string) string {
	t.Helper()
	var res struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(body), &res); err != nil || res.Token == "" {
		t.Fatalf("expected token in body: %s", body)
	}
	return res.Token
}

func bytesContains(haystack string, needle []byte) bool {
	return bytes.Index([]byte(haystack), needle) >= 0
}
