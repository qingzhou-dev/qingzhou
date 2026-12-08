<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import type { Character, Chat, Message, Settings } from '../types'
import * as api from '../api'
import ChatBubble from './ChatBubble.vue'
import { confirmAction } from '../confirm'
import { LeftOutlined, SettingOutlined, ReloadOutlined, SendOutlined, PoweroffOutlined, PlayCircleOutlined, BulbOutlined, ApiOutlined, EditOutlined, HeartOutlined, EyeOutlined, LockOutlined, SafetyOutlined, DashboardOutlined, DownloadOutlined } from '@ant-design/icons-vue'

const props = defineProps<{
  character: Character
  settings: Settings | null
}>()

const emit = defineEmits<{
  (e: 'back-to-hall'): void
  (e: 'open-settings'): void
  (e: 'edit-character', char: Character): void
}>()

const activeChat = ref<Chat | null>(null)
const messages = ref<Message[]>([])
const hasOlderMessages = ref(false)
const olderMessageCursor = ref('')
const isLoadingOlderMessages = ref(false)
const olderMessagesError = ref<string | null>(null)
const inputMessage = ref('')
const isChatLoading = ref(false)
const chatLoadError = ref<string | null>(null)
const isGenerating = ref(false)
const abortController = ref<AbortController | null>(null)
const messagesContainer = ref<HTMLDivElement | null>(null)
const shouldFollowBottom = ref(true)
const nearBottomThreshold = 96
let scrollFrame: number | null = null

onMounted(async () => {
  await loadChat()
})

async function loadChat() {
  isChatLoading.value = true
  chatLoadError.value = null
  try {
    const chat = await api.getOrCreateChat(props.character.id)
    activeChat.value = chat
    const page = await api.fetchMessagePage(chat.id, 50)
    messages.value = page.messages
    hasOlderMessages.value = page.has_more
    olderMessageCursor.value = page.next_cursor
    olderMessagesError.value = null
    scrollToBottom(true)
  } catch (error) {
    console.error('Failed to load character chat:', error)
    const message = error instanceof Error ? error.message : ''
    chatLoadError.value = message && !/^(Failed to|Load failed|NetworkError)/i.test(message)
      ? message
      : '聊天记录加载失败，请重试'
  } finally {
    isChatLoading.value = false
  }
}

async function loadOlderMessages() {
  if (!activeChat.value || !hasOlderMessages.value || isLoadingOlderMessages.value) return
  const container = messagesContainer.value
  const oldHeight = container?.scrollHeight ?? 0
  const oldTop = container?.scrollTop ?? 0
  isLoadingOlderMessages.value = true
  olderMessagesError.value = null
  try {
    const page = await api.fetchMessagePage(activeChat.value.id, 50, olderMessageCursor.value)
    if (page.messages.length === 0) {
      hasOlderMessages.value = false
      olderMessageCursor.value = ''
      return
    }
    messages.value = [...page.messages, ...messages.value]
    hasOlderMessages.value = page.has_more
    olderMessageCursor.value = page.next_cursor
    await nextTick()
    if (container) container.scrollTop = oldTop + (container.scrollHeight - oldHeight)
  } catch (error) {
    console.error('Failed to load older messages:', error)
    olderMessagesError.value = error instanceof Error ? error.message : '更早的聊天记录加载失败，请重试'
  } finally {
    isLoadingOlderMessages.value = false
  }
}

function isNearBottom(element: HTMLDivElement): boolean {
  return element.scrollHeight - element.scrollTop - element.clientHeight <= nearBottomThreshold
}

function handleMessageScroll() {
  const element = messagesContainer.value
  if (element) shouldFollowBottom.value = isNearBottom(element)
}

function scrollToBottom(force = false) {
  if (force) shouldFollowBottom.value = true
  if (!shouldFollowBottom.value || scrollFrame !== null) return

  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = null
    const element = messagesContainer.value
    if (element && shouldFollowBottom.value) element.scrollTop = element.scrollHeight
  })
}

onUnmounted(() => {
  if (scrollFrame !== null) cancelAnimationFrame(scrollFrame)
})

watch(
  () => messages.value.length,
  () => scrollToBottom()
)

async function handleSend(customText?: string) {
  const text = customText !== undefined ? customText : inputMessage.value.trim()
  if (isGenerating.value || !activeChat.value) return
  if (!text && messages.value.length === 0) return

  inputMessage.value = ''
  isGenerating.value = true
  abortController.value = new AbortController()

  if (text) {
    const optimisticUserMsg: Message = {
      id: 'temp_user_' + Date.now(),
      chat_id: activeChat.value.id,
      role: 'user',
      content: text,
      swipes: [text],
      current_swipe_index: 0,
      created_at: new Date().toISOString(),
    }
    messages.value.push(optimisticUserMsg)
    scrollToBottom(true)
  }

  const tempAssistantMsg: Message = {
    id: 'temp_asst_' + Date.now(),
    chat_id: activeChat.value.id,
    role: 'assistant',
    content: '',
    swipes: [''],
    current_swipe_index: 0,
    created_at: new Date().toISOString(),
  }
  messages.value.push(tempAssistantMsg)
  scrollToBottom(true)

  try {
    await api.streamGenerate(
      activeChat.value.id,
      props.character.id,
      text,
      {
        onDelta: (delta: string) => {
          tempAssistantMsg.content += delta
          tempAssistantMsg.swipes[0] = tempAssistantMsg.content
          scrollToBottom()
        },
        onEmotion: (emotion: string) => {
          tempAssistantMsg.emotion = emotion
        },
        onDone: (data: any) => {
          tempAssistantMsg.id = data.message_id
          tempAssistantMsg.content = data.content
          tempAssistantMsg.swipes = data.swipes || [data.content]
          tempAssistantMsg.current_swipe_index = data.current_swipe_index || 0
          tempAssistantMsg.emotion = data.emotion
          isGenerating.value = false
          abortController.value = null
        },
        onError: (err: string) => {
          console.error('Generation stream error:', err)
          tempAssistantMsg.content += `\n[系统提示: 生成中断 - ${err}]`
          isGenerating.value = false
          abortController.value = null
        },
      },
      abortController.value.signal
    )
  } catch (err: any) {
    if (err.name !== 'AbortError') console.error('Send request error:', err)
    isGenerating.value = false
    abortController.value = null
  }
}

function handleStop() {
  if (abortController.value) {
    abortController.value.abort()
    abortController.value = null
    isGenerating.value = false
  }
}

async function handleSwipeNav(msgId: string, index: number) {
  if (!activeChat.value) return
  try {
    const updated = await api.updateMessage(activeChat.value.id, msgId, { current_swipe_index: index })
    const idx = messages.value.findIndex((m) => m.id === msgId)
    if (idx !== -1) messages.value[idx] = updated
  } catch (e) {
    console.error('Failed to change swipe:', e)
  }
}

async function handleReswipe(msgId: string) {
  if (isGenerating.value || !activeChat.value) return
  isGenerating.value = true
  abortController.value = new AbortController()

  const target = messages.value.find((m) => m.id === msgId)
  if (!target) return

  target.swipes.push('')
  target.current_swipe_index = target.swipes.length - 1
  target.content = ''

  try {
    await api.streamSwipe(
      activeChat.value.id,
      props.character.id,
      msgId,
      {
        onDelta: (delta: string) => {
          target.content += delta
          target.swipes[target.current_swipe_index] = target.content
          scrollToBottom()
        },
        onEmotion: (emotion: string) => {
          target.emotion = emotion
        },
        onDone: (data: any) => {
          target.content = data.content
          target.swipes = data.swipes
          target.current_swipe_index = data.current_swipe_index
          target.emotion = data.emotion
          isGenerating.value = false
          abortController.value = null
        },
        onError: (err: string) => {
          console.error('Swipe stream error:', err)
          target.content += `\n[系统提示: 重新生成失败 - ${err}]`
          isGenerating.value = false
          abortController.value = null
        },
      },
      abortController.value.signal
    )
  } catch (err: any) {
    if (err.name !== 'AbortError') console.error('Swipe error:', err)
    isGenerating.value = false
    abortController.value = null
  }
}

async function handleEditMessage(msgId: string, content: string) {
  if (!activeChat.value) return
  try {
    const updated = await api.updateMessage(activeChat.value.id, msgId, { content })
    const idx = messages.value.findIndex((m) => m.id === msgId)
    if (idx !== -1) messages.value[idx] = updated
  } catch (e) {
    console.error('Failed to edit message:', e)
  }
}

async function handleDeleteMessage(msgId: string) {
  if (!activeChat.value) return
  try {
    await api.deleteMessage(activeChat.value.id, msgId)
    messages.value = messages.value.filter((m) => m.id !== msgId)
  } catch (e) {
    console.error('Failed to delete message:', e)
  }
}

async function handleResetChat() {
  if (!activeChat.value) return
  const confirmed = await confirmAction({
    title: '重置当前对话',
    detail: `${props.character.name} · 不可撤销`,
    message: '将清空与该角色的全部历史记录并回到开场白，角色设定与记忆不受影响。',
    warning: '此操作无法撤销。',
    confirmLabel: '确认重置',
  })
  if (!confirmed) return
  try {
    await api.resetChat(activeChat.value.id, props.character.id)
    await loadChat()
  } catch (e) {
    console.error('Failed to reset chat:', e)
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    handleSend()
  }
}

function getAffectionLabel(val?: number) {
  const v = val ?? 35
  if (v >= 80) return '倾心誓约'
  if (v >= 60) return '信赖亲密'
  if (v >= 40) return '友善相知'
  if (v >= 20) return '客套疏离'
  return '戒备敌意'
}

function handleExportCharacter() {
  api.downloadCharacterCard(props.character.id, 'json', props.character.name)
}
</script>

<template>
  <div class="flex-1 flex flex-col h-full min-h-0 overflow-hidden bg-[#0c0e14] select-none text-gray-100">
    <!-- Top Header -->
    <header class="h-14 border-b border-gray-800 bg-[#0d1a22]/90 backdrop-blur-md px-4 flex items-center justify-between z-20">
      <div class="flex items-center space-x-3">
        <button
          @click="emit('back-to-hall')"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-gray-800/80 hover:bg-gray-700 text-gray-200 text-xs font-semibold border border-gray-700/60 transition-all shadow-sm group"
          title="返回剧本大厅"
        >
          <LeftOutlined class="text-[NaNpx] text-rose-400 group-hover:-translate-x-0.5 transition-transform" />
          <span>剧本大厅</span>
        </button>

        <div class="h-4 w-[1px] bg-gray-800 mx-1 hidden sm:block"></div>

        <div class="flex items-center space-x-2.5">
          <img
            v-if="character.avatar"
            :src="character.avatar"
            :alt="character.name"
            class="w-8 h-8 rounded-xl object-cover ring-1 ring-rose-500/50 shadow-md"
          />
          <div v-else class="w-8 h-8 rounded-xl bg-rose-900/60 flex items-center justify-center text-xs">
            <ApiOutlined class="text-[NaNpx] text-rose-300" />
          </div>

          <div class="flex flex-col">
            <div class="flex items-center space-x-2">
              <h2 class="text-xs md:text-sm font-bold text-gray-100 truncate max-w-[200px] md:max-w-md">
                {{ character.name }}
              </h2>
              <span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-950/70 border border-rose-800/40 text-rose-300">
                1对1专属角色
              </span>
            </div>
            <span class="text-[10px] text-gray-400 line-clamp-1 max-w-sm hidden sm:block">
              {{ character.personality }}
            </span>
          </div>
        </div>
      </div>

      <!-- Character Psychological Metrics HUD -->
      <div v-if="character.metrics" class="hidden lg:flex items-center space-x-3 px-3 py-1 rounded-xl bg-gray-900/90 border border-gray-800 text-[11px]">
        <!-- Mood -->
        <span class="text-[10px] px-2 py-0.5 rounded-full bg-teal-950/80 border border-teal-800/50 text-teal-300 font-bold">
          心境: {{ character.metrics.mood || '平静' }}
        </span>

        <!-- Affection -->
        <div class="flex items-center space-x-1 text-rose-300 font-medium" :title="`好感度: ${character.metrics.affection}/100 (${getAffectionLabel(character.metrics.affection)})`">
          <HeartOutlined class="text-[NaNpx] text-rose-400 fill-rose-500/20" />
          <span>好感 {{ character.metrics.affection }}</span>
          <span class="text-[9px] text-rose-400/80">({{ getAffectionLabel(character.metrics.affection) }})</span>
        </div>

        <!-- Fear -->
        <div class="flex items-center space-x-1 text-teal-300 font-medium" :title="`恐惧度: ${character.metrics.fear}/100`">
          <EyeOutlined class="text-[NaNpx] text-teal-400" />
          <span>恐惧 {{ character.metrics.fear }}</span>
        </div>

        <!-- Obedience -->
        <div class="flex items-center space-x-1 text-amber-300 font-medium" :title="`服从度: ${character.metrics.obedience}/100`">
          <LockOutlined class="text-[NaNpx] text-amber-400" />
          <span>服从 {{ character.metrics.obedience }}</span>
        </div>

        <!-- Trust -->
        <div class="flex items-center space-x-1 text-teal-300 font-medium" :title="`信任度: ${character.metrics.trust}/100`">
          <SafetyOutlined class="text-[NaNpx] text-teal-400" />
          <span>信任 {{ character.metrics.trust }}</span>
        </div>
      </div>

      <div class="flex items-center space-x-2">
        <div class="hidden md:flex items-center space-x-1.5 px-2.5 py-1 rounded-full bg-gray-900 border border-gray-800 text-[11px] text-gray-400">
          <span
            class="w-1.5 h-1.5 rounded-full"
            :class="isGenerating ? 'bg-amber-400 animate-ping' : 'bg-emerald-400'"
          ></span>
          <span>{{ isGenerating ? '角色正在构思...' : (settings?.mock_mode || !settings?.api_key ? '拟真角色互动' : settings?.model) }}</span>
        </div>

        <!-- Export Character -->
        <button
          @click="handleExportCharacter"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-emerald-950/60 hover:bg-emerald-900/80 border border-emerald-800/60 text-emerald-200 text-xs font-semibold transition-all shadow-sm"
          title="导出为标准酒馆卡 (.character.json)"
        >
          <DownloadOutlined class="text-[NaNpx]" />
          <span class="hidden sm:inline">导出角色</span>
        </button>

        <!-- Edit Character Settings -->
        <button
          @click="emit('edit-character', character)"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-rose-950/60 hover:bg-rose-900/80 border border-rose-800/60 text-rose-200 text-xs font-semibold transition-all shadow-sm"
          title="编辑角色人设、背景与问候语"
        >
          <EditOutlined class="text-[NaNpx]" />
          <span class="hidden sm:inline">编辑角色设定</span>
        </button>

        <button
          @click="handleResetChat"
          class="p-2 rounded-xl text-gray-400 hover:text-amber-400 hover:bg-gray-800/80 transition-colors"
          title="重置当前角色对话"
        >
          <ReloadOutlined class="text-[NaNpx]" />
        </button>

        <button
          @click="emit('open-settings')"
          class="p-2 rounded-xl text-gray-400 hover:text-white bg-gray-900 border border-gray-800 hover:border-gray-700 transition-colors"
          title="配置 API Key"
        >
          <SettingOutlined class="text-[NaNpx]" />
        </button>
      </div>
    </header>

    <!-- Message Bubbles Scroll Area -->
    <div
      ref="messagesContainer"
      @scroll="handleMessageScroll"
      class="flex-1 overflow-y-auto px-2 md:px-6 py-4 space-y-2 select-text"
    >
      <div v-if="hasOlderMessages || isLoadingOlderMessages || olderMessagesError" class="mx-auto my-2 flex max-w-3xl flex-col items-center gap-2">
        <button
          v-if="hasOlderMessages && !isLoadingOlderMessages"
          @click="loadOlderMessages"
          class="rounded-xl border border-teal-800/60 bg-teal-950/50 px-4 py-2 text-xs font-semibold text-teal-200 hover:bg-teal-900/70"
        >
          {{ olderMessagesError ? '重试加载更早消息' : '加载更早消息' }}
        </button>
        <span v-if="isLoadingOlderMessages" class="text-xs text-gray-400">正在加载更早消息…</span>
        <span v-if="olderMessagesError" role="alert" class="text-xs text-rose-300">{{ olderMessagesError }}</span>
      </div>

      <!-- Opening Scenario Banner -->
      <div v-if="character.scenario" class="max-w-3xl mx-auto my-3 p-4 rounded-2xl bg-[#141824]/80 border border-rose-900/30 shadow-lg text-xs space-y-1.5">
        <div class="flex items-center space-x-2 text-rose-300 font-bold">
          <BulbOutlined class="text-[NaNpx]" />
          <span>【当前情境设定】: {{ character.scenario_title || character.name }}</span>
        </div>
        <p class="text-gray-300 leading-relaxed">
          {{ character.scenario }}
        </p>
      </div>

      <div v-if="isChatLoading" class="mx-auto my-4 max-w-3xl rounded-2xl border border-gray-800 bg-[#141824]/80 px-4 py-3 text-xs text-gray-400">
        正在加载聊天记录…
      </div>
      <div v-else-if="chatLoadError" role="alert" class="mx-auto my-4 flex max-w-3xl items-center justify-between gap-4 rounded-2xl border border-rose-800/60 bg-rose-950/30 px-4 py-3 text-xs">
        <div><strong class="block text-rose-200">聊天记录暂时无法加载</strong><span class="text-rose-100/70">{{ chatLoadError }}</span></div>
        <button @click="loadChat" class="shrink-0 rounded-xl bg-rose-700 px-3 py-2 font-semibold text-white hover:bg-rose-600">重试</button>
      </div>

      <!-- Messages -->
      <ChatBubble
        v-for="(msg, idx) in messages"
        :key="msg.id || idx"
        :message="msg"
        :character="character"
        :user-persona="settings?.user_persona || '旅行者'"
        :is-streaming="isGenerating && idx === messages.length - 1 && msg.role === 'assistant'"
        :is-generating="isGenerating"
        @swipe="(index) => handleSwipeNav(msg.id, index)"
        @reswipe="handleReswipe"
        @edit="handleEditMessage"
        @delete="handleDeleteMessage"
      />
    </div>

    <!-- Bottom Input Dock -->
    <div class="shrink-0 p-3 md:p-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] bg-[#0d1a22]/95 border-t border-slate-700/50 backdrop-blur-md shadow-lg shadow-black/30">
      <div class="max-w-4xl mx-auto flex items-end gap-2.5">
        <div class="flex-1 bg-[#171a27] border border-gray-800 focus-within:border-rose-500/70 rounded-2xl p-2.5 shadow-inner transition-colors select-text">
          <textarea
            v-model="inputMessage"
            @keydown="handleKeydown"
            rows="2"
            :disabled="isGenerating || isChatLoading || !activeChat"
            :placeholder="`以【${settings?.user_persona || '旅行者'}】的身份与 ${character.name} 对话 (Enter发送，Shift+Enter换行)...`"
            class="w-full bg-transparent resize-none text-base sm:text-sm text-gray-100 placeholder-gray-500 focus:outline-none select-text"
          ></textarea>
        </div>

        <div class="flex items-center space-x-1.5 pb-0.5">
          <button
            v-if="isGenerating"
            @click="handleStop"
            class="px-3 py-3 rounded-2xl bg-rose-600 hover:bg-rose-500 text-white font-medium text-xs flex items-center gap-1.5 shadow-lg shadow-rose-900/30 transition-all"
            title="终止当前生成"
          >
            <PoweroffOutlined class="text-[NaNpx] fill-white" />
            <span class="hidden sm:inline">终止</span>
          </button>

          <button
            v-else
            @click="() => handleSend()"
            :disabled="!inputMessage.trim() || isChatLoading || !activeChat"
            class="px-4 py-3 rounded-2xl bg-teal-600 hover:bg-teal-500 disabled:opacity-40 text-white font-semibold text-xs flex items-center gap-1.5 shadow-lg shadow-teal-900/30 transition-all"
            title="发送对话"
          >
            <SendOutlined class="text-[NaNpx]" />
            <span class="hidden sm:inline">发送</span>
          </button>

          <button
            v-if="!isGenerating && !inputMessage.trim() && messages.length > 0"
            @click="() => handleSend('')"
            class="px-3 py-3 rounded-2xl bg-gray-800 hover:bg-gray-700 text-rose-300 font-medium text-xs flex items-center gap-1.5 border border-gray-700/60 shadow transition-all"
            title="让角色继续叙述"
          >
            <PlayCircleOutlined class="text-[NaNpx] fill-current" />
            <span class="hidden sm:inline">继续</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
