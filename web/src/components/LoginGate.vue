<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { PhLock, PhKey, PhShieldCheck } from '@phosphor-icons/vue'
import { authStatus, getToken, setToken, authed } from '../auth'
import * as api from '../api'

const emit = defineEmits<{ (e: 'ready'): void }>()

type Mode = 'loading' | 'login' | 'setup'
const mode = ref<Mode>('loading')
const password = ref('')
const confirm = ref('')
const error = ref('')
const submitting = ref(false)

onMounted(async () => {
  // An existing token may still be valid — skip the gate if so.
  if (getToken()) {
    try {
      await api.fetchSettings()
      authed.value = true
      emit('ready')
      return
    } catch {
      // token invalid/expired — fall through to the password form
    }
  }
  const status = await authStatus()
  mode.value = status === 'not_configured' ? 'setup' : 'login'
})

async function submit() {
  error.value = ''
  if (password.value.length < 8 && mode.value === 'setup') {
    error.value = '密码至少 8 个字符'
    return
  }
  if (mode.value === 'setup' && password.value !== confirm.value) {
    error.value = '两次输入的密码不一致'
    return
  }
  submitting.value = true
  try {
    const res = await api.loginOrSetup(password.value, mode.value === 'setup')
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body.error || '操作失败')
    }
    const body = await res.json()
    setToken(body.token)
    authed.value = true
    emit('ready')
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-950 px-4">
    <div class="w-full max-w-sm">
      <div class="text-center mb-8">
        <div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-teal-500/10 border border-teal-500/30 mb-4">
          <PhLock class="text-[28px] text-teal-400" />
        </div>
        <h1 class="text-xl font-bold text-gray-100">卿舟 · 开放世界角色扮演引擎</h1>
        <p class="text-xs text-gray-500 mt-2">
          {{ mode === 'setup' ? '首次使用，请设置平台访问密码' : '请输入访问密码以继续' }}
        </p>
      </div>

      <form
        @submit.prevent="submit"
        class="bg-gray-900/60 border border-gray-800 rounded-2xl p-6 space-y-4"
      >
        <div class="space-y-2">
          <div class="flex items-center gap-1.5">
            <PhKey class="text-[14px] text-amber-400" />
            <label class="text-xs font-semibold text-gray-300" for="lg-password">访问密码</label>
          </div>
          <input
            id="lg-password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            class="w-full bg-gray-950/80 border border-gray-700 focus:border-teal-500 rounded-xl px-3 py-2.5 text-sm text-gray-100 placeholder-gray-600 focus:outline-none"
            placeholder="请输入密码"
          />
        </div>

        <div v-if="mode === 'setup'" class="space-y-2">
          <div class="flex items-center gap-1.5">
            <PhShieldCheck class="text-[14px] text-amber-400" />
            <label class="text-xs font-semibold text-gray-300" for="lg-confirm">确认密码</label>
          </div>
          <input
            id="lg-confirm"
            v-model="confirm"
            type="password"
            autocomplete="new-password"
            class="w-full bg-gray-950/80 border border-gray-700 focus:border-teal-500 rounded-xl px-3 py-2.5 text-sm text-gray-100 placeholder-gray-600 focus:outline-none"
            placeholder="再输入一次"
          />
        </div>

        <p v-if="error" class="text-xs text-red-400 flex items-center gap-1">
          <span class="w-1.5 h-1.5 rounded-full bg-red-400"></span>{{ error }}
        </p>

        <button
          type="submit"
          :disabled="submitting || !password"
          class="w-full py-2.5 rounded-xl bg-teal-500 hover:bg-teal-400 text-gray-950 text-sm font-bold disabled:opacity-40 transition-colors"
        >
          {{ submitting ? '请稍候…' : mode === 'setup' ? '设置并进入' : '进入平台' }}
        </button>
      </form>

      <p class="text-center text-[11px] text-gray-600 mt-6">
        {{ mode === 'setup' ? '密码仅以 PBKDF2 哈希存储于本地数据库' : '自托管平台 · 仅持密码者可访问' }}
      </p>
    </div>
  </div>
</template>
