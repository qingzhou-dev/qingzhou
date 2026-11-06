<script setup lang="ts">
import { ref } from 'vue'
import type { Settings } from '../types'
import {
  X,
  Sliders,
  Key,
  Globe,
  User,
  Cpu,
  Check,
  Sparkles
} from 'lucide-vue-next'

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
  mock_mode: props.settings?.mock_mode ?? true,
})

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
            <Sliders class="w-4 h-4" />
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
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Form Body -->
      <div class="flex-1 overflow-y-auto p-6 space-y-6">
        <!-- Mock Mode Toggle Banner -->
        <div class="p-4 rounded-2xl bg-gradient-to-r from-purple-950/40 to-indigo-950/40 border border-purple-800/40 flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-xl bg-purple-900/50 text-purple-300">
              <Sparkles class="w-5 h-5" />
            </div>
            <div>
              <h4 class="text-sm font-semibold text-gray-100">内置拟真演播模式 (Mock Mode)</h4>
              <p class="text-xs text-gray-400 mt-0.5">
                无需配置任何 API Key，立即体验完整沉浸式角色对话与立绘情绪切换
              </p>
            </div>
          </div>
          <label class="relative inline-flex items-center cursor-pointer">
            <input
              type="checkbox"
              v-model="form.mock_mode"
              class="sr-only peer"
            />
            <div class="w-11 h-6 bg-gray-800 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-purple-600"></div>
          </label>
        </div>

        <!-- LLM Gateway Configuration -->
        <div class="space-y-4">
          <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider flex items-center gap-1.5">
            <Cpu class="w-3.5 h-3.5 text-purple-400" /> 模型服务接口 (OpenAI 兼容协议)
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
            <label class="block text-xs font-medium text-gray-300 mb-1 flex items-center gap-1.5">
              <Globe class="w-3.5 h-3.5 text-gray-400" /> API Base URL
            </label>
            <input
              v-model="form.base_url"
              type="text"
              placeholder="https://api.deepseek.com"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-purple-500"
            />
          </div>

          <!-- API Key -->
          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1 flex items-center gap-1.5">
              <Key class="w-3.5 h-3.5 text-gray-400" /> API Key
            </label>
            <input
              v-model="form.api_key"
              type="password"
              placeholder="sk-..."
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-purple-500"
            />
          </div>

          <!-- Model Name -->
          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1">模型名称 (Model)</label>
            <input
              v-model="form.model"
              type="text"
              placeholder="deepseek-chat"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-purple-500"
            />
          </div>
        </div>

        <!-- User Persona -->
        <div class="space-y-4 pt-4 border-t border-gray-800">
          <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider flex items-center gap-1.5">
            <User class="w-3.5 h-3.5 text-indigo-400" /> 玩家自设 (User Persona)
          </h3>

          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1">玩家称谓 (宏变量替换 &#123;&#123;user&#125;&#125;)</label>
            <input
              v-model="form.user_persona"
              type="text"
              placeholder="旅行者"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-purple-500"
            />
          </div>

          <div>
            <label class="block text-xs font-medium text-gray-300 mb-1">玩家外貌与身份设定</label>
            <textarea
              v-model="form.user_desc"
              rows="2"
              placeholder="例如：一位戴着银色徽章的年轻游侠，腰挂短剑，性格沉稳冷静……"
              class="w-full bg-[#181b28] border border-gray-800 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-600 focus:outline-none focus:border-purple-500"
            ></textarea>
          </div>
        </div>

        <!-- Sampling Parameters -->
        <div class="space-y-4 pt-4 border-t border-gray-800">
          <div class="flex items-center justify-between">
            <label class="text-xs font-medium text-gray-300">发散度 Temperature: {{ form.temperature }}</label>
            <input
              type="range"
              min="0.1"
              max="1.5"
              step="0.05"
              v-model.number="form.temperature"
              class="w-48 accent-purple-500"
            />
          </div>
        </div>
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
          class="px-5 py-2 rounded-xl text-xs bg-gradient-to-r from-purple-600 to-indigo-600 hover:from-purple-500 hover:to-indigo-500 text-white font-semibold flex items-center gap-1.5 shadow-lg shadow-purple-900/30 transition-all"
        >
          <Check class="w-3.5 h-3.5" /> 保存配置
        </button>
      </div>
    </div>
  </div>
</template>
