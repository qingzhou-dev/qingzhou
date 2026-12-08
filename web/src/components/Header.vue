<script setup lang="ts">
import { computed } from 'vue'
import type { Character, Settings as SettingsType } from '../types'
import { PhArrowLeft, PhGear, PhArrowsClockwise, PhLightbulb, PhCpu } from '@phosphor-icons/vue'
import { avatarFor } from '../utils/avatar'

const props = defineProps<{
  activeCharacter: Character | null
  settings: SettingsType | null
  isGenerating: boolean
}>()

const emit = defineEmits<{
  (e: 'back-to-hall'): void
  (e: 'open-settings'): void
  (e: 'reset-chat'): void
}>()

const statusText = computed(() => {
  if (props.isGenerating) return '正在推演剧情...'
  if (props.settings?.mock_mode || !props.settings?.api_key) return '拟真演播模式'
  return `${props.settings?.model || '已连接'}`
})
</script>

<template>
  <header class="h-16 border-b border-gray-800 bg-[#0d1a22]/90 backdrop-blur-md px-4 md:px-6 flex items-center justify-between select-none z-30">
    <!-- Left: Back to Hall & Active Scenario Info -->
    <div class="flex items-center space-x-3">
      <!-- Back to Scenarios Hall Button -->
      <button
        @click="emit('back-to-hall')"
        class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-gray-800/80 hover:bg-gray-700 text-gray-200 text-xs font-semibold border border-gray-700/60 transition-all shadow-sm group"
        title="返回剧本大厅选择其他剧本"
      >
        <PhArrowLeft class="text-[16px] text-teal-400 group-hover:-translate-x-0.5 transition-transform" />
        <span>剧本大厅</span>
      </button>

      <div class="h-5 w-[1px] bg-gray-800 mx-1 hidden sm:block"></div>

      <!-- Current Scenario & Character Badge -->
      <div class="flex items-center space-x-2.5">
        <img
          v-if="activeCharacter?.avatar"
          :src="avatarFor(activeCharacter.avatar, activeCharacter.name)"
          :alt="activeCharacter.name"
          class="w-8 h-8 rounded-xl object-cover ring-1 ring-teal-500/50 shadow-md"
        />
        <div v-else class="w-8 h-8 rounded-xl bg-teal-900/60 flex items-center justify-center text-xs">
          <PhCpu class="text-[16px] text-teal-300" />
        </div>

        <div class="flex flex-col">
          <div class="flex items-center space-x-2">
            <h2 class="text-xs md:text-sm font-bold text-gray-100 truncate max-w-[200px] md:max-w-md">
              {{ activeCharacter?.scenario_title || activeCharacter?.name }}
            </h2>
            <span class="hidden md:inline px-1.5 py-0.5 rounded bg-teal-950/70 border border-teal-800/40 text-[10px] text-teal-300">
              {{ activeCharacter?.name }}
            </span>
          </div>
          <span class="text-[10px] text-gray-400 line-clamp-1 max-w-sm hidden sm:block">
            {{ activeCharacter?.scenario || activeCharacter?.personality }}
          </span>
        </div>
      </div>
    </div>

    <!-- Right: Status, Reset & Settings -->
    <div class="flex items-center space-x-2.5">
      <!-- Status Badge -->
      <div class="hidden sm:flex items-center space-x-1.5 px-2.5 py-1 rounded-full bg-gray-900/90 border border-gray-800 text-[11px] text-gray-400">
        <span
          class="w-1.5 h-1.5 rounded-full"
          :class="isGenerating ? 'bg-amber-400 animate-ping' : 'bg-emerald-400'"
        ></span>
        <span>{{ statusText }}</span>
      </div>

      <!-- Reset Scenario Chat -->
      <button
        @click="emit('reset-chat')"
        class="flex items-center space-x-1 px-2.5 py-1.5 rounded-xl text-gray-400 hover:text-amber-400 hover:bg-gray-800/80 border border-transparent hover:border-gray-700/60 transition-colors text-xs font-medium"
        title="重置当前剧本剧情重新开局"
      >
        <PhArrowsClockwise class="text-[14px]" />
        <span class="hidden md:inline">重置剧本</span>
      </button>

      <!-- Settings Button -->
      <button
        @click="emit('open-settings')"
        class="p-2 rounded-xl text-gray-400 hover:text-white bg-gray-900 border border-gray-800 hover:border-gray-700 transition-colors"
        title="配置 API Key / 模型"
      >
        <PhGear class="text-[16px]" />
      </button>
    </div>
  </header>
</template>
