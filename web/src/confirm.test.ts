import { describe, expect, it } from 'vitest'
import { confirmAction, pendingConfirm, resolveConfirm } from './confirm'

describe('confirmAction', () => {
  it('resolves with the user choice', async () => {
    const answer = confirmAction({ title: '重置世界', message: '将清空探索记录' })
    expect(pendingConfirm.value?.title).toBe('重置世界')

    resolveConfirm(true)
    expect(await answer).toBe(true)
    expect(pendingConfirm.value).toBeNull()
  })

  it('resolves false when cancelled', async () => {
    const answer = confirmAction({ title: '删除角色', message: '不可撤销' })
    resolveConfirm(false)
    expect(await answer).toBe(false)
  })

  it('cancels a still-open request when another one opens', async () => {
    const first = confirmAction({ title: '第一个', message: '' })
    const second = confirmAction({ title: '第二个', message: '' })

    expect(await first).toBe(false)
    expect(pendingConfirm.value?.title).toBe('第二个')

    resolveConfirm(true)
    expect(await second).toBe(true)
  })
})
