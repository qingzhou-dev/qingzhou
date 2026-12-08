<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { CheckOutlined, AlertOutlined, CloseOutlined } from '@ant-design/icons-vue'
import type { World, Character, Settings, WorldMessage, NPCDelta } from './types'
import * as api from './api'
import ScenarioHall from './components/ScenarioHall.vue'
import WorldAdventure from './components/WorldAdventure.vue'
import CharacterChat from './components/CharacterChat.vue'
import SettingsModal from './components/SettingsModal.vue'
import WorldEditorModal from './components/WorldEditorModal.vue'
import CharacterEditorModal from './components/CharacterEditorModal.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import LoginGate from './components/LoginGate.vue'
import { confirmAction } from './confirm'
import { authed } from './auth'

// State
const worlds = ref<World[]>([])
const characters = ref<Character[]>([])
const activeWorld = ref<World | null>(null)
const activeCharacter = ref<Character | null>(null)
const worldMessages = ref<any[]>([])
const settings = ref<Settings | null>(null)
const settingsError = ref<string | null>(null)
const worldsError = ref<string | null>(null)
const charactersError = ref<string | null>(null)
const worldSelectionError = ref<string | null>(null)
const failedWorldSelection = ref<World | null>(null)
const lastNpcDelta = ref<NPCDelta | null>(null)

// Navigation View:
// 'hall' (大世界与角色大厅)
// 'world_adventure' (开放大世界跑团探索)
// 'character_chat' (独立角色1对1深度互动)
const currentView = ref<'hall' | 'world_adventure' | 'character_chat'>('hall')

const showSettingsModal = ref(false)
const showWorldEditor = ref(false)
const editingWorld = ref<World | null>(null)
const showCharacterEditor = ref(false)
const editingCharacter = ref<Character | null>(null)

const isWorldGenerating = ref(false)
const worldAbortController = ref<AbortController | null>(null)

// Dynamic Viewport Height for Mobile Browser & Virtual Keyboard
const appHeight = ref('100%')

function updateAppHeight() {
  if (typeof window !== 'undefined') {
    if (window.visualViewport) {
      appHeight.value = `${window.visualViewport.height}px`
    } else {
      appHeight.value = `${window.innerHeight}px`
    }
  }
}

// Global Top Toast Notification State
const appToast = ref<{ message: string; type: 'success' | 'error' | 'info' } | null>(null)
let toastTimer: any = null

function showAppToast(message: string, type: 'success' | 'error' | 'info' = 'info') {
  appToast.value = { message, type }
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    if (appToast.value?.message === message) {
      appToast.value = null
    }
  }, 4000)
}

onMounted(async () => {
  updateAppHeight()
  if (typeof window !== 'undefined') {
    window.addEventListener('resize', updateAppHeight)
    window.visualViewport?.addEventListener('resize', updateAppHeight)
    window.visualViewport?.addEventListener('scroll', updateAppHeight)
  }
  await loadInitialData()
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', updateAppHeight)
    window.visualViewport?.removeEventListener('resize', updateAppHeight)
    window.visualViewport?.removeEventListener('scroll', updateAppHeight)
  }
})

async function onAuthed() {
  // LoginGate already set authed + token; reload all platform data.
  await loadInitialData()
}

function loadErrorMessage(error: unknown, fallback: string): string {
  console.error(fallback, error)
  if (error instanceof Error && error.message && !/^(Failed to|Load failed|NetworkError)/i.test(error.message)) {
    return error.message
  }
  return fallback
}

async function loadSettings() {
  settingsError.value = null
  try {
    settings.value = await api.fetchSettings()
  } catch (error) {
    settingsError.value = loadErrorMessage(error, '设置加载失败，请重试')
  }
}

async function loadWorlds() {
  worldsError.value = null
  try {
    worlds.value = await api.fetchWorlds()
  } catch (error) {
    worldsError.value = loadErrorMessage(error, '世界列表加载失败，请重试')
  }
}

async function loadCharacters() {
  charactersError.value = null
  try {
    characters.value = await api.fetchCharacters()
  } catch (error) {
    charactersError.value = loadErrorMessage(error, '角色列表加载失败，请重试')
  }
}

async function loadInitialData() {
  await Promise.allSettled([loadSettings(), loadWorlds(), loadCharacters()])
}

async function refreshAll() {
  await Promise.allSettled([loadWorlds(), loadCharacters()])
}

// ================= Navigation Handlers =================

// Select Open World
async function handleSelectWorld(world: World) {
  activeWorld.value = world
  failedWorldSelection.value = world
  worldSelectionError.value = null
  try {
    worldMessages.value = await api.fetchWorldMessages(world.id)
    failedWorldSelection.value = null
    currentView.value = 'world_adventure'
  } catch (error) {
    worldSelectionError.value = loadErrorMessage(error, '世界消息加载失败，请重试')
  }
}

async function retryWorldSelection() {
  if (failedWorldSelection.value) await handleSelectWorld(failedWorldSelection.value)
}

// Select Single Character
function handleSelectCharacter(char: Character) {
  activeCharacter.value = char
  currentView.value = 'character_chat'
}

// Return to Hall
async function handleBackToHall() {
  currentView.value = 'hall'
  await refreshAll()
}

// ================= Open World Action Handlers =================
const generationError = ref<string | null>(null)

async function handleWorldAction(payload: { action: string; target_npc?: string; move_to?: string; mode?: 'player' | 'director' }) {
  if (isWorldGenerating.value || !activeWorld.value) return

  isWorldGenerating.value = true
  generationError.value = null
  lastNpcDelta.value = null
  worldAbortController.value = new AbortController()

  const isDirector = payload.mode === 'director' || payload.action.startsWith('🎬') || payload.action.startsWith('【导演')

  // Optimistic user action message
  const optimisticMsg: WorldMessage = {
    id: 'temp_user_' + Date.now(),
    world_id: activeWorld.value.id,
    role: 'user',
    speaker_name: isDirector ? '🎬 导演分镜' : activeWorld.value.player.name,
    speaker_avatar: '',
    content: payload.action,
    location: activeWorld.value.current_location,
    choices: [],
    mode: isDirector ? 'director' : 'player',
    created_at: new Date().toISOString(),
  }
  worldMessages.value.push(optimisticMsg)

  const tempDMMsgId = 'temp_dm_' + Date.now()
  const tempDMMsg: WorldMessage = {
    id: tempDMMsgId,
    world_id: activeWorld.value.id,
    role: 'dm',
    speaker_name: '世界意志 (DM)',
    speaker_avatar: activeWorld.value.cover_image,
    content: '',
    location: payload.move_to || activeWorld.value.current_location,
    choices: [],
    created_at: new Date().toISOString(),
  }
  worldMessages.value.push(tempDMMsg)

  try {
    await api.streamWorldAction(
      activeWorld.value.id,
      payload,
      {
        onDelta: (delta: string) => {
          const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
          if (idx !== -1) {
            worldMessages.value[idx].content += delta
          }
        },
        onDone: (data) => {
          const idx = worldMessages.value.findIndex(
            (m) => m.id === tempDMMsgId || m.id === data.message.id
          )
          const finalChoices = Array.isArray(data.message.choices) ? [...data.message.choices] : []
          const finalizedMessage: WorldMessage = {
            ...data.message,
            choices: finalChoices,
          }
          if (idx !== -1) {
            worldMessages.value.splice(idx, 1, finalizedMessage)
          } else {
            worldMessages.value.push(finalizedMessage)
          }
          if (data.world) {
            activeWorld.value = data.world
          }
          if (data.npc_delta) {
            lastNpcDelta.value = data.npc_delta
          }
          generationError.value = null
          isWorldGenerating.value = false
          worldAbortController.value = null
        },
        onError: (err: string) => {
          console.error('World action stream error:', err)
          generationError.value = err
          const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
          if (idx !== -1) {
            if (!worldMessages.value[idx].content.trim()) {
              worldMessages.value.splice(idx, 1)
            } else {
              worldMessages.value[idx].content += `\n[系统提示: 世界推演中断 - ${err}]`
            }
          }
          isWorldGenerating.value = false
          worldAbortController.value = null
        },
      },
      worldAbortController.value.signal
    )
  } catch (err: any) {
    if (err.name !== 'AbortError') {
      console.error('Action error:', err)
      generationError.value = err.message || '网络连接异常'
    }
    const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
    if (idx !== -1 && !worldMessages.value[idx].content.trim()) {
      worldMessages.value.splice(idx, 1)
    }
    isWorldGenerating.value = false
    worldAbortController.value = null
  }
}

async function handleRegenerateWorldAction() {
  if (isWorldGenerating.value || !activeWorld.value) return

  isWorldGenerating.value = true
  generationError.value = null
  lastNpcDelta.value = null
  worldAbortController.value = new AbortController()

  // If last message in worldMessages is a dm message, remove it for clean in-place regeneration
  if (worldMessages.value.length > 0 && worldMessages.value[worldMessages.value.length - 1].role === 'dm') {
    worldMessages.value.pop()
  }

  const tempDMMsgId = 'temp_dm_' + Date.now()
  const tempDMMsg: WorldMessage = {
    id: tempDMMsgId,
    world_id: activeWorld.value.id,
    role: 'dm',
    speaker_name: '世界意志 (DM)',
    speaker_avatar: activeWorld.value.cover_image,
    content: '',
    location: activeWorld.value.current_location,
    choices: [],
    created_at: new Date().toISOString(),
  }
  worldMessages.value.push(tempDMMsg)

  try {
    await api.regenerateWorldAction(
      activeWorld.value.id,
      {
        onDelta: (delta: string) => {
          const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
          if (idx !== -1) {
            worldMessages.value[idx].content += delta
          }
        },
        onDone: (data) => {
          const idx = worldMessages.value.findIndex(
            (m) => m.id === tempDMMsgId || m.id === data.message.id
          )
          const finalChoices = Array.isArray(data.message.choices) ? [...data.message.choices] : []
          const finalizedMessage: WorldMessage = {
            ...data.message,
            choices: finalChoices,
          }
          if (idx !== -1) {
            worldMessages.value.splice(idx, 1, finalizedMessage)
          } else {
            worldMessages.value.push(finalizedMessage)
          }
          if (data.world) {
            activeWorld.value = data.world
          }
          if (data.npc_delta) {
            lastNpcDelta.value = data.npc_delta
          }
          generationError.value = null
          isWorldGenerating.value = false
          worldAbortController.value = null
        },
        onError: (err: string) => {
          console.error('World action regenerate error:', err)
          generationError.value = err
          const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
          if (idx !== -1) {
            worldMessages.value.splice(idx, 1)
          }
          isWorldGenerating.value = false
          worldAbortController.value = null
        },
      },
      worldAbortController.value.signal
    )
  } catch (err: any) {
    if (err.name !== 'AbortError') {
      console.error('Regenerate error:', err)
      generationError.value = err.message || '重新生成异常'
    }
    const idx = worldMessages.value.findIndex((m) => m.id === tempDMMsgId)
    if (idx !== -1) {
      worldMessages.value.splice(idx, 1)
    }
    isWorldGenerating.value = false
    worldAbortController.value = null
  }
}

function handleStopWorldGeneration() {
  if (worldAbortController.value) {
    worldAbortController.value.abort()
    worldAbortController.value = null
    isWorldGenerating.value = false
  }
}

function handleWorldUpdated(newWorld: World, newMsg?: WorldMessage) {
  activeWorld.value = newWorld
  const idx = worlds.value.findIndex((w) => w.id === newWorld.id)
  if (idx !== -1) {
    worlds.value[idx] = newWorld
  }
  if (newMsg) {
    worldMessages.value.push(newMsg)
  }
}

async function handleResetWorld(targetWorld?: World) {
  const w = targetWorld || activeWorld.value
  if (!w) return
  const confirmed = await confirmAction({
    title: '重置开放大世界',
    detail: `${w.title} · 不可撤销`,
    message: '将清空该世界的全部探索记录，世界回到初始场景与初始人物状态。角色卡与人物库不受影响。',
    warning: '此操作无法撤销：已产生的叙事、选项与状态变化都会消失。',
    confirmLabel: '确认重置',
  })
  if (!confirmed) return
  try {
    await api.resetWorld(w.id)
    if (activeWorld.value && activeWorld.value.id === w.id) {
      activeWorld.value = await api.fetchWorld(w.id)
      worldMessages.value = await api.fetchWorldMessages(w.id)
    }
    await refreshAll()
  } catch (e) {
    console.error('Failed to reset world:', e)
  }
}

async function handleDeleteWorld(worldId: string) {
  const confirmed = await confirmAction({
    title: '删除开放大世界',
    message: '该世界及其探索记录会从列表移除，无法恢复。绑定的角色卡会保留在人物库中。',
    warning: '此操作无法撤销。',
    confirmLabel: '确认删除',
  })
  if (!confirmed) return
  try {
    await api.deleteWorld(worldId)
    await refreshAll()
    if (activeWorld.value?.id === worldId) {
      activeWorld.value = null
      currentView.value = 'hall'
    }
  } catch (e) {
    console.error('Failed to delete world:', e)
  }
}

// ================= Character Handlers =================

async function handleResetCharacter(char: Character) {
  const confirmed = await confirmAction({
    title: '重置角色对话',
    detail: `${char.name} · 不可撤销`,
    message: '将清空与该角色的全部对话记录，并回到开场白。角色设定、外貌与记忆摘要不受影响。',
    warning: '此操作无法撤销：聊天历史会消失。',
    confirmLabel: '确认重置',
  })
  if (!confirmed) return
  try {
    const chat = await api.getOrCreateChat(char.id)
    await api.resetChat(chat.id, char.id)
    await refreshAll()
  } catch (e) {
    console.error('Failed to reset character:', e)
  }
}

async function handleDeleteCharacter(charId: string) {
  const confirmed = await confirmAction({
    title: '删除角色卡',
    message: '该角色会从人物库与所有绑定世界中移除，相关对话记录一并失效。',
    warning: '此操作无法撤销。',
    confirmLabel: '确认删除',
  })
  if (!confirmed) return
  try {
    await api.deleteCharacter(charId)
    await refreshAll()
    if (activeCharacter.value?.id === charId) {
      activeCharacter.value = null
      currentView.value = 'hall'
    }
  } catch (e) {
    console.error('Failed to delete character:', e)
  }
}

// Card Upload Handler (creates both Character card & Open World)
async function handleUploadCard(file: File) {
  try {
    const newWorld = await api.uploadWorldCard(file)
    await refreshAll()
    await handleSelectWorld(newWorld)
    showAppToast(`成功导入并开启【${newWorld.title}】！`, 'success')
  } catch (e: any) {
    showAppToast(e.message || '卡片导入失败', 'error')
  }
}

// World & Character Editor Handlers
function handleOpenCreateWorld() {
  editingWorld.value = null
  showWorldEditor.value = true
}

function handleOpenEditWorld(world: World) {
  editingWorld.value = world
  showWorldEditor.value = true
}

async function handleSaveWorld(world: World) {
  try {
    const saved = await api.saveWorld(world)
    await refreshAll()
    if (activeWorld.value?.id === saved.id) {
      activeWorld.value = saved
    }
    showWorldEditor.value = false
    showAppToast(`大世界【${saved.title}】保存成功`, 'success')
  } catch (e: any) {
    showAppToast(e.message || '保存大世界失败', 'error')
  }
}

function handleOpenCreateCharacter() {
  editingCharacter.value = null
  showCharacterEditor.value = true
}

function handleOpenEditCharacter(char: Character) {
  editingCharacter.value = char
  showCharacterEditor.value = true
}

async function handleSaveCharacter(char: Character) {
  try {
    const saved = await api.saveCharacter(char)
    await refreshAll()
    if (activeCharacter.value?.id === saved.id) {
      activeCharacter.value = saved
    }
    showCharacterEditor.value = false
    showAppToast(`角色卡【${saved.name}】保存成功`, 'success')
  } catch (e: any) {
    showAppToast(e.message || '保存角色失败', 'error')
  }
}

// Settings
async function handleSaveSettings(newSettings: Settings) {
  try {
    settings.value = await api.updateSettings(newSettings)
  } catch (e) {
    console.error('Failed to save settings:', e)
  }
}
</script>

<template>
  <div :style="{ height: appHeight }" class="fixed inset-0 w-full flex flex-col bg-[#0b1219] text-gray-100 overflow-hidden font-sans">
    <LoginGate v-if="!authed" @ready="onAuthed" />
    <template v-else>
    <!-- View 1: 大世界与独立角色大厅 (Hall) -->
    <ScenarioHall
      v-if="currentView === 'hall'"
      :worlds="worlds"
      :characters="characters"
      :settings="settings"
      :settings-error="settingsError"
      :worlds-error="worldsError"
      :characters-error="charactersError"
      :world-selection-error="worldSelectionError"
      @retry-settings="loadSettings"
      @retry-worlds="loadWorlds"
      @retry-characters="loadCharacters"
      @retry-world-selection="retryWorldSelection"
      @select-world="handleSelectWorld"
      @select-character="handleSelectCharacter"
      @upload-card="handleUploadCard"
      @delete-world="handleDeleteWorld"
      @delete-character="handleDeleteCharacter"
      @reset-world="handleResetWorld"
      @reset-character="handleResetCharacter"
      @open-settings="showSettingsModal = true"
      @create-world="handleOpenCreateWorld"
      @edit-world="handleOpenEditWorld"
      @create-character="handleOpenCreateCharacter"
      @edit-character="handleOpenEditCharacter"
    />

    <!-- View 2: 开放大世界跑团探索 (World Adventure) -->
    <WorldAdventure
      v-else-if="currentView === 'world_adventure' && activeWorld"
      :world="activeWorld"
      :messages="worldMessages"
      :settings="settings"
      :is-generating="isWorldGenerating"
      :last-npc-delta="lastNpcDelta"
      :generation-error="generationError"
      @back-to-hall="handleBackToHall"
      @take-action="handleWorldAction"
      @regenerate="handleRegenerateWorldAction"
      @reset-world="() => handleResetWorld()"
      @open-settings="showSettingsModal = true"
      @stop-generation="handleStopWorldGeneration"
      @edit-world="handleOpenEditWorld"
      @chat-with-character="handleSelectCharacter"
      @update-world="handleWorldUpdated"
    />

    <!-- View 3: 独立角色1对1深度剧情与互动 (Single Character Chat) -->
    <CharacterChat
      v-else-if="currentView === 'character_chat' && activeCharacter"
      :character="activeCharacter"
      :settings="settings"
      @back-to-hall="handleBackToHall"
      @open-settings="showSettingsModal = true"
      @edit-character="handleOpenEditCharacter"
    />

    <!-- World Editor Modal -->
    <WorldEditorModal
      v-if="showWorldEditor"
      :world="editingWorld"
      :available-characters="characters"
      :settings="settings"
      @close="showWorldEditor = false"
      @save="handleSaveWorld"
      @create-character="handleOpenCreateCharacter"
    />

    <!-- Character Editor Modal -->
    <CharacterEditorModal
      v-if="showCharacterEditor"
      :character="editingCharacter"
      @close="showCharacterEditor = false"
      @save="handleSaveCharacter"
    />

    <!-- Settings Modal -->
    <SettingsModal
      v-if="showSettingsModal"
      :settings="settings"
      @close="showSettingsModal = false"
      @save="handleSaveSettings"
    />

    <!-- Global Confirm Dialog -->
    <ConfirmDialog />

    <!-- Global Top Toast Notification (Top-center z-[110]) -->
    <transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="transform -translate-y-4 opacity-0 scale-95"
      enter-to-class="transform translate-y-0 opacity-100 scale-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="transform translate-y-0 opacity-100 scale-100"
      leave-to-class="transform -translate-y-4 opacity-0 scale-95"
    >
      <div
        v-if="appToast"
        class="fixed top-5 left-1/2 -translate-x-1/2 z-[110] px-5 py-3 rounded-2xl shadow-2xl flex items-center space-x-2.5 text-xs font-semibold backdrop-blur-md border pointer-events-auto"
        :class="appToast.type === 'success' ? 'bg-emerald-950/95 border-emerald-500/80 text-emerald-200 shadow-emerald-950/50' : (appToast.type === 'error' ? 'bg-rose-950/95 border-rose-500/80 text-rose-200 shadow-rose-950/50' : 'bg-teal-950/95 border-teal-500/80 text-teal-200 shadow-teal-950/50')"
      >
        <CheckOutlined v-if="appToast.type === 'success'" class="text-[NaNpx] text-emerald-400 flex-shrink-0" />
        <AlertOutlined v-else class="text-[NaNpx] text-rose-400 flex-shrink-0" />
        <span class="max-w-md leading-relaxed">{{ appToast.message }}</span>
        <button @click="appToast = null" class="ml-2 p-1 hover:bg-white/10 rounded-lg transition-colors">
          <CloseOutlined class="text-[NaNpx]" />
        </button>
      </div>
    </transition>
    </template>
  </div>
</template>
