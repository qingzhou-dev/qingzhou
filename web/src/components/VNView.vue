<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Message, Character } from '../types'
import { PhCaretLeft, PhCaretRight, PhArrowsClockwise, PhPaperPlane, PhClock, PhLightbulb, PhCpu } from '@phosphor-icons/vue'
import { avatarFor } from '../utils/avatar'

const props = defineProps<{
  messages: Message[]
  character: Character | null
  userPersona: string
  isGenerating: boolean
}>()

const emit = defineEmits<{
  (e: 'send', text: string): void
  (e: 'swipe', msgId: string, index: number): void
  (e: 'reswipe', msgId: string): void
}>()

const inputMessage = ref('')
const showLogDrawer = ref(false)

// In VN mode, we focus on the current/latest assistant message, but allow browsing backwards
const currentMsgIndex = ref<number>(-1)

const displayIndex = computed(() => {
  if (props.messages.length === 0) return -1
  if (currentMsgIndex.value < 0 || currentMsgIndex.value >= props.messages.length) {
    return props.messages.length - 1
  }
  return currentMsgIndex.value
})

const currentMessage = computed<Message | null>(() => {
  if (displayIndex.value >= 0 && displayIndex.value < props.messages.length) {
    return props.messages[displayIndex.value]
  }
  return null
})

const isAssistant = computed(() => currentMessage.value?.role === 'assistant')

function handlePrev() {
  if (displayIndex.value > 0) {
    currentMsgIndex.value = displayIndex.value - 1
  }
}

function handleNext() {
  if (displayIndex.value < props.messages.length - 1) {
    currentMsgIndex.value = displayIndex.value + 1
  }
}

function handleSend() {
  if (inputMessage.value.trim() && !props.isGenerating) {
    const text = inputMessage.value
    inputMessage.value = ''
    currentMsgIndex.value = -1 // Reset to latest on send
    emit('send', text)
  }
}

function formatVNText(text: string): string {
  if (!text) return ''
  let escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')

  escaped = escaped.replace(/\*([^*]+)\*/g, '<span class="text-amber-300 font-serif italic">$1</span>')
  return escaped.replace(/\n\n/g, '<br/><br/>').replace(/\n/g, '<br/>')
}

// Background scene generator based on character tags/personality
const sceneBackdrop = computed(() => {
  if (props.character?.id === 'char_aria') {
    return 'https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=1600&q=80' // magical observatory
  }
  if (props.character?.id === 'char_ghost') {
    return 'https://images.unsplash.com/photo-1508739773434-c26b3d09e071?auto=format&fit=crop&w=1600&q=80' // cyberpunk neon city
  }
  return 'https://images.unsplash.com/photo-1543007630-9710e4a00a20?auto=format&fit=crop&w=1600&q=80' // warm wooden tavern
})
</script>

<template>
  <div class="relative w-full h-full flex flex-col justify-between overflow-hidden select-none bg-black">
    <!-- Fullscreen Backdrop Image with atmospheric overlays -->
    <div
      class="absolute inset-0 bg-cover bg-center transition-all duration-1000 scale-105 filter brightness-[0.45] contrast-110"
      :style="{ backgroundImage: `url(${sceneBackdrop})` }"
    ></div>

    <!-- Gradient vignettes -->
    <div class="absolute inset-0 bg-gradient-to-t from-black via-black/40 to-transparent pointer-events-none"></div>
    <div class="absolute inset-0 bg-gradient-to-b from-black/60 via-transparent to-black pointer-events-none"></div>

    <!-- Center Stage: Character Sprite & Emotion Display -->
    <div class="relative z-10 flex-1 flex items-center justify-center pointer-events-none pb-28">
      <div class="relative flex flex-col items-center animate-fade-in group pointer-events-auto">
        <!-- Floating emotion badge -->
        <div
          v-if="currentMessage?.emotion && currentMessage.emotion !== 'neutral'"
          class="mb-3 px-3 py-1 rounded-full bg-teal-900/80 border border-teal-500/50 text-xs font-semibold text-teal-200 backdrop-blur-md shadow-lg shadow-teal-900/40 flex items-center gap-1.5"
        >
          <PhLightbulb class="text-[14px] text-teal-300" />
          <span>{{ currentMessage.emotion }}</span>
        </div>

        <!-- Sprite Box -->
        <div class="relative w-48 h-48 md:w-64 md:h-64 rounded-3xl overflow-hidden ring-2 ring-teal-500/40 shadow-2xl shadow-teal-950/80 bg-gray-900/70 backdrop-blur-sm transition-transform duration-500 hover:scale-105">
          <img
            v-if="character?.avatar"
            :src="avatarFor(character.avatar, character.name)"
            :alt="character.name"
            class="w-full h-full object-cover object-top"
          />
          <div v-else class="w-full h-full flex items-center justify-center">
            <PhCpu class="text-[80px] text-teal-400" />
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom ADV Dialogue Box -->
    <div class="relative z-20 w-full max-w-4xl mx-auto px-4 pb-4">
      <div class="bg-[#0f1a22]/95 border border-teal-500/30 rounded-2xl shadow-2xl backdrop-blur-xl p-5 flex flex-col space-y-3">
        <!-- Dialogue Header: Nameplate & Controls -->
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-2">
            <div class="px-3.5 py-1 rounded-lg bg-gradient-to-r from-teal-800 to-indigo-800 text-teal-100 font-bold text-sm tracking-wide shadow-md ring-1 ring-teal-400/40">
              {{ isAssistant ? (character?.name || '角色') : (userPersona || '你') }}
            </div>
            <span class="text-xs text-gray-400 font-mono">
              [{{ displayIndex + 1 }}/{{ messages.length }}]
            </span>
          </div>

          <!-- History & Navigation Controls -->
          <div class="flex items-center space-x-1">
            <button
              @click="showLogDrawer = true"
              class="px-2.5 py-1 rounded-md text-xs text-gray-300 bg-gray-800/80 hover:bg-gray-700 flex items-center gap-1 transition-colors"
              title="查看历史剧情日志"
            >
              <PhClock class="text-[14px]" /> 历史Log
            </button>
            <button
              @click="handlePrev"
              :disabled="displayIndex <= 0"
              class="p-1 rounded-md bg-gray-800/80 hover:bg-gray-700 text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
              title="上一句"
            >
              <PhCaretLeft class="text-[16px]" />
            </button>
            <button
              @click="handleNext"
              :disabled="displayIndex >= messages.length - 1"
              class="p-1 rounded-md bg-gray-800/80 hover:bg-gray-700 text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
              title="下一句"
            >
              <PhCaretRight class="text-[16px]" />
            </button>
            <button
              v-if="isAssistant && currentMessage"
              @click="emit('reswipe', currentMessage.id)"
              :disabled="isGenerating"
              class="p-1 rounded-md bg-teal-900/60 hover:bg-teal-800 text-teal-200 disabled:opacity-30"
              title="重绘此句 (Swipe)"
            >
              <PhArrowsClockwise class="text-[16px]" />
            </button>
          </div>
        </div>

        <!-- Dialogue Content Body -->
        <div class="min-h-[85px] max-h-36 overflow-y-auto text-gray-100 text-sm md:text-base leading-relaxed tracking-wide font-normal">
          <div
            v-if="currentMessage"
            class="rp-content"
            v-html="formatVNText(currentMessage.content)"
          ></div>
          <div v-else class="text-gray-500 italic text-center py-6">
            暂无对话，输入下方消息开启冒险...
          </div>
        </div>

        <!-- Quick Interaction Input Bar -->
        <div class="pt-2 border-t border-gray-800/80 flex items-center space-x-2">
          <input
            v-model="inputMessage"
            @keydown.enter="handleSend"
            type="text"
            :disabled="isGenerating"
            :placeholder="`对 ${character?.name || '角色'} 说些什么... (按回车发送)`"
            class="flex-1 bg-gray-950/70 border border-gray-800 rounded-xl px-4 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:border-teal-500 transition-colors"
          />
          <button
            @click="handleSend"
            :disabled="isGenerating || !inputMessage.trim()"
            class="px-4 py-2 bg-gradient-to-r from-teal-600 to-indigo-600 hover:from-teal-500 hover:to-indigo-500 disabled:opacity-40 rounded-xl text-white font-medium text-xs flex items-center gap-1.5 shadow-md shadow-teal-900/30 transition-all"
          >
            <PhPaperPlane class="text-[14px]" />
            <span>推进</span>
          </button>
        </div>
      </div>
    </div>

    <!-- History Backlog Drawer -->
    <div
      v-if="showLogDrawer"
      class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex justify-end"
      @click.self="showLogDrawer = false"
    >
      <div class="w-full max-w-lg h-full bg-[#11141e] border-l border-gray-800 flex flex-col p-6 shadow-2xl">
        <div class="flex items-center justify-between pb-4 border-b border-gray-800">
          <h3 class="font-bold text-gray-100 text-base flex items-center gap-2">
            <PhClock class="text-[16px] text-teal-400" /> 对话回放日志 (Backlog)
          </h3>
          <button
            @click="showLogDrawer = false"
            class="text-gray-400 hover:text-white text-sm px-2 py-1 rounded bg-gray-800/80"
          >
            关闭
          </button>
        </div>
        <div class="flex-1 overflow-y-auto space-y-4 py-4 pr-1">
          <div
            v-for="(m, i) in messages"
            :key="m.id"
            class="p-3 rounded-xl border text-xs leading-relaxed"
            :class="m.role === 'assistant' ? 'bg-[#101a22] border-gray-800 text-gray-200' : 'bg-teal-950/30 border-teal-900/40 text-teal-200'"
          >
            <div class="font-bold text-[11px] mb-1 text-gray-400">
              #{{ i + 1 }} {{ m.role === 'assistant' ? character?.name : userPersona }}
            </div>
            <div v-html="formatVNText(m.content)"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
