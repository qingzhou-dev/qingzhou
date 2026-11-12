export interface CharacterMetrics {
  hp: number // default 100
  max_hp: number // default 100
  affection: number // 好感度 0-100, default 35
  fear: number // 恐惧度 0-100, default 5
  obedience: number // 服从度 0-100, default 15
  trust: number // 信任度 0-100, default 30
  mood?: string // 当前心境, 如 "平静", "警惕", "欣悦", "羞怯", "敬服", "仇视"
}

export interface NPCDelta {
  npc_name: string
  hp_delta?: number
  affection_delta?: number
  fear_delta?: number
  obedience_delta?: number
  trust_delta?: number
  mood?: string
}

// 1-on-1 Character Roleplay Types
export interface Character {
  id: string
  name: string
  scenario_title?: string
  cover_image?: string
  avatar: string
  description: string
  personality: string
  scenario: string
  first_mes: string
  mes_example: string
  system_prompt: string
  post_history_instructions: string
  creator_notes: string
  tags: string[]
  alternate_greetings: string[]
  emotion_map?: Record<string, string>
  world_id?: string
  location?: string
  metrics?: CharacterMetrics
  current_look?: string
  memory_notes?: string[]
  created_at?: string
  chat_id?: string
  message_count?: number
}

export interface Chat {
  id: string
  character_id: string
  title: string
  created_at: string
  updated_at: string
}

export interface Message {
  id: string
  chat_id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  swipes: string[]
  current_swipe_index: number
  emotion?: string
  created_at: string
}

// Open World RPG Types
export interface InventoryItem {
  id: string
  name: string
  count: number
  type: string // "consumable", "weapon", "armor", "misc"
  price: number
  description: string
  effect?: string
}

export interface ShopItem {
  id: string
  name: string
  price: number
  stock: number
  type: string
  description: string
  effect?: string
  merchant?: string
}

export interface WorldLocation {
  id: string
  name: string
  description: string
  connected: string[]
  npcs: string[]
  shop_items?: ShopItem[]
  has_bank?: boolean
  memory_notes?: string[]
}

export interface WorldNPC {
  id: string
  name: string
  avatar: string
  title: string
  personality: string
  location: string
  description: string
  current_look?: string
  metrics?: CharacterMetrics
  memory_notes?: string[]
}

export interface PlayerState {
  name: string
  title: string
  hp: number
  max_hp: number
  gold: number
  bank_gold?: number
  inventory: string[]
  inventory_items?: InventoryItem[]
  quests: string[]
  status: string
}

export interface World {
  id: string
  title: string
  model?: string // Selected model override for this story
  cover_image: string
  description: string
  worldview: string
  tags: string[]
  current_location: string
  locations: WorldLocation[]
  npcs: WorldNPC[]
  character_ids?: string[]
  characters?: Character[]
  player: PlayerState
  created_at: string
  updated_at: string
  message_count?: number
}

export interface WorldMessage {
  id: string
  world_id: string
  role: 'dm' | 'user'
  speaker_name: string
  speaker_avatar: string
  content: string
  location: string
  choices: string[]
  mode?: 'player' | 'director'
  created_at: string
}

export interface Settings {
  provider: string
  base_url: string
  api_key: string
  model: string
  user_persona: string
  user_desc: string
  temperature: number
  top_p: number
  max_tokens: number
  context_limit: number
  mock_mode: boolean
}
