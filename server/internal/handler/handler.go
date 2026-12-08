package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"qingzhou/server/internal/auth"
	"qingzhou/server/internal/model"
	"qingzhou/server/internal/service"
	"qingzhou/server/internal/storage"
	"qingzhou/server/pkg/cardparser"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	store          *storage.Storage
	charAssembler  *service.ContextAssembler
	worldAssembler *service.WorldContextAssembler
	toolEngine     *service.ToolEngine
	llm            *service.LLMService
	uploadDir      string
	loginLimiter   *loginRateLimiter
}

func NewHandler(store *storage.Storage, uploadDir string) *Handler {
	_ = os.MkdirAll(uploadDir, 0755)
	return &Handler{
		store:          store,
		charAssembler:  service.NewContextAssembler(),
		worldAssembler: service.NewWorldContextAssembler(),
		toolEngine:     service.NewToolEngine(),
		llm:            service.NewLLMService(),
		uploadDir:      uploadDir,
		loginLimiter:   newLoginRateLimiter(),
	}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		// Public auth endpoints (no token required)
		auth := api.Group("/auth")
		{
			auth.POST("/setup", h.SetupPassword)
			auth.POST("/login", h.Login)
			auth.POST("/logout", h.Logout)
		}

		// Everything below requires a valid bearer token once a password is configured.
		api.Use(h.authMiddleware())

		// Password change requires an active session.
		api.POST("/auth/password", h.ChangePassword)

		// ================= 1-on-1 Character Routes =================
		api.GET("/characters", h.ListCharacters)
		api.GET("/characters/:id", h.GetCharacter)
		api.GET("/characters/:id/export", h.ExportCharacterCard)
		api.POST("/characters", h.SaveCharacter)
		api.PUT("/characters/:id", h.SaveCharacter)
		api.POST("/characters/upload", h.UploadCharacterCard)
		api.DELETE("/characters/:id", h.DeleteCharacter)

		api.GET("/chats", h.GetOrCreateChat)
		api.GET("/chats/:id/messages", h.ListMessages)
		api.POST("/chats/:id/generate", h.GenerateCharacterResponse)
		api.POST("/chats/:id/messages/:msg_id/swipe", h.SwipeCharacterMessage)
		api.PUT("/chats/:id/messages/:msg_id", h.UpdateMessage)
		api.DELETE("/chats/:id/messages/:msg_id", h.DeleteMessage)
		api.POST("/chats/:id/reset", h.ResetChat)

		// ================= Open World RPG Routes =================
		api.GET("/worlds", h.ListWorlds)
		api.GET("/worlds/:id", h.GetWorld)
		api.GET("/worlds/:id/export", h.ExportWorldPackage)
		api.POST("/worlds", h.SaveWorld)
		api.PUT("/worlds/:id", h.SaveWorld)
		api.POST("/worlds/upload", h.UploadWorldCard)
		api.POST("/worlds/import", h.UploadWorldCard)
		api.DELETE("/worlds/:id", h.DeleteWorld)

		api.POST("/worlds/:id/characters/bind", h.BindWorldCharacter)
		api.POST("/worlds/:id/characters/unbind", h.UnbindWorldCharacter)

		// Deterministic Tool Endpoints (Inventory / Shop / Bank)
		api.POST("/worlds/:id/inventory/use", h.UseInventoryItem)
		api.POST("/worlds/:id/inventory/drop", h.DropInventoryItem)
		api.POST("/worlds/:id/shop/buy", h.BuyShopItem)
		api.POST("/worlds/:id/shop/sell", h.SellShopItem)
		api.POST("/worlds/:id/bank/deposit", h.BankDeposit)
		api.POST("/worlds/:id/bank/withdraw", h.BankWithdraw)

		api.GET("/worlds/:id/messages", h.ListWorldMessages)
		api.POST("/worlds/:id/action", h.ExecuteWorldAction)
		api.POST("/worlds/:id/regenerate", h.RegenerateWorldAction)
		api.POST("/worlds/:id/reset", h.ResetWorld)

		// ================= Global Settings & Models =================
		api.GET("/settings", h.GetSettings)
		api.PUT("/settings", h.UpdateSettings)
		api.POST("/models/fetch", h.FetchModels)
		api.GET("/models", h.FetchModels)
	}
}

// ================= Character 1-on-1 Handlers =================

func (h *Handler) ListCharacters(c *gin.Context) {
	list, err := h.store.ListCharacters()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) GetCharacter(c *gin.Context) {
	id := c.Param("id")
	char, err := h.store.GetCharacter(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}
	c.JSON(http.StatusOK, char)
}

func (h *Handler) SaveCharacter(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxCharacterPayloadBytes))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}
	var char model.Character
	if err := json.Unmarshal(body, &char); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}
	var provided map[string]json.RawMessage
	_ = json.Unmarshal(body, &provided)
	hasField := func(name string) bool {
		_, ok := provided[name]
		return ok
	}

	if id := c.Param("id"); id != "" {
		char.ID = id
	}
	if char.ID != "" {
		if existing, err := h.store.GetCharacter(char.ID); err == nil && existing != nil {
			// Only fields omitted from the request inherit the stored value, so an explicit
			// empty string from an editor actually clears the field.
			if !hasField("name") {
				char.Name = existing.Name
			}
			if !hasField("scenario_title") {
				char.ScenarioTitle = existing.ScenarioTitle
			}
			if !hasField("cover_image") {
				char.CoverImage = existing.CoverImage
			}
			if !hasField("avatar") {
				char.Avatar = existing.Avatar
			}
			if !hasField("description") {
				char.Description = existing.Description
			}
			if !hasField("personality") {
				char.Personality = existing.Personality
			}
			if !hasField("scenario") {
				char.Scenario = existing.Scenario
			}
			if !hasField("first_mes") {
				char.FirstMes = existing.FirstMes
			}
			if !hasField("mes_example") {
				char.MesExample = existing.MesExample
			}
			if !hasField("system_prompt") {
				char.SystemPrompt = existing.SystemPrompt
			}
			if !hasField("post_history_instructions") {
				char.PostHistoryInstruction = existing.PostHistoryInstruction
			}
			if !hasField("creator_notes") {
				char.CreatorNotes = existing.CreatorNotes
			}
			if !hasField("tags") {
				char.Tags = existing.Tags
			}
			if !hasField("alternate_greetings") {
				char.AlternateGreetings = existing.AlternateGreetings
			}
			if !hasField("emotion_map") {
				char.EmotionMap = existing.EmotionMap
			}
			if !hasField("memory_notes") {
				char.MemoryNotes = existing.MemoryNotes
			}
			if !hasField("memory_summary") {
				char.MemorySummary = existing.MemorySummary
			}
			if !hasField("memory_archive") {
				char.MemoryArchive = existing.MemoryArchive
			}
			if !hasField("current_look") {
				char.CurrentLook = existing.CurrentLook
			}
		}
	}
	if char.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Character name is required"})
		return
	}
	if err := h.store.SaveCharacterProfile(&char); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, char)
}

func (h *Handler) UploadCharacterCard(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file field required"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取上传文件"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxUploadBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取上传文件"})
		return
	}
	if len(data) > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "文件过大，最大 10MB"})
		return
	}

	char, err := cardparser.ParseCard(data, file.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "角色卡解析失败"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" {
		if !validateImageBytes(data, ext) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "文件内容与扩展名不匹配"})
			return
		}
		avatarName := fmt.Sprintf("avatar_%s%s", char.ID, ext)
		targetPath := filepath.Join(h.uploadDir, avatarName)
		if err := os.WriteFile(targetPath, data, 0644); err == nil {
			char.Avatar = "/uploads/" + avatarName
			char.CoverImage = "/uploads/" + avatarName
		}
	}

	if err := h.store.SaveCharacter(char); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}

	c.JSON(http.StatusOK, char)
}

func (h *Handler) DeleteCharacter(c *gin.Context) {
	id := c.Param("id")
	if err := h.store.DeleteCharacter(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) GetOrCreateChat(c *gin.Context) {
	characterID := c.Query("character_id")
	if characterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "character_id is required"})
		return
	}
	chat, err := h.store.GetOrCreateChat(characterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, chat)
}

func (h *Handler) ListMessages(c *gin.Context) {
	chatID := c.Param("id")
	if c.Query("limit") == "" && c.Query("before") == "" {
		messages, err := h.store.ListMessages(chatID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		c.JSON(http.StatusOK, messages)
		return
	}

	pageSize := 50
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 100"})
			return
		}
		pageSize = parsed
	}
	messages, hasMore, err := h.store.ListMessagePage(chatID, pageSize, c.Query("before"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	cursor := ""
	if hasMore && len(messages) > 0 {
		cursor = messages[0].ID
	}
	c.JSON(http.StatusOK, gin.H{
		"messages":    messages,
		"has_more":    hasMore,
		"next_cursor": cursor,
	})
}

func (h *Handler) UpdateMessage(c *gin.Context) {
	msgID := c.Param("msg_id")
	var req struct {
		Content           string `json:"content"`
		CurrentSwipeIndex *int   `json:"current_swipe_index"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}

	chatID := c.Param("id")
	target, err := h.store.GetMessage(chatID, msgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
		return
	}

	if req.CurrentSwipeIndex != nil && *req.CurrentSwipeIndex >= 0 && *req.CurrentSwipeIndex < len(target.Swipes) {
		target.CurrentSwipeIndex = *req.CurrentSwipeIndex
		target.Content = target.Swipes[target.CurrentSwipeIndex]
	}

	if req.Content != "" {
		target.Content = req.Content
		if len(target.Swipes) > target.CurrentSwipeIndex {
			target.Swipes[target.CurrentSwipeIndex] = req.Content
		} else {
			target.Swipes = append(target.Swipes, req.Content)
		}
	}

	if err := h.store.SaveMessage(target); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	c.JSON(http.StatusOK, target)
}

func (h *Handler) DeleteMessage(c *gin.Context) {
	msgID := c.Param("msg_id")
	if err := h.store.DeleteMessage(msgID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) ResetChat(c *gin.Context) {
	chatID := c.Param("id")
	characterID := c.Query("character_id")

	_ = h.store.ClearChatMessages(chatID)

	if characterID != "" {
		if char, err := h.store.GetCharacter(characterID); err == nil && char.FirstMes != "" {
			firstMsg := &model.Message{
				ID:                uuid.New().String(),
				ChatID:            chatID,
				Role:              "assistant",
				Content:           char.FirstMes,
				Swipes:            []string{char.FirstMes},
				CurrentSwipeIndex: 0,
				CreatedAt:         time.Now(),
			}
			_ = h.store.SaveMessage(firstMsg)
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) GenerateCharacterResponse(c *gin.Context) {
	chatID := c.Param("id")

	var req model.GenerateRequest
	_ = c.ShouldBindJSON(&req)

	characterID := c.Query("character_id")
	char, err := h.store.GetCharacter(characterID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}

	settings, _ := h.store.GetSettings()

	if strings.TrimSpace(req.Message) != "" {
		userMsg := &model.Message{
			ID:                uuid.New().String(),
			ChatID:            chatID,
			Role:              "user",
			Content:           strings.TrimSpace(req.Message),
			Swipes:            []string{strings.TrimSpace(req.Message)},
			CurrentSwipeIndex: 0,
			CreatedAt:         time.Now(),
		}
		if err := h.store.SaveMessage(userMsg); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
	}

	history, _, err := h.store.ListMessagePage(chatID, 30, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	// Long-history memory consolidation: summarize history that slid out of
	// the 30-message window into the character's long-term memory.
	if service.ShouldConsolidate(len(history), 30) {
		chunk := service.HistoryChunkFromModelMessages(history, 30)
		if digest, err := service.ConsolidateHistoryDigest(c.Request.Context(), h.llm, settings, chunk, char.MemorySummary, service.CharMemoryChars); err == nil {
			char.MemorySummary = digest
			_ = h.store.SaveCharacter(char)
		}
	}

	assembled := h.charAssembler.AssemblePrompt(char, settings.UserPersona, settings.UserDesc, history, "")

	assistantMsg := &model.Message{
		ID:                uuid.New().String(),
		ChatID:            chatID,
		Role:              "assistant",
		Content:           "",
		Swipes:            []string{""},
		CurrentSwipeIndex: 0,
		CreatedAt:         time.Now(),
	}

	h.streamCharacterToClient(c, settings, char, assembled, assistantMsg)
}

func (h *Handler) SwipeCharacterMessage(c *gin.Context) {
	chatID := c.Param("id")
	msgID := c.Param("msg_id")

	characterID := c.Query("character_id")
	char, err := h.store.GetCharacter(characterID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}

	targetMsg, err := h.store.GetMessage(chatID, msgID)
	if err != nil || targetMsg.Role != "assistant" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Assistant message not found for swipe"})
		return
	}
	priorHistory, _, err := h.store.ListMessagePage(chatID, 30, msgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	settings, _ := h.store.GetSettings()
	if service.ShouldConsolidate(len(priorHistory), 30) {
		chunk := service.HistoryChunkFromModelMessages(priorHistory, 30)
		if digest, err := service.ConsolidateHistoryDigest(c.Request.Context(), h.llm, settings, chunk, char.MemorySummary, service.CharMemoryChars); err == nil {
			char.MemorySummary = digest
			_ = h.store.SaveCharacter(char)
		}
	}
	assembled := h.charAssembler.AssemblePrompt(char, settings.UserPersona, settings.UserDesc, priorHistory, "")

	targetMsg.Swipes = append(targetMsg.Swipes, "")
	targetMsg.CurrentSwipeIndex = len(targetMsg.Swipes) - 1

	h.streamCharacterToClient(c, settings, char, assembled, targetMsg)
}

func (h *Handler) streamCharacterToClient(
	c *gin.Context,
	settings *model.Settings,
	char *model.Character,
	assembled []service.LLMMessage,
	msg *model.Message,
) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	c.Writer.Flush()

	eventChan := make(chan service.StreamEvent, 100)
	ctx := c.Request.Context()

	go h.llm.StreamResponse(ctx, settings, char, assembled, eventChan)

	var fullContent strings.Builder
	detectedEmotion := "neutral"

	for ev := range eventChan {
		switch ev.Type {
		case "delta":
			fullContent.WriteString(ev.Content)
			data, _ := json.Marshal(gin.H{
				"message_id": msg.ID,
				"delta":      ev.Content,
			})
			fmt.Fprintf(c.Writer, "event: delta\ndata: %s\n\n", data)
			c.Writer.Flush()
		case "emotion":
			detectedEmotion = ev.Emotion
			data, _ := json.Marshal(gin.H{
				"message_id": msg.ID,
				"emotion":    ev.Emotion,
			})
			fmt.Fprintf(c.Writer, "event: emotion\ndata: %s\n\n", data)
			c.Writer.Flush()
		case "error":
			data, _ := json.Marshal(gin.H{"error": ev.Error})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", data)
			c.Writer.Flush()
		case "done":
			if ev.Emotion != "" {
				detectedEmotion = ev.Emotion
			}
		}
	}

	finalText := fullContent.String()
	if finalText == "" && len(msg.Swipes) > msg.CurrentSwipeIndex {
		finalText = msg.Swipes[msg.CurrentSwipeIndex]
	}

	if stateUp := service.ParseStateUpdate(finalText); stateUp != nil && len(stateUp.AppearanceUpdates) > 0 {
		if service.ApplyAppearanceToCharacter(char, stateUp.AppearanceUpdates) {
			_ = h.store.SaveCharacterProfile(char)
		}
	}
	finalText = service.CleanDisplayNarrative(finalText)

	msg.Content = finalText
	if len(msg.Swipes) > msg.CurrentSwipeIndex {
		msg.Swipes[msg.CurrentSwipeIndex] = finalText
	} else {
		msg.Swipes = append(msg.Swipes, finalText)
	}
	msg.Emotion = detectedEmotion

	_ = h.store.SaveMessage(msg)

	doneData, _ := json.Marshal(gin.H{
		"message_id":          msg.ID,
		"content":             msg.Content,
		"swipes":              msg.Swipes,
		"current_swipe_index": msg.CurrentSwipeIndex,
		"emotion":             msg.Emotion,
	})
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", doneData)
	c.Writer.Flush()
}

// ================= Open World Handlers =================

func (h *Handler) ListWorlds(c *gin.Context) {
	list, err := h.store.ListWorlds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) GetWorld(c *gin.Context) {
	id := c.Param("id")
	w, err := h.store.GetWorld(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) SaveWorld(c *gin.Context) {
	var w model.World
	if err := c.ShouldBindJSON(&w); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}
	if id := c.Param("id"); id != "" {
		w.ID = id
	}
	if w.ID != "" {
		if existing, err := h.store.GetWorld(w.ID); err == nil && existing != nil {
			if w.Title == "" {
				w.Title = existing.Title
			}
			if w.CoverImage == "" {
				w.CoverImage = existing.CoverImage
			}
			if w.Description == "" {
				w.Description = existing.Description
			}
			if w.Worldview == "" {
				w.Worldview = existing.Worldview
			}
			if len(w.Tags) == 0 {
				w.Tags = existing.Tags
			}
			if w.CurrentLocation == "" {
				w.CurrentLocation = existing.CurrentLocation
			}
			if len(w.Locations) == 0 {
				w.Locations = existing.Locations
			}
			if len(w.NPCs) == 0 {
				w.NPCs = existing.NPCs
			}
			if len(w.CharacterIDs) == 0 {
				w.CharacterIDs = existing.CharacterIDs
			}
			if w.Player.Name == "" {
				w.Player = existing.Player
			}
		}
	}
	if w.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "World title is required"})
		return
	}
	if err := h.store.SaveWorld(&w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	savedWorld, err := h.store.GetWorld(w.ID)
	if err != nil {
		c.JSON(http.StatusOK, w)
		return
	}
	c.JSON(http.StatusOK, savedWorld)
}

func (h *Handler) BindWorldCharacter(c *gin.Context) {
	worldID := c.Param("id")
	var req struct {
		CharacterID string `json:"character_id"`
		Location    string `json:"location"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.CharacterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "character_id is required"})
		return
	}

	if err := h.store.BindCharacterToWorld(worldID, req.CharacterID, req.Location); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	w, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) UnbindWorldCharacter(c *gin.Context) {
	worldID := c.Param("id")
	var req struct {
		CharacterID string `json:"character_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.CharacterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "character_id is required"})
		return
	}

	if err := h.store.UnbindCharacterFromWorld(worldID, req.CharacterID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	w, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) UploadWorldCard(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file field required"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取上传文件"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxUploadBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取上传文件"})
		return
	}
	if len(data) > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "文件过大，最大 10MB"})
		return
	}

	// 1. Try parsing as Qingzhou World Package (QWP-1.0)
	if pkg, err := cardparser.ParseWorldPackage(data); err == nil && pkg != nil && pkg.Data.Title != "" {
		worldID := "world_custom_" + uuid.New().String()[:8]
		coverURL := pkg.Data.CoverImage

		// If user uploaded an image file directly (e.g. PNG world card), persist it as local cover
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" {
			if !validateImageBytes(data, ext) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "文件内容与扩展名不匹配"})
				return
			}
			coverName := fmt.Sprintf("world_%s%s", worldID, ext)
			targetPath := filepath.Join(h.uploadDir, coverName)
			if err := os.WriteFile(targetPath, data, 0644); err == nil {
				coverURL = "/uploads/" + coverName
			}
		}

		curLoc := pkg.Data.CurrentLocation
		if curLoc == "" && len(pkg.Data.Locations) > 0 {
			curLoc = pkg.Data.Locations[0].Name
		}

		newWorld := &model.World{
			ID:              worldID,
			Title:           pkg.Data.Title,
			Model:           pkg.Data.Model,
			CoverImage:      coverURL,
			Description:     pkg.Data.Description,
			Worldview:       pkg.Data.Worldview,
			Tags:            pkg.Data.Tags,
			CurrentLocation: curLoc,
			Locations:       pkg.Data.Locations,
			NPCs:            pkg.Data.NPCs,
			Player:          pkg.Data.Player,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		// Import bundled characters if present
		for _, ch := range pkg.Data.Characters {
			if ch == nil || ch.Name == "" {
				continue
			}
			if ch.ID == "" {
				ch.ID = uuid.New().String()
			}
			ch.WorldID = worldID
			if ch.Metrics == nil {
				def := model.DefaultCharacterMetrics()
				ch.Metrics = &def
			}
			_ = h.store.SaveCharacter(ch)
			newWorld.CharacterIDs = append(newWorld.CharacterIDs, ch.ID)
			newWorld.Characters = append(newWorld.Characters, ch)
		}

		// Ensure structured inventory items & health
		h.toolEngine.EnsureStructuredInventory(newWorld)
		if newWorld.Player.HP <= 0 {
			newWorld.Player.HP = 100
			newWorld.Player.MaxHP = 100
		}
		if newWorld.Player.Name == "" {
			newWorld.Player.Name = "你 (旅行者)"
			newWorld.Player.Title = "流浪冒险者"
		}

		if err := h.store.SaveWorld(newWorld); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}

		// Scaffold initial DM greeting
		choices := []string{
			"环顾四周，仔细观察当前的场景与周围的人物",
			"检查自己的行囊物资与随身金币",
		}
		if len(newWorld.NPCs) > 0 {
			choices = append(choices, fmt.Sprintf("向距离最近的【%s】打招呼表明来意", newWorld.NPCs[0].Name))
		} else if len(newWorld.Locations) > 0 && len(newWorld.Locations[0].Connected) > 0 {
			choices = append(choices, fmt.Sprintf("动身前往【%s】进行探索", newWorld.Locations[0].Connected[0]))
		}

		initMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       newWorld.ID,
			Role:          "dm",
			SpeakerName:   "世界意志 (DM)",
			SpeakerAvatar: coverURL,
			Location:      curLoc,
			Content:       fmt.Sprintf("欢迎踏入开放大世界《%s》。\n\n%s\n\n你此刻驻足于【%s】。宿命的齿轮已经转动，冒险正式启程！", newWorld.Title, newWorld.Description, curLoc),
			Choices:       choices,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(initMsg)

		c.JSON(http.StatusOK, newWorld)
		return
	}

	// 2. Fallback: Parse as single character TavernCard and scaffold Open World
	char, err := cardparser.ParseCard(data, file.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未能识别为合法的世界包或角色卡"})
		return
	}

	avatarURL := ""
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" {
		avatarName := fmt.Sprintf("avatar_%s%s", char.ID, ext)
		targetPath := filepath.Join(h.uploadDir, avatarName)
		if err := os.WriteFile(targetPath, data, 0644); err == nil {
			avatarURL = "/uploads/" + avatarName
			char.Avatar = avatarURL
			char.CoverImage = avatarURL
		}
	}

	if char.Metrics == nil {
		def := model.DefaultCharacterMetrics()
		char.Metrics = &def
	}
	_ = h.store.SaveCharacter(char)

	worldID := "world_custom_" + uuid.New().String()[:8]
	locName := "初遇之地"
	if char.Scenario != "" {
		locName = "核心区域"
	}

	newWorld := &model.World{
		ID:              worldID,
		Title:           fmt.Sprintf("《%s 的奇幻世界》", char.Name),
		CoverImage:      avatarURL,
		Description:     char.Description,
		Worldview:       fmt.Sprintf("围绕【%s】展开的开放世界。人设背景：%s。场景设定：%s", char.Name, char.Personality, char.Scenario),
		Tags:            append(char.Tags, "自定义世界", "酒馆卡导入"),
		CurrentLocation: locName,
		Locations: []model.WorldLocation{
			{
				ID:          "loc_start",
				Name:        locName,
				Description: char.Scenario,
				Connected:   []string{"周边探索区域", "避难所大厅"},
				NPCs:        []string{char.Name},
			},
			{
				ID:          "loc_surround",
				Name:        "周边探索区域",
				Description: "静谧而充满未知的外部区域，隐藏着可供搜寻的物资与遗迹。",
				Connected:   []string{locName},
				NPCs:        []string{},
			},
		},
		NPCs: []model.WorldNPC{
			{
				ID:          "npc_" + char.ID,
				Name:        char.Name,
				Avatar:      avatarURL,
				Title:       "核心住民",
				Personality: char.Personality,
				Location:    locName,
				Description: char.Description,
				Metrics:     char.Metrics,
			},
		},
		CharacterIDs: []string{char.ID},
		Characters:   []*model.Character{char},
		Player: model.PlayerState{
			Name:      "你 (旅行者)",
			Title:     "流浪冒险者",
			HP:        100,
			MaxHP:     100,
			Gold:      50,
			BankGold:  100,
			Inventory: []string{"便携背包", "旅行干粮", "防身短刃"},
			InventoryItems: []model.InventoryItem{
				{ID: "inv_init_1", Name: "防身短刃", Count: 1, Type: "weapon", Price: 25, Description: "一把随身携带的锋利短刃", Effect: "equip:attack_3"},
				{ID: "inv_init_2", Name: "旅行干粮", Count: 2, Type: "consumable", Price: 8, Description: "耐储存的行军麦饼", Effect: "heal:15"},
			},
			Quests: []string{fmt.Sprintf("与【%s】建立联系并探索世界", char.Name)},
			Status: "健康",
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.store.SaveWorld(newWorld); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	firstMes := char.FirstMes
	if firstMes == "" {
		firstMes = fmt.Sprintf("*伴随着脚步声，你踏入了这片属于【%s】的世界。*\n\n前方空气微凝，视线交汇之处，宿命的轮盘已然悄然开转。", char.Name)
	}

	initMsg := &model.WorldMessage{
		ID:            uuid.New().String(),
		WorldID:       newWorld.ID,
		Role:          "dm",
		SpeakerName:   "世界意志 (DM)",
		SpeakerAvatar: avatarURL,
		Location:      locName,
		Content:       firstMes,
		Choices: []string{
			fmt.Sprintf("主动上前，向【%s】打招呼表明来意", char.Name),
			"保持谨慎距离，先观察周围环境与安全退路",
			"检查自己随身携带的装备物品",
		},
		CreatedAt: time.Now(),
	}
	_ = h.store.SaveWorldMessage(initMsg)

	c.JSON(http.StatusOK, newWorld)
}

var filenameRegex = regexp.MustCompile(`[\\/:*?"<>|\r\n\t]`)

const maxCharacterPayloadBytes = 4 << 20
const maxUploadBytes = 10 << 20 // 10 MB limit for file uploads

// imageMagicValidators maps file extensions to their expected magic bytes.
var imageMagicValidators = map[string][]byte{
	".png":  {0x89, 0x50, 0x4E, 0x47},
	".jpg":  {0xFF, 0xD8, 0xFF},
	".jpeg": {0xFF, 0xD8, 0xFF},
	".webp": {0x52, 0x49, 0x46, 0x46}, // RIFF header
}

// validateImageBytes checks that the file content actually matches the
// claimed extension. Returns false if the content doesn't look like
// the claimed image type.
func validateImageBytes(data []byte, ext string) bool {
	magic, ok := imageMagicValidators[ext]
	if !ok {
		return true // non-image files are not validated here
	}
	if len(data) < len(magic) {
		return false
	}
	for i, b := range magic {
		if data[i] != b {
			return false
		}
	}
	return true
}

// loginRateLimiter tracks failed login attempts per client IP.
type loginRateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func newLoginRateLimiter() *loginRateLimiter {
	return &loginRateLimiter{attempts: make(map[string][]time.Time)}
}

// allow records an attempt and reports whether the IP is still allowed.
// After 5 failures within 15 minutes, the IP is blocked for 15 minutes.
func (l *loginRateLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-15 * time.Minute)
	// prune old entries
	attempts := l.attempts[ip]
	kept := attempts[:0]
	for _, t := range attempts {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 5 {
		l.attempts[ip] = kept
		return false
	}
	l.attempts[ip] = append(kept, now)
	return true
}

func sanitizeFilename(name string) string {
	cleaned := filenameRegex.ReplaceAllString(name, "_")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "file"
	}
	return cleaned
}

// ExportWorldPackage handles exporting a World into standard QWP-1.0 JSON or PNG
func (h *Handler) ExportWorldPackage(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil || world == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "world not found"})
		return
	}

	format := strings.ToLower(c.DefaultQuery("format", "json"))
	safeTitle := sanitizeFilename(world.Title)

	jsonData, err := cardparser.ExportWorldPackageJSON(world)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出世界失败"})
		return
	}

	if format == "png" {
		var coverBytes []byte
		if strings.HasPrefix(world.CoverImage, "/uploads/") {
			localPath := filepath.Join(h.uploadDir, strings.TrimPrefix(world.CoverImage, "/uploads/"))
			coverBytes, _ = os.ReadFile(localPath)
		}
		if len(coverBytes) > 8 {
			pngData, err := cardparser.EmbedMetadataIntoPNG(coverBytes, "qingzhou_world", jsonData)
			if err == nil {
				c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.world.png\"", safeTitle))
				c.Data(http.StatusOK, "image/png", pngData)
				return
			}
		}
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.world.json\"", safeTitle))
	c.Data(http.StatusOK, "application/json; charset=utf-8", jsonData)
}

// ExportCharacterCard handles exporting a single Character into standard TavernCard V2 JSON or PNG
func (h *Handler) ExportCharacterCard(c *gin.Context) {
	charID := c.Param("id")
	char, err := h.store.GetCharacter(charID)
	if err != nil || char == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not found"})
		return
	}

	format := strings.ToLower(c.DefaultQuery("format", "json"))
	safeName := sanitizeFilename(char.Name)

	jsonData, err := cardparser.ExportCharacterTavernV2JSON(char)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出角色失败"})
		return
	}

	if format == "png" {
		var avatarBytes []byte
		if strings.HasPrefix(char.Avatar, "/uploads/") {
			localPath := filepath.Join(h.uploadDir, strings.TrimPrefix(char.Avatar, "/uploads/"))
			avatarBytes, _ = os.ReadFile(localPath)
		}
		if len(avatarBytes) > 8 {
			pngData, err := cardparser.EmbedMetadataIntoPNG(avatarBytes, "chara", jsonData)
			if err == nil {
				c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.png\"", safeName))
				c.Data(http.StatusOK, "image/png", pngData)
				return
			}
		}
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.character.json\"", safeName))
	c.Data(http.StatusOK, "application/json; charset=utf-8", jsonData)
}

func (h *Handler) DeleteWorld(c *gin.Context) {
	id := c.Param("id")
	if err := h.store.DeleteWorld(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) ListWorldMessages(c *gin.Context) {
	worldID := c.Param("id")
	messages, err := h.store.ListWorldMessages(worldID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, messages)
}

func (h *Handler) executeWorldTool(worldID string, execute func(*model.World) (*service.ToolResult, error)) (*model.World, *service.ToolResult, error) {
	var result *service.ToolResult
	world, err := h.store.UpdateWorld(worldID, func(world *model.World) (bool, error) {
		var err error
		result, err = execute(world)
		if err != nil {
			return false, err
		}
		return result != nil && result.Success, nil
	})
	return world, result, err
}

// ================= Deterministic Tool Handlers =================

func (h *Handler) UseInventoryItem(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		ItemName string `json:"item_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.ItemName) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Item name is required"})
		return
	}

	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteUseItem(latest, req.ItemName)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) DropInventoryItem(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		ItemName string `json:"item_name"`
		Count    int    `json:"count"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.ItemName) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Item name is required"})
		return
	}
	if req.Count <= 0 {
		req.Count = 1
	}

	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteDropItem(latest, req.ItemName, req.Count)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) BuyShopItem(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		ItemID   string `json:"item_id"`
		ItemName string `json:"item_name"`
		Count    int    `json:"count"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	target := req.ItemID
	if target == "" {
		target = req.ItemName
	}
	if strings.TrimSpace(target) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Item identifier is required"})
		return
	}
	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteBuyItem(latest, target, req.Count)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) SellShopItem(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		ItemName string `json:"item_name"`
		Count    int    `json:"count"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.ItemName) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Item name is required"})
		return
	}
	if req.Count <= 0 {
		req.Count = 1
	}

	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteSellItem(latest, req.ItemName, req.Count)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) BankDeposit(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		Amount int `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid deposit amount is required"})
		return
	}

	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteBankDeposit(latest, req.Amount)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) BankWithdraw(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	var req struct {
		Amount int `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid withdraw amount is required"})
		return
	}

	world, result, err := h.executeWorldTool(worldID, func(latest *model.World) (*service.ToolResult, error) {
		return h.toolEngine.ExecuteBankWithdraw(latest, req.Amount)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}

	if result.Success {
		sysMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "系统提示",
			SpeakerAvatar: world.CoverImage,
			Content:       result.Message,
			Location:      world.CurrentLocation,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(sysMsg)
		c.JSON(http.StatusOK, gin.H{
			"success":        true,
			"message":        result.Message,
			"world":          world,
			"system_message": sysMsg,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": result.Message,
		"world":   world,
	})
}

func (h *Handler) ExecuteWorldAction(c *gin.Context) {
	worldID := c.Param("id")

	var req model.WorldActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}

	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	h.streamAction(c, world, req.Action, req.TargetNPC, req.MoveTo, req.Mode, false)
}

func (h *Handler) RegenerateWorldAction(c *gin.Context) {
	worldID := c.Param("id")
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "World not found"})
		return
	}

	latest, err := h.store.GetLatestWorldMessage(worldID, "")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "暂无可重新推演的历史记录"})
		return
	}
	if latest.Role == "dm" {
		_ = h.store.DeleteWorldMessage(latest.ID)
	}
	lastUserMsg, err := h.store.GetLatestWorldMessage(worldID, "user")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到需要重新推演的玩家行动"})
		return
	}

	mode := "player"
	if strings.Contains(lastUserMsg.SpeakerName, "导演") || strings.HasPrefix(lastUserMsg.Content, "🎬") || strings.HasPrefix(lastUserMsg.Content, "【导演") {
		mode = "director"
	}

	h.streamAction(c, world, lastUserMsg.Content, "", "", mode, true)
}

func (h *Handler) compactPersonalMemory(settings *model.Settings, modelName string, memory service.PersonalMemory) (service.PersonalMemory, bool) {
	plan, ok := service.PlanMemoryCompaction(memory)
	if !ok {
		return memory, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	summary, err := h.llm.SummarizeMemory(ctx, settings, modelName, plan.PreviousSummary, plan.ArchiveNotes)
	if err != nil {
		return memory, false
	}
	return plan.Apply(memory, summary)
}

func equalNotes(a, b []string) bool {
	return reflect.DeepEqual(a, b)
}

func (h *Handler) compactWorldMemories(worldID, modelName string, settings *model.Settings) {
	world, err := h.store.GetWorld(worldID)
	if err != nil {
		return
	}

	for _, character := range world.Characters {
		if character == nil {
			continue
		}
		original := service.PersonalMemory{Summary: character.MemorySummary, Notes: append([]string(nil), character.MemoryNotes...), Archive: append([]string(nil), character.MemoryArchive...)}
		compacted, changed := h.compactPersonalMemory(settings, modelName, original)
		if !changed {
			continue
		}
		saved, err := h.store.UpdateCharacterMemory(character.ID, original.Summary, original.Notes, compacted.Summary, compacted.Notes, compacted.Archive)
		if err != nil || !saved {
			continue
		}

		_, _ = h.store.UpdateWorld(worldID, func(latest *model.World) (bool, error) {
			for i := range latest.NPCs {
				npc := &latest.NPCs[i]
				if npc.ID != "npc_"+character.ID && npc.Name != character.Name {
					continue
				}
				if npc.MemorySummary != original.Summary || !equalNotes(npc.MemoryNotes, original.Notes) || !equalNotes(npc.MemoryArchive, original.Archive) {
					return false, nil
				}
				npc.MemorySummary = compacted.Summary
				npc.MemoryNotes = append([]string(nil), compacted.Notes...)
				npc.MemoryArchive = append([]string(nil), compacted.Archive...)
				return true, nil
			}
			return false, nil
		})
	}

	world, err = h.store.GetWorld(worldID)
	if err != nil {
		return
	}
	for _, npc := range world.NPCs {
		bound := false
		for _, character := range world.Characters {
			if character != nil && (npc.ID == "npc_"+character.ID || npc.Name == character.Name) {
				bound = true
				break
			}
		}
		if bound {
			continue
		}
		original := service.PersonalMemory{Summary: npc.MemorySummary, Notes: append([]string(nil), npc.MemoryNotes...), Archive: append([]string(nil), npc.MemoryArchive...)}
		compacted, changed := h.compactPersonalMemory(settings, modelName, original)
		if !changed {
			continue
		}
		_, _ = h.store.UpdateWorld(worldID, func(latest *model.World) (bool, error) {
			for i := range latest.NPCs {
				current := &latest.NPCs[i]
				if current.ID != npc.ID {
					continue
				}
				if current.MemorySummary != original.Summary || !equalNotes(current.MemoryNotes, original.Notes) || !equalNotes(current.MemoryArchive, original.Archive) {
					return false, nil
				}
				current.MemorySummary = compacted.Summary
				current.MemoryNotes = append([]string(nil), compacted.Notes...)
				current.MemoryArchive = append([]string(nil), compacted.Archive...)
				return true, nil
			}
			return false, nil
		})
	}
}

func preservePlayerChanges(snapshot, latest *model.World, update *service.StateUpdate) *service.StateUpdate {
	merged := *update
	if latest.Player.Gold != snapshot.Player.Gold {
		merged.GoldDelta = 0
	}
	if latest.Player.HP != snapshot.Player.HP {
		merged.HPDelta = 0
	}
	if !reflect.DeepEqual(latest.Player.Inventory, snapshot.Player.Inventory) || !reflect.DeepEqual(latest.Player.InventoryItems, snapshot.Player.InventoryItems) {
		merged.ItemAdd = ""
		merged.ItemRemove = ""
	}
	if latest.CurrentLocation != snapshot.CurrentLocation {
		merged.Location = ""
	}
	return &merged
}

func (h *Handler) streamAction(c *gin.Context, world *model.World, rawAction, targetNPC, moveTo, mode string, isRegenerate bool) {
	worldID := world.ID
	settings, _ := h.store.GetSettings()

	actionText := strings.TrimSpace(rawAction)
	if actionText == "" && moveTo != "" {
		actionText = fmt.Sprintf("动身前往【%s】", moveTo)
	}

	isDirector := mode == "director" || strings.HasPrefix(actionText, "🎬") || strings.HasPrefix(actionText, "【导演") || strings.HasPrefix(actionText, "[导演]")

	// 1. Resolve Target NPC from @Name if present in user action
	if targetNPC == "" {
		reAt := regexp.MustCompile(`@([^\s，,：:!！?？]+)`)
		if m := reAt.FindStringSubmatch(actionText); len(m) > 1 {
			targetNPC = strings.TrimSpace(m[1])
		}
	}

	// 2. Resolve Movement Intent deterministically from natural action text or explicit moveTo (only in player mode)
	var hasTool bool
	var toolRes *service.ToolResult
	var npcMoveReceipt string
	if !isDirector {
		var updateErr error
		world, updateErr = h.store.UpdateWorld(worldID, func(latest *model.World) (bool, error) {
			changed := false
			destLoc, isMove := h.toolEngine.ResolveMovementIntent(latest, actionText, moveTo)
			if isMove && destLoc != "" {
				moveTo = destLoc
				latest.CurrentLocation = destLoc
				changed = true
				for _, characterID := range service.MoveFollowersTo(latest, destLoc) {
					for _, character := range latest.Characters {
						if character != nil && character.ID == characterID {
							_ = h.store.SaveCharacter(character)
							break
						}
					}
				}
			}

			// Deterministic NPC move commands ("让冴子去车库", "叫冴子过来", "跟着我").
			if intent, ok := h.toolEngine.ResolveNPCMoveIntent(latest, actionText, targetNPC, destLoc); ok {
				for _, characterID := range service.ApplyNPCMoveIntent(latest, intent) {
					for _, character := range latest.Characters {
						if character != nil && character.ID == characterID {
							_ = h.store.SaveCharacter(character)
							break
						}
					}
				}
				npcMoveReceipt = intent.Receipt
				changed = true
			}

			// Deterministic Tool Intent Pre-execution (Anti-Hallucination)
			h.toolEngine.EnsureStructuredInventory(latest)
			var executed bool
			toolRes, executed = h.toolEngine.ParseAndExecuteNaturalIntent(latest, actionText)
			hasTool = executed
			return changed || executed, nil
		})
		if updateErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": updateErr.Error()})
			return
		}
	}

	// Resolve the scene location for narrative context & message recording
	sceneLoc := world.CurrentLocation
	if moveTo != "" {
		sceneLoc = moveTo
	} else if isDirector {
		resolved := service.ResolveDirectorSceneLocation(world, actionText, targetNPC, moveTo)
		if resolved != "" {
			sceneLoc = resolved
		}
	}

	// Save user message only if this is a fresh new action (not regenerate)
	if !isRegenerate {
		speakerName := world.Player.Name
		if isDirector {
			speakerName = "🎬 导演分镜"
		}
		userMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       worldID,
			Role:          "user",
			SpeakerName:   speakerName,
			SpeakerAvatar: "",
			Content:       actionText,
			Location:      sceneLoc,
			Choices:       nil,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(userMsg)
	}

	// Inject deterministic execution receipt into prompt if a tool was executed
	promptAction := actionText
	if !isDirector && hasTool && toolRes != nil {
		promptAction = fmt.Sprintf("%s\n\n%s", actionText, toolRes.Message)
	}
	if npcMoveReceipt != "" {
		promptAction = fmt.Sprintf("%s\n\n%s\n（位置变动已由系统生效，叙事必须与之一致，不要重复移动或忽略。）", promptAction, npcMoveReceipt)
	}

	history, _ := h.store.ListRecentWorldMessages(worldID, 20)
	// Long-history memory consolidation: summarize world history that slid out
	// of the 20-message window into the world's long-term digest.
	if service.ShouldConsolidate(len(history), 20) {
		dropped := len(history) - 20
		start := dropped - service.MemoryChunkStep
		if start < 0 {
			start = 0
		}
		chunk := make([]service.LLMMessage, 0, dropped-start)
		for _, m := range history[start:dropped] {
			chunk = append(chunk, service.LLMMessage{Role: m.Role, Content: m.Content})
		}
		if digest, err := service.ConsolidateHistoryDigest(c.Request.Context(), h.llm, settings, chunk, world.HistoryDigest, service.MemoryDigestChars); err == nil {
			_, _ = h.store.UpdateWorld(worldID, func(w *model.World) (bool, error) {
				w.HistoryDigest = digest
				return true, nil
			})
			world.HistoryDigest = digest
		}
	}
	assembled := h.worldAssembler.AssembleWorldPrompt(world, history, promptAction, targetNPC, moveTo, mode)

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	c.Writer.Flush()

	eventChan := make(chan service.WorldStreamEvent, 100)
	ctx := c.Request.Context()

	go h.llm.StreamWorldResponse(ctx, settings, world, assembled, promptAction, targetNPC, moveTo, eventChan)

	var fullContent strings.Builder
	var finalChoices []string
	var finalStateUp *service.StateUpdate
	var streamError string

	for ev := range eventChan {
		switch ev.Type {
		case "delta":
			fullContent.WriteString(ev.Content)
			data, _ := json.Marshal(gin.H{"delta": ev.Content})
			fmt.Fprintf(c.Writer, "event: delta\ndata: %s\n\n", data)
			c.Writer.Flush()
		case "error":
			streamError = ev.Error
			data, _ := json.Marshal(gin.H{"error": ev.Error})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", data)
			c.Writer.Flush()
		case "done":
			fullContent.Reset()
			fullContent.WriteString(ev.Content)
			finalChoices = ev.Choices
			finalStateUp = ev.StateUpdate
		}
	}

	cleanContent := strings.TrimSpace(fullContent.String())
	if cleanContent == "" {
		if streamError == "" {
			streamError = "大模型推演未能生成有效内容，请点击重新生成重试"
			data, _ := json.Marshal(gin.H{"error": streamError})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", data)
			c.Writer.Flush()
		}
		// DO NOT save empty message to DB, and DO NOT send event: done!
		return
	}

	if finalStateUp != nil {
		snapshot := world
		var updateErr error
		world, updateErr = h.store.UpdateWorld(worldID, func(latest *model.World) (bool, error) {
			finalStateUp = preservePlayerChanges(snapshot, latest, finalStateUp)
			world = latest
			if finalStateUp.Location != "" {
				for _, loc := range world.Locations {
					if loc.Name == finalStateUp.Location || strings.Contains(loc.Name, finalStateUp.Location) || strings.Contains(finalStateUp.Location, loc.Name) {
						world.CurrentLocation = loc.Name
						break
					}
				}
			}
			// If a deterministic tool was executed, don't let LLM double apply gold delta
			if !hasTool && finalStateUp.GoldDelta != 0 {
				world.Player.Gold += finalStateUp.GoldDelta
				if world.Player.Gold < 0 {
					world.Player.Gold = 0
				}
			}
			if finalStateUp.HPDelta != 0 {
				world.Player.HP += finalStateUp.HPDelta
				if world.Player.HP > world.Player.MaxHP {
					world.Player.HP = world.Player.MaxHP
				}
			}
			if !hasTool && finalStateUp.ItemAdd != "" {
				world.Player.Inventory = append(world.Player.Inventory, finalStateUp.ItemAdd)
			}
			if !hasTool && finalStateUp.ItemRemove != "" {
				var newInv []string
				for _, it := range world.Player.Inventory {
					if it != finalStateUp.ItemRemove {
						newInv = append(newInv, it)
					}
				}
				world.Player.Inventory = newInv
			}

			if finalStateUp.NPCDelta != nil {
				targetName := strings.TrimSpace(finalStateUp.NPCDelta.NPCName)
				if targetName == "" {
					targetName = strings.TrimSpace(targetNPC)
				}
				if targetName == "" {
					// Fall back to characters present in current location
					for _, ch := range world.Characters {
						if ch.Location == world.CurrentLocation || ch.Location == "" {
							targetName = ch.Name
							break
						}
					}
					if targetName == "" {
						for _, npc := range world.NPCs {
							if npc.Location == world.CurrentLocation || npc.Location == "" {
								targetName = npc.Name
								break
							}
						}
					}
				}
				finalStateUp.NPCDelta.NPCName = targetName
				clamp := func(val, min, max int) int {
					if val < min {
						return min
					}
					if val > max {
						return max
					}
					return val
				}

				// 1. Delta damping: limit single-turn delta to [-8, +8] to eliminate wild roller-coaster swings
				dampDelta := func(delta int) int {
					if delta > 8 {
						return 8
					}
					if delta < -8 {
						return -8
					}
					return delta
				}

				// 2. Hostile action detector: only legitimate betrayal/violence/insult can drop trust/affection when high
				isHostileAction := func(act string) bool {
					lower := strings.ToLower(act)
					hostileKeywords := []string{
						"杀", "打", "刺", "砍", "偷", "抢", "骗", "背叛", "毒", "辱", "骂",
						"撕", "滚", "绑", "威胁", "勒索", "出卖", "诬陷", "嘲讽", "侮辱",
					}
					for _, kw := range hostileKeywords {
						if strings.Contains(lower, kw) {
							return true
						}
					}
					return false
				}

				hostile := isHostileAction(actionText)

				trustDelta := dampDelta(finalStateUp.NPCDelta.TrustDelta)
				affecDelta := dampDelta(finalStateUp.NPCDelta.AffectionDelta)
				fearDelta := dampDelta(finalStateUp.NPCDelta.FearDelta)
				obedDelta := dampDelta(finalStateUp.NPCDelta.ObedienceDelta)

				applyMetrics := func(m *model.CharacterMetrics) {
					if m == nil {
						return
					}
					if m.MaxHP <= 0 {
						m.MaxHP = 100
					}

					curTrustDelta := trustDelta
					curAffecDelta := affecDelta
					curObedDelta := obedDelta

					// 3. High Trust Shield: when Trust >= 70, peaceful interactions NEVER decay trust
					if m.Trust >= 70 && curTrustDelta < 0 && !hostile {
						curTrustDelta = 0
					}
					// 4. High Affection Shield: when Affection >= 70, peaceful interactions NEVER decay affection
					if m.Affection >= 70 && curAffecDelta < 0 && !hostile {
						curAffecDelta = 0
					}
					// 5. High Obedience Shield: when Obedience >= 70, peaceful interactions preserve obedience
					if m.Obedience >= 70 && curObedDelta < 0 && !hostile {
						curObedDelta = 0
					}

					m.Affection = clamp(m.Affection+curAffecDelta, 0, 100)
					m.Fear = clamp(m.Fear+fearDelta, 0, 100)
					m.Obedience = clamp(m.Obedience+curObedDelta, 0, 100)
					m.Trust = clamp(m.Trust+curTrustDelta, 0, 100)

					if finalStateUp.NPCDelta.HPDelta != 0 {
						m.HP = clamp(m.HP+finalStateUp.NPCDelta.HPDelta, 0, m.MaxHP)
					}
					if strings.TrimSpace(finalStateUp.NPCDelta.Mood) != "" {
						m.Mood = strings.TrimSpace(finalStateUp.NPCDelta.Mood)
					}
				}

				// Apply to world.NPCs
				for i := range world.NPCs {
					if world.NPCs[i].Name == targetName || strings.Contains(world.NPCs[i].Name, targetName) || strings.Contains(targetName, world.NPCs[i].Name) {
						if world.NPCs[i].Metrics == nil {
							def := model.DefaultCharacterMetrics()
							world.NPCs[i].Metrics = &def
						}
						applyMetrics(world.NPCs[i].Metrics)
					}
				}

				// Apply to world.Characters
				for _, ch := range world.Characters {
					if ch.Name == targetName || strings.Contains(ch.Name, targetName) || strings.Contains(targetName, ch.Name) {
						if ch.Metrics == nil {
							def := model.DefaultCharacterMetrics()
							ch.Metrics = &def
						}
						applyMetrics(ch.Metrics)
						_ = h.store.SaveCharacter(ch)
					}
				}
			}

			// Handle NPC Personal Memory Notes (专属记忆与信息差沉淀)
			var npcMemories []service.NPCMemoryUpdate
			if finalStateUp.NPCMemory != nil {
				npcMemories = append(npcMemories, *finalStateUp.NPCMemory)
			}
			if len(finalStateUp.NPCMemories) > 0 {
				npcMemories = append(npcMemories, finalStateUp.NPCMemories...)
			}
			for _, mem := range npcMemories {
				targetName := strings.TrimSpace(mem.NPCName)
				note := strings.TrimSpace(mem.Memory)
				if targetName == "" || note == "" {
					continue
				}

				// Apply to world.NPCs
				for i := range world.NPCs {
					if world.NPCs[i].Name == targetName || strings.Contains(world.NPCs[i].Name, targetName) || strings.Contains(targetName, world.NPCs[i].Name) {
						exists := false
						for _, existing := range world.NPCs[i].MemoryNotes {
							if existing == note {
								exists = true
								break
							}
						}
						if !exists {
							world.NPCs[i].MemoryNotes = append(world.NPCs[i].MemoryNotes, note)
						}
					}
				}

				// Apply to world.Characters & persist
				for _, ch := range world.Characters {
					if ch.Name == targetName || strings.Contains(ch.Name, targetName) || strings.Contains(targetName, ch.Name) {
						exists := false
						for _, existing := range ch.MemoryNotes {
							if existing == note {
								exists = true
								break
							}
						}
						if !exists {
							ch.MemoryNotes = append(ch.MemoryNotes, note)
						}
						_ = h.store.SaveCharacter(ch)
					}
				}
			}

			// Handle Location Memories / Persistent Notes
			if strings.TrimSpace(finalStateUp.LocationNote) != "" {
				note := strings.TrimSpace(finalStateUp.LocationNote)
				for i := range world.Locations {
					if world.Locations[i].Name == sceneLoc {
						exists := false
						for _, existing := range world.Locations[i].MemoryNotes {
							if existing == note {
								exists = true
								break
							}
						}
						if !exists {
							world.Locations[i].MemoryNotes = append(world.Locations[i].MemoryNotes, note)
						}
						break
					}
				}
			}

			// Handle Dynamic NPC Relocations & Companion Following
			if len(finalStateUp.NPCMoves) > 0 {
				for _, move := range finalStateUp.NPCMoves {
					npcName := strings.TrimSpace(move.NPCName)
					if npcName == "" {
						continue
					}
					destLoc := strings.TrimSpace(move.NewLocation)
					if destLoc == "跟随玩家" || destLoc == "follow_player" || destLoc == "" {
						destLoc = world.CurrentLocation
					}

					// Explicit reassignment ends any persistent follow state.
					endsFollow := destLoc != world.CurrentLocation

					// Update in world.NPCs
					for i := range world.NPCs {
						if world.NPCs[i].Name == npcName || strings.Contains(world.NPCs[i].Name, npcName) || strings.Contains(npcName, world.NPCs[i].Name) {
							world.NPCs[i].Location = destLoc
							if endsFollow {
								world.NPCs[i].FollowingPlayer = false
							}
						}
					}

					// Update in world.Characters & persist
					for _, ch := range world.Characters {
						if ch.Name == npcName || strings.Contains(ch.Name, npcName) || strings.Contains(npcName, ch.Name) {
							ch.Location = destLoc
							if endsFollow {
								ch.FollowingPlayer = false
							}
							_ = h.store.SaveCharacter(ch)
						}
					}
				}
			}

			if len(finalStateUp.NPCAdds) > 0 {
				service.AppendNewNPCs(world, finalStateUp.NPCAdds, sceneLoc)
			}

			if len(finalStateUp.AppearanceUpdates) > 0 {
				for _, characterID := range service.ApplyAppearanceUpdates(world, finalStateUp.AppearanceUpdates) {
					for _, character := range world.Characters {
						if character != nil && character.ID == characterID {
							_ = h.store.SaveCharacter(character)
							break
						}
					}
				}
			}

			h.toolEngine.EnsureStructuredInventory(world)
			return true, nil
		})
		if updateErr != nil {
			data, _ := json.Marshal(gin.H{"error": updateErr.Error()})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", data)
			c.Writer.Flush()
			return
		}
	} else {
		if latest, err := h.store.GetWorld(worldID); err == nil {
			world = latest
		}
	}
	h.compactWorldMemories(worldID, world.Model, settings)
	if latest, err := h.store.GetWorld(worldID); err == nil {
		world = latest
	}

	dmMsg := &model.WorldMessage{
		ID:            uuid.New().String(),
		WorldID:       worldID,
		Role:          "dm",
		SpeakerName:   "世界意志 (DM)",
		SpeakerAvatar: world.CoverImage,
		Content:       fullContent.String(),
		Location:      sceneLoc,
		Choices:       finalChoices,
		CreatedAt:     time.Now(),
	}
	_ = h.store.SaveWorldMessage(dmMsg)

	var npcDeltaObj interface{} = nil
	if finalStateUp != nil && finalStateUp.NPCDelta != nil {
		npcDeltaObj = finalStateUp.NPCDelta
	}

	doneData, _ := json.Marshal(gin.H{
		"message":   dmMsg,
		"world":     world,
		"npc_delta": npcDeltaObj,
	})
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", doneData)
	c.Writer.Flush()
}

func (h *Handler) ResetWorld(c *gin.Context) {
	worldID := c.Param("id")
	_ = h.store.ClearWorldMessages(worldID)

	world, err := h.store.UpdateWorld(worldID, func(world *model.World) (bool, error) {
		if len(world.Locations) > 0 {
			world.CurrentLocation = world.Locations[0].Name
		}
		world.Player.HP = world.Player.MaxHP
		return true, nil
	})
	if err == nil {
		openingText := fmt.Sprintf("*时间回溯，宿命重置。你重新回到了【%s】。*\n\n世界等待着你崭新的抉择。", world.CurrentLocation)
		initChoices := service.GenerateDynamicFallbackChoices(world, "")

		initMsg := &model.WorldMessage{
			ID:            uuid.New().String(),
			WorldID:       world.ID,
			Role:          "dm",
			SpeakerName:   "世界意志 (DM)",
			SpeakerAvatar: world.CoverImage,
			Location:      world.CurrentLocation,
			Content:       openingText,
			Choices:       initChoices,
			CreatedAt:     time.Now(),
		}
		_ = h.store.SaveWorldMessage(initMsg)
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// ================= Global Settings Handlers =================

func (h *Handler) GetSettings(c *gin.Context) {
	st, err := h.store.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, publicSettings(st))
}

// publicSettings strips secrets and masks the API key for client responses.
func publicSettings(st *model.Settings) gin.H {
	return gin.H{
		"provider":       st.Provider,
		"base_url":       st.BaseURL,
		"api_key":        auth.MaskAPIKey(st.APIKey),
		"model":          st.Model,
		"user_persona":   st.UserPersona,
		"user_desc":      st.UserDesc,
		"temperature":    st.Temperature,
		"top_p":          st.TopP,
		"max_tokens":     st.MaxTokens,
		"context_limit":  st.ContextLimit,
		"mock_mode":      st.MockMode,
	}
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	st, err := h.store.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	var patch model.Settings
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}

	// Password changes go through the dedicated endpoint (POST /auth/password),
	// which re-hashes and keeps the same signing secret.
	if patch.APIKey != "" && !auth.IsMaskedAPIKey(patch.APIKey) {
		st.APIKey = patch.APIKey
	}
	if patch.Provider != "" {
		st.Provider = patch.Provider
	}
	if patch.BaseURL != "" {
		st.BaseURL = patch.BaseURL
	}
	if patch.Model != "" {
		st.Model = patch.Model
	}
	st.UserPersona = patch.UserPersona
	st.UserDesc = patch.UserDesc
	if patch.Temperature != 0 {
		st.Temperature = patch.Temperature
	}
	if patch.TopP != 0 {
		st.TopP = patch.TopP
	}
	if patch.MaxTokens != 0 {
		st.MaxTokens = patch.MaxTokens
	}
	if patch.ContextLimit != 0 {
		st.ContextLimit = patch.ContextLimit
	}
	st.MockMode = patch.MockMode

	if err := h.store.SaveSettings(st); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, publicSettings(st))
}

// SetupPassword configures the initial password; only available before any
// password exists (the forced-configuration bootstrap flow).
func (h *Handler) SetupPassword(c *gin.Context) {
	clientIP := c.ClientIP()
	if !h.loginLimiter.allow(clientIP) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "尝试过于频繁，请稍后再试", "code": "rate_limited"})
		return
	}

	st, err := h.store.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	if st.AuthPasswordHash != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "密码已配置，请直接登录"})
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}
	if len([]rune(req.Password)) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码至少 8 个字符"})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	st.AuthPasswordHash = hash
	if st.AuthSecret == "" {
		if secret, err := auth.NewSecret(); err == nil {
			st.AuthSecret = secret
		}
	}
	if err := h.store.SaveSettings(st); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	token, err := auth.IssueToken(st.AuthSecret, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "token": token})
}

// Login verifies the password and issues a session token.
func (h *Handler) Login(c *gin.Context) {
	clientIP := c.ClientIP()
	if !h.loginLimiter.allow(clientIP) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "尝试过于频繁，请稍后再试", "code": "rate_limited"})
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}

	st, err := h.store.GetSettings()
	if err != nil || st.AuthPasswordHash == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "平台尚未设置访问密码，请先设置初始密码", "code": "auth_not_configured"})
		return
	}
	if !auth.VerifyPassword(req.Password, st.AuthPasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "密码错误", "code": "auth_invalid"})
		return
	}
	token, err := auth.IssueToken(st.AuthSecret, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "令牌签发失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "token": token})
}

// Logout is a client-side token clear; kept as an endpoint for symmetry.
func (h *Handler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ChangePassword changes the access password for an authenticated session.
func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		Old string `json:"old"`
		New string `json:"new"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求处理失败"})
		return
	}
	if len([]rune(req.New)) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码至少 8 个字符"})
		return
	}

	st, err := h.store.GetSettings()
	if err != nil || st.AuthPasswordHash == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "平台尚未设置访问密码", "code": "auth_not_configured"})
		return
	}
	if !auth.VerifyPassword(req.Old, st.AuthPasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "旧密码错误", "code": "auth_invalid"})
		return
	}

	hash, err := auth.HashPassword(req.New)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	st.AuthPasswordHash = hash
	if err := h.store.SaveSettings(st); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// authMiddleware gates the API group once a password is configured.
func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		st, err := h.store.GetSettings()
		if err != nil || st.AuthPasswordHash == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "平台尚未设置访问密码，请先设置初始密码",
				"code":  "auth_not_configured",
			})
			return
		}
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !auth.VerifyToken(st.AuthSecret, token, time.Now()) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "未登录或登录已过期，请重新登录",
				"code":  "auth_required",
			})
			return
		}
		c.Next()
	}
}

// FetchModelsRequest specifies optional overrides for testing/fetching models
type FetchModelsRequest struct {
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
}

func (h *Handler) FetchModels(c *gin.Context) {
	var req FetchModelsRequest
	_ = c.ShouldBindJSON(&req)

	settings, _ := h.store.GetSettings()
	baseURL := strings.TrimSpace(req.BaseURL)
	if baseURL == "" && settings != nil {
		baseURL = strings.TrimSpace(settings.BaseURL)
	}
	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" && settings != nil {
		apiKey = strings.TrimSpace(settings.APIKey)
	}

	if baseURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先配置 API Base URL"})
		return
	}

	models, err := h.llm.FetchAvailableModels(c.Request.Context(), baseURL, apiKey)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("获取模型失败: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"models": models})
}
