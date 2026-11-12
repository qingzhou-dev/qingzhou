import { ref } from 'vue'

export type ConfirmOptions = {
  title: string
  message: string
  detail?: string
  warning?: string
  confirmLabel?: string
  cancelLabel?: string
}

export const pendingConfirm = ref<ConfirmOptions | null>(null)
let resolver: ((confirmed: boolean) => void) | null = null

/** Opens the in-app confirmation dialog and resolves with the user's choice. */
export function confirmAction(options: ConfirmOptions): Promise<boolean> {
  // A second request while one is open replaces nothing: resolve it as cancelled first.
  if (resolver) {
    resolver(false)
    resolver = null
  }
  pendingConfirm.value = options
  return new Promise<boolean>((resolve) => {
    resolver = resolve
  })
}

export function resolveConfirm(confirmed: boolean) {
  const resolve = resolver
  resolver = null
  pendingConfirm.value = null
  resolve?.(confirmed)
}

export function isConfirmOpen() {
  return pendingConfirm.value !== null
}
