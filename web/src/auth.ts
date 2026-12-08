import { ref } from 'vue'

export const TOKEN_KEY = 'qingzhou_token'

// authed flips to false whenever any API call reports 401; App.vue renders
// the login gate instead of the app while it is false.
export const authed = ref(false)

export function getToken(): string {
  try {
    return localStorage.getItem(TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export function setToken(token: string): void {
  try {
    if (token) {
      localStorage.setItem(TOKEN_KEY, token)
    } else {
      localStorage.removeItem(TOKEN_KEY)
    }
  } catch {
    // storage unavailable (private mode etc.) — sessions simply won't persist
  }
}

export function clearToken(): void {
  setToken('')
}

export type AuthStatus = 'configured' | 'not_configured' | 'invalid'

// authStatus probes whether the platform password has been configured,
// without triggering the 401 redirect logic.
export async function authStatus(): Promise<AuthStatus> {
  try {
    const res = await fetch('/api/v1/settings')
    if (res.status === 401) {
      const body = await res.json().catch(() => ({}))
      return body.code === 'auth_not_configured' ? 'not_configured' : 'invalid'
    }
    return res.ok ? 'configured' : 'invalid'
  } catch {
    return 'invalid'
  }
}
