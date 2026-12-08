<script setup lang="ts">
import { ref } from 'vue'
import type { Character } from '../types'
import { PhX, PhUploadSimple, PhCheck, PhTrash, PhLightbulb, PhCpu, PhTag } from '@phosphor-icons/vue'
import { avatarFor } from '../utils/avatar'

const props = defineProps<{
  characters: Character[]
  activeCharacter: Character | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'select', char: Character): void
  (e: 'upload', file: File): void
  (e: 'delete', charId: string): void
}>()

const isDragging = ref(false)
const uploadInput = ref<HTMLInputElement | null>(null)

function handleDrop(e: DragEvent) {
  isDragging.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    emit('upload', e.dataTransfer.files[0])
  }
}

function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    emit('upload', target.files[0])
    target.value = ''
  }
}
</script>

<template>
  <div class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-4">
    <div class="bg-[#131622] border border-gray-800 rounded-3xl w-full max-w-4xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden">
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-gray-800 flex items-center justify-between">
        <div class="flex items-center space-x-2.5">
          <div class="p-2 rounded-xl bg-teal-950/60 border border-teal-800/40 text-teal-300">
            <PhLightbulb class="text-[16px]" />
          </div>
          <div>
            <h2 class="text-base font-bold text-gray-100">角色工坊 (Character Workshop)</h2>
            <p class="text-xs text-gray-400">选择角色开启冒险，或拖入酒馆 PNG / JSON 角色卡导入</p>
          </div>
        </div>
        <button
          @click="emit('close')"
          class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
        >
          <PhX class="text-[20px]" />
        </button>
      </div>

      <!-- Modal Body -->
      <div class="flex-1 overflow-y-auto p-6 space-y-6">
        <!-- Drag & Drop Upload Banner -->
        <div
          @dragover.prevent="isDragging = true"
          @dragleave.prevent="isDragging = false"
          @drop.prevent="handleDrop"
          @click="uploadInput?.click()"
          :class="isDragging ? 'border-teal-500 bg-teal-950/30' : 'border-gray-800 hover:border-teal-500/50 bg-[#12212b]/60'"
          class="border-2 border-dashed rounded-2xl p-6 text-center cursor-pointer transition-all flex flex-col items-center justify-center space-y-2 group"
        >
          <input
            ref="uploadInput"
            id="char-modal-upload"
            type="file"
            accept=".png,.json"
            aria-label="上传角色卡"
            class="hidden"
            @change="handleFileChange"
          />
          <div class="w-12 h-12 rounded-2xl bg-gray-900 border border-gray-800 group-hover:border-teal-500/40 flex items-center justify-center text-teal-400 transition-colors">
            <PhUploadSimple class="text-[24px]" />
          </div>
          <div>
            <p class="text-sm font-semibold text-gray-200">
              点击或拖拽上传 Tavern 角色卡 (PNG / JSON)
            </p>
            <p class="text-xs text-gray-400 mt-1">
              自动解析 PNG 隐藏 tEXt 数据与 TavernCard V2/V3 标准格式
            </p>
          </div>
        </div>

        <!-- Characters Grid -->
        <div>
          <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-3">
            已就绪的角色卡 ({{ characters.length }})
          </h3>

          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <div
              v-for="char in characters"
              :key="char.id"
              @click="emit('select', char)"
              :class="activeCharacter?.id === char.id ? 'ring-2 ring-teal-500 bg-[#1e2336]/80' : 'border border-gray-800/80 bg-[#171a27]/60 hover:bg-[#1a1f30]'"
              class="rounded-2xl p-4 cursor-pointer transition-all flex flex-col justify-between group relative overflow-hidden shadow-lg"
            >
              <!-- Active Tag -->
              <div
                v-if="activeCharacter?.id === char.id"
                class="absolute top-3 right-3 px-2 py-0.5 rounded-full bg-teal-600/90 text-white text-[10px] font-bold flex items-center gap-1 shadow-md"
              >
                <PhCheck class="text-[12px]" /> 当前
              </div>

              <div>
                <!-- Avatar & Name -->
                <div class="flex items-center space-x-3 mb-3">
                  <img
                    v-if="char.avatar"
                    :src="avatarFor(char.avatar, char.name)"
                    :alt="char.name"
                    class="w-12 h-12 rounded-xl object-cover ring-1 ring-teal-500/30"
                  />
                  <div v-else class="w-12 h-12 rounded-xl bg-teal-950 flex items-center justify-center text-teal-300">
                    <PhCpu class="text-[24px]" />
                  </div>

                  <div class="min-w-0 flex-1">
                    <h4 class="font-bold text-sm text-gray-100 truncate group-hover:text-teal-300 transition-colors">
                      {{ char.name }}
                    </h4>
                    <p class="text-xs text-gray-400 truncate mt-0.5">
                      {{ char.personality || '无性格描述' }}
                    </p>
                  </div>
                </div>

                <!-- Description Snippet -->
                <p class="text-xs text-gray-300 line-clamp-3 leading-relaxed mb-3">
                  {{ char.description || char.scenario || '暂无详细描述。' }}
                </p>
              </div>

              <!-- Tags & Footer -->
              <div class="pt-3 border-t border-gray-800/60 flex items-center justify-between">
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="tag in (char.tags || []).slice(0, 3)"
                    :key="tag"
                    class="px-1.5 py-0.5 rounded bg-gray-900 border border-gray-800 text-[10px] text-gray-400 flex items-center gap-0.5"
                  >
                    <PhTag class="text-[10px]" /> {{ tag }}
                  </span>
                </div>

                <!-- Delete (only for non-presets) -->
                <button
                  v-if="!['char_aria', 'char_ghost', 'char_mac'].includes(char.id)"
                  @click.stop="emit('delete', char.id)"
                  class="p-1 rounded text-gray-500 hover:text-rose-400 transition-colors"
                  title="删除此角色"
                >
                  <PhTrash class="text-[14px]" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
