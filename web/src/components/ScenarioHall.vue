<script setup lang="ts">
import { ref, computed } from 'vue'
import type { World, Character, Settings } from '../types'
import { BulbOutlined, UploadOutlined, SettingOutlined, CompassOutlined, EnvironmentOutlined, TeamOutlined, InboxOutlined, ClockCircleOutlined, RightOutlined, ReloadOutlined, DeleteOutlined, TagOutlined, CheckCircleOutlined, ApiOutlined, EditOutlined, PlusOutlined, DownloadOutlined } from '@ant-design/icons-vue'
import * as api from '../api'

const props = defineProps<{
  worlds: World[]
  characters: Character[]
  settings: Settings | null
  settingsError?: string | null
  worldsError?: string | null
  charactersError?: string | null
  worldSelectionError?: string | null
}>()

const emit = defineEmits<{
  (e: 'select-world', world: World): void
  (e: 'select-character', char: Character): void
  (e: 'upload-card', file: File): void
  (e: 'delete-world', worldId: string): void
  (e: 'delete-character', charId: string): void
  (e: 'reset-world', world: World): void
  (e: 'reset-character', char: Character): void
  (e: 'open-settings'): void
  (e: 'retry-settings'): void
  (e: 'retry-worlds'): void
  (e: 'retry-characters'): void
  (e: 'retry-world-selection'): void
  (e: 'create-world'): void
  (e: 'edit-world', world: World): void
  (e: 'create-character'): void
  (e: 'edit-character', char: Character): void
}>()

// Mode toggle in Hall: 'worlds' (开放大世界) | 'characters' (独立角色剧本)
const activeTab = ref<'worlds' | 'characters'>('worlds')
const selectedTag = ref<string>('全部')
const fileInput = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)

// Collect all unique tags depending on active tab
const allTags = computed(() => {
  const set = new Set<string>()
  if (activeTab.value === 'worlds') {
    props.worlds.forEach((w) => w.tags?.forEach((t) => set.add(t)))
  } else {
    props.characters.forEach((c) => c.tags?.forEach((t) => set.add(t)))
  }
  return ['全部', ...Array.from(set)]
})

const filteredWorlds = computed(() => {
  if (selectedTag.value === '全部') return props.worlds
  return props.worlds.filter((w) => w.tags?.includes(selectedTag.value))
})

const filteredCharacters = computed(() => {
  if (selectedTag.value === '全部') return props.characters
  return props.characters.filter((c) => c.tags?.includes(selectedTag.value))
})

function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    emit('upload-card', target.files[0])
    target.value = ''
  }
}

function handleDrop(e: DragEvent) {
  isDragging.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    emit('upload-card', e.dataTransfer.files[0])
  }
}

function handleExportWorld(world: World, e: Event) {
  e.stopPropagation()
  api.downloadWorldPackage(world.id, 'json', world.title)
}

function handleExportCharacter(char: Character, e: Event) {
  e.stopPropagation()
  api.downloadCharacterCard(char.id, 'json', char.name)
}
</script>

<template>
  <div class="flex-1 min-h-0 overflow-y-auto bg-[#0b1219] text-gray-100 flex flex-col select-none">
    <!-- Top Header in Hall -->
    <header class="border-b border-gray-800/80 px-4 md:px-6 py-2.5 md:py-0 h-auto md:h-16 flex flex-col md:flex-row md:items-center justify-between gap-3 bg-[#0d1a22]/85 backdrop-blur-md sticky top-0 z-20">
      <div class="flex items-center justify-between w-full md:w-auto">
        <div class="flex items-center space-x-2.5">
          <div class="w-8 h-8 md:w-9 md:h-9 rounded-xl bg-teal-950/80 border border-teal-600/40 flex items-center justify-center shadow-lg shadow-teal-900/20">
            <CompassOutlined class="text-[NaNpx] md:w-5 md:h-5 text-teal-300" />
          </div>
          <div>
            <h1 class="font-bold text-sm md:text-base text-gray-100">
              卿舟 <span class="text-teal-300">Qingzhou</span> · 世界引擎
            </h1>
            <p class="text-[10px] text-gray-400 hidden xs:block">开放大世界探索 & 独立角色剧本双模驱动</p>
          </div>
        </div>

        <!-- Mobile Actions on top-right -->
        <div class="flex items-center space-x-1.5 md:hidden">
          <button
            @click="fileInput?.click()"
            class="p-2 rounded-xl bg-teal-950/60 border border-teal-800/60 text-teal-200 text-xs"
            title="导入"
          >
            <UploadOutlined class="text-[NaNpx]" />
          </button>
          <button
            @click="activeTab === 'worlds' ? emit('create-world') : emit('create-character')"
            class="p-2 rounded-xl bg-teal-600 text-white text-xs font-semibold"
            title="新建"
          >
            <PlusOutlined class="text-[NaNpx]" />
          </button>
          <button
            @click="emit('open-settings')"
            class="p-2 rounded-xl text-gray-400 hover:text-white bg-gray-900 border border-gray-800"
            title="设置"
          >
            <SettingOutlined class="text-[NaNpx]" />
          </button>
        </div>
      </div>

      <!-- Center Tab Switcher: 开放大世界 vs 独立角色 -->
      <div class="flex items-center justify-center bg-gray-950/80 p-1 rounded-2xl border border-gray-800 shadow-inner w-full md:w-auto">
        <button
          @click="activeTab = 'worlds'; selectedTag = '全部'"
          :class="activeTab === 'worlds' ? 'bg-teal-500/12 text-teal-200 border border-teal-500/25 font-semibold' : 'text-gray-400 hover:text-gray-200 border border-transparent'"
          class="flex-1 md:flex-none flex items-center justify-center space-x-1.5 px-3.5 py-1.5 rounded-xl text-xs transition-all"
        >
          <CompassOutlined class="text-[NaNpx]" />
          <span>开放大世界 ({{ worlds.length }})</span>
        </button>

        <button
          @click="activeTab = 'characters'; selectedTag = '全部'"
          :class="activeTab === 'characters' ? 'bg-rose-500/12 border border-rose-500/30 text-rose-200 font-semibold' : 'text-gray-400 hover:text-gray-200 border border-transparent'"
          class="flex-1 md:flex-none flex items-center justify-center space-x-1.5 px-3.5 py-1.5 rounded-xl text-xs transition-all"
        >
          <CheckCircleOutlined class="text-[NaNpx]" />
          <span>独立角色卡 ({{ characters.length }})</span>
        </button>
      </div>

      <!-- Desktop Right Actions -->
      <div class="hidden md:flex items-center space-x-2.5">
        <!-- Create Button depending on activeTab -->
        <button
          v-if="activeTab === 'worlds'"
          @click="emit('create-world')"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-md transition-all"
        >
          <PlusOutlined class="text-[NaNpx]" />
          <span>新建大世界</span>
        </button>

        <button
          v-else
          @click="emit('create-character')"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-500 text-white text-xs font-semibold shadow-md transition-all"
        >
          <PlusOutlined class="text-[NaNpx]" />
          <span>新建角色</span>
        </button>

        <!-- Import Card -->
        <button
          @click="fileInput?.click()"
          class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-teal-950/60 hover:bg-teal-900/80 border border-teal-800/60 text-teal-200 text-xs font-medium transition-all shadow-sm"
          title="导入青舟大世界规范包 (.world.json) 或 SillyTavern 角色卡 (PNG / JSON)"
        >
          <UploadOutlined class="text-[NaNpx]" />
          <span>导入世界/卡片</span>
        </button>

        <input
          ref="fileInput"
          type="file"
          accept=".json,.png,.world.json"
          class="hidden"
          @change="handleFileChange"
        />

        <!-- Settings Button -->
        <button
          @click="emit('open-settings')"
          class="p-2 rounded-xl text-gray-400 hover:text-white bg-gray-900 border border-gray-800 hover:border-gray-700 transition-colors"
          title="系统与模型配置"
        >
          <SettingOutlined class="text-[NaNpx]" />
        </button>
      </div>
    </header>

    <!-- Main Content Area -->
    <div class="flex-1 max-w-7xl w-full mx-auto p-6 md:p-8 space-y-8">
      <div v-if="settingsError" role="alert" class="flex items-center justify-between gap-4 rounded-2xl border border-amber-700/50 bg-amber-950/30 px-4 py-3 text-sm">
        <div><strong class="block text-amber-200">设置暂时无法加载</strong><span class="text-amber-100/70">{{ settingsError }}</span></div>
        <button @click="emit('retry-settings')" class="shrink-0 rounded-xl bg-amber-700/70 px-3 py-2 text-xs font-semibold text-white hover:bg-amber-600">重试</button>
      </div>

      <!-- Hero Banner -->
      <div class="relative rounded-3xl overflow-hidden border border-slate-700/40 bg-[radial-gradient(ellipse_at_top_right,rgba(45,212,191,0.12),transparent_55%),#0e1a22] p-8">
        <div class="relative z-10 max-w-3xl space-y-3">
          <div class="inline-flex items-center space-x-1.5 px-3 py-1 rounded-full bg-teal-900/50 border border-teal-600/40 text-[11px] text-teal-200 font-medium shadow-sm">
            <BulbOutlined class="text-[NaNpx] text-teal-300" />
            <span>{{ activeTab === 'worlds' ? '开放大世界跑团探索模式' : '独立角色专属剧情与深度对话' }}</span>
          </div>

          <h2 class="text-2xl md:text-3xl font-extrabold text-white tracking-tight">
            {{ activeTab === 'worlds' ? '踏入拥有多地点与在场NPC的宏大世界' : '与你喜爱的角色开启1对1专属羁绊' }}
          </h2>

          <p class="text-sm text-gray-300 leading-relaxed">
            <template v-if="activeTab === 'worlds'">
              在<strong>开放大世界</strong>中，地下城主 (DM) 将根据你的每个举动实时演进世界。你可以在多个地图区域间转移、直面多名 NPC 的同场交锋、收集行囊道具并做出具有因果影响的抉择。
            </template>
            <template v-else>
              在<strong>独立角色模式</strong>中，你可以体验最原汁原味的酒馆卡角色扮演：沉浸于角色的专属设定、开场白与内心描写中，支持左右 <strong>Swipe 候选分支生成</strong> 与动作高亮。
            </template>
          </p>
        </div>
      </div>

      <div v-if="activeTab === 'worlds' && worldsError" role="alert" class="flex items-center justify-between gap-4 rounded-2xl border border-rose-800/60 bg-rose-950/30 px-4 py-3 text-sm">
        <div><strong class="block text-rose-200">世界列表暂时无法加载</strong><span class="text-rose-100/70">{{ worldsError }}</span></div>
        <button @click="emit('retry-worlds')" class="shrink-0 rounded-xl bg-teal-700 px-3 py-2 text-xs font-semibold text-white hover:bg-teal-600">重试</button>
      </div>
      <div v-if="activeTab === 'worlds' && worldSelectionError" role="alert" class="flex items-center justify-between gap-4 rounded-2xl border border-rose-800/60 bg-rose-950/30 px-4 py-3 text-sm">
        <div><strong class="block text-rose-200">暂时无法进入该世界</strong><span class="text-rose-100/70">{{ worldSelectionError }}</span></div>
        <button @click="emit('retry-world-selection')" class="shrink-0 rounded-xl bg-teal-700 px-3 py-2 text-xs font-semibold text-white hover:bg-teal-600">重试</button>
      </div>
      <div v-if="activeTab === 'characters' && charactersError" role="alert" class="flex items-center justify-between gap-4 rounded-2xl border border-rose-800/60 bg-rose-950/30 px-4 py-3 text-sm">
        <div><strong class="block text-rose-200">角色列表暂时无法加载</strong><span class="text-rose-100/70">{{ charactersError }}</span></div>
        <button @click="emit('retry-characters')" class="shrink-0 rounded-xl bg-rose-700 px-3 py-2 text-xs font-semibold text-white hover:bg-rose-600">重试</button>
      </div>

      <!-- Tag Filters & Dropzone -->
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <!-- Tag pills -->
        <div class="flex items-center space-x-2 overflow-x-auto pb-1 text-xs">
          <span class="text-gray-500 flex items-center gap-1 pl-1">
            <TagOutlined class="text-[NaNpx]" /> 题材:
          </span>
          <button
            v-for="tag in allTags"
            :key="tag"
            @click="selectedTag = tag"
            :class="selectedTag === tag ? 'bg-teal-500/12 border border-teal-500/30 text-teal-200 font-semibold' : 'bg-gray-900/80 text-gray-400 hover:bg-gray-800 hover:text-gray-200 border border-gray-800'"
            class="px-3 py-1.5 rounded-xl transition-all whitespace-nowrap"
          >
            {{ tag }}
          </button>
        </div>

        <div class="text-xs text-gray-400">
          已就绪 <span class="text-teal-300 font-bold">{{ activeTab === 'worlds' ? filteredWorlds.length : filteredCharacters.length }}</span> 个可游玩项目
        </div>
      </div>

      <!-- Quick Import Dropzone -->
      <div
        @dragover.prevent="isDragging = true"
        @dragleave.prevent="isDragging = false"
        @drop.prevent="handleDrop"
        @click="fileInput?.click()"
        :class="isDragging ? 'border-teal-500 bg-teal-950/40' : 'border-gray-800/80 hover:border-teal-500/40 bg-[#0f1a22]/60'"
        class="border-2 border-dashed rounded-2xl py-3 px-6 text-center cursor-pointer transition-all flex items-center justify-center space-x-3 group"
      >
        <UploadOutlined class="text-[NaNpx] text-teal-400 group-hover:scale-110 transition-transform" />
        <span class="text-xs text-gray-300 font-medium">
          点击或拖拽上传 <span class="text-teal-300 font-bold">青舟大世界规范包 (.world.json)</span> 或 <span class="text-rose-300 font-bold">SillyTavern 角色卡 (PNG / JSON)</span>，即插即玩
        </span>
      </div>

      <!-- TAB 1: Open Worlds Grid -->
      <div v-if="activeTab === 'worlds'" class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div
          v-for="world in filteredWorlds"
          :key="world.id"
          @click="emit('select-world', world)"
          class="group rounded-3xl border border-gray-800/90 bg-[#0f1a22] hover:border-teal-500/50 hover:bg-[#131f2a] transition-all duration-300 flex flex-col justify-between overflow-hidden cursor-pointer hover:shadow-lg hover:shadow-teal-950/20"
        >
          <div class="relative h-52 w-full overflow-hidden bg-gray-900">
            <img
              :src="world.cover_image"
              :alt="world.title"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700 filter brightness-90 contrast-105"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-[#0f1a22] via-black/40 to-transparent"></div>

            <div class="absolute top-3 left-3 flex flex-wrap gap-1.5">
              <span
                v-if="world.model"
                class="px-2 py-0.5 rounded-lg bg-indigo-950/80 backdrop-blur-md border border-indigo-500/40 text-[10px] text-indigo-300 font-medium flex items-center gap-1 shadow-sm"
                title="该故事独立绑定的执行模型"
              >
                <ApiOutlined class="text-[NaNpx] text-indigo-400" />
                {{ world.model }}
              </span>
              <span
                v-for="t in (world.tags || []).slice(0, 3)"
                :key="t"
                class="px-2.5 py-0.5 rounded-lg bg-black/70 backdrop-blur-md border border-white/10 text-[10px] text-teal-200 font-medium"
              >
                {{ t }}
              </span>
            </div>

            <div class="absolute top-3 right-3">
              <span
                v-if="world.message_count && world.message_count > 1"
                class="px-2.5 py-0.5 rounded-full bg-emerald-950/90 border border-emerald-500/40 text-emerald-300 text-[11px] font-semibold backdrop-blur-md flex items-center gap-1 shadow-sm"
              >
                <ClockCircleOutlined class="text-[NaNpx]" /> 已历经 {{ world.message_count }} 轮
              </span>
              <span
                v-else
                class="px-2.5 py-0.5 rounded-full bg-teal-950/90 border border-teal-500/40 text-teal-200 text-[11px] font-semibold backdrop-blur-md flex items-center gap-1 shadow-sm"
              >
                <BulbOutlined class="text-[NaNpx]" /> 全新大世界
              </span>
            </div>

            <div class="absolute bottom-3 left-4 flex items-center space-x-2 text-white text-xs drop-shadow font-semibold">
              <EnvironmentOutlined class="text-[NaNpx] text-rose-400" />
              <span>当前驻足: {{ world.current_location }}</span>
            </div>
          </div>

          <div class="p-6 flex-1 flex flex-col justify-between space-y-4">
            <div class="space-y-3">
              <h3 class="text-lg font-bold text-white group-hover:text-teal-300 transition-colors">
                {{ world.title }}
              </h3>

              <p class="text-xs text-gray-400 line-clamp-3 leading-relaxed">
                {{ world.description }}
              </p>

              <div class="grid grid-cols-2 gap-2 pt-1 text-xs">
                <div class="p-2.5 rounded-xl bg-gray-900/80 border border-gray-800 flex items-center space-x-2">
                  <EnvironmentOutlined class="text-[NaNpx] text-teal-400 flex-shrink-0" />
                  <div class="min-w-0">
                    <span class="text-[10px] text-gray-500 block">开放探索区域</span>
                    <span class="text-xs font-semibold text-gray-200 truncate block">
                      {{ world.locations?.length || 1 }} 处连通区域
                    </span>
                  </div>
                </div>

                <div class="p-2.5 rounded-xl bg-gray-900/80 border border-gray-800 flex items-center space-x-2">
                  <InboxOutlined class="text-[NaNpx] text-indigo-400 flex-shrink-0" />
                  <div class="min-w-0">
                    <span class="text-[10px] text-gray-500 block">初始行囊装备</span>
                    <span class="text-xs font-semibold text-gray-200 truncate block">
                      {{ (world.player?.inventory || []).slice(0, 2).join(', ') || '探险基础物资' }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Bound Characters Section -->
              <div class="p-3 rounded-2xl bg-[#12212b]/90 border border-teal-950/60 space-y-2">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-bold text-gray-200 flex items-center gap-1.5">
                    <TeamOutlined class="text-[NaNpx] text-teal-400" />
                    已绑定入驻角色 ({{ (world.characters || []).length || (world.npcs || []).length }})
                  </span>
                  <button
                    @click.stop="emit('edit-world', world)"
                    class="text-[11px] text-teal-400 hover:text-teal-300 font-medium"
                    title="在此大世界中添加或解绑角色"
                  >
                    + 绑定/调整角色
                  </button>
                </div>

                <div v-if="(world.characters && world.characters.length > 0) || (world.npcs && world.npcs.length > 0)" class="flex flex-wrap items-center gap-2">
                  <div
                    v-for="c in (world.characters && world.characters.length > 0 ? world.characters : world.npcs)"
                    :key="c.id || c.name"
                    class="flex items-center space-x-1.5 px-2.5 py-1 rounded-xl bg-gray-900/90 border border-gray-800"
                  >
                    <img :src="c.avatar" :alt="c.name" class="w-5 h-5 rounded-lg object-cover ring-1 ring-teal-500/40" />
                    <span class="text-xs font-medium text-gray-200">{{ c.name }}</span>
                  </div>
                </div>
                <div v-else class="text-[11px] text-gray-500 italic">
                  暂未绑定专属角色，点击「+ 绑定/调整角色」指派角色入驻本大世界
                </div>
              </div>
            </div>

            <div class="pt-4 border-t border-gray-800/80 flex items-center justify-between">
              <div class="flex items-center space-x-2 text-xs font-bold text-teal-200 bg-teal-500/10 border border-teal-500/30 px-4 py-2 rounded-xl group-hover:bg-teal-500/20 transition-all">
                <CompassOutlined class="text-[NaNpx]" />
                <span>{{ world.message_count && world.message_count > 1 ? '继续世界冒险' : '进入大世界游玩' }}</span>
                <RightOutlined class="text-[NaNpx] group-hover:translate-x-1 transition-transform" />
              </div>

              <div class="flex items-center space-x-1">
                <button
                  @click.stop="handleExportWorld(world, $event)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-emerald-400 hover:bg-gray-800/80 transition-colors"
                  title="导出大世界规范包 (.world.json) 便于分享给好友"
                >
                  <DownloadOutlined class="text-[NaNpx]" />
                </button>

                <button
                  @click.stop="emit('edit-world', world)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-teal-300 hover:bg-gray-800/80 transition-colors"
                  title="编辑世界背景故事、地点与NPC"
                >
                  <EditOutlined class="text-[NaNpx]" />
                </button>

                <button
                  v-if="world.message_count && world.message_count > 1"
                  @click.stop="emit('reset-world', world)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-amber-400 hover:bg-gray-800/80 transition-colors"
                  title="重置本世界所有探索进度与事件"
                >
                  <ReloadOutlined class="text-[NaNpx]" />
                </button>

                <button
                  v-if="!['world_tavern_blizzard', 'world_cyberpunk_2077'].includes(world.id)"
                  @click.stop="emit('delete-world', world.id)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800/80 transition-colors"
                  title="删除此世界"
                >
                  <DeleteOutlined class="text-[NaNpx]" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 2: Single Characters Grid -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="char in filteredCharacters"
          :key="char.id"
          @click="emit('select-character', char)"
          class="group rounded-3xl border border-gray-800/90 bg-[#0f1a22] hover:border-rose-500/50 hover:bg-[#131f2a] transition-all duration-300 flex flex-col justify-between overflow-hidden cursor-pointer hover:shadow-lg hover:shadow-rose-950/20"
        >
          <!-- Card Top: Avatar Banner -->
          <div class="relative h-44 w-full overflow-hidden bg-gray-900">
            <img
              :src="char.cover_image || char.avatar"
              :alt="char.name"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700 filter brightness-90 contrast-105"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-[#0f1a22] via-black/30 to-transparent"></div>

            <div class="absolute top-3 left-3 flex flex-wrap gap-1.5">
              <span
                v-for="t in (char.tags || []).slice(0, 2)"
                :key="t"
                class="px-2 py-0.5 rounded-lg bg-black/60 backdrop-blur-md border border-white/10 text-[10px] text-rose-200 font-medium"
              >
                {{ t }}
              </span>
            </div>

            <div class="absolute top-3 right-3">
              <span
                v-if="char.message_count && char.message_count > 1"
                class="px-2.5 py-0.5 rounded-full bg-emerald-950/80 border border-emerald-500/40 text-emerald-300 text-[11px] font-semibold backdrop-blur-md flex items-center gap-1 shadow-sm"
              >
                <ClockCircleOutlined class="text-[NaNpx]" /> 已对话 {{ char.message_count }} 轮
              </span>
              <span
                v-else
                class="px-2.5 py-0.5 rounded-full bg-rose-950/80 border border-rose-500/40 text-rose-200 text-[11px] font-semibold backdrop-blur-md flex items-center gap-1 shadow-sm"
              >
                <ApiOutlined class="text-[NaNpx]" /> 专属角色
              </span>
            </div>

            <div class="absolute bottom-3 left-4 right-4 flex items-center space-x-2.5">
              <img
                :src="char.avatar"
                :alt="char.name"
                class="w-10 h-10 rounded-xl object-cover ring-2 ring-rose-500/50 shadow-md"
              />
              <div class="min-w-0">
                <span class="text-xs font-bold text-white drop-shadow truncate block">
                  {{ char.name }}
                </span>
                <span class="text-[10px] text-gray-300 drop-shadow truncate block opacity-90">
                  {{ char.personality }}
                </span>
              </div>
            </div>
          </div>

          <!-- Card Body: Description -->
          <div class="p-5 flex-1 flex flex-col justify-between space-y-4">
            <div class="space-y-2">
              <h3 class="text-base font-bold text-white group-hover:text-rose-300 transition-colors line-clamp-1">
                {{ char.scenario_title || char.name }}
              </h3>

              <p class="text-xs text-gray-400 line-clamp-3 leading-relaxed">
                {{ char.description || char.scenario }}
              </p>
            </div>

            <div class="pt-3 border-t border-gray-800/80 flex items-center justify-between">
              <div class="flex items-center space-x-1.5 text-xs font-semibold text-rose-400 group-hover:text-rose-300 transition-colors">
                <span>{{ char.message_count && char.message_count > 1 ? '继续对话' : '开启专属剧情' }}</span>
                <RightOutlined class="text-[NaNpx] group-hover:translate-x-1 transition-transform" />
              </div>

              <div class="flex items-center space-x-1">
                <button
                  @click.stop="handleExportCharacter(char, $event)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-emerald-400 hover:bg-gray-800/80 transition-colors"
                  title="导出为标准酒馆角色卡 (.character.json)"
                >
                  <DownloadOutlined class="text-[NaNpx]" />
                </button>

                <button
                  @click.stop="emit('edit-character', char)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-rose-300 hover:bg-gray-800/80 transition-colors"
                  title="编辑角色人设、背景与问候语"
                >
                  <EditOutlined class="text-[NaNpx]" />
                </button>

                <button
                  v-if="char.message_count && char.message_count > 1"
                  @click.stop="emit('reset-character', char)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-amber-400 hover:bg-gray-800/80 transition-colors"
                  title="重置该角色的记忆与对话"
                >
                  <ReloadOutlined class="text-[NaNpx]" />
                </button>

                <button
                  v-if="!['char_aria', 'char_ghost', 'char_mac'].includes(char.id)"
                  @click.stop="emit('delete-character', char.id)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800/80 transition-colors"
                  title="删除此角色卡"
                >
                  <DeleteOutlined class="text-[NaNpx]" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
