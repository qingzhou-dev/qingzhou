<script setup lang="ts">
import { ref, computed, nextTick, watch, onMounted, onUnmounted } from 'vue'
import type { World, WorldMessage, Settings, InventoryItem, ShopItem, CharacterMetrics, NPCDelta } from '../types'
import * as api from '../api'
import { formatNarrative, getUserActionForDM } from '../utils/novelFormat'
import { getAffectionInfo, getFearInfo, getObedienceInfo, getTrustInfo } from '../utils/worldMetrics'
import { getItemTypeLabel, getItemTypeBadgeClass } from '../utils/itemLabels'
import { avatarFor } from '../utils/avatar'
import { useWorldTools } from '../composables/useWorldTools'
import { PhArrowLeft, PhArrowsClockwise, PhGear, PhCompass, PhMapPin, PhArrowsOutSimple, PhArrowsInSimple, PhUsersThree, PhBackpack, PhHeart, PhCoins, PhPaperPlane, PhPower, PhLightbulb, PhScroll, PhChatCircle, PhQuestion, PhCpu, PhBookOpen, PhPencilSimple, PhShoppingCart, PhStorefront, PhBank, PhPackage, PhShield, PhSword, PhFlask, PhTrash, PhX, PhCheck, PhWarningCircle, PhArrowsLeftRight, PhEye, PhHeartbeat, PhFlame, PhSmiley, PhLock, PhCheckCircle, PhHand, PhDownloadSimple, PhDotsThree, PhFilmSlate, PhCaretDown } from '@phosphor-icons/vue'

const props = defineProps<{
  world: World
  messages: WorldMessage[]
  settings: Settings | null
  isGenerating: boolean
  lastNpcDelta?: NPCDelta | null
  generationError?: string | null
}>()

const emit = defineEmits<{
  (e: 'back-to-hall'): void
  (e: 'take-action', payload: { action: string; target_npc?: string; move_to?: string; mode?: 'player' | 'director' }): void
  (e: 'regenerate'): void
  (e: 'reset-world'): void
  (e: 'open-settings'): void
  (e: 'stop-generation'): void
  (e: 'edit-world', world: World): void
  (e: 'chat-with-character', char: any): void
  (e: 'update-world', world: World, newMsg?: WorldMessage): void
}>()

const inputAction = ref('')
const actionInputRef = ref<HTMLTextAreaElement | null>(null)
const interactionMode = ref<'player' | 'director'>('player')
const selectedNPC = ref<string>('')
const messagesContainer = ref<HTMLDivElement | null>(null)
const isMobile = ref(false)
const showChoices = ref(false)

function updateMobileState() {
  if (typeof window !== 'undefined') {
    isMobile.value = window.innerWidth < 768
  }
}

const showWorldMenu = ref(false)
const inputFocused = ref(false)
const sidebarCollapsed = ref(false)
const INPUT_MAX_HEIGHT = 160

function autoGrowInput(el: HTMLTextAreaElement) {
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, INPUT_MAX_HEIGHT)}px`
}

function handleInputKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    handleSend()
  }
}

function insertAtTarget(name: string) {
  handleSelectNPCTarget(name)
  nextTick(() => {
    const el = actionInputRef.value
    if (el) {
      autoGrowInput(el)
      el.focus()
    }
  })
}

// Wrap the current input in () to mark it as an action (not dialogue).
// Clicking again unwraps. The backend treats parenthesised text as
// physical action, everything else as spoken language.
function wrapAsAction() {
  const el = actionInputRef.value
  if (!el) return
  const text = inputAction.value.trim()
  if (!text) return
  if (text.startsWith('(') && text.endsWith(')')) {
    inputAction.value = text.slice(1, -1).trim()
  } else {
    inputAction.value = `(${text})`
  }
  nextTick(() => {
    el.focus()
    const len = inputAction.value.length
    el.setSelectionRange(len, len)
    autoGrowInput(el)
  })
}

function handleInputFocus() {
  inputFocused.value = true
  if (isMobile.value) {
    showChoices.value = false
  }
  setTimeout(() => {
    scrollToBottom()
  }, 100)
}

function handleViewportResize() {
  if (isMobile.value) {
    scrollToBottom()
  }
}

function isDirectorAction(text: string | null | undefined): boolean {
  if (!text) return false
  return (
    text.startsWith('🎬') ||
    text.startsWith('【导演') ||
    text.startsWith('[导演]') ||
    text.includes('导演指令') ||
    text.includes('导演分镜') ||
    text.includes('导演调度')
  )
}

function isDirectorMsg(msg: WorldMessage): boolean {
  return msg.mode === 'director' || msg.speaker_name?.includes('导演') || isDirectorAction(msg.content)
}

// Deterministic tool modals (backpack / shop / bank): state + handlers
// live in the useWorldTools composable to keep this component manageable.
const {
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
} = useWorldTools(props.world, (w, newMsg) => emit('update-world', w, newMsg))

// Psychological Dossier & Metric State
const inspectingCharacter = ref<any | null>(null)
const metricToast = ref<{ npc_name: string; text: string; details: string[] } | null>(null)

// Mobile responsiveness states
const showMobileHUD = ref(false)
const showMobileMoreMenu = ref(false)

watch(
  () => inputAction.value,
  (val) => {
    if (!val) {
      const el = actionInputRef.value
      if (el) el.style.height = 'auto'
    }
  }
)

watch(() => props.generationError, (err) => {
  if (err) {
    showFeedback('error', `推演异常: ${err}`)
  }
})

watch(() => props.lastNpcDelta, (delta) => {
  if (!delta) return
  const details: string[] = []
  if (delta.affection_delta) {
    details.push(`好感度 ${delta.affection_delta > 0 ? '+' : ''}${delta.affection_delta}`)
  }
  if (delta.fear_delta) {
    details.push(`恐惧度 ${delta.fear_delta > 0 ? '+' : ''}${delta.fear_delta}`)
  }
  if (delta.obedience_delta) {
    details.push(`服从度 ${delta.obedience_delta > 0 ? '+' : ''}${delta.obedience_delta}`)
  }
  if (delta.trust_delta) {
    details.push(`信任度 ${delta.trust_delta > 0 ? '+' : ''}${delta.trust_delta}`)
  }
  if (delta.hp_delta) {
    details.push(`生命值 ${delta.hp_delta > 0 ? '+' : ''}${delta.hp_delta}`)
  }
  if (delta.mood) {
    details.push(`心境转为「${delta.mood}」`)
  }

  if (details.length > 0) {
    metricToast.value = {
      npc_name: delta.npc_name,
      text: details.join(' | '),
      details
    }
    setTimeout(() => {
      metricToast.value = null
    }, 6000)
  }
})

function openCharacterDossier(c: any) {
  inspectingCharacter.value = c
}

function closeCharacterDossier() {
  inspectingCharacter.value = null
}

function handleQuickRoleplayAction(targetName: string, actionDesc: string) {
  closeCharacterDossier()
  selectedNPC.value = targetName
  inputAction.value = `@${targetName} ${actionDesc}`
  handleSend()
}

// Quantitative Status Helpers
// Current location info
const currentLocationInfo = computed(() => {
  return props.world.locations.find((l) => l.name === props.world.current_location) || props.world.locations[0]
})

// Unified bound characters list
const allBoundCharacters = computed(() => {
  let list: any[] = []
  if (props.world.characters && props.world.characters.length > 0) {
    list = props.world.characters
  } else {
    list = (props.world.npcs || []).map((n) => ({
      id: n.id.replace('npc_', ''),
      name: n.name,
      avatar: n.avatar,
      scenario_title: n.title,
      personality: n.personality,
      description: n.description,
      location: n.location,
      metrics: n.metrics,
      scenario: '',
      first_mes: '',
      mes_example: '',
      system_prompt: '',
      post_history_instructions: '',
      creator_notes: '',
      tags: [],
      alternate_greetings: []
    }))
  }

  return list.map((c) => {
    let m = c.metrics
    if (!m && props.world.npcs) {
      const matchNPC = props.world.npcs.find((n) => n.name === c.name || n.id === 'npc_' + c.id)
      if (matchNPC?.metrics) {
        m = matchNPC.metrics
      }
    }
    return {
      ...c,
      metrics: m || {
        hp: 100,
        max_hp: 100,
        affection: 35,
        fear: 5,
        obedience: 15,
        trust: 30,
        mood: '平静'
      }
    }
  })
})

// Characters currently in this location
const presentCharacters = computed(() => {
  return allBoundCharacters.value.filter(
    (c) => (c.location || props.world.current_location) === props.world.current_location
  )
})

// Characters residing in other locations of this world
const otherCharacters = computed(() => {
  return allBoundCharacters.value.filter(
    (c) => c.location && c.location !== props.world.current_location
  )
})

// Connected locations from current spot
const connectedLocations = computed(() => {
  return currentLocationInfo.value?.connected || []
})

// Structured Inventory computed
const structuredInventory = computed<InventoryItem[]>(() => {
  if (props.world.player?.inventory_items && props.world.player.inventory_items.length > 0) {
    return props.world.player.inventory_items
  }
  return (props.world.player?.inventory || []).map((name, idx) => ({
    id: `item_legacy_${idx}`,
    name,
    count: 1,
    type: (name.includes('剑') || name.includes('刀') || name.includes('弓')) ? 'weapon' : (name.includes('药') || name.includes('酒') || name.includes('肉') || name.includes('粮')) ? 'consumable' : (name.includes('甲') || name.includes('斗篷')) ? 'armor' : 'misc',
    price: 10,
    description: '随身物品',
    effect: (name.includes('药') || name.includes('酒') || name.includes('肉')) ? 'heal:20' : '',
  }))
})

const filteredInventory = computed(() => {
  if (backpackFilter.value === 'all') return structuredInventory.value
  return structuredInventory.value.filter((item) => item.type === backpackFilter.value)
})

// Shop items at current location
const currentLocationShopItems = computed<ShopItem[]>(() => {
  return currentLocationInfo.value?.shop_items || []
})

// Has bank in current location
const currentLocationHasBank = computed(() => {
  if (currentLocationInfo.value?.has_bank) return true
  const name = currentLocationInfo.value?.name || ''
  return name.includes('酒馆') || name.includes('钱庄') || name.includes('银行') || name.includes('大厅')
})

// Tool API Operations
// Get latest DM choices with intelligent fallbacks
const latestChoices = computed(() => {
  for (let i = props.messages.length - 1; i >= 0; i--) {
    const m = props.messages[i]
    if (m.role === 'dm') {
      // Ignore system tool receipts so that using/buying items doesn't wipe out narrative choices
      if (m.content && (m.content.startsWith('【系统') || m.content.startsWith('【钱庄'))) {
        continue
      }
      if (Array.isArray(m.choices) && m.choices.length > 0) {
        return m.choices
      }
    }
  }

  // Safety fallback if no DM message has explicit choices
  const fallbacks: string[] = []
  if (presentCharacters.value.length > 1) {
    fallbacks.push(`退至帘栊后静默旁观，细听【${presentCharacters.value[0].name}】与【${presentCharacters.value[1].name}】私下商议`)
  } else if (presentCharacters.value.length === 1) {
    fallbacks.push(`暂不作声，退立一旁静观【${presentCharacters.value[0].name}】的微表情与暗中动向`)
  }
  if (presentCharacters.value.length > 0) {
    fallbacks.push(`主动与【${presentCharacters.value[0].name}】交谈`)
  }
  if (connectedLocations.value.length > 0) {
    fallbacks.push(`动身前往【${connectedLocations.value[0]}】`)
  }
  if (props.world?.player?.inventory?.length) {
    fallbacks.push(`查看随身行囊中的【${props.world.player.inventory[0]}】`)
  }
  fallbacks.push(`仔细端详【${props.world?.current_location || '当前区域'}】四周的陈设与环境`)
  return fallbacks
})

function scrollToBottom(smooth = false) {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTo({
        top: messagesContainer.value.scrollHeight,
        behavior: smooth ? 'smooth' : 'auto',
      })
    }
    setTimeout(() => {
      if (messagesContainer.value) {
        messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
      }
    }, 120)
  })
}

watch(
  () => props.messages.length,
  () => scrollToBottom(true)
)

watch(
  () => props.isGenerating,
  (val) => {
    if (!val) {
      scrollToBottom(true)
    }
  }
)

const availableModels = ref<string[]>([])

onMounted(() => {
  scrollToBottom()
  updateMobileState()
  if (typeof window !== 'undefined') {
    window.addEventListener('resize', updateMobileState)
    window.visualViewport?.addEventListener('resize', handleViewportResize)
    window.visualViewport?.addEventListener('scroll', handleViewportResize)
    showChoices.value = window.innerWidth >= 768
  }
  const cached = localStorage.getItem('qingzhou_available_models')
  if (cached) {
    try {
      const parsed = JSON.parse(cached)
      if (Array.isArray(parsed) && parsed.length > 0) {
        availableModels.value = parsed
      }
    } catch (e) {}
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', updateMobileState)
    window.visualViewport?.removeEventListener('resize', handleViewportResize)
    window.visualViewport?.removeEventListener('scroll', handleViewportResize)
  }
})

async function handleQuickModelChange(e: Event) {
  const target = e.target as HTMLSelectElement
  const newModel = target.value
  props.world.model = newModel
  try {
    await api.saveWorld(props.world)
    showFeedback('success', `本故事模型已切换为：${newModel || '全局默认 (' + (props.settings?.model || 'deepseek-chat') + ')'}`)
  } catch (err: any) {
    showFeedback('error', '切换模型失败: ' + err.message)
  }
}

// Action handling
function handleSend() {
  const text = inputAction.value.trim()
  if (!text || props.isGenerating) return

  if (interactionMode.value === 'director') {
    emit('take-action', {
      action: text.startsWith('🎬') ? text : `🎬 导演指令：${text}`,
      mode: 'director',
    })
    inputAction.value = ''
    return
  }

  // 1. Target NPC extraction: from @NPC name or selectedNPC
  let targetNPC = selectedNPC.value
  const atMatch = text.match(/@([^\s，,：:!！?？]+)/)
  if (atMatch) {
    targetNPC = atMatch[1]
  }

  // 2. Movement Intent extraction
  let moveTo: string | undefined = undefined
  const moveMatch = text.match(/(?:前往|动身前往|去往|赶往|移动到|移步至|步入|回|转入|来到|走入|走到|去)【?([^】\s，,。！？!]+)】?/)
  if (moveMatch) {
    const candidate = moveMatch[1].trim()
    const matchedLoc = props.world.locations?.find(
      (l) => l.name === candidate || l.name.includes(candidate) || candidate.includes(l.name)
    )
    if (matchedLoc) {
      moveTo = matchedLoc.name
    }
  }

  emit('take-action', {
    action: text,
    target_npc: targetNPC,
    move_to: moveTo,
    mode: 'player',
  })
  inputAction.value = ''
}

function handleDirectorPreset(template: string) {
  if (props.isGenerating) return
  emit('take-action', {
    action: template.startsWith('🎬') ? template : `🎬 导演指令：${template}`,
    mode: 'director',
  })
}

function handleChooseChoice(choice: string) {
  if (props.isGenerating) return
  if (isMobile.value) {
    showChoices.value = false
  }

  let moveTo: string | undefined = undefined
  const moveMatch = choice.match(/(?:前往|动身前往|去往|赶往|移动到|移步至|步入|回|转入|来到|走入|走到|去)【?([^】\s，,。！？!]+)】?/)
  if (moveMatch) {
    const candidate = moveMatch[1].trim()
    const matchedLoc = props.world.locations?.find(
      (l) => l.name === candidate || l.name.includes(candidate) || candidate.includes(l.name)
    )
    if (matchedLoc) {
      moveTo = matchedLoc.name
    }
  }

  const isDirector = isDirectorAction(choice)

  emit('take-action', {
    action: choice,
    move_to: moveTo,
    mode: isDirector ? 'director' : 'player',
  })
}

function handleBystanderObserve() {
  if (props.isGenerating) return
  if (presentCharacters.value.length > 1) {
    const c1 = presentCharacters.value[0].name
    const c2 = presentCharacters.value[1].name
    emit('take-action', {
      action: `退后数步隐入屏风帘栊之后，静默收声，暗中观察【${c1}】与【${c2}】私下如何商议对话与神色互动`,
    })
  } else if (presentCharacters.value.length === 1) {
    const c1 = presentCharacters.value[0].name
    emit('take-action', {
      action: `暂不言语，退立一旁静观【${c1}】此刻的微表情、自语与暗中动向`,
    })
  } else {
    emit('take-action', {
      action: `静立暗处收敛声息，细心探查四周的私下动向与各方动静`,
    })
  }
}

function handleMoveTo(locName: string) {
  showMobileHUD.value = false
  if (props.isGenerating) return
  emit('take-action', {
    action: `动身前往【${locName}】`,
    move_to: locName,
  })
}

function handleSelectNPCTarget(npcName: string) {
  showMobileHUD.value = false
  selectedNPC.value = npcName
  if (!inputAction.value.includes(`@${npcName}`)) {
    inputAction.value = `@${npcName} ` + inputAction.value
  }
}

function handleExportWorld() {
  api.downloadWorldPackage(props.world.id, 'json', props.world.title)
}
</script>

<template>
  <div class="flex-1 flex flex-col h-full min-h-0 overflow-hidden bg-[#0b1219] select-none text-gray-100 relative">
    <!-- Top Adventure Header -->
    <header class="h-14 border-b border-gray-800/90 bg-[#0d1a22]/90 backdrop-blur-md px-3 md:px-4 flex items-center justify-between z-20 shrink-0">
      <!-- Left: Back Button & Location / Mobile HUD Trigger -->
      <div class="flex items-center space-x-2 sm:space-x-3 min-w-0">
        <button
          @click="emit('back-to-hall')"
          class="flex items-center space-x-1 px-2.5 py-1.5 rounded-xl bg-gray-800/90 hover:bg-gray-700 text-gray-200 text-xs font-semibold border border-gray-700/60 transition-all shadow-sm group shrink-0"
          title="离开大世界返回剧本大厅"
        >
          <PhArrowLeft class="text-[16px] text-teal-400 group-hover:-translate-x-0.5 transition-transform" />
          <span class="hidden sm:inline">大厅</span>
        </button>

        <div class="h-4 w-[1px] bg-gray-800 mx-0.5 hidden sm:block"></div>

        <h2 class="text-xs md:text-sm font-bold text-white truncate max-w-[120px] md:max-w-xs hidden sm:block">
          {{ world.title }}
        </h2>

        <!-- Current Location Button (Click to open HUD on mobile or inspect on desktop) -->
        <button
          @click="showMobileHUD = true"
          class="px-2.5 py-1 rounded-xl bg-rose-950/70 hover:bg-rose-900/90 border border-rose-800/50 text-xs text-rose-200 font-bold flex items-center gap-1.5 shadow-sm active:scale-95 transition-all truncate"
          title="点击查看当前驻足区域详情、探索移动与在场角色"
        >
          <PhMapPin class="text-[14px] text-rose-400 shrink-0" />
          <span class="truncate max-w-[90px] md:max-w-xs">{{ world.current_location }}</span>
          <span class="text-[9px] px-1 py-0.2 rounded bg-rose-900/80 text-rose-300 font-mono lg:hidden shrink-0">状态</span>
        </button>
      </div>

      <!-- Center: Deterministic Tools Quick Access Bar (mobile/tablet only; desktop has the sidebar) -->
      <div class="hidden lg:flex items-center space-x-1 sm:space-x-1.5 shrink-0">
        <!-- 🎒 Backpack Tool Button -->
        <button
          @click="activeToolModal = 'backpack'"
          class="flex items-center space-x-1 px-2 sm:px-2.5 py-1.5 rounded-xl bg-teal-950/60 hover:bg-teal-900/80 border border-teal-800/60 text-teal-200 text-xs font-semibold transition-all shadow-sm"
          title="打开行囊背包（消耗品、武器与物品管理）"
        >
          <PhBackpack class="text-[14px] text-teal-400" />
          <span class="hidden md:inline">行囊</span>
          <span class="px-1.5 py-0.2 rounded-full bg-teal-800/80 text-[10px] text-white font-mono">
            {{ structuredInventory.length }}
          </span>
        </button>

        <!-- 🛒 Shop Tool Button -->
        <button
          @click="activeToolModal = 'shop'"
          class="flex items-center space-x-1 px-2 sm:px-2.5 py-1.5 rounded-xl bg-amber-950/60 hover:bg-amber-900/80 border border-amber-800/60 text-amber-200 text-xs font-semibold transition-all shadow-sm"
          title="访问当前区域货铺与商人货架"
        >
          <PhShoppingCart class="text-[14px] text-amber-400" />
          <span class="hidden md:inline">货铺</span>
          <span v-if="currentLocationShopItems.length > 0" class="px-1.5 py-0.2 rounded-full bg-amber-700/80 text-[10px] text-white font-mono">
            {{ currentLocationShopItems.length }}
          </span>
        </button>

        <!-- 🏦 Bank Tool Button -->
        <button
          @click="activeToolModal = 'bank'"
          class="flex items-center space-x-1 px-2 sm:px-2.5 py-1.5 rounded-xl bg-blue-950/60 hover:bg-blue-900/80 border border-blue-800/60 text-blue-200 text-xs font-semibold transition-all shadow-sm"
          title="访问钱庄保险库（资金避险安全储蓄）"
        >
          <PhBank class="text-[14px] text-blue-400" />
          <span class="hidden md:inline">钱庄</span>
          <span class="text-[10px] text-blue-300 font-mono font-bold">
            {{ world.player?.bank_gold || 0 }}G
          </span>
        </button>
      </div>

      <!-- Right: Desktop Controls -->
      <div class="hidden lg:flex items-center space-x-2 shrink-0">
        <!-- Mock Mode Alert if active -->
        <button
          v-if="settings?.mock_mode"
          @click="emit('open-settings')"
          class="flex items-center space-x-1 px-2.5 py-1 rounded-xl bg-amber-950/70 border border-amber-600/50 text-xs text-amber-300 hover:bg-amber-900 transition-colors"
          title="当前处于离线演播模式，点击打开设置开启真实大模型"
        >
          <PhLightbulb class="text-[14px] text-amber-400 animate-pulse" />
          <span class="font-semibold">离线演播中</span>
        </button>

        <!-- Story Model Indicator -->
        <div class="flex items-center space-x-1.5 px-2.5 py-1 rounded-xl bg-teal-950/40 border border-teal-800/50 text-xs">
          <span
            class="w-1.5 h-1.5 rounded-full"
            :class="isGenerating ? 'bg-amber-400 animate-ping' : (settings?.mock_mode ? 'bg-amber-400' : 'bg-emerald-400')"
          ></span>
          <PhCpu class="text-[14px] text-teal-400 flex-shrink-0" />
          <span class="text-[11px] text-gray-400">模型:</span>
          <select
            :value="props.world.model || ''"
            @change="handleQuickModelChange"
            class="bg-transparent text-teal-200 text-xs font-semibold focus:outline-none cursor-pointer max-w-[130px] truncate"
            title="点击为当前故事切换 AI 模型"
          >
            <option value="" class="bg-[#0f1a22] text-gray-300">
              全局: {{ props.settings?.model || 'deepseek-chat' }}
            </option>
            <option v-for="m in availableModels" :key="m" :value="m" class="bg-[#0f1a22] text-gray-100">
              {{ m }}
            </option>
          </select>
        </div>

        <!-- World Tools Dropdown: export / edit / reset / settings -->
        <div class="relative">
          <button
            @click="showWorldMenu = !showWorldMenu"
            class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-gray-900 border border-gray-800 hover:border-gray-700 text-gray-300 hover:text-white text-xs font-medium transition-all shadow-sm"
            title="世界操作"
          >
            <PhDotsThree class="text-[14px]" />
            <span>世界</span>
          </button>
          <div
            v-if="showWorldMenu"
            class="absolute right-0 top-full mt-1.5 w-40 rounded-2xl border border-gray-800 bg-[#101a22] shadow-xl overflow-hidden z-30"
          >
            <button
              @click="showWorldMenu = false; handleExportWorld()"
              class="w-full flex items-center space-x-2 px-3.5 py-2.5 text-xs text-emerald-200 hover:bg-emerald-950/50 transition-colors"
            >
              <PhDownloadSimple class="text-[14px]" /> 导出世界包
            </button>
            <button
              @click="showWorldMenu = false; emit('edit-world', world)"
              class="w-full flex items-center space-x-2 px-3.5 py-2.5 text-xs text-teal-200 hover:bg-teal-950/50 transition-colors"
            >
              <PhBookOpen class="text-[14px]" /> 编辑世界设定
            </button>
            <button
              @click="showWorldMenu = false; emit('reset-world')"
              class="w-full flex items-center space-x-2 px-3.5 py-2.5 text-xs text-amber-200 hover:bg-amber-950/50 transition-colors"
            >
              <PhArrowsClockwise class="text-[14px]" /> 重置探索进度
            </button>
            <div class="h-px bg-gray-800"></div>
            <button
              @click="showWorldMenu = false; emit('open-settings')"
              class="w-full flex items-center space-x-2 px-3.5 py-2.5 text-xs text-gray-300 hover:bg-gray-800 transition-colors"
            >
              <PhGear class="text-[14px]" /> 系统设置
            </button>
          </div>
        </div>
      </div>

      <!-- Right: Mobile More Menu Button -->
      <div class="flex lg:hidden items-center space-x-1 shrink-0">
        <button
          @click="showMobileMoreMenu = true"
          class="p-2 rounded-xl text-gray-300 hover:text-white bg-gray-900/90 border border-gray-800 hover:border-gray-700 transition-colors shadow-sm"
          title="更多操作菜单"
        >
          <PhDotsThree class="text-[16px] text-teal-400" />
        </button>
      </div>
    </header>

    <!-- Main Workspace Layout: Left World HUD Panel + Right Narrative & Action Stream -->
    <div class="flex-1 flex min-h-0 min-w-0 w-full overflow-hidden">
      <!-- Left World HUD Sidebar (可折叠或固定) -->
      <aside
        v-if="!sidebarCollapsed"
        class="w-80 border-r border-gray-800/80 bg-[#0d1018]/95 overflow-y-auto p-4 flex flex-col space-y-4 hidden lg:flex select-text"
      >
        <!-- Collapse toggle -->
        <button
          @click="sidebarCollapsed = true"
          class="w-full flex items-center justify-center gap-1.5 py-1.5 rounded-xl text-gray-500 hover:text-teal-300 hover:bg-gray-800/60 text-[11px] transition-colors"
          title="收起面板，沉浸阅读"
        >
          <PhArrowsInSimple class="text-[14px]" />
          <span>收起面板</span>
        </button>

        <!-- 1. Location Card & Teleportation / Movement -->
        <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
              <PhMapPin class="text-[16px] text-rose-400" /> 当前驻足地点
            </span>
            <span class="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400">区域</span>
          </div>

          <div class="text-sm font-bold text-white">
            {{ currentLocationInfo?.name }}
          </div>

          <p class="text-xs text-gray-400 leading-relaxed">
            {{ currentLocationInfo?.description }}
          </p>

          <!-- Scene History & Memory Notes -->
          <div v-if="currentLocationInfo?.memory_notes && currentLocationInfo.memory_notes.length > 0" class="pt-2 border-t border-gray-800/80 space-y-1.5">
            <span class="text-[10px] font-semibold text-amber-400/90 uppercase tracking-wider flex items-center gap-1">
              <PhBookOpen class="text-[12px] text-amber-400" /> 场景过往痕迹 (长期印记):
            </span>
            <div class="space-y-1">
              <div
                v-for="(note, nIdx) in currentLocationInfo.memory_notes"
                :key="nIdx"
                class="text-[11px] text-amber-200/80 bg-amber-950/30 px-2 py-1 rounded border border-amber-900/40 flex items-start gap-1.5"
              >
                <span class="text-amber-400 text-xs leading-none mt-0.5">•</span>
                <span class="leading-tight">{{ note }}</span>
              </div>
            </div>
          </div>

          <!-- Connected movement locations -->
          <div v-if="connectedLocations.length > 0" class="pt-2 border-t border-gray-800/80 space-y-2">
            <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider flex items-center gap-1">
              <PhMapPin class="text-[12px]" /> 可动身前往的区域:
            </span>
            <div class="flex flex-col gap-1.5">
              <button
                v-for="loc in connectedLocations"
                :key="loc"
                @click="handleMoveTo(loc)"
                :disabled="isGenerating"
                class="px-2.5 py-1.5 rounded-xl bg-gray-900 hover:bg-teal-950/60 border border-gray-800 hover:border-teal-600/50 text-left text-xs text-teal-200 font-medium transition-all flex items-center justify-between group disabled:opacity-40"
              >
                <span>前往【{{ loc }}】</span>
                <span class="text-[10px] text-gray-500 group-hover:text-teal-300">移动 →</span>
              </button>
            </div>
          </div>
        </div>

        <!-- 2. Present Characters in this location -->
        <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
              <PhUsersThree class="text-[16px] text-teal-400" /> 在场入驻角色 ({{ presentCharacters.length }})
            </span>
            <button
              @click="emit('edit-world', world)"
              class="text-[10px] text-teal-400 hover:text-teal-300"
              title="管理本大世界角色"
            >
              + 管理角色
            </button>
          </div>

          <div v-if="presentCharacters.length > 0" class="space-y-2">
            <div
              v-for="c in presentCharacters"
              :key="c.id || c.name"
              :class="[
                'p-2.5 rounded-2xl border transition-all flex flex-col space-y-2 group shadow-sm',
                c.name === selectedNPC
                  ? 'border-teal-500/50 bg-teal-950/30'
                  : 'bg-[#12212b] border-gray-800/90 hover:border-teal-500/50'
              ]"
            >
              <!-- Character Row: avatar + name + mood -->
              <div class="flex items-center space-x-2.5">
                <div class="relative cursor-pointer" @click="openCharacterDossier(c)" title="查看该角色的心境与量化档案">
                  <img
                    :src="avatarFor(c.avatar, c.name)"
                    :alt="c.name"
                    class="w-9 h-9 rounded-xl object-cover ring-1 ring-teal-500/40 group-hover:ring-teal-400 transition-all shadow-md flex-shrink-0"
                  />
                  <span class="absolute -bottom-1 -right-1 text-[8px] px-1 py-0.2 rounded bg-gray-950/90 text-teal-300 ring-1 ring-teal-500/50 font-medium">
                    {{ c.metrics?.mood || '平静' }}
                  </span>
                </div>
                <div class="min-w-0 flex-1">
                  <span
                    @click="openCharacterDossier(c)"
                    class="text-xs font-bold text-white group-hover:text-teal-300 transition-colors truncate cursor-pointer hover:underline"
                  >
                    {{ c.name }}
                  </span>
                  <p class="text-[10px] text-gray-400 line-clamp-1 mt-0.5" :title="c.personality || c.description">
                    {{ c.personality || c.description }}
                  </p>
                </div>
              </div>

              <!-- Compact Meters: HP/Affection dual row + Fear/Obedience/Trust mini row -->
              <div class="space-y-1.5 bg-gray-950/60 p-2 rounded-xl border border-gray-800/80 text-[10px]">
                <div class="grid grid-cols-2 gap-2">
                  <div class="space-y-0.5">
                    <div class="flex items-center justify-between text-[9px] text-gray-400">
                      <span class="flex items-center gap-1 text-emerald-400">
                        <PhHeartbeat class="text-[10px]" /> 体魄
                      </span>
                      <span class="font-mono text-gray-300">{{ c.metrics?.hp || 100 }}/{{ c.metrics?.max_hp || 100 }}</span>
                    </div>
                    <div class="h-1.5 w-full bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                      <div
                        class="h-full bg-gradient-to-r from-emerald-500 to-teal-400 transition-all duration-500"
                        :style="{ width: `${Math.min(100, Math.max(0, ((c.metrics?.hp || 100) / (c.metrics?.max_hp || 100)) * 100))}%` }"
                      ></div>
                    </div>
                  </div>
                  <div class="space-y-0.5">
                    <div class="flex items-center justify-between text-[9px]">
                      <span class="flex items-center gap-1 text-rose-400">
                        <PhHeart class="text-[10px]" /> 好感
                      </span>
                      <span :class="getAffectionInfo(c.metrics?.affection).color" class="font-medium text-[8px]">
                        {{ getAffectionInfo(c.metrics?.affection).label }} ({{ c.metrics?.affection ?? 35 }})
                      </span>
                    </div>
                    <div class="h-1.5 w-full bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                      <div
                        class="h-full transition-all duration-500"
                        :class="getAffectionInfo(c.metrics?.affection).barColor"
                        :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.affection ?? 35))}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
                <div class="grid grid-cols-3 gap-1.5 pt-1 border-t border-gray-900">
                  <div class="space-y-0.5">
                    <div class="flex items-center justify-between text-[8px]">
                      <span class="flex items-center gap-0.5 text-teal-400">
                        <PhEye class="text-[8px]" /> 恐惧
                      </span>
                      <span :class="getFearInfo(c.metrics?.fear).color" class="font-mono">{{ c.metrics?.fear ?? 5 }}</span>
                    </div>
                    <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                      <div
                        class="h-full transition-all duration-500"
                        :class="getFearInfo(c.metrics?.fear).barColor"
                        :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.fear ?? 5))}%` }"
                      ></div>
                    </div>
                  </div>
                  <div class="space-y-0.5">
                    <div class="flex items-center justify-between text-[8px]">
                      <span class="flex items-center gap-0.5 text-amber-400">
                        <PhLock class="text-[8px]" /> 服从
                      </span>
                      <span :class="getObedienceInfo(c.metrics?.obedience).color" class="font-mono">{{ c.metrics?.obedience ?? 15 }}</span>
                    </div>
                    <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                      <div
                        class="h-full transition-all duration-500"
                        :class="getObedienceInfo(c.metrics?.obedience).barColor"
                        :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.obedience ?? 15))}%` }"
                      ></div>
                    </div>
                  </div>
                  <div class="space-y-0.5">
                    <div class="flex items-center justify-between text-[8px]">
                      <span class="flex items-center gap-0.5 text-teal-400">
                        <PhShield class="text-[8px]" /> 信任
                      </span>
                      <span :class="getTrustInfo(c.metrics?.trust).color" class="font-mono">{{ c.metrics?.trust ?? 30 }}</span>
                    </div>
                    <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                      <div
                        class="h-full transition-all duration-500"
                        :class="getTrustInfo(c.metrics?.trust).barColor"
                        :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.trust ?? 30))}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action buttons row -->
              <div class="flex items-center space-x-1.5">
                <button
                  @click="openCharacterDossier(c)"
                  class="flex-1 py-1.5 px-2 rounded-lg bg-gray-900 hover:bg-gray-800 border border-gray-800 text-[10px] text-gray-300 font-medium flex items-center justify-center gap-1 transition-colors"
                  title="查看TA的心境演变与量化详情"
                >
                  <PhHeartbeat class="text-[12px] text-teal-400" />
                  <span>档案</span>
                </button>
                <button
                  @click="handleSelectNPCTarget(c.name)"
                  class="flex-1 py-1.5 px-2 rounded-lg bg-teal-950/60 hover:bg-teal-900/80 border border-gray-800 hover:border-teal-600/50 text-[10px] text-teal-300 font-medium flex items-center justify-center gap-1 transition-colors"
                  title="在当前大世界剧情中向TA搭话"
                >
                  <PhUsersThree class="text-[12px] text-teal-400" />
                  <span>交谈</span>
                </button>
                <button
                  @click="emit('chat-with-character', c)"
                  class="flex-1 py-1.5 px-2 rounded-lg bg-rose-950/40 hover:bg-rose-900/60 border border-rose-800/40 text-[10px] text-rose-300 font-medium flex items-center justify-center gap-1 transition-colors"
                  title="开启与该角色的专属深度对话"
                >
                  <PhChatCircle class="text-[12px] text-rose-400" />
                  <span>私聊</span>
                </button>
              </div>
            </div>
          </div>
          <div v-else class="text-xs text-gray-500 italic py-2">
            当前区域暂无入驻角色，您可以前往其他区域探索，或点击右上角「+ 管理角色」指派角色。
          </div>

          <!-- Other Characters in World -->
          <div v-if="otherCharacters.length > 0" class="pt-3 border-t border-gray-800/80 space-y-2">
            <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider block">
              本世界其他区域角色 ({{ otherCharacters.length }}):
            </span>
            <div class="space-y-1.5">
              <div
                v-for="c in otherCharacters"
                :key="c.id || c.name"
                class="p-2 rounded-xl bg-gray-950/60 border border-gray-800 flex items-center justify-between text-xs"
              >
                <div class="flex items-center space-x-2 min-w-0">
                  <img :src="avatarFor(c.avatar, c.name)" class="w-6 h-6 rounded-lg object-cover" />
                  <span class="text-gray-300 font-medium truncate">{{ c.name }}</span>
                  <span class="text-[10px] text-teal-400">在【{{ c.location }}】</span>
                </div>
                <button
                  @click="handleMoveTo(c.location!)"
                  class="text-[10px] text-teal-400 hover:text-teal-300 flex items-center gap-0.5 ml-2 whitespace-nowrap"
                >
                  <span>前往 →</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- 3. Player Stats & Inventory & Deterministic Tools -->
        <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
              <PhHeart class="text-[16px] text-rose-500" /> 冒险者状态
            </span>
            <span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-950/80 text-emerald-300 border border-emerald-800/40">
              {{ world.player?.status || '正常' }}
            </span>
          </div>

          <!-- HP Bar -->
          <div class="space-y-2 pt-1 text-xs">
            <div>
              <div class="flex justify-between text-[11px] mb-1 font-semibold text-gray-300">
                <span>生命值 (HP)</span>
                <span class="font-mono">{{ world.player?.hp }} / {{ world.player?.max_hp }}</span>
              </div>
              <div class="w-full h-2 rounded-full bg-gray-900 overflow-hidden">
                <div
                  class="h-full bg-gradient-to-r from-rose-600 to-rose-400 transition-all duration-500"
                  :style="{ width: `${Math.min(100, Math.max(0, ((world.player?.hp || 0) / (world.player?.max_hp || 100)) * 100))}%` }"
                ></div>
              </div>
            </div>

            <!-- Dual Economy: Cash on Hand vs Bank Savings -->
            <div class="grid grid-cols-2 gap-2 pt-1">
              <div class="p-2.5 rounded-xl bg-gray-900/90 border border-gray-800/90 flex flex-col justify-between">
                <div class="text-[10px] text-gray-400 flex items-center gap-1 font-medium">
                  <PhCoins class="text-[12px] text-amber-400" /> 随身现金
                </div>
                <div class="font-bold text-amber-300 font-mono text-sm mt-1">
                  {{ world.player?.gold || 0 }} <span class="text-[10px] font-normal text-amber-400/80">G</span>
                </div>
              </div>

              <div class="p-2.5 rounded-xl bg-blue-950/30 border border-blue-900/40 flex flex-col justify-between">
                <div class="text-[10px] text-blue-300 flex items-center gap-1 font-medium">
                  <PhBank class="text-[12px] text-blue-400" /> 钱庄储蓄
                </div>
                <div class="font-bold text-blue-300 font-mono text-sm mt-1">
                  {{ world.player?.bank_gold || 0 }} <span class="text-[10px] font-normal text-blue-400/80">G</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Deterministic Tools Fast Access Buttons -->
          <div class="grid grid-cols-3 gap-1.5 pt-1">
            <button
              @click="activeToolModal = 'backpack'"
              class="py-1.5 px-1.5 rounded-xl bg-teal-950/40 hover:bg-teal-900/60 border border-teal-800/40 text-teal-200 text-[10px] font-semibold flex flex-col items-center justify-center gap-0.5 transition-all shadow-sm"
              title="打开背包整理道具"
            >
              <PhBackpack class="text-[14px] text-teal-400" />
              <span>行囊({{ structuredInventory.length }})</span>
            </button>

            <button
              @click="activeToolModal = 'shop'"
              class="py-1.5 px-1.5 rounded-xl bg-amber-950/40 hover:bg-amber-900/60 border border-amber-800/40 text-amber-200 text-[10px] font-semibold flex flex-col items-center justify-center gap-0.5 transition-all shadow-sm"
              title="访问当地货铺与商人"
            >
              <PhShoppingCart class="text-[14px] text-amber-400" />
              <span>货铺({{ currentLocationShopItems.length }})</span>
            </button>

            <button
              @click="activeToolModal = 'bank'"
              class="py-1.5 px-1.5 rounded-xl bg-blue-950/40 hover:bg-blue-900/60 border border-blue-800/40 text-blue-200 text-[10px] font-semibold flex flex-col items-center justify-center gap-0.5 transition-all shadow-sm"
              title="访问钱庄保险库存取资金"
            >
              <PhBank class="text-[14px] text-blue-400" />
              <span>钱庄存取</span>
            </button>
          </div>

          <!-- Structured Inventory Quick List with One-Click Use -->
          <div class="pt-2 border-t border-gray-800/80 space-y-1.5">
            <div class="flex items-center justify-between text-[10px] font-semibold text-gray-500 uppercase tracking-wider">
              <span class="flex items-center gap-1">
                <PhPackage class="text-[12px] text-teal-400" /> 随身行囊道具:
              </span>
              <button
                @click="activeToolModal = 'backpack'"
                class="text-teal-400 hover:text-teal-300 normal-case"
              >
                全部详情 →
              </button>
            </div>

            <div v-if="structuredInventory.length > 0" class="space-y-1.5">
              <div
                v-for="item in structuredInventory.slice(0, 4)"
                :key="item.id"
                class="p-1.5 rounded-lg bg-gray-900/90 border border-gray-800/90 flex items-center justify-between text-xs"
              >
                <div class="flex items-center space-x-1.5 min-w-0">
                  <PhFlask v-if="item.type === 'consumable'" class="text-[12px] text-emerald-400 flex-shrink-0" />
                  <PhSword v-else-if="item.type === 'weapon'" class="text-[12px] text-rose-400 flex-shrink-0" />
                  <PhShield v-else-if="item.type === 'armor'" class="text-[12px] text-blue-400 flex-shrink-0" />
                  <PhPackage v-else class="text-[12px] text-gray-400 flex-shrink-0" />
                  <span class="text-gray-200 truncate font-medium text-[11px]">{{ item.name }}</span>
                  <span v-if="item.count > 1" class="text-[10px] text-gray-400 font-mono">x{{ item.count }}</span>
                </div>

                <div class="flex items-center space-x-1 flex-shrink-0">
                  <button
                    v-if="item.type === 'consumable'"
                    @click="handleUseItem(item)"
                    :disabled="toolLoading"
                    class="px-2 py-0.5 rounded bg-emerald-950 hover:bg-emerald-800 text-[10px] text-emerald-300 border border-emerald-700/50 font-semibold transition-colors disabled:opacity-40"
                    title="立即服用"
                  >
                    使用
                  </button>
                  <span v-else class="text-[9px] px-1.5 py-0.2 rounded bg-gray-800 text-gray-400">
                    {{ getItemTypeLabel(item.type) }}
                  </span>
                </div>
              </div>
              <div v-if="structuredInventory.length > 4" class="text-center pt-0.5">
                <button
                  @click="activeToolModal = 'backpack'"
                  class="text-[10px] text-gray-400 hover:text-gray-300 underline"
                >
                  还有 {{ structuredInventory.length - 4 }} 件物品...
                </button>
              </div>
            </div>
            <div v-else class="text-xs text-gray-500 italic py-1">
              行囊空空如也，可前往货铺采购
            </div>
          </div>

          <!-- Quests / Rumors -->
          <div v-if="world.player?.quests && world.player.quests.length > 0" class="pt-2 border-t border-gray-800/80 space-y-1.5">
            <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider flex items-center gap-1">
              <PhScroll class="text-[12px] text-teal-400" /> 当前调查目标 / 线索:
            </span>
            <ul class="space-y-1 text-[11px] text-teal-200 list-disc list-inside">
              <li v-for="q in world.player.quests" :key="q" class="leading-tight">
                {{ q }}
              </li>
            </ul>
          </div>
        </div>

        <!-- 4. World Lore & Background Lore Card -->
        <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-2.5 shadow-md">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
              <PhBookOpen class="text-[16px] text-teal-400" /> 世界背景与法则
            </span>
            <button
              @click="emit('edit-world', world)"
              class="text-[11px] text-teal-400 hover:text-teal-300 flex items-center gap-1 transition-colors"
            >
              <PhPencilSimple class="text-[12px]" />
              <span>编辑</span>
            </button>
          </div>
          <p class="text-[11px] text-gray-400 leading-relaxed line-clamp-4">
            {{ world.worldview || world.description }}
          </p>
        </div>
      </aside>

      <!-- Center & Right: DM Narrative Stream & Action Dock -->
        <!-- Reopen HUD when sidebar is collapsed -->
        <button
          v-if="sidebarCollapsed"
          @click="sidebarCollapsed = false"
          class="hidden lg:flex items-center gap-2 px-3.5 py-3 rounded-xl bg-[#12212b] border border-teal-800/50 hover:border-teal-500/60 text-teal-200 text-xs font-medium transition-colors shrink-0"
          title="展开大世界状态面板"
        >
          <PhArrowsOutSimple class="text-[16px] text-teal-400" />
          <span>状态面板</span>
        </button>

      <main class="flex-1 flex flex-col min-h-0 min-w-0 overflow-hidden bg-[#0b1219]">
        <!-- Messages Narrative Scroll -->
        <div
          ref="messagesContainer"
          class="flex-1 min-h-0 overflow-y-auto px-3 sm:px-6 md:px-8 py-3 sm:py-6 space-y-4 sm:space-y-6 select-text scroll-smooth"
        >
          <!-- Message Turns -->
          <div
            v-for="(msg, idx) in messages"
            :key="msg.id || idx"
            class="max-w-3xl mx-auto w-full transition-all"
          >
            <!-- DM World Narrative Card -->
            <div
              v-if="msg.role === 'dm'"
              class="relative rounded-3xl p-5 md:p-7 bg-[#101a22]/95 border border-slate-700/40 backdrop-blur-md overflow-hidden space-y-4 transition-all"
            >
              <!-- Decorative Top Accent Glow Line -->
              <div class="absolute top-0 left-0 right-0 h-[2px] bg-gradient-to-r from-transparent via-teal-500/70 to-transparent"></div>

              <div class="flex items-center justify-between pb-3 border-b border-teal-900/30">
                <div class="flex items-center space-x-2.5">
                  <div class="w-7 h-7 rounded-xl bg-teal-900/60 border border-teal-500/40 flex items-center justify-center text-teal-300 shadow-md">
                    <PhLightbulb class="text-[14px]" />
                  </div>
                  <span class="text-xs font-bold text-teal-200">
                    {{ msg.speaker_name || '世界意志 (DM)' }}
                  </span>
                  <span class="text-[11px] px-2 py-0.5 rounded-full bg-teal-950/80 border border-teal-800/50 text-teal-300 flex items-center gap-1 shadow-inner">
                    <PhMapPin class="text-[10px] text-teal-400" />
                    {{ msg.location || world.current_location }}
                  </span>
                </div>
                <div class="flex items-center space-x-2.5">
                  <span class="text-[10px] text-gray-500 font-mono">
                    {{ new Date(msg.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) }}
                  </span>
                  <button
                    v-if="idx === messages.length - 1 && !isGenerating"
                    @click="emit('regenerate')"
                    class="px-2 py-1 rounded-lg bg-teal-950/80 hover:bg-teal-900/80 border border-teal-700/50 hover:border-teal-500/80 text-teal-200 hover:text-white text-[11px] flex items-center gap-1 transition-all shadow-sm group"
                    title="重新生成本轮推演"
                  >
                    <PhArrowsClockwise class="text-[12px] text-teal-400 group-hover:-rotate-90 transition-transform" />
                    <span>重新生成</span>
                  </button>
                </div>
              </div>

              <!-- Origin Action Lead-in (Subtle, clean novel-heading style) -->
              <div
                v-if="getUserActionForDM(messages, idx)"
                class="text-xs text-gray-400/80 pb-2 mb-2.5 border-b border-gray-800/60 flex items-center gap-1.5 min-w-0"
              >
                <span :class="isDirectorAction(getUserActionForDM(messages, idx)!) ? 'text-amber-400 font-bold' : 'text-teal-400 font-bold'">↳</span>
                <span class="font-medium shrink-0">{{ isDirectorAction(getUserActionForDM(messages, idx)!) ? '🎬 导演调度：' : '承接行动：' }}</span>
                <span class="text-gray-300 italic truncate select-text">“{{ getUserActionForDM(messages, idx) }}”</span>
              </div>

              <!-- Case 1: Actively streaming or completed narrative content -->
              <div
                v-if="msg.content && msg.content.trim()"
                class="rp-content text-[15px] md:text-base leading-relaxed text-gray-200 tracking-wide font-normal"
              >
                <div v-html="formatNarrative(msg.content, world.player?.name || '你')"></div>
                <!-- Inline typing pulse when this is the actively generating message -->
                <span
                  v-if="isGenerating && idx === messages.length - 1"
                  class="inline-block w-2 h-4 ml-1.5 align-middle bg-teal-400 animate-pulse rounded-sm"
                ></span>
              </div>

              <!-- Case 2: Actively Generating / Inferring, but content has not yet arrived (Reasoning / Warmup) -->
              <div
                v-else-if="isGenerating"
                class="py-6 flex flex-col items-center justify-center space-y-3 text-teal-300/80"
              >
                <div class="relative flex items-center justify-center">
                  <div class="w-8 h-8 rounded-full border-2 border-teal-500/30 border-t-teal-400 animate-spin"></div>
                  <PhLightbulb class="text-[14px] text-teal-300 absolute" />
                </div>
                <div class="text-xs font-medium tracking-wide animate-pulse flex items-center gap-1.5">
                  <span>世界意志正在深度推演局势与角色反应...</span>
                </div>
              </div>

              <!-- Case 3: Generation has stopped, and content is still empty (Actual failure) -->
              <div
                v-else
                class="p-4 rounded-2xl bg-rose-950/40 border border-rose-500/40 text-rose-200 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3"
              >
                <div class="flex items-center space-x-2">
                  <PhWarningCircle class="text-[16px] text-rose-400 shrink-0" />
                  <span class="text-xs leading-relaxed">本轮推演未生成有效叙事内容，或由于上游中断。您可以点击重新推演。</span>
                </div>
                <button
                  @click="emit('regenerate')"
                  class="px-3 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-500 text-white font-medium text-xs flex items-center gap-1.5 shrink-0 shadow-lg shadow-rose-900/40 transition-all"
                >
                  <PhArrowsClockwise class="text-[14px]" />
                  <span>立即重新生成</span>
                </button>
              </div>
            </div>

            <!-- User Message Card: Player Action or Director Directive -->
            <div
              v-else
              class="flex justify-end"
            >
              <!-- Case A: Director Directive Slate Card -->
              <div
                v-if="isDirectorMsg(msg)"
                class="max-w-xl w-full rounded-2xl p-4 md:p-5 bg-gradient-to-r from-amber-950/80 via-yellow-950/60 to-slate-950/90 border border-amber-500/50 text-white shadow-xl shadow-amber-950/30 space-y-2"
              >
                <div class="flex items-center justify-between gap-2 border-b border-amber-600/30 pb-2 text-xs font-bold text-amber-300">
                  <div class="flex items-center gap-1.5">
                    <PhFilmSlate class="text-[16px] text-amber-400 shrink-0" />
                    <span>🎬 导演场面调度与分镜指令</span>
                  </div>
                  <span class="text-[10px] px-2 py-0.5 rounded-full bg-amber-900/60 text-amber-200 border border-amber-700/50 font-mono">上帝全知视角</span>
                </div>
                <div class="text-sm md:text-[15px] font-medium leading-relaxed tracking-wide text-amber-50/90 select-text">
                  {{ msg.content }}
                </div>
              </div>

              <!-- Case B: Protagonist Player Action Card -->
              <div
                v-else
                class="max-w-xl rounded-2xl p-4 md:p-5 bg-gradient-to-r from-indigo-700/80 to-teal-700/80 border border-indigo-400/40 text-white shadow-xl space-y-1.5"
              >
                <div class="text-[11px] font-semibold text-teal-200 flex items-center gap-1.5">
                  <PhMapPin class="text-[12px]" />
                  <span>你的行动抉择与表达:</span>
                </div>
                <div class="text-sm md:text-[15px] font-medium leading-relaxed tracking-wide select-text">
                  {{ msg.content }}
                </div>
              </div>
            </div>
          </div>

          <!-- Error Alert & Recovery prompt if inference failed -->
          <div
            v-if="generationError && !isGenerating"
            class="max-w-3xl mx-auto rounded-2xl p-4 bg-rose-950/70 border border-rose-500/50 text-rose-200 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 shadow-xl backdrop-blur-md"
          >
            <div class="flex items-center space-x-3">
              <PhWarningCircle class="text-[20px] text-rose-400 shrink-0" />
              <div>
                <p class="text-xs font-bold text-rose-200">推演未正常完成</p>
                <p class="text-[11px] text-rose-300/80 mt-0.5">{{ generationError }}</p>
              </div>
            </div>
            <button
              @click="emit('regenerate')"
              class="px-3.5 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-500 text-white font-bold text-xs flex items-center gap-1.5 shrink-0 shadow-md shadow-rose-950/50 transition-all"
            >
              <PhArrowsClockwise class="text-[14px]" />
              <span>重新生成</span>
            </button>
          </div>

          <!-- Typing indicator while streaming -->
          <div
            v-if="isGenerating"
            class="max-w-3xl mx-auto flex items-center space-x-2 text-teal-400 text-xs py-2 px-4 rounded-xl bg-teal-950/30 border border-teal-800/30"
          >
            <PhLightbulb class="text-[16px] animate-spin text-teal-400" />
            <span>世界意志正在推演各方动态与事件后果...</span>
          </div>
        </div>

        <!-- Bottom Action Dock -->
        <div class="shrink-0 relative z-30 p-2 sm:p-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] bg-[#0d1a22]/98 border-t border-gray-800/90 backdrop-blur-md shadow-2xl">
          <div class="max-w-3xl mx-auto space-y-2 sm:space-y-2.5">
            <!-- Compact Single-Line Control Toolbar -->
            <div class="flex items-center justify-between gap-1.5 px-0.5">
              <!-- Left: Mode Toggle Pill -->
              <div class="inline-flex p-0.5 rounded-xl bg-[#131623] border border-gray-800/90 shadow-inner shrink-0">
                <button
                  type="button"
                  @click="interactionMode = 'player'"
                  :class="interactionMode === 'player'
                    ? 'bg-gradient-to-r from-teal-600 to-indigo-600 text-white shadow font-bold'
                    : 'text-gray-400 hover:text-gray-200'"
                  class="px-2.5 py-1 rounded-lg text-xs flex items-center gap-1 transition-all"
                  title="以主角身份行动与对话"
                >
                  <span>🎭 扮演</span>
                </button>
                <button
                  type="button"
                  @click="interactionMode = 'director'"
                  :class="interactionMode === 'director'
                    ? 'bg-gradient-to-r from-amber-600 to-orange-600 text-white shadow font-bold ring-1 ring-amber-400/50'
                    : 'text-gray-400 hover:text-amber-300'"
                  class="px-2.5 py-1 rounded-lg text-xs flex items-center gap-1 transition-all"
                  title="切换为上帝视角的剧本导演，调度运镜、控制配角私下会面与突发事件"
                >
                  <PhFilmSlate class="text-[12px] text-amber-200" />
                  <span>🎬 导演</span>
                </button>
              </div>

              <!-- Right: Suggestions Drawer Toggle & Quick Observe -->
              <div class="flex items-center gap-1.5 shrink-0">
                <!-- Action Suggestions Expand/Collapse Toggle -->
                <button
                  v-if="latestChoices.length > 0 && !isGenerating"
                  type="button"
                  @click="showChoices = !showChoices"
                  :class="showChoices
                    ? 'bg-teal-900/60 text-teal-200 border-teal-500/60 shadow-teal-950/40'
                    : 'bg-[#151928] text-gray-300 hover:text-white border-gray-800'"
                  class="px-2.5 py-1 rounded-xl border text-xs flex items-center gap-1.5 transition-all shadow-sm font-medium"
                  title="展开/收起情境行动建议"
                >
                  <PhQuestion class="text-[14px] text-teal-400" />
                  <span>建议 ({{ latestChoices.length }})</span>
                  <PhCaretDown
                    class="text-[12px] text-teal-400 transition-transform duration-200"
                    :class="{ 'rotate-180': showChoices }"
                  />
                </button>

                <!-- Bystander Observe Button -->
                <button
                  @click="handleBystanderObserve"
                  type="button"
                  class="px-2.5 py-1 rounded-xl bg-violet-950/70 hover:bg-violet-900 border border-violet-700/50 hover:border-violet-400 text-violet-200 hover:text-white text-xs flex items-center gap-1 transition-all shadow-sm shrink-0"
                  title="退避帘后，观摩在场配角私下对谈"
                >
                  <PhEye class="text-[14px] text-violet-400" />
                  <span class="hidden sm:inline">旁观私语</span>
                  <span class="sm:hidden">旁观</span>
                </button>
              </div>
            </div>

            <!-- Expandable Action Suggestions Drawer (Collapsible on mobile so it doesn't crowd out narrative) -->
            <transition
              enter-active-class="transition-all duration-200 ease-out"
              enter-from-class="opacity-0 -translate-y-2 scale-98 max-h-0"
              enter-to-class="opacity-100 translate-y-0 scale-100 max-h-64"
              leave-active-class="transition-all duration-150 ease-in"
              leave-from-class="opacity-100 translate-y-0 scale-100 max-h-64"
              leave-to-class="opacity-0 -translate-y-2 scale-98 max-h-0"
            >
              <div
                v-if="showChoices && latestChoices.length > 0 && !isGenerating"
                class="p-2 sm:p-2.5 rounded-2xl bg-[#121522]/95 border border-teal-500/30 shadow-xl backdrop-blur-md space-y-1.5"
              >
                <div class="flex items-center justify-between text-[11px] text-teal-300 font-semibold px-1 pb-1 border-b border-teal-900/30">
                  <span class="flex items-center gap-1">
                    <PhLightbulb class="text-[12px] text-teal-400" /> 当前情境行动建议 (点击直接执行):
                  </span>
                  <button
                    @click="showChoices = false"
                    class="text-[10px] text-gray-400 hover:text-gray-200 px-1 py-0.5 rounded hover:bg-gray-800"
                  >
                    收起 ✕
                  </button>
                </div>
                <div class="max-h-32 sm:max-h-56 overflow-y-auto space-y-1 pr-0.5 scrollbar-thin">
                  <button
                    v-for="(choice, cIdx) in latestChoices"
                    :key="cIdx"
                    @click="handleChooseChoice(choice)"
                    class="w-full text-left px-3 py-1.5 sm:py-2 rounded-xl bg-[#171b29] hover:bg-teal-900/60 border border-gray-800 hover:border-teal-500/50 text-xs text-gray-200 hover:text-white transition-all shadow-sm flex items-center justify-between gap-2 group"
                  >
                    <div class="flex items-center gap-2 min-w-0">
                      <span class="text-teal-400 font-bold group-hover:scale-110 transition-transform shrink-0">▸</span>
                      <span class="leading-relaxed truncate sm:whitespace-normal">{{ choice }}</span>
                    </div>
                    <span class="text-[10px] text-teal-400/70 group-hover:text-teal-300 shrink-0 font-mono">执行</span>
                  </button>
                </div>
              </div>
            </transition>

            <!-- Director Quick Preset Chips (Horizontal Swipe Ribbon in Director Mode) -->
            <div
              v-if="interactionMode === 'director' && !isGenerating"
              class="flex items-center gap-1.5 overflow-x-auto scrollbar-none py-1 px-1 rounded-xl bg-amber-950/20 border border-amber-600/30 text-xs shadow-inner"
            >
              <span class="text-[11px] font-semibold text-amber-300 flex items-center gap-1 shrink-0 pl-1">
                <PhFilmSlate class="text-[12px] text-amber-400" /> 分镜:
              </span>
              <button
                type="button"
                @click="handleDirectorPreset('镜头切到无人角落，推演在场配角之间褪去防备后的私下对谈与深层心声')"
                class="px-2.5 py-1 rounded-lg bg-amber-900/40 hover:bg-amber-800/60 border border-amber-600/40 text-amber-200 hover:text-white transition-all text-[11px] shrink-0 whitespace-nowrap"
              >
                🎬 配角私下对谈
              </button>
              <button
                type="button"
                @click="handleDirectorPreset('镜头切入密室/走廊，推演配角暗中如何密谋接下来的动向与机密')"
                class="px-2.5 py-1 rounded-lg bg-amber-900/40 hover:bg-amber-800/60 border border-amber-600/40 text-amber-200 hover:text-white transition-all text-[11px] shrink-0 whitespace-nowrap"
              >
                🎬 密谋私语
              </button>
              <button
                type="button"
                @click="handleDirectorPreset('镜头对准配角的微表情与神色变幻，展现其内心深处的矛盾与暗中算计')"
                class="px-2.5 py-1 rounded-lg bg-amber-900/40 hover:bg-amber-800/60 border border-amber-600/40 text-amber-200 hover:text-white transition-all text-[11px] shrink-0 whitespace-nowrap"
              >
                🎬 心理独白特写
              </button>
              <button
                type="button"
                @click="handleDirectorPreset('安排突发意外变故打破平静（如外界异响/突传急报/不速之客现身），推演众人反应')"
                class="px-2.5 py-1 rounded-lg bg-amber-900/40 hover:bg-amber-800/60 border border-amber-600/40 text-amber-200 hover:text-white transition-all text-[11px] shrink-0 whitespace-nowrap"
              >
                🎬 突发情节点
              </button>
            </div>

            <!-- @NPC quick-mention chips (shown while the input is focused) -->
            <div
              v-if="inputFocused && presentCharacters.length > 0 && !isGenerating"
              class="flex flex-wrap items-center gap-1.5 mb-2"
            >
              <span class="text-[10px] text-gray-500">@搭话:</span>
              <button
                v-for="c in presentCharacters"
                :key="c.id || c.name"
                @mousedown.prevent="insertAtTarget(c.name)"
                class="px-2.5 py-1 rounded-full bg-teal-950/60 border border-teal-800/50 text-[10px] text-teal-200 hover:bg-teal-900/70 transition-colors"
              >
                @{{ c.name }}
              </button>
            </div>

            <!-- Free-form Action Input Bar -->
            <div class="flex items-center space-x-1.5 sm:space-x-2">
              <div
                :class="interactionMode === 'director'
                  ? 'bg-[#181512] border-amber-500/50 focus-within:border-amber-400 focus-within:ring-1 focus-within:ring-amber-500/30'
                  : 'bg-[#151825] border-gray-800 focus-within:border-teal-500 focus-within:ring-1 focus-within:ring-teal-500/30'"
                class="flex-1 border rounded-2xl px-3 py-1.5 sm:px-4 sm:py-2 flex items-center space-x-2 shadow-inner transition-all select-text min-w-0"
              >
                <!-- Leading badge for director mode -->
                <div
                  v-if="interactionMode === 'director'"
                  class="shrink-0 px-1.5 py-0.5 rounded-lg bg-amber-500/20 text-amber-300 border border-amber-500/40 text-[10px] sm:text-[11px] font-bold flex items-center gap-1 shadow-sm"
                >
                  <PhFilmSlate class="text-[12px] text-amber-400" />
                  <span class="hidden sm:inline">导演</span>
                </div>

                <textarea
                  ref="actionInputRef"
                  v-model="inputAction"
                  @keydown="handleInputKeydown"
                  @input="autoGrowInput($event.target as HTMLTextAreaElement)"
                  @focus="handleInputFocus"
                  @blur="inputFocused = false"
                  rows="1"
                  :disabled="isGenerating"
                  :placeholder="interactionMode === 'director'
                    ? '🎬 设定剧情：如【镜头切到隔壁，推演配角密谈】...'
                    : '说对话语 (动作) — Enter 发送 / Shift+Enter 换行'"
                  :class="interactionMode === 'director' ? 'text-amber-100 placeholder-amber-400/40' : 'text-gray-100 placeholder-gray-500'"
                  class="flex-1 bg-transparent text-base sm:text-sm focus:outline-none select-text min-w-0 resize-none overflow-hidden leading-relaxed"
                ></textarea>
              </div>

              <!-- Stop Button while streaming -->
              <button
                v-if="isGenerating"
                @click="emit('stop-generation')"
                class="px-3 sm:px-4 py-2 sm:py-2.5 rounded-2xl bg-rose-600 hover:bg-rose-500 text-white font-medium text-xs flex items-center gap-1 shadow-lg shadow-rose-900/30 transition-all shrink-0"
                title="终止当前推演"
              >
                <PhPower class="text-[14px]" />
                <span class="hidden sm:inline">终止</span>
              </button>

              <!-- Regenerate Last Turn Button -->
              <button
                v-if="!isGenerating && messages.length > 1"
                @click="emit('regenerate')"
                class="px-2.5 sm:px-3.5 py-2 sm:py-2.5 rounded-2xl bg-[#1d2238] hover:bg-teal-900/60 border border-teal-800/40 hover:border-teal-600/60 text-teal-200 hover:text-white text-xs font-semibold flex items-center gap-1 shadow-sm transition-all shrink-0"
                title="重新生成上一轮推演"
              >
                <PhArrowsClockwise class="text-[14px] text-teal-400" />
                <span class="hidden sm:inline">重推</span>
              </button>

              <!-- Action Wrapper Button: wraps input in () to mark as physical action -->
              <button
                v-if="!isGenerating && interactionMode !== 'director'"
                @click="wrapAsAction"
                :disabled="!inputAction.trim()"
                :class="inputAction.trim().startsWith('(') && inputAction.trim().endsWith(')')
                  ? 'bg-amber-500/20 border-amber-500/50 text-amber-300'
                  : 'bg-[#1d2238] border-gray-700/50 text-gray-300 hover:bg-amber-900/40 hover:border-amber-600/50 hover:text-amber-200'"
                class="px-2.5 sm:px-3 py-2 sm:py-2.5 rounded-2xl border text-xs font-semibold flex items-center gap-1 shadow-sm transition-all shrink-0 disabled:opacity-40 active:scale-95"
                title="将输入标记为动作（包进括号）；再次点击取消"
              >
                <PhHand class="text-[14px]" />
                <span class="hidden sm:inline">(动作)</span>
              </button>

              <!-- Send Action / Direct Button -->
              <button
                v-if="!isGenerating"
                @click="handleSend"
                :disabled="!inputAction.trim()"
                :class="interactionMode === 'director'
                  ? 'bg-gradient-to-r from-amber-600 to-orange-600 hover:from-amber-500 hover:to-orange-500 shadow-amber-900/40'
                  : 'bg-gradient-to-r from-teal-600 to-indigo-600 hover:from-teal-500 hover:to-indigo-500 shadow-teal-900/40'"
                class="px-3.5 sm:px-5 py-2 sm:py-2.5 rounded-2xl disabled:opacity-40 text-white font-bold text-xs flex items-center gap-1 shadow-lg transition-all shrink-0 active:scale-95"
                :title="interactionMode === 'director' ? '下达导演调度分镜' : '执行主角行动'"
              >
                <component :is="interactionMode === 'director' ? PhFilmSlate : PhPaperPlane" class="text-[14px]" />
                <span>{{ interactionMode === 'director' ? '调度' : '发送' }}</span>
              </button>
            </div>
          </div>
        </div>
      </main>
    </div>

    <!-- ================= Mobile HUD Sheet (Drawer) ================= -->
    <div
      v-if="showMobileHUD"
      class="fixed inset-0 z-50 lg:hidden bg-black/75 backdrop-blur-sm flex flex-col justify-end animate-in fade-in duration-200"
      @click="showMobileHUD = false"
    >
      <div
        class="bg-[#0d1a22] border-t border-teal-500/40 rounded-t-3xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden"
        @click.stop
      >
        <!-- Header -->
        <div class="px-5 py-3.5 border-b border-gray-800/90 flex items-center justify-between bg-[#131624]">
          <div class="flex items-center space-x-2">
            <PhCompass class="text-[16px] text-teal-400" />
            <span class="text-sm font-bold text-white">大世界全景 HUD 面板</span>
            <span class="text-[10px] px-2 py-0.5 rounded-full bg-rose-950/90 text-rose-300 border border-rose-800/50">
              {{ world.current_location }}
            </span>
          </div>
          <button
            @click="showMobileHUD = false"
            class="p-1.5 rounded-xl bg-gray-800/80 hover:bg-gray-700 text-gray-400 hover:text-white transition-colors"
          >
            <PhX class="text-[16px]" />
          </button>
        </div>

        <!-- Scrollable HUD content -->
        <div class="flex-1 overflow-y-auto p-4 space-y-4">
          <!-- 1. Location & Movement Card -->
          <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
                <PhMapPin class="text-[16px] text-rose-400" /> 当前驻足地点
              </span>
              <span class="text-[10px] px-1.5 py-0.5 rounded bg-gray-800 text-gray-400">区域</span>
            </div>
            <div class="text-sm font-bold text-white">
              {{ currentLocationInfo?.name }}
            </div>
            <p class="text-xs text-gray-400 leading-relaxed">
              {{ currentLocationInfo?.description }}
            </p>

            <!-- Memory Notes -->
            <div v-if="currentLocationInfo?.memory_notes && currentLocationInfo.memory_notes.length > 0" class="pt-2 border-t border-gray-800/80 space-y-1.5">
              <span class="text-[10px] font-semibold text-amber-400/90 uppercase tracking-wider flex items-center gap-1">
                <PhBookOpen class="text-[12px] text-amber-400" /> 场景过往痕迹 (长期印记):
              </span>
              <div class="space-y-1">
                <div
                  v-for="(note, nIdx) in currentLocationInfo.memory_notes"
                  :key="nIdx"
                  class="text-[11px] text-amber-200/80 bg-amber-950/30 px-2 py-1 rounded border border-amber-900/40 flex items-start gap-1.5"
                >
                  <span class="text-amber-400 text-xs leading-none mt-0.5">•</span>
                  <span class="leading-tight">{{ note }}</span>
                </div>
              </div>
            </div>

            <!-- Connected Locations -->
            <div v-if="connectedLocations.length > 0" class="pt-2 border-t border-gray-800/80 space-y-2">
              <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider flex items-center gap-1">
                <PhMapPin class="text-[12px]" /> 可动身前往的区域:
              </span>
              <div class="flex flex-col gap-1.5">
                <button
                  v-for="loc in connectedLocations"
                  :key="loc"
                  @click="handleMoveTo(loc)"
                  :disabled="isGenerating"
                  class="px-3 py-2 rounded-xl bg-gray-900 hover:bg-teal-950/60 border border-gray-800 hover:border-teal-600/50 text-left text-xs text-teal-200 font-medium transition-all flex items-center justify-between group disabled:opacity-40 active:scale-[0.99]"
                >
                  <span>前往【{{ loc }}】</span>
                  <span class="text-[10px] text-gray-500 group-hover:text-teal-300">移动 →</span>
                </button>
              </div>
            </div>
          </div>

          <!-- 2. Present Characters Card -->
          <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
                <PhUsersThree class="text-[16px] text-teal-400" /> 在场入驻角色 ({{ presentCharacters.length }})
              </span>
              <button
                @click="emit('edit-world', world); showMobileHUD = false"
                class="text-[10px] text-teal-400 hover:text-teal-300"
              >
                + 管理角色
              </button>
            </div>

            <div v-if="presentCharacters.length > 0" class="space-y-2">
              <div
                v-for="c in presentCharacters"
                :key="c.id || c.name"
                class="p-3 rounded-2xl bg-[#12212b] border border-gray-800/90 transition-all flex flex-col space-y-2.5 shadow-sm"
              >
                <!-- Character Header -->
                <div class="flex items-start space-x-2.5">
                  <div class="relative cursor-pointer" @click="openCharacterDossier(c); showMobileHUD = false">
                    <img
                      :src="avatarFor(c.avatar, c.name)"
                      :alt="c.name"
                      class="w-11 h-11 rounded-xl object-cover ring-2 ring-teal-500/40 shadow-md flex-shrink-0"
                    />
                    <span
                      class="absolute -bottom-1 -right-1 text-[8px] px-1 py-0.2 rounded bg-gray-950/90 text-teal-300 ring-1 ring-teal-500/50 font-medium scale-90"
                    >
                      {{ c.metrics?.mood || '平静' }}
                    </span>
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center justify-between">
                      <span
                        @click="openCharacterDossier(c); showMobileHUD = false"
                        class="text-xs font-bold text-white truncate cursor-pointer hover:underline"
                      >
                        {{ c.name }}
                      </span>
                      <span class="text-[9px] px-1.5 py-0.5 rounded bg-teal-950 text-teal-300 border border-teal-800/40 truncate max-w-[90px]">
                        {{ c.scenario_title || '入驻角色' }}
                      </span>
                    </div>
                    <p class="text-[10px] text-gray-400 line-clamp-1 mt-0.5">
                      {{ c.personality || c.description }}
                    </p>
                  </div>
                </div>

                <!-- Meters -->
                <div class="space-y-1.5 bg-gray-950/60 p-2 rounded-xl border border-gray-800/80 text-[10px]">
                  <div class="grid grid-cols-2 gap-2">
                    <div class="space-y-0.5">
                      <div class="flex items-center justify-between text-[9px] text-gray-400">
                        <span class="flex items-center gap-1 text-emerald-400">
                          <PhHeartbeat class="text-[10px]" /> 体魄
                        </span>
                        <span class="font-mono text-gray-300">{{ c.metrics?.hp || 100 }}/{{ c.metrics?.max_hp || 100 }}</span>
                      </div>
                      <div class="h-1.5 w-full bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                        <div
                          class="h-full bg-gradient-to-r from-emerald-500 to-teal-400"
                          :style="{ width: `${Math.min(100, Math.max(0, ((c.metrics?.hp || 100) / (c.metrics?.max_hp || 100)) * 100))}%` }"
                        ></div>
                      </div>
                    </div>
                    <div class="space-y-0.5">
                      <div class="flex items-center justify-between text-[9px]">
                        <span class="flex items-center gap-1 text-rose-400">
                          <PhHeart class="text-[10px]" /> 好感
                        </span>
                        <span :class="getAffectionInfo(c.metrics?.affection).color" class="font-medium text-[8px]">
                          {{ getAffectionInfo(c.metrics?.affection).label }} ({{ c.metrics?.affection ?? 35 }})
                        </span>
                      </div>
                      <div class="h-1.5 w-full bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                        <div
                          class="h-full"
                          :class="getAffectionInfo(c.metrics?.affection).barColor"
                          :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.affection ?? 35))}%` }"
                        ></div>
                      </div>
                    </div>
                  </div>
                  <div class="grid grid-cols-3 gap-1.5 pt-0.5 border-t border-gray-900">
                    <div class="space-y-0.5">
                      <div class="flex items-center justify-between text-[8px]">
                        <span class="text-teal-400">恐惧</span>
                        <span :class="getFearInfo(c.metrics?.fear).color" class="font-mono">{{ c.metrics?.fear ?? 5 }}</span>
                      </div>
                      <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                        <div class="h-full" :class="getFearInfo(c.metrics?.fear).barColor" :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.fear ?? 5))}%` }"></div>
                      </div>
                    </div>
                    <div class="space-y-0.5">
                      <div class="flex items-center justify-between text-[8px]">
                        <span class="text-amber-400">服从</span>
                        <span :class="getObedienceInfo(c.metrics?.obedience).color" class="font-mono">{{ c.metrics?.obedience ?? 15 }}</span>
                      </div>
                      <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                        <div class="h-full" :class="getObedienceInfo(c.metrics?.obedience).barColor" :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.obedience ?? 15))}%` }"></div>
                      </div>
                    </div>
                    <div class="space-y-0.5">
                      <div class="flex items-center justify-between text-[8px]">
                        <span class="text-teal-400">信任</span>
                        <span :class="getTrustInfo(c.metrics?.trust).color" class="font-mono">{{ c.metrics?.trust ?? 30 }}</span>
                      </div>
                      <div class="h-1 w-full bg-gray-900 rounded-full overflow-hidden">
                        <div class="h-full" :class="getTrustInfo(c.metrics?.trust).barColor" :style="{ width: `${Math.min(100, Math.max(0, c.metrics?.trust ?? 30))}%` }"></div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action buttons -->
                <div class="flex items-center space-x-1.5 pt-1 border-t border-gray-800/60">
                  <button
                    @click="openCharacterDossier(c); showMobileHUD = false"
                    class="py-1.5 px-2.5 rounded-lg bg-gray-900 hover:bg-gray-800 border border-gray-800 text-[10px] text-gray-300 font-medium flex items-center justify-center space-x-1"
                  >
                    <PhHeartbeat class="text-[12px] text-teal-400" />
                    <span>心境档案</span>
                  </button>
                  <button
                    @click="handleSelectNPCTarget(c.name)"
                    class="flex-1 py-1.5 px-2.5 rounded-lg bg-gray-900 hover:bg-teal-950/60 border border-gray-800 text-[10px] text-teal-300 font-medium flex items-center justify-center space-x-1"
                  >
                    <PhUsersThree class="text-[12px] text-teal-400" />
                    <span>场景交谈</span>
                  </button>
                  <button
                    @click="emit('chat-with-character', c); showMobileHUD = false"
                    class="flex-1 py-1.5 px-2.5 rounded-lg bg-rose-950/40 hover:bg-rose-900/60 border border-rose-800/40 text-[10px] text-rose-300 font-medium flex items-center justify-center space-x-1"
                  >
                    <PhChatCircle class="text-[12px] text-rose-400" />
                    <span>专属对话</span>
                  </button>
                </div>
              </div>
            </div>
            <div v-else class="text-xs text-gray-500 italic py-2">
              当前区域暂无入驻角色
            </div>

            <!-- Other Characters -->
            <div v-if="otherCharacters.length > 0" class="pt-3 border-t border-gray-800/80 space-y-2">
              <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider block">
                本世界其他区域角色 ({{ otherCharacters.length }}):
              </span>
              <div class="space-y-1.5">
                <div
                  v-for="c in otherCharacters"
                  :key="c.id || c.name"
                  class="p-2 rounded-xl bg-gray-950/60 border border-gray-800 flex items-center justify-between text-xs"
                >
                  <div class="flex items-center space-x-2 min-w-0">
                    <img :src="avatarFor(c.avatar, c.name)" class="w-6 h-6 rounded-lg object-cover" />
                    <span class="text-gray-300 font-medium truncate">{{ c.name }}</span>
                    <span class="text-[10px] text-teal-400">在【{{ c.location }}】</span>
                  </div>
                  <button
                    @click="handleMoveTo(c.location!)"
                    class="text-[10px] text-teal-400 hover:text-teal-300 flex items-center gap-0.5 ml-2 whitespace-nowrap"
                  >
                    <span>前往 →</span>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 3. Player Stats & Inventory Card -->
          <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-3 shadow-md">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
                <PhHeart class="text-[16px] text-rose-500" /> 冒险者状态
              </span>
              <span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-950/80 text-emerald-300 border border-emerald-800/40">
                {{ world.player?.status || '正常' }}
              </span>
            </div>

            <div class="space-y-2 pt-1 text-xs">
              <div>
                <div class="flex justify-between text-[11px] mb-1 font-semibold text-gray-300">
                  <span>生命值 (HP)</span>
                  <span class="font-mono">{{ world.player?.hp }} / {{ world.player?.max_hp }}</span>
                </div>
                <div class="w-full h-2 rounded-full bg-gray-900 overflow-hidden">
                  <div
                    class="h-full bg-gradient-to-r from-rose-600 to-rose-400"
                    :style="{ width: `${Math.min(100, Math.max(0, ((world.player?.hp || 0) / (world.player?.max_hp || 100)) * 100))}%` }"
                  ></div>
                </div>
              </div>

              <div class="grid grid-cols-2 gap-2 pt-1">
                <div class="p-2.5 rounded-xl bg-gray-900/90 border border-gray-800/90 flex flex-col justify-between">
                  <div class="text-[10px] text-gray-400 flex items-center gap-1 font-medium">
                    <PhCoins class="text-[12px] text-amber-400" /> 随身现金
                  </div>
                  <div class="font-bold text-amber-300 font-mono text-sm mt-1">
                    {{ world.player?.gold || 0 }} <span class="text-[10px] font-normal text-amber-400/80">G</span>
                  </div>
                </div>

                <div class="p-2.5 rounded-xl bg-blue-950/30 border border-blue-900/40 flex flex-col justify-between">
                  <div class="text-[10px] text-blue-300 flex items-center gap-1 font-medium">
                    <PhBank class="text-[12px] text-blue-400" /> 钱庄储蓄
                  </div>
                  <div class="font-bold text-blue-300 font-mono text-sm mt-1">
                    {{ world.player?.bank_gold || 0 }} <span class="text-[10px] font-normal text-blue-400/80">G</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Quests -->
            <div v-if="world.player?.quests && world.player.quests.length > 0" class="pt-2 border-t border-gray-800/80 space-y-1.5">
              <span class="text-[10px] font-semibold text-gray-500 uppercase tracking-wider flex items-center gap-1">
                <PhScroll class="text-[12px] text-teal-400" /> 当前调查目标 / 线索:
              </span>
              <ul class="space-y-1 text-[11px] text-teal-200 list-disc list-inside">
                <li v-for="q in world.player.quests" :key="q" class="leading-tight">
                  {{ q }}
                </li>
              </ul>
            </div>
          </div>

          <!-- 4. World Lore Card -->
          <div class="rounded-2xl border border-gray-800 bg-[#131622] p-4 space-y-2.5 shadow-md">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-gray-200 flex items-center gap-1.5">
                <PhBookOpen class="text-[16px] text-teal-400" /> 世界背景与法则
              </span>
              <button
                @click="emit('edit-world', world); showMobileHUD = false"
                class="text-[10px] text-teal-400 hover:text-teal-300 flex items-center gap-0.5"
              >
                <PhPencilSimple class="text-[10px]" /> 编辑
              </button>
            </div>
            <p class="text-xs text-gray-400 leading-relaxed max-h-40 overflow-y-auto whitespace-pre-wrap select-text">
              {{ world.worldview || world.description }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- ================= Mobile More Menu Sheet ================= -->
    <div
      v-if="showMobileMoreMenu"
      class="fixed inset-0 z-50 lg:hidden bg-black/75 backdrop-blur-sm flex flex-col justify-end animate-in fade-in duration-200"
      @click="showMobileMoreMenu = false"
    >
      <div
        class="bg-[#121522] border-t border-teal-500/40 rounded-t-3xl p-5 space-y-4 shadow-2xl"
        @click.stop
      >
        <div class="flex items-center justify-between pb-3 border-b border-gray-800">
          <span class="text-sm font-bold text-white flex items-center gap-2">
            <PhGear class="text-[16px] text-teal-400" /> 世界与系统菜单
          </span>
          <button
            @click="showMobileMoreMenu = false"
            class="p-1 rounded-lg text-gray-400 hover:text-white"
          >
            <PhX class="text-[16px]" />
          </button>
        </div>

        <!-- Model Switcher in Mobile Sheet -->
        <div class="space-y-1.5">
          <label class="text-xs font-semibold text-gray-300 flex items-center gap-1.5">
            <PhCpu class="text-[14px] text-teal-400" /> 本故事 AI 模型:
          </label>
          <select
            :value="props.world.model || ''"
            @change="handleQuickModelChange"
            class="w-full bg-[#181d2e] border border-gray-700 rounded-xl px-3 py-2 text-xs text-teal-200 font-semibold focus:outline-none"
          >
            <option value="" class="bg-[#0f1a22] text-gray-300">
              全局默认: {{ props.settings?.model || 'deepseek-chat' }}
            </option>
            <option v-for="m in availableModels" :key="m" :value="m" class="bg-[#0f1a22] text-gray-100">
              {{ m }}
            </option>
          </select>
        </div>

        <!-- Mobile Action Buttons Grid -->
        <div class="grid grid-cols-2 gap-2 pt-2">
          <button
            v-if="messages.length > 1"
            :disabled="isGenerating"
            @click="emit('regenerate'); showMobileMoreMenu = false"
            class="flex items-center justify-center space-x-1.5 px-3 py-2.5 rounded-xl bg-teal-900/70 hover:bg-teal-800 border border-teal-600/60 text-teal-100 text-xs font-semibold col-span-2 disabled:opacity-50"
          >
            <PhArrowsClockwise class="text-[16px] text-teal-300" />
            <span>重新推演上一轮</span>
          </button>

          <button
            @click="emit('edit-world', world); showMobileMoreMenu = false"
            class="flex items-center justify-center space-x-1.5 px-3 py-2.5 rounded-xl bg-teal-950/60 hover:bg-teal-900 border border-teal-800/60 text-teal-200 text-xs font-semibold"
          >
            <PhBookOpen class="text-[16px]" />
            <span>编辑世界</span>
          </button>

          <button
            @click="handleExportWorld(); showMobileMoreMenu = false"
            class="flex items-center justify-center space-x-1.5 px-3 py-2.5 rounded-xl bg-emerald-950/60 hover:bg-emerald-900 border border-emerald-800/60 text-emerald-200 text-xs font-semibold"
          >
            <PhDownloadSimple class="text-[16px]" />
            <span>导出世界</span>
          </button>

          <button
            @click="emit('reset-world'); showMobileMoreMenu = false"
            class="flex items-center justify-center space-x-1.5 px-3 py-2.5 rounded-xl bg-gray-900 hover:bg-amber-950/40 border border-gray-800 hover:border-amber-700/50 text-amber-300 text-xs font-semibold"
          >
            <PhArrowsClockwise class="text-[16px]" />
            <span>重置进度</span>
          </button>

          <button
            @click="emit('open-settings'); showMobileMoreMenu = false"
            class="flex items-center justify-center space-x-1.5 px-3 py-2.5 rounded-xl bg-gray-900 hover:bg-gray-800 border border-gray-800 text-gray-200 text-xs font-semibold"
          >
            <PhGear class="text-[16px] text-teal-400" />
            <span>系统设置</span>
          </button>
        </div>
      </div>
    </div>

    <!-- ================= Deterministic Tool Modal 1: 🎒 行囊背包 ================= -->
    <div
      v-if="activeToolModal === 'backpack'"
      class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 animate-in fade-in duration-150"
    >
      <div
        class="bg-[#121522] border border-gray-800 rounded-3xl w-full max-w-xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden"
        @click.stop
      >
        <!-- Modal Header -->
        <div class="px-6 py-4 border-b border-gray-800/80 flex items-center justify-between bg-[#12212b]">
          <div class="flex items-center space-x-3">
            <div class="w-9 h-9 rounded-xl bg-teal-950/80 border border-teal-800/50 flex items-center justify-center text-teal-300">
              <PhBackpack class="text-[20px]" />
            </div>
            <div>
              <div class="flex items-center space-x-2">
                <h3 class="text-sm font-bold text-white">冒险者行囊</h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-teal-950 text-teal-300 border border-teal-800/40">
                  {{ structuredInventory.length }} 件随身物品
                </span>
              </div>
              <p class="text-[11px] text-gray-400 mt-0.5">确定性道具管理 · 杜绝AI虚构与幽灵消耗</p>
            </div>
          </div>
          <button
            @click="activeToolModal = null"
            class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
          >
            <PhX class="text-[16px]" />
          </button>
        </div>

        <!-- Filter tabs -->
        <div class="px-6 py-2.5 flex items-center space-x-1.5 border-b border-gray-800/60 bg-[#141826] overflow-x-auto">
          <button
            @click="backpackFilter = 'all'"
            :class="backpackFilter === 'all' ? 'bg-teal-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-3 py-1 rounded-lg text-xs transition-colors whitespace-nowrap"
          >
            全部 ({{ structuredInventory.length }})
          </button>
          <button
            @click="backpackFilter = 'consumable'"
            :class="backpackFilter === 'consumable' ? 'bg-emerald-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-3 py-1 rounded-lg text-xs transition-colors whitespace-nowrap"
          >
            消耗品
          </button>
          <button
            @click="backpackFilter = 'weapon'"
            :class="backpackFilter === 'weapon' ? 'bg-rose-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-3 py-1 rounded-lg text-xs transition-colors whitespace-nowrap"
          >
            武器
          </button>
          <button
            @click="backpackFilter = 'armor'"
            :class="backpackFilter === 'armor' ? 'bg-blue-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-3 py-1 rounded-lg text-xs transition-colors whitespace-nowrap"
          >
            防具
          </button>
          <button
            @click="backpackFilter = 'misc'"
            :class="backpackFilter === 'misc' ? 'bg-gray-700 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-3 py-1 rounded-lg text-xs transition-colors whitespace-nowrap"
          >
            杂物
          </button>
        </div>

        <!-- Items list -->
        <div class="flex-1 overflow-y-auto p-6 space-y-3">
          <div v-if="filteredInventory.length > 0" class="space-y-2.5">
            <div
              v-for="item in filteredInventory"
              :key="item.id"
              class="p-3 rounded-2xl bg-[#171b29] border border-gray-800/90 hover:border-teal-600/40 transition-all flex items-start justify-between gap-3 group"
            >
              <div class="flex items-start space-x-3 min-w-0">
                <div class="w-10 h-10 rounded-xl bg-gray-900 border border-gray-800 flex items-center justify-center flex-shrink-0 mt-0.5">
                  <PhFlask v-if="item.type === 'consumable'" class="text-[20px] text-emerald-400" />
                  <PhSword v-else-if="item.type === 'weapon'" class="text-[20px] text-rose-400" />
                  <PhShield v-else-if="item.type === 'armor'" class="text-[20px] text-blue-400" />
                  <PhPackage v-else class="text-[20px] text-gray-400" />
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex items-center space-x-2">
                    <span class="text-xs font-bold text-white">{{ item.name }}</span>
                    <span class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-gray-800 text-teal-300 font-semibold">
                      x{{ item.count }}
                    </span>
                    <span :class="getItemTypeBadgeClass(item.type)" class="text-[9px] px-1.5 py-0.2 rounded border">
                      {{ getItemTypeLabel(item.type) }}
                    </span>
                  </div>

                  <p class="text-[11px] text-gray-400 mt-1 leading-relaxed">
                    {{ item.description || '随身携带的物品' }}
                  </p>

                  <div class="flex items-center space-x-3 mt-2 text-[10px] text-gray-400">
                    <span v-if="item.effect" class="text-emerald-300 font-medium flex items-center gap-0.5">
                      <PhLightbulb class="text-[12px] text-emerald-400" /> 效果: {{ item.effect }}
                    </span>
                    <span class="flex items-center gap-0.5 text-amber-400/90">
                      <PhCoins class="text-[12px] text-amber-400" /> 估计售价: {{ Math.max(1, Math.floor(item.price / 2)) }} G
                    </span>
                  </div>
                </div>
              </div>

              <!-- Item action buttons -->
              <div class="flex flex-col gap-1.5 flex-shrink-0">
                <button
                  v-if="item.type === 'consumable' || item.effect"
                  @click="handleUseItem(item)"
                  :disabled="toolLoading"
                  class="px-3 py-1.5 rounded-xl bg-emerald-950 hover:bg-emerald-900/90 border border-emerald-700/60 text-emerald-300 text-xs font-bold transition-all disabled:opacity-40 flex items-center justify-center gap-1 shadow-sm"
                >
                  <PhFlask class="text-[14px]" />
                  <span>使用</span>
                </button>

                <button
                  @click="handleDropItem(item)"
                  :disabled="toolLoading"
                  class="px-2.5 py-1 rounded-xl bg-gray-900 hover:bg-rose-950/60 border border-gray-800 hover:border-rose-800/50 text-gray-400 hover:text-rose-300 text-[11px] font-medium transition-all disabled:opacity-40 flex items-center justify-center gap-1"
                  title="丢弃一件该物品"
                >
                  <PhTrash class="text-[12px]" />
                  <span>丢弃</span>
                </button>
              </div>
            </div>
          </div>

          <div v-else class="text-center py-12 space-y-2">
            <PhPackage class="text-[40px] text-gray-600 mx-auto" />
            <p class="text-xs text-gray-400">行囊中暂无此类物品</p>
          </div>
        </div>
      </div>
    </div>

    <!-- ================= Deterministic Tool Modal 2: 🛒 区域货铺 & 商人 ================= -->
    <div
      v-if="activeToolModal === 'shop'"
      class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 animate-in fade-in duration-150"
    >
      <div
        class="bg-[#121522] border border-gray-800 rounded-3xl w-full max-w-2xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden"
        @click.stop
      >
        <!-- Modal Header -->
        <div class="px-6 py-4 border-b border-gray-800/80 flex items-center justify-between bg-[#12212b]">
          <div class="flex items-center space-x-3">
            <div class="w-9 h-9 rounded-xl bg-amber-950/80 border border-amber-800/50 flex items-center justify-center text-amber-300">
              <PhStorefront class="text-[20px]" />
            </div>
            <div>
              <div class="flex items-center space-x-2">
                <h3 class="text-sm font-bold text-white">区域货铺 & 商业柜台</h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-rose-950/80 text-rose-300 border border-rose-800/40">
                  {{ world.current_location }}
                </span>
              </div>
              <p class="text-[11px] text-gray-400 mt-0.5">
                随身携带现金: <span class="font-mono text-amber-300 font-bold">{{ world.player?.gold || 0 }} G</span>
                · 钱庄安全储蓄: <span class="font-mono text-blue-300 font-semibold">{{ world.player?.bank_gold || 0 }} G</span>
              </p>
            </div>
          </div>
          <button
            @click="activeToolModal = null"
            class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
          >
            <PhX class="text-[16px]" />
          </button>
        </div>

        <!-- Buy / Sell Mode Tabs -->
        <div class="px-6 py-2.5 flex items-center space-x-2 border-b border-gray-800/60 bg-[#141826]">
          <button
            @click="shopTab = 'buy'"
            :class="shopTab === 'buy' ? 'bg-amber-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-4 py-1.5 rounded-xl text-xs font-semibold flex items-center gap-1.5 transition-colors"
          >
            <PhShoppingCart class="text-[14px]" />
            <span>选购商品 ({{ currentLocationShopItems.length }})</span>
          </button>
          <button
            @click="shopTab = 'sell'"
            :class="shopTab === 'sell' ? 'bg-amber-600 text-white font-bold' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
            class="px-4 py-1.5 rounded-xl text-xs font-semibold flex items-center gap-1.5 transition-colors"
          >
            <PhCoins class="text-[14px]" />
            <span>出售行囊物品 ({{ structuredInventory.length }})</span>
          </button>
        </div>

        <!-- Content Area -->
        <div class="flex-1 overflow-y-auto p-6 space-y-3">
          <!-- 1. BUY TAB -->
          <div v-if="shopTab === 'buy'">
            <div v-if="currentLocationShopItems.length > 0" class="space-y-3">
              <div
                v-for="item in currentLocationShopItems"
                :key="item.id"
                class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800/90 hover:border-amber-500/40 transition-all flex items-center justify-between gap-4 group"
              >
                <div class="flex items-start space-x-3 min-w-0">
                  <div class="w-10 h-10 rounded-xl bg-gray-900 border border-gray-800 flex items-center justify-center flex-shrink-0 mt-0.5">
                    <PhFlask v-if="item.type === 'consumable'" class="text-[20px] text-emerald-400" />
                    <PhSword v-else-if="item.type === 'weapon'" class="text-[20px] text-rose-400" />
                    <PhShield v-else-if="item.type === 'armor'" class="text-[20px] text-blue-400" />
                    <PhPackage v-else class="text-[20px] text-gray-400" />
                  </div>

                  <div class="min-w-0 flex-1">
                    <div class="flex items-center space-x-2">
                      <span class="text-xs font-bold text-white">{{ item.name }}</span>
                      <span :class="getItemTypeBadgeClass(item.type)" class="text-[9px] px-1.5 py-0.2 rounded border">
                        {{ getItemTypeLabel(item.type) }}
                      </span>
                      <span v-if="item.merchant" class="text-[9px] px-1.5 py-0.2 rounded bg-gray-800 text-gray-400">
                        {{ item.merchant }}
                      </span>
                    </div>

                    <p class="text-[11px] text-gray-400 mt-1 leading-relaxed">
                      {{ item.description }}
                    </p>

                    <div v-if="item.effect" class="mt-1 text-[10px] text-emerald-300 flex items-center gap-1 font-medium">
                      <PhLightbulb class="text-[12px] text-emerald-400" /> 道具效果: {{ item.effect }}
                    </div>
                  </div>
                </div>

                <div class="flex flex-col items-end gap-1.5 flex-shrink-0">
                  <div class="font-mono text-sm font-bold text-amber-300 flex items-center gap-1">
                    <PhCoins class="text-[14px] text-amber-400" />
                    <span>{{ item.price }} G</span>
                  </div>

                  <button
                    @click="handleBuyItem(item)"
                    :disabled="toolLoading || (world.player?.gold || 0) < item.price"
                    class="px-3.5 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-500 disabled:bg-gray-800 disabled:text-gray-500 text-white text-xs font-bold transition-all shadow-md flex items-center gap-1"
                  >
                    <PhShoppingCart class="text-[14px]" />
                    <span>{{ (world.player?.gold || 0) >= item.price ? '购买 1件' : '金币不足' }}</span>
                  </button>
                </div>
              </div>
            </div>

            <div v-else class="text-center py-10 space-y-3">
              <PhStorefront class="text-[48px] text-gray-600 mx-auto" />
              <div class="text-xs text-gray-300 font-semibold">当前区域暂无常驻商贩</div>
              <p class="text-[11px] text-gray-500 max-w-md mx-auto leading-relaxed">
                当前驻足地点【{{ world.current_location }}】没有设立常规货柜。您可以动身前往【破损之盾酒馆】设立的吧台杂货柜，或【避难所中心广场】的市场采购冒险补给。
              </p>
              <div class="pt-2">
                <button
                  @click="handleMoveTo('破损之盾酒馆'); activeToolModal = null"
                  class="px-4 py-2 rounded-xl bg-teal-950/80 hover:bg-teal-900 border border-teal-800/60 text-teal-200 text-xs font-semibold transition-all inline-flex items-center gap-1.5"
                >
                  <PhMapPin class="text-[14px]" />
                  <span>动身前往【破损之盾酒馆】采购</span>
                </button>
              </div>
            </div>
          </div>

          <!-- 2. SELL TAB -->
          <div v-else>
            <div v-if="structuredInventory.length > 0" class="space-y-3">
              <div
                v-for="item in structuredInventory"
                :key="item.id"
                class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800/90 hover:border-amber-500/40 transition-all flex items-center justify-between gap-4 group"
              >
                <div class="flex items-start space-x-3 min-w-0">
                  <div class="w-10 h-10 rounded-xl bg-gray-900 border border-gray-800 flex items-center justify-center flex-shrink-0 mt-0.5">
                    <PhFlask v-if="item.type === 'consumable'" class="text-[20px] text-emerald-400" />
                    <PhSword v-else-if="item.type === 'weapon'" class="text-[20px] text-rose-400" />
                    <PhShield v-else-if="item.type === 'armor'" class="text-[20px] text-blue-400" />
                    <PhPackage v-else class="text-[20px] text-gray-400" />
                  </div>

                  <div class="min-w-0 flex-1">
                    <div class="flex items-center space-x-2">
                      <span class="text-xs font-bold text-white">{{ item.name }}</span>
                      <span class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-gray-800 text-teal-300 font-semibold">
                        x{{ item.count }}
                      </span>
                      <span :class="getItemTypeBadgeClass(item.type)" class="text-[9px] px-1.5 py-0.2 rounded border">
                        {{ getItemTypeLabel(item.type) }}
                      </span>
                    </div>

                    <p class="text-[11px] text-gray-400 mt-1 leading-relaxed">
                      {{ item.description }}
                    </p>
                  </div>
                </div>

                <div class="flex flex-col items-end gap-1.5 flex-shrink-0">
                  <div class="font-mono text-sm font-bold text-amber-300 flex items-center gap-1">
                    <PhCoins class="text-[14px] text-amber-400" />
                    <span>+{{ Math.max(1, Math.floor(item.price / 2)) }} G</span>
                  </div>

                  <button
                    @click="handleSellItem(item)"
                    :disabled="toolLoading"
                    class="px-3.5 py-1.5 rounded-xl bg-gray-800 hover:bg-amber-950/70 border border-gray-700 hover:border-amber-600/50 text-amber-200 text-xs font-bold transition-all flex items-center gap-1"
                  >
                    <PhCoins class="text-[14px]" />
                    <span>出售 1件</span>
                  </button>
                </div>
              </div>
            </div>

            <div v-else class="text-center py-10 space-y-2">
              <PhPackage class="text-[40px] text-gray-600 mx-auto" />
              <p class="text-xs text-gray-400">行囊中没有可以出售的物品</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ================= Deterministic Tool Modal 3: 🏦 帝国钱庄 · 保险库 ================= -->
    <div
      v-if="activeToolModal === 'bank'"
      class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 animate-in fade-in duration-150"
    >
      <div
        class="bg-[#121522] border border-gray-800 rounded-3xl w-full max-w-lg max-h-[85vh] flex flex-col shadow-2xl overflow-hidden"
        @click.stop
      >
        <!-- Modal Header -->
        <div class="px-6 py-4 border-b border-gray-800/80 flex items-center justify-between bg-[#12212b]">
          <div class="flex items-center space-x-3">
            <div class="w-9 h-9 rounded-xl bg-blue-950/80 border border-blue-800/50 flex items-center justify-center text-blue-300">
              <PhBank class="text-[20px]" />
            </div>
            <div>
              <div class="flex items-center space-x-2">
                <h3 class="text-sm font-bold text-white">帝国钱庄分号 · 保险库</h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-blue-950 text-blue-300 border border-blue-800/40">
                  法术契约保障
                </span>
              </div>
              <p class="text-[11px] text-gray-400 mt-0.5">双轨经济系统 · 探险现金与金柜储蓄</p>
            </div>
          </div>
          <button
            @click="activeToolModal = null"
            class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
          >
            <PhX class="text-[16px]" />
          </button>
        </div>

        <!-- Dual Balance Cards -->
        <div class="p-6 space-y-4">
          <div class="grid grid-cols-2 gap-3">
            <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-1">
              <span class="text-[11px] text-gray-400 flex items-center gap-1 font-medium">
                <PhCoins class="text-[14px] text-amber-400" /> 随身携带现金
              </span>
              <div class="text-xl font-bold font-mono text-amber-300">
                {{ world.player?.gold || 0 }} <span class="text-xs font-normal text-amber-400/80">G</span>
              </div>
              <span class="text-[10px] text-amber-500/80 block">随时可消费，但野外有被劫掠风险</span>
            </div>

            <div class="p-3.5 rounded-2xl bg-blue-950/30 border border-blue-900/40 space-y-1">
              <span class="text-[11px] text-blue-300 flex items-center gap-1 font-medium">
                <PhBank class="text-[14px] text-blue-400" /> 钱庄安全储蓄
              </span>
              <div class="text-xl font-bold font-mono text-blue-300">
                {{ world.player?.bank_gold || 0 }} <span class="text-xs font-normal text-blue-400/80">G</span>
              </div>
              <span class="text-[10px] text-blue-400/80 block">金石契约庇护，绝对不可剥夺</span>
            </div>
          </div>

          <!-- Mode Toggle -->
          <div class="p-1 rounded-2xl bg-gray-900/90 border border-gray-800 flex items-center">
            <button
              @click="bankMode = 'deposit'"
              :class="bankMode === 'deposit' ? 'bg-blue-600 text-white font-bold shadow-md' : 'text-gray-400 hover:text-gray-200'"
              class="flex-1 py-2 rounded-xl text-xs font-semibold transition-all flex items-center justify-center gap-1.5"
            >
              <PhCoins class="text-[14px]" />
              <span>存入资金 (Deposit)</span>
            </button>
            <button
              @click="bankMode = 'withdraw'"
              :class="bankMode === 'withdraw' ? 'bg-blue-600 text-white font-bold shadow-md' : 'text-gray-400 hover:text-gray-200'"
              class="flex-1 py-2 rounded-xl text-xs font-semibold transition-all flex items-center justify-center gap-1.5"
            >
              <PhBank class="text-[14px]" />
              <span>支取现金 (Withdraw)</span>
            </button>
          </div>

          <!-- Amount Input & Quick Presets -->
          <div class="space-y-2 pt-1">
            <label class="text-[11px] font-semibold text-gray-400 flex items-center justify-between">
              <span>{{ bankMode === 'deposit' ? '存入金额 (G):' : '取款金额 (G):' }}</span>
              <span class="text-[10px] text-gray-500">
                {{ bankMode === 'deposit' ? `最多可存入 ${world.player?.gold || 0} G` : `最多可支取 ${world.player?.bank_gold || 0} G` }}
              </span>
            </label>

            <div class="flex items-center space-x-2">
              <input
                v-model.number="bankAmount"
                type="number"
                min="1"
                class="flex-1 bg-[#171b29] border border-gray-800 rounded-xl px-4 py-2 text-white font-mono text-base focus:outline-none focus:border-blue-500"
              />
            </div>

            <!-- Quick Presets -->
            <div class="flex items-center space-x-2 pt-1">
              <button
                @click="bankAmount = 10"
                class="flex-1 py-1 rounded-lg bg-gray-900 hover:bg-gray-800 border border-gray-800 text-[11px] text-gray-300 font-mono transition-colors"
              >
                10 G
              </button>
              <button
                @click="bankAmount = 50"
                class="flex-1 py-1 rounded-lg bg-gray-900 hover:bg-gray-800 border border-gray-800 text-[11px] text-gray-300 font-mono transition-colors"
              >
                50 G
              </button>
              <button
                @click="bankAmount = 100"
                class="flex-1 py-1 rounded-lg bg-gray-900 hover:bg-gray-800 border border-gray-800 text-[11px] text-gray-300 font-mono transition-colors"
              >
                100 G
              </button>
              <button
                @click="bankAmount = bankMode === 'deposit' ? (world.player?.gold || 0) : (world.player?.bank_gold || 0)"
                class="flex-1 py-1 rounded-lg bg-blue-950/60 hover:bg-blue-900/80 border border-blue-800/40 text-[11px] text-blue-300 font-semibold transition-colors"
              >
                全部金额
              </button>
            </div>
          </div>

          <!-- Submit Button with smart self-explanatory state -->
          <div class="pt-2">
            <button
              @click="handleBankExecute"
              :disabled="toolLoading || bankAmount <= 0 || (bankMode === 'deposit' && (world.player?.gold || 0) < bankAmount) || (bankMode === 'withdraw' && (world.player?.bank_gold || 0) < bankAmount)"
              class="w-full py-3 rounded-2xl bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-500 hover:to-indigo-500 disabled:opacity-40 disabled:cursor-not-allowed text-white font-bold text-sm shadow-xl shadow-blue-950/50 transition-all flex items-center justify-center gap-2"
            >
              <PhArrowsLeftRight class="text-[16px]" />
              <span v-if="bankMode === 'deposit' && (world.player?.gold || 0) <= 0">
                随身现金不足 (当前 0 G)
              </span>
              <span v-else-if="bankMode === 'deposit' && (world.player?.gold || 0) < bankAmount">
                随身现金不足 (缺 {{ bankAmount - (world.player?.gold || 0) }} G)
              </span>
              <span v-else-if="bankMode === 'withdraw' && (world.player?.bank_gold || 0) < bankAmount">
                钱庄储蓄不足 (缺 {{ bankAmount - (world.player?.bank_gold || 0) }} G)
              </span>
              <span v-else>
                {{ bankMode === 'deposit' ? `确认存入 ${bankAmount || 0} 金币至保险库` : `确认支取 ${bankAmount || 0} 金币现金` }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- ================= NPC Psychological Dossier Modal: 🎭 角色心境与量化档案 ================= -->
    <div
      v-if="inspectingCharacter"
      class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-4 animate-in fade-in duration-150"
      @click.self="closeCharacterDossier"
    >
      <div
        class="bg-[#121522] border border-gray-800 rounded-3xl w-full max-w-2xl max-h-[90vh] flex flex-col shadow-2xl overflow-hidden text-gray-100"
      >
        <!-- Modal Top Banner & Portrait -->
        <div class="relative bg-gradient-to-b from-teal-950/60 to-[#121522] p-6 pb-4 border-b border-gray-800 flex items-start justify-between">
          <div class="flex items-center space-x-4">
            <div class="relative">
              <img
                :src="avatarFor(inspectingCharacter.avatar, inspectingCharacter.name)"
                :alt="inspectingCharacter.name"
                class="w-16 h-16 rounded-2xl object-cover ring-2 ring-teal-500/50 shadow-xl"
              />
              <span class="absolute -bottom-1 -right-1 text-[9px] px-1.5 py-0.5 rounded-full bg-teal-900 text-teal-200 border border-teal-600 font-bold">
                {{ inspectingCharacter.metrics?.mood || '平静' }}
              </span>
            </div>
            <div>
              <div class="flex items-center space-x-2">
                <h3 class="text-base font-extrabold text-white">
                  {{ inspectingCharacter.name }}
                </h3>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-teal-950 text-teal-300 border border-teal-800/40 font-medium">
                  {{ inspectingCharacter.scenario_title || '入驻角色' }}
                </span>
                <span class="text-[10px] text-gray-400">
                  驻留于【{{ inspectingCharacter.location || world.current_location }}】
                </span>
              </div>
              <p class="text-xs text-gray-400 mt-1 line-clamp-2 max-w-lg">
                {{ inspectingCharacter.personality || inspectingCharacter.description }}
              </p>
            </div>
          </div>
          <button
            @click="closeCharacterDossier"
            class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800 transition-colors"
          >
            <PhX class="text-[20px]" />
          </button>
        </div>

        <!-- Scrollable Modal Body -->
        <div class="p-6 overflow-y-auto space-y-5">
          <!-- 1. Quantitative Mind Meters Overview -->
          <div class="space-y-3">
            <div class="flex items-center justify-between">
              <h4 class="text-xs font-bold text-gray-300 flex items-center gap-1.5 uppercase tracking-wider">
                <PhHeartbeat class="text-[16px] text-teal-400" />
                <span>心理量化与羁绊状态指标</span>
              </h4>
              <span class="text-[10px] text-gray-500">
                数值随剧情交互实时增减 [0 - 100]
              </span>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
              <!-- Affection Card -->
              <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold text-rose-400 flex items-center gap-1.5">
                    <PhHeart class="text-[16px]" /> 好感羁绊 (Affection)
                  </span>
                  <span :class="getAffectionInfo(inspectingCharacter.metrics?.affection).badgeBg" class="text-[10px] px-2 py-0.5 rounded-full border font-bold">
                    {{ getAffectionInfo(inspectingCharacter.metrics?.affection).label }}
                  </span>
                </div>
                <div class="flex items-center space-x-3">
                  <div class="h-2 flex-1 bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                    <div
                      class="h-full transition-all duration-500"
                      :class="getAffectionInfo(inspectingCharacter.metrics?.affection).barColor"
                      :style="{ width: `${Math.min(100, Math.max(0, inspectingCharacter.metrics?.affection ?? 35))}%` }"
                    ></div>
                  </div>
                  <span class="font-mono text-xs font-bold text-white">{{ inspectingCharacter.metrics?.affection ?? 35 }}/100</span>
                </div>
                <p class="text-[10px] text-gray-400 leading-relaxed">
                  反映角色对你的喜爱与情感认同。高好感将解锁秘密委托、同行邀请与专属誓约剧情。
                </p>
              </div>

              <!-- Fear Card -->
              <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold text-teal-400 flex items-center gap-1.5">
                    <PhEye class="text-[16px]" /> 恐惧威慑 (Fear)
                  </span>
                  <span :class="getFearInfo(inspectingCharacter.metrics?.fear).badgeBg" class="text-[10px] px-2 py-0.5 rounded-full border font-bold">
                    {{ getFearInfo(inspectingCharacter.metrics?.fear).label }}
                  </span>
                </div>
                <div class="flex items-center space-x-3">
                  <div class="h-2 flex-1 bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                    <div
                      class="h-full transition-all duration-500"
                      :class="getFearInfo(inspectingCharacter.metrics?.fear).barColor"
                      :style="{ width: `${Math.min(100, Math.max(0, inspectingCharacter.metrics?.fear ?? 5))}%` }"
                    ></div>
                  </div>
                  <span class="font-mono text-xs font-bold text-white">{{ inspectingCharacter.metrics?.fear ?? 5 }}/100</span>
                </div>
                <p class="text-[10px] text-gray-400 leading-relaxed">
                  反映角色对你的畏惧程度。高恐惧可压制反抗心理促成迫使服从，但可能损害好感度。
                </p>
              </div>

              <!-- Obedience Card -->
              <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold text-amber-400 flex items-center gap-1.5">
                    <PhLock class="text-[16px]" /> 服从遵从 (Obedience)
                  </span>
                  <span :class="getObedienceInfo(inspectingCharacter.metrics?.obedience).badgeBg" class="text-[10px] px-2 py-0.5 rounded-full border font-bold">
                    {{ getObedienceInfo(inspectingCharacter.metrics?.obedience).label }}
                  </span>
                </div>
                <div class="flex items-center space-x-3">
                  <div class="h-2 flex-1 bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                    <div
                      class="h-full transition-all duration-500"
                      :class="getObedienceInfo(inspectingCharacter.metrics?.obedience).barColor"
                      :style="{ width: `${Math.min(100, Math.max(0, inspectingCharacter.metrics?.obedience ?? 15))}%` }"
                    ></div>
                  </div>
                  <span class="font-mono text-xs font-bold text-white">{{ inspectingCharacter.metrics?.obedience ?? 15 }}/100</span>
                </div>
                <p class="text-[10px] text-gray-400 leading-relaxed">
                  反映角色听从调遣与配合指令的程度。高服从可让角色执行高危探索或让渡利益。
                </p>
              </div>

              <!-- Trust Card -->
              <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-2">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold text-teal-400 flex items-center gap-1.5">
                    <PhShield class="text-[16px]" /> 信任心防 (Trust)
                  </span>
                  <span class="text-[10px] px-2 py-0.5 rounded-full bg-teal-950/80 border border-teal-800 text-teal-300 font-bold">
                    {{ getTrustInfo(inspectingCharacter.metrics?.trust).label }}
                  </span>
                </div>
                <div class="flex items-center space-x-3">
                  <div class="h-2 flex-1 bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                    <div
                      class="h-full transition-all duration-500"
                      :class="getTrustInfo(inspectingCharacter.metrics?.trust).barColor"
                      :style="{ width: `${Math.min(100, Math.max(0, inspectingCharacter.metrics?.trust ?? 30))}%` }"
                    ></div>
                  </div>
                  <span class="font-mono text-xs font-bold text-white">{{ inspectingCharacter.metrics?.trust ?? 30 }}/100</span>
                </div>
                <p class="text-[10px] text-gray-400 leading-relaxed">
                  反映角色的心防开放程度。高信任可触发托付重要机密信物、共享财宝与真心托付。
                </p>
              </div>
            </div>

            <!-- HP Card -->
            <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 flex items-center justify-between">
              <div class="flex items-center space-x-3">
                <div class="w-8 h-8 rounded-xl bg-emerald-950/80 border border-emerald-800 text-emerald-400 flex items-center justify-center">
                  <PhHeartbeat class="text-[16px]" />
                </div>
                <div>
                  <div class="text-xs font-bold text-white flex items-center gap-2">
                    <span>生命值与生理状态 (HP)</span>
                    <span class="font-mono text-emerald-400">{{ inspectingCharacter.metrics?.hp || 100 }} / {{ inspectingCharacter.metrics?.max_hp || 100 }}</span>
                  </div>
                  <div class="text-[10px] text-gray-400 mt-0.5">当角色遭遇战斗或负面状态时将动态扣减</div>
                </div>
              </div>
              <div class="w-40 h-2.5 bg-gray-900 rounded-full overflow-hidden border border-gray-800">
                <div
                  class="h-full bg-gradient-to-r from-emerald-500 to-teal-400 transition-all duration-500"
                  :style="{ width: `${Math.min(100, Math.max(0, ((inspectingCharacter.metrics?.hp || 100) / (inspectingCharacter.metrics?.max_hp || 100)) * 100))}%` }"
                ></div>
              </div>
            </div>

            <!-- 角色专属已知记忆与心结 (Personal Memories & Cognitive Boundaries) -->
            <div class="p-3.5 rounded-2xl bg-[#171b29] border border-gray-800 space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold text-amber-300 flex items-center gap-1.5">
                  <PhBookOpen class="text-[16px] text-amber-400" /> 角色独立已知记忆与心结 (Personal Memories)
                </span>
                <span class="text-[10px] text-gray-500 font-mono">
                  {{ inspectingCharacter.memory_notes?.length || 0 }} 条已知事迹
                </span>
              </div>
              <div v-if="inspectingCharacter.memory_notes && inspectingCharacter.memory_notes.length > 0" class="space-y-1.5">
                <div
                  v-for="(note, idx) in inspectingCharacter.memory_notes"
                  :key="idx"
                  class="flex items-start gap-2 p-2 rounded-xl bg-gray-900/80 border border-gray-800 text-[11px] text-gray-300 leading-relaxed"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-amber-400 mt-1.5 flex-shrink-0"></span>
                  <span class="flex-1">{{ note }}</span>
                </div>
              </div>
              <div v-else class="text-[11px] text-gray-500 italic py-1">
                暂无专属经历或秘密记忆（TA仅知晓其亲身在场所见所闻，遵循认知视界隔离）
              </div>
            </div>
          </div>

          <!-- 2. Quick RPG Interaction Chips -->
          <div class="space-y-2.5 pt-2 border-t border-gray-800/80">
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-teal-300 flex items-center gap-1.5">
                <PhLightbulb class="text-[14px] text-teal-400" /> 交互策略与快捷指令 (点击直接向TA行动)
              </span>
              <span class="text-[10px] text-gray-500">将基于其性格产生真实的心理量化反馈</span>
            </div>

            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '恭敬地递上一杯热气腾腾的麦酒，并诚挚表达结交之意')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-rose-950/60 border border-gray-800 hover:border-rose-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-rose-300 text-xs font-bold group-hover:text-rose-200">
                  <PhHeart class="text-[14px]" /> 赠礼示好
                </div>
                <div class="text-[9px] text-gray-400 mt-1">敬酒拉近距离，提升好感与信任</div>
              </button>

              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '放缓语调，温和地向其致以问候，由衷称赞其卓越才识与风度')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-amber-950/60 border border-gray-800 hover:border-amber-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-amber-300 text-xs font-bold group-hover:text-amber-200">
                  <PhSmiley class="text-[14px]" /> 赞美关怀
                </div>
                <div class="text-[9px] text-gray-400 mt-1">言辞温和，改善心境并消除戒备</div>
              </button>

              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '压低声音靠近，试探性地询问关于地窖与矿道深处异象的真实线索')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-teal-950/60 border border-gray-800 hover:border-teal-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-teal-300 text-xs font-bold group-hover:text-teal-200">
                  <PhShield class="text-[14px]" /> 试探秘辛
                </div>
                <div class="text-[9px] text-gray-400 mt-1">考验信任，挖掘情报或探知虚实</div>
              </button>

              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '面色骤然一沉，按紧腰间兵刃，以冷酷锋利的姿态施加威慑')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-teal-950/60 border border-gray-800 hover:border-teal-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-teal-300 text-xs font-bold group-hover:text-teal-200">
                  <PhEye class="text-[14px]" /> 拔刃威慑
                </div>
                <div class="text-[9px] text-gray-400 mt-1">提升恐惧与服从，可能恶化好感</div>
              </button>

              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '郑重提出结成探险同盟，提出战利品与悬赏平分的合作契约')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-blue-950/60 border border-gray-800 hover:border-blue-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-blue-300 text-xs font-bold group-hover:text-blue-200">
                  <PhHand class="text-[14px]" /> 提议结盟
                </div>
                <div class="text-[9px] text-gray-400 mt-1">以利益契约建立牢固协作</div>
              </button>

              <button
                @click="handleQuickRoleplayAction(inspectingCharacter.name, '取出行囊中的治愈伤药与绷带，小心为其包扎伤口')"
                class="p-2.5 rounded-xl bg-gray-900 hover:bg-emerald-950/60 border border-gray-800 hover:border-emerald-700/50 text-left transition-all group"
              >
                <div class="flex items-center gap-1.5 text-emerald-300 text-xs font-bold group-hover:text-emerald-200">
                  <PhHeartbeat class="text-[14px]" /> 施术疗伤
                </div>
                <div class="text-[9px] text-gray-400 mt-1">恢复其生命，大幅增进情感信任</div>
              </button>
            </div>
          </div>
        </div>

        <!-- Modal Footer -->
        <div class="px-6 py-3.5 border-t border-gray-800 bg-[#12212b] flex items-center justify-between">
          <button
            @click="emit('chat-with-character', inspectingCharacter); closeCharacterDossier()"
            class="px-4 py-2 rounded-xl bg-rose-950/70 hover:bg-rose-900 border border-rose-800/60 text-xs font-bold text-rose-300 flex items-center gap-1.5 transition-all"
          >
            <PhChatCircle class="text-[14px]" />
            <span>切换为1对1专属深度剧情</span>
          </button>

          <button
            @click="closeCharacterDossier"
            class="px-5 py-2 rounded-xl bg-gray-800 hover:bg-gray-700 text-gray-200 text-xs font-semibold transition-colors"
          >
            关闭档案
          </button>
        </div>
      </div>
    </div>

    <!-- ================= Top Floating Toast Stack (Top-center z-[100]) ================= -->
    <div class="fixed top-5 left-1/2 -translate-x-1/2 z-[100] flex flex-col items-center space-y-2 pointer-events-none max-w-xl w-full px-4">
      <!-- 1. NPC Psychological Metric Change Toast Notification -->
      <transition
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="transform -translate-y-4 opacity-0 scale-95"
        enter-to-class="transform translate-y-0 opacity-100 scale-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="transform translate-y-0 opacity-100 scale-100"
        leave-to-class="transform -translate-y-4 opacity-0 scale-95"
      >
        <div
          v-if="metricToast"
          class="pointer-events-auto px-5 py-3 rounded-2xl bg-gradient-to-r from-teal-950/95 via-gray-950/95 to-rose-950/95 border border-teal-500/80 shadow-2xl shadow-teal-950/80 backdrop-blur-md flex items-center space-x-3 text-xs text-white"
        >
          <div class="w-8 h-8 rounded-xl bg-teal-900/60 border border-teal-400/50 flex items-center justify-center text-teal-300 flex-shrink-0 animate-pulse">
            <PhLightbulb class="text-[16px] text-teal-300" />
          </div>
          <div class="min-w-0">
            <div class="flex items-center space-x-1.5 font-bold">
              <span class="text-teal-300 truncate">【{{ metricToast.npc_name }}】</span>
              <span class="text-gray-200">心理状态发生演变</span>
            </div>
            <div class="text-[11px] text-teal-200/90 font-medium mt-0.5">
              {{ metricToast.text }}
            </div>
          </div>
          <button @click="metricToast = null" class="ml-3 p-1 hover:bg-white/10 rounded-lg text-gray-400 hover:text-white transition-colors">
            <PhX class="text-[14px]" />
          </button>
        </div>
      </transition>

      <!-- 2. Global Deterministic Tool / System Floating Toast -->
      <transition
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="transform -translate-y-4 opacity-0 scale-95"
        enter-to-class="transform translate-y-0 opacity-100 scale-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="transform translate-y-0 opacity-100 scale-100"
        leave-to-class="transform -translate-y-4 opacity-0 scale-95"
      >
        <div
          v-if="toolFeedback"
          class="pointer-events-auto px-5 py-3 rounded-2xl shadow-2xl flex items-center space-x-2.5 text-xs font-semibold backdrop-blur-md border"
          :class="toolFeedback.type === 'success' ? 'bg-emerald-950/95 border-emerald-500/80 text-emerald-200 shadow-emerald-950/50' : 'bg-rose-950/95 border-rose-500/80 text-rose-200 shadow-rose-950/50'"
        >
          <PhCheck v-if="toolFeedback.type === 'success'" class="text-[16px] text-emerald-400 flex-shrink-0" />
          <PhWarningCircle v-else class="text-[16px] text-rose-400 flex-shrink-0" />
          <span class="max-w-md leading-relaxed">{{ toolFeedback.message }}</span>
          <button @click="toolFeedback = null" class="ml-2 p-1 hover:bg-white/10 rounded-lg transition-colors">
            <PhX class="text-[14px]" />
          </button>
        </div>
      </transition>
    </div>
  </div>
</template>
