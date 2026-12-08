<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import type { Character } from '../types'
import { PhX, PhFloppyDisk, PhLightbulb, PhCheckCircle, PhCpu, PhChatCircle, PhWarningCircle } from '@phosphor-icons/vue'
import { avatarFor } from '../utils/avatar'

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
  current_look: string
  mes_example: string
  system_prompt: string
  post_history_instructions: string
  creator_notes: string
  alternateGreetings: string[]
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
  current_look: '',
  mes_example: '',
  system_prompt: '',
  post_history_instructions: '',
  creator_notes: '',
  alternateGreetings: [],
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
      form.current_look = val.current_look || ''
      form.mes_example = val.mes_example || ''
      form.system_prompt = val.system_prompt || ''
      form.post_history_instructions = val.post_history_instructions || ''
      form.creator_notes = val.creator_notes || ''
      form.alternateGreetings = [...(val.alternate_greetings || [])]
      form.tagsInput = (val.tags || []).join(', ')
    } else {
      form.id = ''
      form.name = '新角色'
      form.scenario_title = '《新角色的邂逅》'
      form.avatar = ''
      form.cover_image = ''
      form.personality = '温柔、神秘、富有洞察力'
      form.description = '一位身披星纹斗篷的年轻学者，目光清澈，随身携带一本写满古文字的笔记。'
      form.scenario = '你在安静的图书室角落遇见了正在查阅古卷的TA。窗外细雨霏霏，室内只有翻书的沙沙声。'
      form.current_look = ''
      form.first_mes = '（轻轻合上厚重的皮质古籍，抬起眼眸看向你）\n……你也是被这本古卷上的星轨记录吸引过来的吗？'
      form.mes_example = ''
      form.system_prompt = '你扮演这位角色，严格遵从设定的性格特征，使用第一人称与用户自然交互。善于通过括号描写细腻的神态与动作。'
      form.post_history_instructions = ''
      form.creator_notes = ''
      form.alternateGreetings = []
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
    current_look: form.current_look.trim(),
    mes_example: form.mes_example.trim(),
    system_prompt: form.system_prompt.trim(),
    post_history_instructions: form.post_history_instructions.trim(),
    creator_notes: form.creator_notes.trim(),
    tags,
    alternate_greetings: form.alternateGreetings.map((g) => g.trim()).filter(Boolean),
    emotion_map: props.character?.emotion_map || {}
  }

  emit('save', result)
}

function addAlternateGreeting() {
  form.alternateGreetings.push('')
}

function removeAlternateGreeting(index: number) {
  form.alternateGreetings.splice(index, 1)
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
        <PhWarningCircle class="text-[16px] text-rose-400 flex-shrink-0" />
        <span>{{ modalToast }}</span>
        <button @click="modalToast = null" class="ml-2 p-1 hover:bg-white/10 rounded-lg transition-colors">
          <PhX class="text-[14px]" />
        </button>
      </div>
    </transition>

    <div class="bg-[#0f1a22] border border-gray-800 rounded-3xl w-full max-w-3xl max-h-[92vh] flex flex-col shadow-2xl overflow-hidden text-gray-100">
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-gray-800 flex items-center justify-between bg-[#151928]">
        <div class="flex items-center space-x-3">
          <div class="p-2 rounded-xl bg-rose-950/70 border border-rose-800/50 text-rose-300">
            <PhCheckCircle class="text-[20px]" />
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
          <PhX class="text-[20px]" />
        </button>
      </div>

      <!-- Form Content Area -->
      <div class="flex-1 overflow-y-auto p-6 select-text space-y-5">
        <!-- Basic: Name & Title & Tags -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-name">
              角色姓名 <span class="text-rose-400">*</span>
            </label>
            <input
              id="ce-name"
              v-model="form.name"
              type="text"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
              placeholder="例如：艾莉亚·逐星者"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-scenario-title">
              剧本副标题 / 称号
            </label>
            <input
              id="ce-scenario-title"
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
            <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-avatar">
              角色头像 URL
            </label>
            <div class="flex space-x-2">
              <input
                id="ce-avatar"
                v-model="form.avatar"
                type="text"
                class="flex-1 bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="https://... 或 /uploads/..."
              />
              <div class="w-9 h-9 rounded-xl overflow-hidden border border-gray-700 bg-gray-800 flex-shrink-0">
                <img v-if="form.avatar" :src="avatarFor(form.avatar, form.name)" class="w-full h-full object-cover" />
                <div v-else class="w-full h-full flex items-center justify-center text-gray-500">
                  <PhCpu class="text-[16px]" />
                </div>
              </div>
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-cover-image">
              背景壁纸 / 卡片封面 URL
            </label>
            <div class="flex space-x-2">
              <input
                id="ce-cover-image"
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
          <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-tags">
            题材标签 (以逗号分隔)
          </label>
          <input
            id="ce-tags"
            v-model="form.tagsInput"
            type="text"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
            placeholder="奇幻, 学士, 傲娇, 专属剧情"
          />
        </div>

        <!-- Personality -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-personality">
            性格特征 (Personality)
          </label>
          <input
            id="ce-personality"
            v-model="form.personality"
            type="text"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
            placeholder="例如：冷静、知性、毒舌但重情义，面对星象时格外执着"
          />
        </div>

        <!-- Description -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-description">
            外貌与背景身世 (Description / Lore)
          </label>
          <textarea
            id="ce-description"
            v-model="form.description"
            rows="3"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="银发齐腰，眼眸犹如北境冰原的淡蓝星海。身着星象学士的深蓝法袍，手中总握着记载星轨的古卷..."
          ></textarea>
        </div>

        <!-- Scenario -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5" for="ce-scenario">
            开场场景与环境设定 (Scenario)
          </label>
          <textarea
            id="ce-scenario"
            v-model="form.scenario"
            rows="2"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="极寒暴风雪之夜，老橡木酒馆壁炉旁。艾莉亚独自占据着最好的观察窗位..."
          ></textarea>
        </div>

        <!-- First Message -->
        <div>
          <label class="block text-xs font-semibold text-rose-300 mb-1.5 flex items-center gap-1.5" for="ce-first-mes">
            <PhChatCircle class="text-[14px] text-rose-400" />
            第一声问候 / 开场白 (First Message)
          </label>
          <textarea
            id="ce-first-mes"
            v-model="form.first_mes"
            rows="4"
            class="w-full bg-gray-900/90 border border-rose-900/50 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            placeholder="（艾莉亚轻轻吹熄羽毛笔上的微光，抬头冷冷看了你一眼）
……外面的以太风暴已经刮到镇口了吗？坐下吧，不过别碰我的星图。"
          ></textarea>
        </div>

        <!-- Current Look -->
        <div>
          <label class="block text-xs font-semibold text-rose-200 mb-1.5 flex items-center gap-1.5" for="ce-current-look">
            <PhLightbulb class="text-[14px] text-rose-300" />
            当前外貌与着装 (Current Look)
          </label>
          <textarea
            id="ce-current-look"
            v-model="form.current_look"
            rows="3"
            class="w-full bg-gray-900/90 border border-rose-900/50 focus:border-rose-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="留空则沿用上面的外貌设定。游玩中换装、换造型或身体改造后会自动写在这里，作为最新外观优先于最初设定。"
          ></textarea>
          <p class="text-[11px] text-gray-500 mt-1">
            剧情里改动的服装、发型、妆造、义肢或改造会记录在此；与「外貌与背景身世」冲突时以本项为准。
          </p>
        </div>

        <!-- System Prompt -->
        <div>
          <label class="block text-xs font-semibold text-teal-300 mb-1.5 flex items-center gap-1.5" for="ce-system-prompt">
            <PhLightbulb class="text-[14px] text-teal-400" />
            角色核心 System Prompt (人设注入提示词)
          </label>
          <textarea
            id="ce-system-prompt"
            v-model="form.system_prompt"
            rows="4"
            class="w-full bg-gray-900/90 border border-teal-900/50 focus:border-teal-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            placeholder="你将扮演该角色与 {{user}} 展开角色扮演。保持人物性格鲜明，对话富有生动细节与心理描写。"
          ></textarea>
        </div>

        <!-- Dialogue Style Example -->
        <div>
          <label class="block text-xs font-semibold text-indigo-300 mb-1.5 flex items-center gap-1.5" for="ce-mes-example">
            <PhChatCircle class="text-[14px] text-indigo-400" />
            对话风格范例 (Dialogue Example)
          </label>
          <textarea
            id="ce-mes-example"
            v-model="form.mes_example"
            rows="4"
            class="w-full bg-gray-900/90 border border-indigo-900/50 focus:border-indigo-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            :placeholder="'<START>\n{{user}}: （推开酒馆大门）外面风雪太大了。\n{{char}}: *她头也不抬，只是将一杯热酒推到你面前* “先暖手，别急着说话。”'"
          ></textarea>
          <p class="text-[11px] text-gray-500 mt-1" v-pre>
            提供给模型的语气与描写范例，单角色聊天与开放世界都会注入；支持 &lt;START&gt;、{{char}}、{{user}} 写法。
          </p>
        </div>

        <!-- Post History Instructions -->
        <div>
          <label class="block text-xs font-semibold text-amber-300 mb-1.5 flex items-center gap-1.5" for="ce-post-history">
            <PhWarningCircle class="text-[14px] text-amber-400" />
            历史后指令 (Post-History Instructions)
          </label>
          <textarea
            id="ce-post-history"
            v-model="form.post_history_instructions"
            rows="3"
            class="w-full bg-gray-900/90 border border-amber-900/50 focus:border-amber-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
            placeholder="[保持她克制而疏离的语气，每次回复不超过三段；可在结尾附上 [EMOTION: calm]]"
          ></textarea>
          <p class="text-[11px] text-gray-500 mt-1" v-pre>
            追加在对话历史之后的硬性要求，优先级高于普通人设描述；支持 {{char}}、{{user}} 安插。
          </p>
        </div>

        <!-- Alternate Greetings -->
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label class="block text-xs font-semibold text-teal-300 flex items-center gap-1.5" for="ce-alternate">
              <PhCpu class="text-[14px] text-teal-400" />
              备用开场白 ({{ form.alternateGreetings.length }})
            </label>
            <button
              @click="addAlternateGreeting"
              class="px-2.5 py-1 rounded-lg bg-teal-950/60 border border-teal-800/60 text-teal-200 text-[11px] font-semibold hover:bg-teal-900/70 transition-colors"
            >
              + 添加一条
            </button>
          </div>
          <div v-if="form.alternateGreetings.length > 0" class="space-y-2">
            <div
              v-for="(greeting, index) in form.alternateGreetings"
              :key="index"
              class="flex items-start gap-2"
            >
              <textarea
                :id="'ce-alternate-' + index"
                v-model="form.alternateGreetings[index]"
                rows="2"
                class="flex-1 bg-gray-900/90 border border-teal-900/40 focus:border-teal-500 rounded-xl p-2.5 text-xs text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
                :placeholder="`备用开场白 ${index + 1}：不同的初遇场景或语气`"
              ></textarea>
              <button
                @click="removeAlternateGreeting(index)"
                class="mt-1 p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800/80 transition-colors shrink-0"
                title="删除这条开场白"
              >
                <PhX class="text-[14px]" />
              </button>
            </div>
          </div>
          <p v-else class="text-[11px] text-gray-500">
            目前仅随卡片保留与导出，尚未在开聊时提供选择。
          </p>
        </div>

        <!-- Creator Notes -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1.5 flex items-center gap-1.5" for="ce-creator-notes">
            <PhCheckCircle class="text-[14px] text-gray-400" />
            作者备注 (Creator Notes)
          </label>
          <textarea
            id="ce-creator-notes"
            v-model="form.creator_notes"
            rows="2"
            class="w-full bg-gray-900/90 border border-gray-800 focus:border-gray-600 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
            placeholder="设定来源、扮演注意事项等；不会注入提示词。"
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
            class="flex items-center space-x-1.5 px-5 py-2 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-bold shadow-lg shadow-teal-900/30 transition-all"
          >
            <PhFloppyDisk class="text-[16px]" />
            <span>保存角色设定</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>