import type { Character, Chat, Message, World, WorldMessage, Settings, NPCDelta } from './types'
import { consumeSSE } from './sse'
import { getToken, clearToken, authed } from './auth'

const API_BASE = '/api/v1'

// Raw fetch kept aside so apiFetch can wrap it without recursion.
const nodeFetch = fetch.bind(globalThis)

export class AuthError extends Error {}

// apiFetch injects the session token and funnels 401s into the auth gate.
async function apiFetch(url: string, init: RequestInit = {}): Promise<Response> {
  const token = getToken()
  const headers = new Headers(init.headers || {})
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  const res = await nodeFetch(url, { ...init, headers })
  if (res.status === 401) {
    const body = await res.json().catch(() => ({}))
    clearToken()
    authed.value = false
    if (body.code !== 'auth_invalid') {
      throw new AuthError(body.error || '未登录或登录已过期')
    }
    throw new AuthError(body.error || '密码错误')
  }
  return res
}

// ================= Character 1-on-1 API =================

export async function loginOrSetup(password: string, isSetup: boolean): Promise<Response> {
  const res = await apiFetch(`${API_BASE}/auth/${isSetup ? 'setup' : 'login'}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password }),
  })
  return res
}

export async function changePassword(old: string, next: string): Promise<Response> {
  const res = await apiFetch(`${API_BASE}/auth/password`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ old, new: next }),
  })
  return res
}

export async function fetchCharacters(): Promise<Character[]> {
  const res = await apiFetch(`${API_BASE}/characters`)
  if (!res.ok) throw new Error('Failed to fetch characters')
  return res.json()
}

export async function fetchCharacter(id: string): Promise<Character> {
  const res = await apiFetch(`${API_BASE}/characters/${id}`)
  if (!res.ok) throw new Error('Failed to fetch character')
  return res.json()
}

export async function saveCharacter(character: Partial<Character> & { name: string }): Promise<Character> {
  const isUpdate = !!character.id
  const url = isUpdate ? `${API_BASE}/characters/${character.id}` : `${API_BASE}/characters`
  const method = isUpdate ? 'PUT' : 'POST'

  const res = await apiFetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(character),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to save character')
  }
  return res.json()
}

export async function uploadCharacterCard(file: File): Promise<Character> {
  const formData = new FormData()
  formData.append('file', file)
  const res = await apiFetch(`${API_BASE}/characters/upload`, {
    method: 'POST',
    body: formData,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to upload character card')
  }
  return res.json()
}

export async function deleteCharacter(id: string): Promise<void> {
  const res = await apiFetch(`${API_BASE}/characters/${id}`, { method: 'DELETE' })
  if (!res.ok) throw new Error('Failed to delete character')
}

export async function getOrCreateChat(characterId: string): Promise<Chat> {
  const res = await apiFetch(`${API_BASE}/chats?character_id=${characterId}`)
  if (!res.ok) throw new Error('Failed to get/create chat')
  return res.json()
}

export type MessagePage = {
  messages: Message[]
  has_more: boolean
  next_cursor: string
}

export async function fetchMessagePage(chatId: string, limit = 50, before?: string): Promise<MessagePage> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (before) params.set('before', before)
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/messages?${params.toString()}`)
  if (!res.ok) throw new Error('Failed to fetch message page')
  return res.json()
}

export async function updateMessage(
  chatId: string,
  msgId: string,
  payload: { content?: string; current_swipe_index?: number }
): Promise<Message> {
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/messages/${msgId}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  if (!res.ok) throw new Error('Failed to update message')
  return res.json()
}

export async function deleteMessage(chatId: string, msgId: string): Promise<void> {
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/messages/${msgId}`, { method: 'DELETE' })
  if (!res.ok) throw new Error('Failed to delete message')
}

export async function resetChat(chatId: string, characterId: string): Promise<void> {
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/reset?character_id=${characterId}`, { method: 'POST' })
  if (!res.ok) throw new Error('Failed to reset chat')
}

export async function streamGenerate(
  chatId: string,
  characterId: string,
  message: string,
  callbacks: {
    onDelta: (delta: string) => void
    onEmotion: (emotion: string) => void
    onDone: (data: any) => void
    onError: (err: string) => void
  },
  signal?: AbortSignal
) {
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/generate?character_id=${characterId}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message }),
    signal,
  })
  if (!res.ok) {
    const err = await res.text()
    callbacks.onError(err || 'Server responded with error')
    return
  }
  await readSSE(res, callbacks)
}

export async function streamSwipe(
  chatId: string,
  characterId: string,
  msgId: string,
  callbacks: {
    onDelta: (delta: string) => void
    onEmotion: (emotion: string) => void
    onDone: (data: any) => void
    onError: (err: string) => void
  },
  signal?: AbortSignal
) {
  const res = await apiFetch(`${API_BASE}/chats/${chatId}/messages/${msgId}/swipe?character_id=${characterId}`, {
    method: 'POST',
    signal,
  })
  if (!res.ok) {
    const err = await res.text()
    callbacks.onError(err || 'Server responded with error')
    return
  }
  await readSSE(res, callbacks)
}

// ================= Open World RPG API =================

export async function fetchWorlds(): Promise<World[]> {
  const res = await apiFetch(`${API_BASE}/worlds`)
  if (!res.ok) throw new Error('Failed to fetch worlds')
  return res.json()
}

export async function fetchWorld(id: string): Promise<World> {
  const res = await apiFetch(`${API_BASE}/worlds/${id}`)
  if (!res.ok) throw new Error('Failed to fetch world')
  return res.json()
}

export async function saveWorld(world: Partial<World> & { title: string }): Promise<World> {
  const isUpdate = !!world.id
  const url = isUpdate ? `${API_BASE}/worlds/${world.id}` : `${API_BASE}/worlds`
  const method = isUpdate ? 'PUT' : 'POST'

  const res = await apiFetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(world),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to save world')
  }
  return res.json()
}

export async function uploadWorldCard(file: File): Promise<World> {
  const formData = new FormData()
  formData.append('file', file)
  const res = await apiFetch(`${API_BASE}/worlds/upload`, {
    method: 'POST',
    body: formData,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to upload world card')
  }
  return res.json()
}

export function getWorldExportUrl(id: string, format: 'json' | 'png' = 'json'): string {
  return `${API_BASE}/worlds/${id}/export?format=${format}`
}

export function getCharacterExportUrl(id: string, format: 'json' | 'png' = 'json'): string {
  return `${API_BASE}/characters/${id}/export?format=${format}`
}

export function downloadWorldPackage(id: string, format: 'json' | 'png' = 'json', fallbackName?: string): void {
  const url = getWorldExportUrl(id, format)
  const a = document.createElement('a')
  a.href = url
  a.download = fallbackName ? `${fallbackName}.world.${format}` : `world.${format}`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

export function downloadCharacterCard(id: string, format: 'json' | 'png' = 'json', fallbackName?: string): void {
  const url = getCharacterExportUrl(id, format)
  const a = document.createElement('a')
  a.href = url
  a.download = fallbackName ? `${fallbackName}.${format}` : `character.${format}`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

export async function deleteWorld(id: string): Promise<void> {
  const res = await apiFetch(`${API_BASE}/worlds/${id}`, { method: 'DELETE' })
  if (!res.ok) throw new Error('Failed to delete world')
}

export async function bindCharacterToWorld(worldId: string, characterId: string, location?: string): Promise<World> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/characters/bind`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ character_id: characterId, location }),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to bind character to world')
  }
  return res.json()
}

export async function unbindCharacterFromWorld(worldId: string, characterId: string): Promise<World> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/characters/unbind`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ character_id: characterId }),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || 'Failed to unbind character from world')
  }
  return res.json()
}

export async function fetchWorldMessages(worldId: string): Promise<WorldMessage[]> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/messages`)
  if (!res.ok) throw new Error('Failed to fetch world messages')
  return res.json()
}

export async function resetWorld(worldId: string): Promise<void> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/reset`, { method: 'POST' })
  if (!res.ok) throw new Error('Failed to reset world')
}

export async function streamWorldAction(
  worldId: string,
  payload: { action: string; target_npc?: string; move_to?: string; mode?: 'player' | 'director' },
  callbacks: {
    onDelta: (delta: string) => void
    onDone: (data: { message: WorldMessage; world: World; npc_delta?: NPCDelta }) => void
    onError: (err: string) => void
  },
  signal?: AbortSignal
) {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/action`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
    signal,
  })
  if (!res.ok) {
    const err = await res.text()
    callbacks.onError(err || 'Server responded with error')
    return
  }
  await readWorldSSE(res, callbacks)
}

export async function regenerateWorldAction(
  worldId: string,
  callbacks: {
    onDelta: (delta: string) => void
    onDone: (data: { message: WorldMessage; world: World; npc_delta?: NPCDelta }) => void
    onError: (err: string) => void
  },
  signal?: AbortSignal
) {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/regenerate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    signal,
  })
  if (!res.ok) {
    const err = await res.text()
    callbacks.onError(err || '重新生成失败')
    return
  }
  await readWorldSSE(res, callbacks)
}

// ================= Open World RPG Deterministic Tools API =================

export interface ToolActionResult {
  success: boolean
  message: string
  world: World
  system_message?: WorldMessage
}

export async function useInventoryItem(worldId: string, itemName: string): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/inventory/use`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ item_name: itemName }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '使用物品失败')
  return data
}

export async function dropInventoryItem(worldId: string, itemName: string, count = 1): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/inventory/drop`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ item_name: itemName, count }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '丢弃物品失败')
  return data
}

export async function buyShopItem(worldId: string, itemId: string, count = 1): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/shop/buy`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ item_id: itemId, count }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '购买商品失败')
  return data
}

export async function sellShopItem(worldId: string, itemName: string, count = 1): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/shop/sell`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ item_name: itemName, count }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '出售物品失败')
  return data
}

export async function bankDeposit(worldId: string, amount: number): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/bank/deposit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ amount }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '钱庄存款失败')
  return data
}

export async function bankWithdraw(worldId: string, amount: number): Promise<ToolActionResult> {
  const res = await apiFetch(`${API_BASE}/worlds/${worldId}/bank/withdraw`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ amount }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.message || '钱庄取款失败')
  return data
}

// ================= Settings API =================

export async function fetchSettings(): Promise<Settings> {
  const res = await apiFetch(`${API_BASE}/settings`)
  if (!res.ok) throw new Error('Failed to fetch settings')
  return res.json()
}

export async function updateSettings(settings: Settings): Promise<Settings> {
  const res = await apiFetch(`${API_BASE}/settings`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(settings),
  })
  if (!res.ok) throw new Error('Failed to update settings')
  return res.json()
}

export async function fetchAvailableModels(params?: { base_url?: string; api_key?: string }): Promise<string[]> {
  const res = await apiFetch(`${API_BASE}/models/fetch`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(params || {}),
  })
  const data = await res.json()
  if (!res.ok) {
    throw new Error(data.error || '获取模型列表失败')
  }
  return data.models || []
}

// ================= SSE Parser Helpers =================

async function readSSE(
  response: Response,
  callbacks: {
    onDelta: (delta: string) => void
    onEmotion: (emotion: string) => void
    onDone: (data: any) => void
    onError: (err: string) => void
  }
) {
  if (!response.body) throw new Error('ReadableStream not supported')
  await consumeSSE(response.body, ({ event, data }) => {
    if (!data.trim()) return
    try {
      const payload = JSON.parse(data)
      if (event === 'delta') callbacks.onDelta(payload.delta || '')
      else if (event === 'emotion') callbacks.onEmotion(payload.emotion || '')
      else if (event === 'error') callbacks.onError(payload.error || 'Unknown stream error')
      else if (event === 'done') callbacks.onDone(payload)
    } catch (e) {
      console.error('Failed to parse SSE frame:', data, e)
    }
  })
}

async function readWorldSSE(
  response: Response,
  callbacks: {
    onDelta: (delta: string) => void
    onDone: (data: { message: WorldMessage; world: World; npc_delta?: NPCDelta }) => void
    onError: (err: string) => void
  }
) {
  if (!response.body) throw new Error('ReadableStream not supported')
  await consumeSSE(response.body, ({ event, data }) => {
    if (!data.trim()) return
    try {
      const payload = JSON.parse(data)
      if (event === 'delta') callbacks.onDelta(payload.delta || '')
      else if (event === 'error') callbacks.onError(payload.error || 'Unknown stream error')
      else if (event === 'done') callbacks.onDone(payload)
    } catch (e) {
      console.error('Failed to parse World SSE frame:', data, e)
    }
  })
}
