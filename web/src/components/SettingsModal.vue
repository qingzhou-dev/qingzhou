<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import type { Settings } from '../types'
import * as api from '../api'
import { PhX, PhSlidersHorizontal, PhKey, PhGlobe, PhUser, PhCpu, PhCheck, PhLightbulb, PhArrowsClockwise, PhWarningCircle, PhLock } from '@phosphor-icons/vue'

const props = defineProps<{
  settings: Settings | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'save', newSettings: Settings): void
}>()

const form = ref<Settings>({
  provider: props.settings?.provider || 'openai',
  base_url: props.settings?.base_url || 'https://api.openai.com/v1',
  api_key: props.settings?.api_key || '',
  model: props.settings?.model || 'deepseek-chat',
  user_persona: props.settings?.user_persona || '旅行者',
  user_desc: props.settings?.user_desc || '',
  temperature: props.settings?.temperature ?? 0.85,
  top_p: props.settings?.top_p ?? 0.95,
  max_tokens: props.settings?.max_tokens || 1024,
  context_limit: props.settings?.context_limit || 4096,
  mock_mode: props.settings?.mock_mode ?? false,
})

const fetchingModels = ref(false)
const availableModels = ref<string[]>([])
const fetchError = ref('')
const customModelMode = ref(false)

const oldPwd = ref('')
const newPwd = ref('')
const pwdError = ref('')
const pwdSaving = ref(false)

async function changePwd() {
  pwdError.value = ''
  if (newPwd.value.length < 8) {
    pwdError.value = '新密码至少 8 个字符'
    return
  }
  pwdSaving.value = true
  try {
    const res = await api.changePassword(oldPwd.value, newPwd.value)
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body.error || '修改失败')
    }
    oldPwd.value = ''
    newPwd.value = ''
    emit('close')
  } catch (e) {
    pwdError.value = e instanceof Error ? e.message : '修改失败'
  } finally {
    pwdSaving.value = false
  }
}

watch(
  () => form.value.api_key,
  (newKey) => {
    if (newKey && newKey.trim().length > 3) {
      form.value.mock_mode = false
    }
  }
)

onMounted(() => {
  const cached = localStorage.getItem('qingzhou_available_models')
  if (cached) {
    try {
      const parsed = JSON.parse(cached)
      if (Array.isArray(parsed) && parsed.length > 0) {
        availableModels.value = parsed
      }
    } catch (e) {
      // ignore
    }
  }
})

async function fetchModels() {
  if (!form.value.base_url) {
    fetchError.value = '请先输入 Base URL'
    return
  }
  fetchingModels.value = true
  fetchError.value = ''
  try {
    const list = await api.fetchAvailableModels({
      base_url: form.value.base_url,
      api_key: form.value.api_key,
    })
    availableModels.value = list
    localStorage.setItem('qingzhou_available_models', JSON.stringify(list))
    if (list.length > 0 && (!form.value.model || !list.includes(form.value.model))) {
      form.value.model = list[0]
    }
    // Fetching models indicates intention to use real AI
    form.value.mock_mode = false
  } catch (err: any) {
    fetchError.value = err.message || '获取模型列表失败'
  } finally {
    fetchingModels.value = false
  }
}

function setPreset(baseUrl: string, model: string) {
  form.value.base_url = baseUrl
  form.value.model = model
}

function handleSave() {
  emit('save', { ...form.value })
  emit('close')
}
</script>

<template>
  <div class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-4">
    <div class="bg-[#131622] border border-gray-800 rounded-3xl w-full max-w-2xl max-h-[90vh] flex flex-col shadow-2xl overflow-hidden">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-gray-800 flex items-center justify-between">
        <div class="flex items-center space-x-2.5">
          <div class="p-2 rounded-xl bg-indigo-950/60 border border-indigo-800/40 text-indigo-300">
            <PhSlidersHorizontal class="text-[16px]" />
          </div>
          <div>
            <h2 class="text-base font-bold text-gray-100">引擎设置 (Settings)</h2>
            <p class="text-xs text-gray-400">配置模型网关、玩家人设及生成参数</p>
          </div>
        </div>
        <button
          @click="emit('close')"
          class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
        >
          <PhX class="text-[20px]" />
        </button>
      </div>

      <!-- Form Body -->
      <div class="flex-1 overflow-y-auto p-6 space-y-6">
        <!-- Mode Status Banner -->
        <div
          class="p-4 rounded-2xl border flex items-center justify-between transition-all"
          :class="form.mock_mode
            ? 'bg-gradient-to-r from-amber-950/40 to-orange-950/30 border-amber-800/50'
            : 'bg-gradient-to-r from-emerald-950/40 to-teal-950/30 border-emerald-800/50'"
        >
          <div class="flex items-center space-x-3">
            <div
              class="p-2.5 rounded-xl flex-shrink-0"
              :class="form.mock_mode ? 'bg-amber-900/60 text-amber-300' : 'bg-emerald-900/60 text-emerald-300'"
            >
              <PhLightbulb v-if="form.mock_mode" class="text-[20px]" />
              <PhCpu v-else class="text-[20px]" />
            </div>
            <div>
              <div class="flex items-center gap-2">
                <h4 class="text-sm font-semibold text-gray-100">
                  {{ form.mock_mode ? '内置拟真演播模式 (Mock Mode)' : '真实大模型在线驱动模式 (Real AI)' }}
                </h4>
                <span
                  class="px-2 py-0.5 rounded text-[10px] font-bold"
                  :class="form.mock_mode
                    ? 'bg-amber-950 text-amber-200 border border-amber-700/60'
                    : 'bg-emerald-950 text-emerald-200 border border-emerald-700/60'"
                >
                  {{ form.mock_mode ? '离线剧情模式' : '调用真实大模型' }}
                </span>
              </div>
              <p class="text-xs text-gray-400 mt-0.5 leading-relaxed">
                <template v-if="form.mock_mode">
                  当前处于离线演播模式，由本地预设剧情驱动。<strong>若已配置 API Key 并想调用真实 AI，请关闭右侧开关。</strong>
                </template>
                <template v-else>
                  已连接远程模型平台，所有对话与世界推演将实时请求你指定的 AI 模型。
                </template>
              </p>
            </div>
          </div>
          <label class="relative inline-flex items-center cursor-pointer ml-3 flex-shrink-0" for="sm-mock-mode" title="切换离线拟真演播或真实AI生成">
            <input
              id="sm-mock-mode"
              type="checkbox"
              v-model="form.mock_mode"
              class="sr-only peer"
            />
            <div class="w-11 h-6 bg-gray-800 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-amber-600"></div>
          </label>
        </div>

        <!-- LLM Gateway Configuration -->
        <div class="space-y-4">
          <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider flex items-center gap-1.5">
            <PhCpu class="text-[14px] text-teal-400" /> 模型服务接口 (OpenAI 兼容协议)
          </h3>

          <!-- Quick Presets -->
          <div class="flex flex-wrap gap-2 text-xs">
            <span class="text-gray-500 self-center">快捷填入:</span>
            <button
              type="button"
              @click="setPreset('https://api.deepseek.com', 'deepseek-chat')"
              class="px-2.5 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 border border-gray-700/60"
            >
              DeepSeek
            </button>
            <button
              type="button"
              @click="setPreset('https://api.openai.com/v1', 'gpt-4o-mini')"
              class="px-2.5 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 border border-gray-700/60"
            >
              OpenAI
            </button>
            <button
              type="button"
              @click="setPreset('http://localhost:11434/v1', 'qwen2.5:7b')"
              class="px-2.5 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 border border-gray-700/60"
            >
              Ollama (本地)
            </button>
          </div>

          <!-- Base URL -->
          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1 flex items-center gap-1.5" for="sm-base-url">
              <PhGlobe class="text-[14px] text-gray-400" /> API Base URL
            </label>
            <input
              id="sm-base-url"
              v-model="form.base_url"
              type="text"
              placeholder="https://api.deepseek.com"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-teal-500"
            />
          </div>

          <!-- API Key -->
          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1 flex items-center gap-1.5" for="sm-api-key">
              <PhKey class="text-[14px] text-gray-400" /> API Key
            </label>
            <input
              id="sm-api-key"
              v-model="form.api_key"
              type="password"
              placeholder="sk-..."
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-teal-500"
            />
          </div>

          <!-- Model Name -->
          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="block text-xs font-medium text-gray-300" for="sm-model">全局默认模型 (Model)</label>
              <button
                type="button"
                @click="fetchModels"
                :disabled="fetchingModels || !form.base_url"
                class="text-xs text-teal-400 hover:text-teal-300 flex items-center gap-1 transition-colors disabled:opacity-50"
                title="向当前 Base URL 请求 /v1/models 获取可用模型"
              >
                <PhArrowsClockwise class="text-[12px]" :class="{ 'animate-spin': fetchingModels }" />
                <span>{{ fetchingModels ? '拉取中...' : '拉取平台模型' }}</span>
              </button>
            </div>

            <!-- Model Dropdown or Manual Input -->
            <div v-if="availableModels.length > 0 && !customModelMode" class="space-y-1.5">
              <div class="flex gap-2">
                <select
                  id="sm-model"
                  v-model="form.model"
                  class="flex-1 bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 focus:outline-none focus:border-teal-500"
                >
                  <option v-for="m in availableModels" :key="m" :value="m">{{ m }}</option>
                </select>
                <button
                  type="button"
                  @click="customModelMode = true"
                  class="px-3 py-2 rounded-xl text-xs bg-gray-800 hover:bg-gray-700 text-gray-300 border border-gray-700 whitespace-nowrap"
                >
                  手动输入
                </button>
              </div>
              <p class="text-[11px] text-gray-500">
                已拉取 {{ availableModels.length }} 个模型；在各个大世界剧本中还可针对单故事独立指定模型。
              </p>
            </div>

            <div v-else class="space-y-1.5">
              <div class="flex gap-2">
                <input
                  id="sm-model"
                  v-model="form.model"
                  type="text"
                  placeholder="deepseek-chat 或 gpt-4o"
                  class="flex-1 bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-teal-500"
                />
                <button
                  v-if="availableModels.length > 0"
                  type="button"
                  @click="customModelMode = false"
                  class="px-3 py-2 rounded-xl text-xs bg-teal-950/60 hover:bg-teal-900 border border-teal-800 text-teal-300 whitespace-nowrap"
                >
                  选择下拉
                </button>
              </div>
            </div>

            <p v-if="fetchError" class="text-xs text-rose-400 mt-1 flex items-center gap-1">
              <PhWarningCircle class="text-[14px] flex-shrink-0" />
              <span>{{ fetchError }}</span>
            </p>
          </div>
        </div>

        <!-- User Persona -->
        <div class="space-y-4 pt-4 border-t border-gray-800">
          <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider flex items-center gap-1.5">
            <PhUser class="text-[14px] text-indigo-400" /> 玩家自设 (User Persona)
          </h3>

          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1" for="sm-user-persona">玩家称谓 (宏变量替换 &#123;&#123;user&#125;&#125;)</label>
            <input
              id="sm-user-persona"
              v-model="form.user_persona"
              type="text"
              placeholder="旅行者"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-teal-500"
            />
          </div>

          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1" for="sm-user-desc">玩家外貌与身份设定</label>
            <textarea
              id="sm-user-desc"
              v-model="form.user_desc"
              rows="2"
              placeholder="例如：一位戴着银色徽章的年轻游侠，腰挂短剑，性格沉稳冷静……"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-teal-500"
            ></textarea>
          </div>
        </div>

        <!-- Sampling Parameters -->
        <div class="space-y-4 pt-4 border-t border-gray-800">
          <div class="flex items-center justify-between">
            <label class="text-xs font-medium text-gray-300" for="sm-temperature">发散度 Temperature: {{ form.temperature }}</label>
            <input
              id="sm-temperature"
              type="range"
              min="0.1"
              max="1.5"
              step="0.05"
              v-model.number="form.temperature"
              class="w-48 accent-teal-500"
            />
          </div>
        </div>
      </div>

      <!-- Access password -->
      <div class="px-6 py-4 border-t border-gray-800 bg-[#11131c]">
        <div class="flex items-center gap-1.5 mb-3">
          <PhLock class="text-[14px] text-amber-400" />
          <label class="text-xs font-semibold text-gray-300" for="sm-old-pwd">平台访问密码</label>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <input
            id="sm-old-pwd"
            v-model="oldPwd"
            type="password"
            autocomplete="current-password"
            placeholder="旧密码"
            class="bg-gray-950/80 border border-gray-700 focus:border-amber-500 rounded-xl px-3 py-2 text-xs text-gray-100 placeholder-gray-600 focus:outline-none"
          />
          <input
            id="sm-new-pwd"
            v-model="newPwd"
            type="password"
            autocomplete="new-password"
            placeholder="新密码（≥8 字符）"
            class="bg-gray-950/80 border border-gray-700 focus:border-amber-500 rounded-xl px-3 py-2 text-xs text-gray-100 placeholder-gray-600 focus:outline-none"
          />
        </div>
        <p v-if="pwdError" class="text-[11px] text-red-400 mt-2">{{ pwdError }}</p>
        <button
          @click="changePwd"
          :disabled="pwdSaving || !oldPwd || !newPwd"
          class="mt-3 px-4 py-1.5 rounded-lg text-xs bg-amber-600/20 hover:bg-amber-600/30 text-amber-300 border border-amber-600/40 disabled:opacity-40 transition-colors"
        >
          {{ pwdSaving ? '修改中…' : '修改访问密码' }}
        </button>
      </div>

      <!-- Footer -->
      <div class="px-6 py-4 border-t border-gray-800 flex justify-end space-x-3 bg-[#11131c]">
        <button
          @click="emit('close')"
          class="px-4 py-2 rounded-xl text-xs text-gray-400 hover:bg-gray-800 transition-colors"
        >
          取消
        </button>
        <button
          @click="handleSave"
          class="px-5 py-2 rounded-xl text-xs bg-gradient-to-r from-teal-600 to-indigo-600 hover:from-teal-500 hover:to-indigo-500 text-white font-semibold flex items-center gap-1.5 shadow-lg shadow-teal-900/30 transition-all"
        >
          <PhCheck class="text-[14px]" /> 保存配置
        </button>
      </div>
    </div>
  </div>
</template>
