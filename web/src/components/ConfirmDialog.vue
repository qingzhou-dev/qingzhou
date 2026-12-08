<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { WarningOutlined, CloseOutlined } from '@ant-design/icons-vue'
import { pendingConfirm, resolveConfirm } from '../confirm'

const options = pendingConfirm
const confirmButton = ref<HTMLButtonElement | null>(null)

const confirmLabel = computed(() => options.value?.confirmLabel || '确认')
const cancelLabel = computed(() => options.value?.cancelLabel || '取消')

function cancel() {
  resolveConfirm(false)
}

function accept() {
  resolveConfirm(true)
}

function handleKeydown(event: KeyboardEvent) {
  if (!options.value) return
  if (event.key === 'Escape') {
    event.preventDefault()
    cancel()
  } else if (event.key === 'Enter') {
    event.preventDefault()
    accept()
  }
}

watch(
  options,
  async (value) => {
    if (!value) return
    await nextTick()
    confirmButton.value?.focus()
  },
  { immediate: true }
)

onMounted(() => window.addEventListener('keydown', handleKeydown))
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))
</script>

<template>
  <transition
    enter-active-class="transition duration-150 ease-out"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition duration-100 ease-in"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div
      v-if="options"
      class="fixed inset-0 z-[120] flex items-center justify-center bg-black/70 backdrop-blur-sm p-4 select-none"
      role="dialog"
      aria-modal="true"
      :aria-label="options.title"
      @click.self="cancel"
    >
      <div class="w-full max-w-md rounded-3xl border border-rose-900/50 bg-gradient-to-b from-[#1a1520] to-[#0f1a22] shadow-2xl shadow-black/60 overflow-hidden">
        <div class="flex items-start gap-3 px-6 pt-5">
          <div class="w-10 h-10 rounded-2xl bg-rose-950/70 border border-rose-700/60 flex items-center justify-center shrink-0">
            <WarningOutlined class="text-[NaNpx] text-rose-400" />
          </div>
          <div class="min-w-0 flex-1">
            <h3 class="text-sm font-bold text-white">{{ options.title }}</h3>
            <p v-if="options.detail" class="text-[11px] text-gray-400 mt-0.5 truncate">{{ options.detail }}</p>
          </div>
          <button
            @click="cancel"
            class="p-1.5 rounded-lg text-gray-500 hover:text-white hover:bg-white/10 transition-colors shrink-0"
            title="取消 (Esc)"
          >
            <CloseOutlined class="text-[NaNpx]" />
          </button>
        </div>

        <p class="px-6 pt-4 text-sm leading-relaxed text-gray-300 select-text">{{ options.message }}</p>

        <p v-if="options.warning" class="mx-6 mt-4 rounded-xl border border-rose-800/60 bg-rose-950/40 px-3 py-2 text-[11px] leading-relaxed text-rose-200">
          {{ options.warning }}
        </p>

        <div class="flex items-center justify-end gap-2.5 px-6 py-5">
          <button
            @click="cancel"
            class="px-4 py-2 rounded-xl bg-[#1b2030] border border-gray-700 text-xs font-semibold text-gray-300 hover:bg-[#232a3d] transition-colors"
          >
            {{ cancelLabel }}
          </button>
          <button
            ref="confirmButton"
            @click="accept"
            class="px-4 py-2 rounded-xl bg-rose-600 border border-rose-500 text-xs font-bold text-white shadow-lg shadow-rose-950/40 hover:bg-rose-500 transition-colors"
          >
            {{ confirmLabel }}
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>
