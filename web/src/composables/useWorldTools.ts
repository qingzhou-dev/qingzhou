import { ref } from 'vue'
import type { World, WorldMessage, InventoryItem, ShopItem } from '../types'
import * as api from '../api'
import { confirmAction } from '../confirm'

// State + handlers for the deterministic tool modals (backpack / shop / bank).
// Owned by WorldAdventure via useWorldTools so the tool logic stays out of the
// 3000-line component and can be reasoned about (and eventually tested) alone.
export function useWorldTools(
  world: World,
  emitUpdate: (world: World, newMsg?: WorldMessage) => void
) {
  const activeToolModal = ref<'backpack' | 'shop' | 'bank' | null>(null)
  const toolLoading = ref(false)
  const toolFeedback = ref<{ type: 'success' | 'error'; message: string } | null>(null)

  // Tool tabs & inputs
  const backpackFilter = ref<string>('all')
  const shopTab = ref<'buy' | 'sell'>('buy')
  const bankMode = ref<'deposit' | 'withdraw'>('deposit')
  const bankAmount = ref<number>(20)

  function showFeedback(type: 'success' | 'error', message: string) {
    toolFeedback.value = { type, message }
    setTimeout(() => {
      if (toolFeedback.value?.message === message) {
        toolFeedback.value = null
      }
    }, 4500)
  }

  async function handleUseItem(item: InventoryItem) {
    if (toolLoading.value) return
    toolLoading.value = true
    try {
      const res = await api.useInventoryItem(world.id, item.name)
      emitUpdate(res.world, res.system_message)
      showFeedback('success', res.message)
    } catch (err: any) {
      showFeedback('error', err.message || '使用物品失败')
    } finally {
      toolLoading.value = false
    }
  }

  async function handleDropItem(item: InventoryItem) {
    if (toolLoading.value) return
    const confirmed = await confirmAction({
      title: '丢弃物品',
      detail: item.name,
      message: `确定要从行囊中丢弃【${item.name}】吗？丢弃后该物品会留在当前场景。`,
      confirmLabel: '确认丢弃',
    })
    if (!confirmed) return
    toolLoading.value = true
    try {
      const res = await api.dropInventoryItem(world.id, item.name, 1)
      emitUpdate(res.world, res.system_message)
      showFeedback('success', res.message)
    } catch (err: any) {
      showFeedback('error', err.message || '丢弃物品失败')
    } finally {
      toolLoading.value = false
    }
  }

  async function handleBuyItem(shopItem: ShopItem) {
    if (toolLoading.value) return
    const currentGold = world.player?.gold || 0
    if (currentGold < shopItem.price) {
      showFeedback('error', `随身金币不足！购买【${shopItem.name}】需 ${shopItem.price} G，您随身仅有 ${currentGold} G。`)
      return
    }
    toolLoading.value = true
    try {
      const res = await api.buyShopItem(world.id, shopItem.id || shopItem.name, 1)
      emitUpdate(res.world, res.system_message)
      showFeedback('success', res.message)
    } catch (err: any) {
      showFeedback('error', err.message || '购买商品失败')
    } finally {
      toolLoading.value = false
    }
  }

  async function handleSellItem(item: InventoryItem) {
    if (toolLoading.value) return
    toolLoading.value = true
    try {
      const res = await api.sellShopItem(world.id, item.name, 1)
      emitUpdate(res.world, res.system_message)
      showFeedback('success', res.message)
    } catch (err: any) {
      showFeedback('error', err.message || '出售物品失败')
    } finally {
      toolLoading.value = false
    }
  }

  async function handleBankExecute() {
    if (toolLoading.value) return
    const amt = Math.floor(bankAmount.value)
    if (!amt || amt <= 0) {
      showFeedback('error', '请输入有效的金额（必须大于0）')
      return
    }
    if (bankMode.value === 'deposit' && (world.player?.gold || 0) < amt) {
      showFeedback('error', `随身现金不足！您打算存入 ${amt} G，但随身现金仅有 ${world.player?.gold || 0} G。`)
      return
    }
    if (bankMode.value === 'withdraw' && (world.player?.bank_gold || 0) < amt) {
      showFeedback('error', `钱庄储蓄不足！您打算支取 ${amt} G，但钱庄储蓄仅有 ${world.player?.bank_gold || 0} G。`)
      return
    }

    toolLoading.value = true
    try {
      if (bankMode.value === 'deposit') {
        const res = await api.bankDeposit(world.id, amt)
        emitUpdate(res.world, res.system_message)
        showFeedback('success', res.message)
      } else {
        const res = await api.bankWithdraw(world.id, amt)
        emitUpdate(res.world, res.system_message)
        showFeedback('success', res.message)
      }
    } catch (err: any) {
      showFeedback('error', err.message || '钱庄操作失败')
    } finally {
      toolLoading.value = false
    }
  }

  return {
    activeToolModal,
    toolLoading,
    toolFeedback,
    backpackFilter,
    shopTab,
    bankMode,
    bankAmount,
    showFeedback,
    handleUseItem,
    handleDropItem,
    handleBuyItem,
    handleSellItem,
    handleBankExecute,
  }
}
