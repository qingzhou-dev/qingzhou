<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import type { Character } from '../types'
import {
  X,
  Save,
  Sparkles,
  UserCheck,
  Bot,
  MessageSquare,
  AlertCircle
} from 'lucide-vue-next'

const props = defineProps<{
  character: Character | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'save', character: Character): void
}>()

const modalToast = ref<string | null>(null)
let modalToastTimer: any = null

function showModalToast(msg: string) {
  modalToast.value = msg
  if (modalToastTimer) clearTimeout(modalToastTimer)
  modalToastTimer = setTimeout(() => {
    if (modalToast.value === msg) {
      modalToast.value = null
    }
  }, 3500)
}

const form = reactive<{
  id: string
  name: string
  scenario_title: string
  cover_image: string
  avatar: string
  personality: string
  description: string
  scenario: string
  first_mes: string
  system_prompt: string
  tagsInput: string
}>({
  id: '',
  name: '',
  scenario_title: '',
  cover_image: '',
  avatar: '',
  personality: '',
  description: '',
  scenario: '',
  first_mes: '',
  system_prompt: '',
  tagsInput: ''
})

watch(
  () => props.character,
  (val) => {
    if (val) {
      form.id = val.id || ''
      form.name = val.name || ''
      form.scenario_title = val.scenario_title || ''
      form.cover_image = val.cover_image || ''
      form.avatar = val.avatar || ''
      form.personality = val.personality || ''
      form.description = val.description || ''
      form.scenario = val.scenario || ''
      form.first_mes = val.first_mes || ''
      form.system_prompt = val.system_prompt || ''
      form.tagsInput = (val.tags || []).join(', ')
    } else {
      form.id = ''
      form.name = '新角色'
      form.scenario_title = '《新角色的邂逅》'
      form.avatar = 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=400&q=80'
      form.cover_image = 'https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=1200&q=80'
      form.personality = '温柔、神秘、富有洞察力'
      form.description = '一位身披星纹斗篷的年轻学者，目光清澈，随身携带一本写满古文字的笔记。'
      form.scenario = '你在安静的图书室角落遇见了正在查阅古卷的TA。窗外细雨霏霏，室内只有翻书的沙沙声。'
      form.first_mes = '（轻轻合上厚重的皮质古籍，抬起眼眸看向你）\n……你也是被这本古卷上的星轨记录吸引过来的吗？'
      form.system_prompt = '你扮演这位角色，严格遵从设定的性格特征，使用第一人称与用户自然交互。善于通过括号描写细腻的神态与动作。'
      form.tagsInput = '单人专属, 奇幻, 羁绊'
    }
  },
  { immediate: true }
)

function handleSave() {
  if (!form.name.trim()) {
    showModalToast('请输入角色姓名！')
    return
  }

  const tags = form.tagsInput
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)

  const result: Character = {
    id: form.id,
    name: form.name.trim(),
    scenario_title: form.scenario_title.trim() || `《${form.name} 的专属故事》`,
    cover_image: form.cover_image.trim() || form.avatar.trim(),
    avatar: form.avatar.trim(),
    personality: form.personality.trim(),
    description: form.description.trim(),
    scenario: form.scenario.trim(),
    first_mes: form.first_mes.trim(),
    mes_example: props.character?.mes_example || '',
    system_prompt: form.system_prompt.trim(),
    post_history_instructions: props.character?.post_history_instructions || '',
    creator_notes: props.character?.creator_notes || '',
    tags,
    alternate_greetings: props.character?.alternate_greetings || [],
    emotion_map: props.character?.emotion_map || {}
  }

  emit('save', result)
}
</script>

<template>
  <div class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-3 md:p-6 select-none">
    <!-- Modal Top Toast Notification (Top-center z-[80]) -->
    <transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="transform -translate-y-4 opacity-0 scale-95"
      enter-to-class="transform translate-y-0 opacity-100 scale-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="transform translate-y-0 opacity-100 scale-100"
      leave-to-class="transform -translate-y-4 opacity-0 scale-95"
    >
      <div
        v-if="modalToast"
        class="fixed top-6 left-1/2 -translate-x-1/2 z-[80] px-5 py-3 rounded-2xl shadow-2xl flex items-center space-x-2.5 text-xs font-semibold backdrop-blur-md border bg-rose-950/95 border-rose-500/80 text-rose-200 shadow-rose-950/50 pointer-events-auto"
      >
        <AlertCircle class="w-4 h-4 text-rose-400 flex-shrink-0" />
        <span>{{ modalToast }}</span>
        <button @click="modalToast = null" class="ml-2 p-1 hover:bg-white/10 rounded-lg transition-colors">
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </transition>

    <div class="bg-[#121520] border border-gray-800 rounded-3xl w-full max-w-3xl max-h-[92vh] flex flex-col shadow-2xl overflow-hidden text-gray-100">
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-gray-800 flex items-center justify-between bg-[#151928]">
        <div class="flex items-center space-x-3">
          <div class="p-2 rounded-xl bg-rose-950/70 border border-rose-800/50 text-rose-300">
            <UserCheck class="w-5 h-5" />
          </div>
          <div>
            <h2 class="text-base font-bold text-white">
              {{ character?.id ? `编辑角色设定: 【${character.name}】` : '新建独立角色' }}
            </h2>
            <p class="text-xs text-gray-400">
              定制角色的性格、外貌身世、开场场景、开场白与专属 System Prompt
            </p>
          </div>
        </div>

        <button
          @click="emit('close')"
          class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800/80 transition-colors"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Form Content Area -->
      <div class="flex-1 overflow-y-auto p-6 select-text space-y-5">
        <!-- Basic: Name & Title & Tags -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              角色姓名 <span class="text-rose-400">*</span>
            </label>
            <input
              v-model="form.name"
              type="text"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
              placeholder="例如：艾莉亚·逐星者"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              剧本副标题 / 称号
            </label>
            <input
              v-model="form.scenario_title"
              type="text"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
              placeholder="例如：《逐星者的永恒夜空》"
            />
          </div>
        </div>

        <!-- Images: Avatar & Cover -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              角色头像 URL
            </label>
            <div class="flex space-x-2">
              <input
                v-model="form.avatar"
                type="text"
                class="flex-1 bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="https://... 或 /uploads/..."
              />
              <div class="w-9 h-9 rounded-xl overflow-hidden border border-gray-700 bg-gray-800 flex-shrink-0">
                <img v-if="form.avatar" :src="form.avatar" class="w-full h-full object-cover" />
                <div v-else class="w-full h-full flex items-center justify-center text-gray-500">
                  <Bot class="w-4 h-4" />
                </div>
              </div>
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              背景壁纸 / 卡片封面 URL
            </label>
            <div class="flex space-x-2">
              <input
                v-model="form.cover_image"
                type="text"
                class="flex-1 bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="https://... 或 /uploads/..."
              />
              <div v-if="form.cover_image" class="w-9 h-9 rounded-xl overflow-hidden border border-gray-700 flex-shrink-0">
                <img :src="form.cover_image" class="w-full h-full object-cover" />
              </div>
            </div>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5">
            题材标签 (以逗号分隔)
          </label>
          <input
            v-model="form.tagsInput"
            type="text"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
            placeholder="奇幻, 学士, 傲娇, 专属剧情"
          />
        </div>

        <!-- Personality -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5">
            性格特征 (Personality)
          </label>
          <input
            v-model="form.personality"
            type="text"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
            placeholder="例如：冷静、知性、毒舌但重情义，面对星象时格外执着"
          />
        </div>

        <!-- Description -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5">
            外貌与背景身世 (Description / Lore)
          </label>
          <textarea
            v-model="form.description"
            rows="3"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="银发齐腰，眼眸犹如北境冰原的淡蓝星海。身着星象学士的深蓝法袍，手中总握着记载星轨的古卷..."
          ></textarea>
        </div>

        <!-- Scenario -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5">
            开场场景与环境设定 (Scenario)
          </label>
          <textarea
            v-model="form.scenario"
            rows="2"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="极寒暴风雪之夜，老橡木酒馆壁炉旁。艾莉亚独自占据着最好的观察窗位..."
          ></textarea>
        </div>

        <!-- First Message -->
        <div>
          <label class="block text-xs font-semibold text-rose-300 mb-1.5 flex items-center gap-1.5">
            <MessageSquare class="w-3.5 h-3.5 text-rose-400" />
            第一声问候 / 开场白 (First Message)
          </label>
          <textarea
            v-model="form.first_mes"
            rows="4"
            class="w-full bg-gray-900/90 border border-rose-900/50 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            placeholder="（艾莉亚轻轻吹熄羽毛笔上的微光，抬头冷冷看了你一眼）
……外面的以太风暴已经刮到镇口了吗？坐下吧，不过别碰我的星图。"
          ></textarea>
        </div>

        <!-- System Prompt -->
        <div>
          <label class="block text-xs font-semibold text-purple-300 mb-1.5 flex items-center gap-1.5">
            <Sparkles class="w-3.5 h-3.5 text-purple-400" />
            角色核心 System Prompt (人设注入提示词)
          </label>
          <textarea
            v-model="form.system_prompt"
            rows="4"
            class="w-full bg-gray-900/90 border border-purple-900/50 focus:border-purple-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            placeholder="你将扮演该角色与 {{user}} 展开角色扮演。保持人物性格鲜明，对话富有生动细节与心理描写。"
          ></textarea>
        </div>
      </div>

      <!-- Modal Footer -->
      <div class="px-6 py-4 border-t border-gray-800 flex items-center justify-between bg-[#151928]">
        <span class="text-xs text-gray-500">
          保存后将实时更新本地数据库与角色对话配置
        </span>

        <div class="flex items-center space-x-3">
          <button
            @click="emit('close')"
            class="px-4 py-2 rounded-xl text-xs font-medium text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
          >
            取消
          </button>

          <button
            @click="handleSave"
            class="flex items-center space-x-1.5 px-5 py-2 rounded-xl bg-gradient-to-r from-rose-600 to-purple-600 hover:from-rose-500 hover:to-purple-500 text-white text-xs font-bold shadow-lg shadow-rose-900/40 transition-all"
          >
            <Save class="w-4 h-4" />
            <span>保存角色设定</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>