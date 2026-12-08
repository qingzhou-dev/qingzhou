<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Message, Character } from '../types'
import { PhCaretLeft, PhCaretRight, PhArrowsClockwise, PhPencilSimple, PhTrash, PhCheck, PhX, PhUser, PhCpu } from '@phosphor-icons/vue'
import { avatarFor } from '../utils/avatar'

const props = defineProps<{
  message: Message
  character: Character | null
  userPersona: string
  isStreaming?: boolean
  isGenerating?: boolean
}>()

const emit = defineEmits<{
  (e: 'swipe', index: number): void
  (e: 'reswipe', msgId: string): void
  (e: 'edit', msgId: string, content: string): void
  (e: 'delete', msgId: string): void
}>()

const isEditing = ref(false)
const editContent = ref('')

const isAssistant = computed(() => props.message.role === 'assistant')
const swipesCount = computed(() => props.message.swipes?.length || 1)
const currentSwipe = computed(() => props.message.current_swipe_index ?? 0)

function startEdit() {
  editContent.value = props.message.content
  isEditing.value = true
}

function saveEdit() {
  if (editContent.value.trim() !== '') {
    emit('edit', props.message.id, editContent.value)
  }
  isEditing.value = false
}

function cancelEdit() {
  isEditing.value = false
}

function prevSwipe() {
  if (currentSwipe.value > 0) {
    emit('swipe', currentSwipe.value - 1)
  }
}

function nextSwipe() {
  if (currentSwipe.value < swipesCount.value - 1) {
    emit('swipe', currentSwipe.value + 1)
  }
}

// Convert markdown italic actions (*whispers*) into HTML tags for styling
function formatContent(text: string): string {
  if (!text) return ''
  // Escape basic HTML
  let escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')

  // Replace *action* with <em>*action*</em>
  escaped = escaped.replace(/\*([^*]+)\*/g, '<em class="text-amber-300/90 font-serif italic text-[0.96em]">$1</em>')

  // Convert newlines to paragraphs
  return escaped.replace(/\n\n/g, '<br/><br/>').replace(/\n/g, '<br/>')
}

const emotionLabelMap: Record<string, { label: string; color: string }> = {
  happy: { label: '开心', color: 'bg-emerald-950/80 text-emerald-400 border-emerald-800/40' },
  smug: { label: '得意', color: 'bg-amber-950/80 text-amber-300 border-amber-800/40' },
  blush: { label: '脸红', color: 'bg-rose-950/80 text-rose-300 border-rose-800/40' },
  cold: { label: '冷淡', color: 'bg-cyan-950/80 text-cyan-300 border-cyan-800/40' },
  alert: { label: '警惕', color: 'bg-red-950/80 text-red-400 border-red-800/40' },
  thoughtful: { label: '沉思', color: 'bg-indigo-950/80 text-indigo-300 border-indigo-800/40' },
  calm: { label: '冷静', color: 'bg-slate-800 text-slate-300 border-slate-700' },
}

const emotionBadge = computed(() => {
  if (!props.message.emotion || props.message.emotion === 'neutral') return null
  return emotionLabelMap[props.message.emotion] || { label: props.message.emotion, color: 'bg-gray-800 text-gray-300' }
})
</script>

<template>
  <div
    class="flex w-full py-2.5 px-4 group transition-colors"
    :class="isAssistant ? 'justify-start' : 'justify-end'"
  >
    <div
      class="flex max-w-[88%] md:max-w-[78%] gap-3"
      :class="isAssistant ? 'flex-row' : 'flex-row-reverse'"
    >
      <!-- Avatar -->
      <div class="flex-shrink-0 mt-0.5">
        <template v-if="isAssistant">
          <img
            v-if="character?.avatar"
            :src="avatarFor(character.avatar, character.name)"
            :alt="character.name"
            class="w-9 h-9 rounded-xl object-cover ring-1 ring-teal-500/40 shadow-md"
          />
          <div v-else class="w-9 h-9 rounded-xl bg-teal-900/60 flex items-center justify-center ring-1 ring-teal-500/40">
            <PhCpu class="text-[20px] text-teal-300" />
          </div>
        </template>
        <template v-else>
          <div class="w-9 h-9 rounded-xl bg-gradient-to-tr from-rose-600 to-amber-600 flex items-center justify-center shadow-md">
            <PhUser class="text-[20px] text-white" />
          </div>
        </template>
      </div>

      <!-- Bubble Content Area -->
      <div class="flex flex-col min-w-0" :class="isAssistant ? 'items-start' : 'items-end'">
        <!-- Name & Emotion Header -->
        <div class="flex items-center space-x-2 mb-1 px-1 text-xs">
          <span class="font-medium text-gray-300">
            {{ isAssistant ? (character?.name || '角色') : (userPersona || '你') }}
          </span>

          <span
            v-if="isAssistant && emotionBadge"
            :class="emotionBadge.color"
            class="px-1.5 py-0.5 rounded text-[10px] border"
          >
            {{ emotionBadge.label }}
          </span>

          <span class="text-[10px] text-gray-500">
            {{ new Date(message.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) }}
          </span>
        </div>

        <!-- Main Card Bubble -->
        <div
          class="relative rounded-2xl px-4 py-3 text-sm leading-relaxed shadow-lg backdrop-blur-sm transition-all"
          :class="[
            isAssistant
              ? 'bg-[#101a22]/90 border border-slate-700/60 text-gray-100 rounded-tl-sm'
              : 'bg-[#12303a] border border-teal-500/30 text-gray-100 rounded-tr-sm'
          ]"
        >
          <!-- Editing Mode -->
          <div v-if="isEditing" class="space-y-2 w-full min-w-[280px]">
            <textarea
              id="chat-edit-textarea"
              v-model="editContent"
              rows="4"
              aria-label="编辑消息内容"
              class="w-full rounded-lg bg-gray-900/90 border border-gray-700 p-2 text-sm text-gray-100 focus:outline-none focus:border-teal-500"
            ></textarea>
            <div class="flex justify-end space-x-2">
              <button
                @click="cancelEdit"
                class="px-2 py-1 rounded text-xs text-gray-400 hover:bg-gray-800 flex items-center gap-1"
              >
                <PhX class="text-[14px]" /> 取消
              </button>
              <button
                @click="saveEdit"
                class="px-2.5 py-1 rounded text-xs bg-teal-600 hover:bg-teal-500 text-white font-medium flex items-center gap-1"
              >
                <PhCheck class="text-[14px]" /> 保存
              </button>
            </div>
          </div>

          <!-- Normal Display Mode -->
          <div v-else>
            <div
              class="rp-content break-words whitespace-pre-wrap select-text font-normal"
              v-html="formatContent(message.content)"
            ></div>

            <!-- Streaming typing cursor indicator -->
            <span
              v-if="isStreaming"
              class="inline-block w-1.5 h-4 ml-1 bg-teal-400 animate-pulse align-middle"
            ></span>
          </div>
        </div>

        <!-- Toolbar (Swipe navigation & actions) -->
        <div
          v-if="!isEditing"
          class="flex items-center space-x-1.5 mt-1 px-1 opacity-0 group-hover:opacity-100 transition-opacity text-gray-400"
        >
          <!-- Swipes Pager (Only for Assistant) -->
          <div
            v-if="isAssistant && swipesCount > 1"
            class="flex items-center space-x-1 bg-gray-900/80 px-1.5 py-0.5 rounded-md border border-gray-800 text-[11px]"
          >
            <button
              @click="prevSwipe"
              :disabled="currentSwipe <= 0"
              class="p-0.5 rounded hover:text-white disabled:opacity-30 disabled:cursor-not-allowed"
              title="上一分支"
            >
              <PhCaretLeft class="text-[12px]" />
            </button>
            <span class="text-gray-300 font-mono">{{ currentSwipe + 1 }}/{{ swipesCount }}</span>
            <button
              @click="nextSwipe"
              :disabled="currentSwipe >= swipesCount - 1"
              class="p-0.5 rounded hover:text-white disabled:opacity-30 disabled:cursor-not-allowed"
              title="下一分支"
            >
              <PhCaretRight class="text-[12px]" />
            </button>
          </div>

          <!-- Reswipe / Regenerate (Only for Assistant) -->
          <button
            v-if="isAssistant"
            @click="emit('reswipe', message.id)"
            :disabled="isGenerating"
            class="p-1 rounded hover:bg-gray-800 hover:text-teal-300 transition-colors disabled:opacity-40"
            title="生成新的替代回答 (Swipe)"
          >
            <PhArrowsClockwise class="text-[14px]" />
          </button>

          <!-- Edit Button -->
          <button
            @click="startEdit"
            class="p-1 rounded hover:bg-gray-800 hover:text-indigo-300 transition-colors"
            title="编辑内容"
          >
            <PhPencilSimple class="text-[14px]" />
          </button>

          <!-- Delete Button -->
          <button
            @click="emit('delete', message.id)"
            class="p-1 rounded hover:bg-gray-800 hover:text-rose-400 transition-colors"
            title="删除此消息"
          >
            <PhTrash class="text-[14px]" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
