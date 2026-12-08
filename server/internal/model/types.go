package model

import (
	"time"
)

// Character represents an RP character / Single Character Scenario (TavernCard V2/V3 compatible)
type Character struct {
	ID                     string            `json:"id"`
	Name                   string            `json:"name"`
	ScenarioTitle          string            `json:"scenario_title"` // Character personal scenario title
	CoverImage             string            `json:"cover_image"`    // Cover banner
	Avatar                 string            `json:"avatar"`
	Description            string            `json:"description"`
	Personality            string            `json:"personality"`
	Scenario               string            `json:"scenario"`
	FirstMes               string            `json:"first_mes"`
	MesExample             string            `json:"mes_example"`
	SystemPrompt           string            `json:"system_prompt"`
	PostHistoryInstruction string            `json:"post_history_instructions"`
	CreatorNotes           string            `json:"creator_notes"`
	Tags                   []string          `json:"tags"`
	AlternateGreetings     []string          `json:"alternate_greetings"`
	EmotionMap             map[string]string `json:"emotion_map"`                // emotion -> image/sprite url
	WorldID                string            `json:"world_id,omitempty"`         // bound world ID
	Location               string            `json:"location,omitempty"`         // resident location in the world
	Metrics                *CharacterMetrics `json:"metrics,omitempty"`          // psychological & relationship metrics
	CurrentLook            string            `json:"current_look,omitempty"`     // 当前外貌、着装与身体改造（会随剧情改变）
	FollowingPlayer        bool              `json:"following_player,omitempty"` // 是否奉命持续跟随玩家
	MemoryNotes            []string          `json:"memory_notes,omitempty"`     // 活动中的个人记忆
	MemorySummary          string            `json:"memory_summary,omitempty"`
	MemoryArchive          []string          `json:"memory_archive,omitempty"`
	CreatedAt              time.Time         `json:"created_at"`
	ChatID                 string            `json:"chat_id,omitempty"`
	MessageCount           int               `json:"message_count"`
}

// Chat represents a 1-on-1 conversation session with a character
type Chat struct {
	ID          string    `json:"id"`
	CharacterID string    `json:"character_id"`
	Title       string    `json:"title"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Message represents a single message in the 1-on-1 character chat
type Message struct {
	ID                string    `json:"id"`
	ChatID            string    `json:"chat_id"`
	Role              string    `json:"role"` // "user", "assistant", "system"
	Content           string    `json:"content"`
	Swipes            []string  `json:"swipes"` // alternative generation responses
	CurrentSwipeIndex int       `json:"current_swipe_index"`
	Emotion           string    `json:"emotion,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

// GenerateRequest payload for starting a 1-on-1 generation
type GenerateRequest struct {
	Message string `json:"message,omitempty"`
}

// --- Open World Structures ---

// InventoryItem represents a structured item in the player's backpack
type InventoryItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Type        string `json:"type"`  // "consumable", "weapon", "armor", "quest", "misc"
	Price       int    `json:"price"` // base gold value
	Description string `json:"description"`
	Effect      string `json:"effect"` // e.g. "heal:20", "buff:cold_resist", "equip:atk_5"
}

// ShopItem represents a commodity sold at a location or by a merchant
type ShopItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"` // -1 for unlimited
	Type        string `json:"type"`
	Description string `json:"description"`
	Effect      string `json:"effect"`
	Merchant    string `json:"merchant"` // e.g. "麦格老板"
}

// WorldLocation represents a specific place in the open world
type WorldLocation struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Connected   []string   `json:"connected"` // names of places player can travel to
	NPCs        []string   `json:"npcs"`      // names of NPCs in this area
	ShopItems   []ShopItem `json:"shop_items,omitempty"`
	HasBank     bool       `json:"has_bank,omitempty"`
	MemoryNotes []string   `json:"memory_notes,omitempty"` // 场景历史残留痕迹与发生过的关键事件
}

// NPCMove represents an NPC's movement or following player
type NPCMove struct {
	NPCName     string `json:"npc_name"`
	NewLocation string `json:"new_location"` // e.g. "酒馆地窖密道" 或 "跟随玩家"
}

// AppearanceUpdate records a character's new look, outfit or body modification.
type AppearanceUpdate struct {
	NPCName    string `json:"npc_name,omitempty"` // empty in single-character chat
	Appearance string `json:"appearance"`
}

// CharacterMetrics tracks quantitative psychological, relationship, and health metrics
type CharacterMetrics struct {
	HP        int    `json:"hp"`        // 当前生命值 (0-MaxHP, default 100)
	MaxHP     int    `json:"max_hp"`    // 最大生命值 (default 100)
	Affection int    `json:"affection"` // 好感度 / 亲密羁绊 (0-100, default 35)
	Fear      int    `json:"fear"`      // 恐惧度 / 威慑敬畏 (0-100, default 5)
	Obedience int    `json:"obedience"` // 服从度 / 顺从听令 (0-100, default 15)
	Trust     int    `json:"trust"`     // 信任度 / 心防开放 (0-100, default 30)
	Mood      string `json:"mood"`      // 心理状态/当前心境 (如 "平静", "警惕", "欣悦", "羞怯", "震慑", "崇敬")
}

func DefaultCharacterMetrics() CharacterMetrics {
	return CharacterMetrics{
		HP:        100,
		MaxHP:     100,
		Affection: 35,
		Fear:      5,
		Obedience: 15,
		Trust:     30,
		Mood:      "平静",
	}
}

// WorldNPC represents an inhabitant of the open world
type WorldNPC struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Avatar          string            `json:"avatar"`
	Title           string            `json:"title"`
	Personality     string            `json:"personality"`
	Location        string            `json:"location"`
	Description     string            `json:"description"`
	CurrentLook     string            `json:"current_look,omitempty"`
	FollowingPlayer bool              `json:"following_player,omitempty"`
	Metrics         *CharacterMetrics `json:"metrics,omitempty"`
	MemoryNotes     []string          `json:"memory_notes,omitempty"`
	MemorySummary   string            `json:"memory_summary,omitempty"`
	MemoryArchive   []string          `json:"memory_archive,omitempty"`
}

// PlayerState tracks player RPG attributes, inventory, and quests in Open World
type PlayerState struct {
	Name           string          `json:"name"`
	Title          string          `json:"title"`
	HP             int             `json:"hp"`
	MaxHP          int             `json:"max_hp"`
	Gold           int             `json:"gold"`      // 随身携带现金
	BankGold       int             `json:"bank_gold"` // 钱庄/银行安全储蓄
	Inventory      []string        `json:"inventory"` // legacy string list
	InventoryItems []InventoryItem `json:"inventory_items"`
	Quests         []string        `json:"quests"`
	Status         string          `json:"status"`
}

// World represents an Open World RPG Scenario
type World struct {
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	Model           string          `json:"model,omitempty"` // Per-story execution model override
	CoverImage      string          `json:"cover_image"`
	Description     string          `json:"description"`
	Worldview       string          `json:"worldview"`
	Tags            []string        `json:"tags"`
	CurrentLocation string          `json:"current_location"`
	Locations       []WorldLocation `json:"locations"`
	NPCs            []WorldNPC      `json:"npcs"`
	CharacterIDs    []string        `json:"character_ids"`
	Characters      []*Character    `json:"characters"`
	Player          PlayerState     `json:"player"`
	HistoryDigest   string          `json:"history_digest,omitempty"` // 世界模式：窗口滑出历史的剧情长期摘要
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	MessageCount    int             `json:"message_count"`
}

// WorldMessage represents a turn in the open world narrative
type WorldMessage struct {
	ID            string    `json:"id"`
	WorldID       string    `json:"world_id"`
	Role          string    `json:"role"` // "dm", "user"
	SpeakerName   string    `json:"speaker_name"`
	SpeakerAvatar string    `json:"speaker_avatar"`
	Content       string    `json:"content"`
	Location      string    `json:"location"`
	Choices       []string  `json:"choices"`
	CreatedAt     time.Time `json:"created_at"`
}

// WorldActionRequest represents user action in the open world
type WorldActionRequest struct {
	Action    string `json:"action"`
	TargetNPC string `json:"target_npc,omitempty"`
	MoveTo    string `json:"move_to,omitempty"`
	Mode      string `json:"mode,omitempty"`
}

// Settings represents system LLM & user persona configurations
type Settings struct {
	Provider     string  `json:"provider"`
	BaseURL      string  `json:"base_url"`
	APIKey       string  `json:"api_key"`
	Model        string  `json:"model"`
	UserPersona  string  `json:"user_persona"`
	UserDesc     string  `json:"user_desc"`
	Temperature  float64 `json:"temperature"`
	TopP         float64 `json:"top_p"`
	MaxTokens    int     `json:"max_tokens"`
	ContextLimit int     `json:"context_limit"`
	MockMode     bool    `json:"mock_mode"`
	AuthPasswordHash string `json:"auth_password_hash,omitempty"` // PBKDF2 哈希；空 = 未配置密码
	AuthSecret       string `json:"auth_secret,omitempty"`       // token 签名密钥（随机生成）
}

// TavernCardV2 representation for card import
type TavernCardV2 struct {
	Spec        string           `json:"spec"`
	SpecVersion string           `json:"spec_version"`
	Data        TavernCardV2Data `json:"data"`
}

type TavernCardV2Data struct {
	Name                   string                 `json:"name"`
	Description            string                 `json:"description"`
	Personality            string                 `json:"personality"`
	Scenario               string                 `json:"scenario"`
	FirstMes               string                 `json:"first_mes"`
	MesExample             string                 `json:"mes_example"`
	CreatorNotes           string                 `json:"creator_notes"`
	SystemPrompt           string                 `json:"system_prompt"`
	PostHistoryInstruction string                 `json:"post_history_instructions"`
	Tags                   []string               `json:"tags"`
	AlternateGreetings     []string               `json:"alternate_greetings"`
	Extensions             map[string]interface{} `json:"extensions"`
}

// WorldExportMeta contains package generation metadata
type WorldExportMeta struct {
	Format     string    `json:"format"`
	Version    string    `json:"version"`
	Engine     string    `json:"engine"`
	ExportedAt time.Time `json:"exported_at"`
	Author     string    `json:"author,omitempty"`
	Notes      string    `json:"notes,omitempty"`
}

// WorldPackageData contains the full payload of an open world scenario
type WorldPackageData struct {
	Title           string           `json:"title"`
	Model           string           `json:"model,omitempty"`
	Description     string           `json:"description"`
	Worldview       string           `json:"worldview"`
	Tags            []string         `json:"tags"`
	CoverImage      string           `json:"cover_image"`
	CurrentLocation string           `json:"current_location"`
	Locations       []WorldLocation  `json:"locations"`
	NPCs            []WorldNPC       `json:"npcs"`
	Characters      []*Character     `json:"characters"`
	Player          PlayerState      `json:"player"`
	ExportMeta      *WorldExportMeta `json:"export_meta,omitempty"`
}

// QingzhouWorldPackage represents the standard QWP-1.0 export/import container
type QingzhouWorldPackage struct {
	Spec        string           `json:"spec"`         // "qingzhou_world"
	SpecVersion string           `json:"spec_version"` // "1.0"
	Data        WorldPackageData `json:"data"`
}
