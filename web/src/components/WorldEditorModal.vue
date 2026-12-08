<script setup lang="ts">
import { ref, reactive, watch, computed, onMounted } from 'vue'
import type { World, WorldLocation, WorldNPC, PlayerState, Character, ShopItem, CharacterMetrics } from '../types'
import { CloseOutlined, SaveOutlined, BulbOutlined, EnvironmentOutlined, TeamOutlined, InboxOutlined, PlusOutlined, DeleteOutlined, ReadOutlined, LinkOutlined, CheckOutlined, ApiOutlined, ShoppingCartOutlined, ShopOutlined, BankOutlined, DollarOutlined, ThunderboltOutlined, SafetyOutlined, ExperimentOutlined, HeartOutlined, EyeOutlined, LockOutlined, DashboardOutlined, SmileOutlined, ReloadOutlined, AlertOutlined } from '@ant-design/icons-vue'
import * as api from '../api'
import type { Settings } from '../types'

const props = defineProps<{
  world: World | null
  availableCharacters: Character[]
  settings?: Settings | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'save', world: World): void
  (e: 'create-character'): void
}>()

const activeTab = ref<'lore' | 'locations' | 'shops' | 'characters' | 'player'>('characters')
const showCharacterPicker = ref(false)
const selectedShopLocationId = ref<string>('')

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

// Model selection state
const fetchingModels = ref(false)
const availableModels = ref<string[]>([])
const fetchError = ref('')
const customModelMode = ref(false)
const defaultGlobalModel = computed(() => props.settings?.model || 'deepseek-chat')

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
  fetchingModels.value = true
  fetchError.value = ''
  try {
    const list = await api.fetchAvailableModels({
      base_url: props.settings?.base_url,
      api_key: props.settings?.api_key,
    })
    availableModels.value = list
    localStorage.setItem('qingzhou_available_models', JSON.stringify(list))
  } catch (err: any) {
    fetchError.value = err.message || '获取模型列表失败'
  } finally {
    fetchingModels.value = false
  }
}

// Clone or init form state
const form = reactive<{
  id: string
  title: string
  model: string
  cover_image: string
  description: string
  worldview: string
  tagsInput: string
  current_location: string
  locations: WorldLocation[]
  npcs: WorldNPC[]
  character_ids: string[]
  player: PlayerState
  created_at: string
  updated_at: string
}>({
  id: '',
  title: '',
  model: '',
  cover_image: '',
  description: '',
  worldview: '',
  tagsInput: '',
  current_location: '',
  locations: [],
  npcs: [],
  character_ids: [],
  player: {
    name: '流浪冒险者',
    title: '初出茅庐的探求者',
    hp: 100,
    max_hp: 100,
    gold: 50,
    bank_gold: 150,
    inventory: ['生锈的短剑', '探险火把', '行军干粮 x3'],
    quests: ['在当前区域打探消息'],
    status: '健康'
  },
  created_at: '',
  updated_at: ''
})

const playerInventoryInput = ref('')
const playerQuestsInput = ref('')

watch(
  () => props.world,
  (val) => {
    if (val) {
      form.id = val.id || ''
      form.title = val.title || ''
      form.model = val.model || ''
      form.cover_image = val.cover_image || ''
      form.description = val.description || ''
      form.worldview = val.worldview || ''
      form.tagsInput = (val.tags || []).join(', ')
      form.current_location = val.current_location || ''
      form.locations = JSON.parse(JSON.stringify(val.locations || []))
      for (const loc of form.locations) {
        loc.shop_items = loc.shop_items || []
        loc.has_bank = !!loc.has_bank
      }
      form.npcs = JSON.parse(JSON.stringify(val.npcs || []))
      form.character_ids = JSON.parse(JSON.stringify(val.character_ids || []))

      // Fallback: If character_ids is empty, try matching by name
      if (form.character_ids.length === 0 && props.availableCharacters.length > 0 && form.npcs.length > 0) {
        for (const npc of form.npcs) {
          const match = props.availableCharacters.find(
            (c) => c.name === npc.name || c.id === npc.id.replace('npc_', '')
          )
          if (match && !form.character_ids.includes(match.id)) {
            form.character_ids.push(match.id)
          }
        }
      }

      form.player = JSON.parse(JSON.stringify(val.player || {
        name: '流浪冒险者',
        title: '初出茅庐的探求者',
        hp: 100,
        max_hp: 100,
        gold: 50,
        bank_gold: 150,
        inventory: ['生锈的短剑', '探险火把', '行军干粮 x3'],
        quests: ['在当前区域打探消息'],
        status: '健康'
      }))
      if (form.player.bank_gold === undefined) {
        form.player.bank_gold = 150
      }
      playerInventoryInput.value = (form.player.inventory || []).join(', ')
      playerQuestsInput.value = (form.player.quests || []).join(', ')
      form.created_at = val.created_at || ''
      form.updated_at = val.updated_at || ''
    } else {
      // Default new world template
      form.id = ''
      form.title = '未命名的大世界'
      form.cover_image = 'https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=1200&q=80'
      form.description = '这是一个充满未知与奇遇的世界，等待着勇敢的冒险者前来探索。'
      form.worldview = '【世界法则与历史背景】\n这个世界由古老的魔力与法则维系。在很久以前，大陆发生过一场天地异变，导致多方阵营与遗迹分散在各地。'
      form.tagsInput = '奇幻大世界, TRPG跑团, 探索'
      form.current_location = '起点酒馆'
      form.locations = [
        {
          id: 'loc_start_' + Date.now(),
          name: '起点酒馆',
          description: '冒险者汇聚的温暖驿站，壁炉燃烧着柴火，人们在此交换情报与美酒。',
          connected: ['城镇广场', '阴暗后巷'],
          npcs: [],
          has_bank: true,
          shop_items: [
            {
              id: 'item_start_1',
              name: '滚烫麦芽酒',
              price: 5,
              stock: -1,
              type: 'consumable',
              description: '暖胃驱寒的麦芽热酒，恢复15点生命值',
              effect: 'heal:15',
              merchant: '酒馆掌柜'
            },
            {
              id: 'item_start_2',
              name: '烟熏鹿肉干',
              price: 12,
              stock: -1,
              type: 'consumable',
              description: '补充大量探险体力，恢复25点生命值',
              effect: 'heal:25',
              merchant: '酒馆掌柜'
            },
            {
              id: 'item_start_3',
              name: '防寒毛呢斗篷',
              price: 35,
              stock: 1,
              type: 'armor',
              description: '抵御刺骨寒风的大衣',
              effect: 'buff:防寒护佑',
              merchant: '流动商贩'
            }
          ]
        },
        {
          id: 'loc_square_' + Date.now(),
          name: '城镇广场',
          description: '开阔的石砖广场，耸立着古老的英雄雕像，周边散布着行商与守卫。',
          connected: ['起点酒馆'],
          npcs: [],
          has_bank: false,
          shop_items: [
            {
              id: 'item_start_4',
              name: '精钢防身短匕',
              price: 30,
              stock: 2,
              type: 'weapon',
              description: '锋利的随身短刃，便于突刺',
              effect: 'equip:attack_3',
              merchant: '铁匠学徒'
            },
            {
              id: 'item_start_5',
              name: '应急止血绷带',
              price: 15,
              stock: -1,
              type: 'consumable',
              description: '紧急包扎创伤，恢复20点生命值',
              effect: 'heal:20',
              merchant: '守卫行囊'
            }
          ]
        }
      ]
      form.character_ids = []
      form.npcs = []
      form.player = {
        name: '流浪冒险者',
        title: '初出茅庐的探求者',
        hp: 100,
        max_hp: 100,
        gold: 50,
        bank_gold: 150,
        inventory: ['精钢短剑', '粗布绷带 x2', '火绒盒'],
        quests: ['探索周边区域并寻找落脚点'],
        status: '健康'
      }
      playerInventoryInput.value = form.player.inventory.join(', ')
      playerQuestsInput.value = form.player.quests.join(', ')
    }

    if (form.locations.length > 0 && (!selectedShopLocationId.value || !form.locations.some(l => l.id === selectedShopLocationId.value))) {
      selectedShopLocationId.value = form.locations[0].id
    }
  },
  { immediate: true }
)

// Computed: Characters currently bound to this world
const boundCharacters = computed(() => {
  const ids = new Set(form.character_ids)
  return props.availableCharacters.filter((c) => ids.has(c.id))
})

// Computed: Characters available to be bound to this world
const unbondedCharacters = computed(() => {
  const ids = new Set(form.character_ids)
  return props.availableCharacters.filter((c) => !ids.has(c.id))
})

// Computed: world NPCs that do not correspond to any bound character card,
// including NPCs the world model registered on the player's request during play.
const standaloneNPCs = computed(() => {
  const boundNames = new Set(boundCharacters.value.map((c) => c.name))
  const boundIDs = new Set(boundCharacters.value.map((c) => 'npc_' + c.id))
  return form.npcs.filter((npc) => !boundNames.has(npc.name) && !boundIDs.has(npc.id))
})

function handleUpdateNPCLocation(npc: WorldNPC, locName: string) {
  npc.location = locName
}

function handleDeleteNPC(npc: WorldNPC) {
  form.npcs = form.npcs.filter((n) => n.id !== npc.id)
}

// Ensure character has initialized metrics
function ensureCharMetrics(char: Character): CharacterMetrics {
  if (!char.metrics) {
    const npc = form.npcs.find((n) => n.name === char.name || n.id === 'npc_' + char.id)
    if (npc?.metrics) {
      char.metrics = JSON.parse(JSON.stringify(npc.metrics))
    } else {
      char.metrics = {
        hp: 100,
        max_hp: 100,
        affection: 35,
        fear: 5,
        obedience: 15,
        trust: 30,
        mood: '平静'
      }
    }
  }
  return char.metrics!
}

function handleUpdateCharMetric(char: Character, field: keyof CharacterMetrics, val: any) {
  const m = ensureCharMetrics(char)
  ;(m as any)[field] = val
  syncCharMetricsToNPC(char)
}

function applyArchetypePreset(char: Character, preset: string) {
  const m = ensureCharMetrics(char)
  switch (preset) {
    case 'servant': // 温顺侍从
      m.affection = 70
      m.fear = 5
      m.obedience = 80
      m.trust = 75
      m.mood = '恭顺'
      break
    case 'scholar': // 高傲学者
      m.affection = 25
      m.fear = 0
      m.obedience = 10
      m.trust = 35
      m.mood = '冷淡'
      break
    case 'ranger': // 戒备游侠
      m.affection = 30
      m.fear = 10
      m.obedience = 20
      m.trust = 30
      m.mood = '警惕'
      break
    case 'captive': // 畏缩俘虏
      m.affection = 10
      m.fear = 75
      m.obedience = 65
      m.trust = 15
      m.mood = '惶恐'
      break
    case 'enemy': // 狂妄仇敌
      m.affection = 5
      m.fear = 5
      m.obedience = 0
      m.trust = 0
      m.mood = '仇视'
      break
  }
  syncCharMetricsToNPC(char)
}

function syncCharMetricsToNPC(char: Character) {
  const npc = form.npcs.find((n) => n.name === char.name || n.id === 'npc_' + char.id)
  if (npc && char.metrics) {
    npc.metrics = JSON.parse(JSON.stringify(char.metrics))
  }
}

// Bind an existing character to this world
function handleBindCharacter(char: Character) {
  if (!form.character_ids.includes(char.id)) {
    form.character_ids.push(char.id)
  }
  const m = ensureCharMetrics(char)
  // Also sync to form.npcs
  const existing = form.npcs.find((n) => n.name === char.name || n.id === 'npc_' + char.id)
  if (!existing) {
    form.npcs.push({
      id: 'npc_' + char.id,
      name: char.name,
      avatar: char.avatar,
      title: char.scenario_title || '入驻角色',
      personality: char.personality,
      location: form.current_location || form.locations[0]?.name || '未分配区域',
      description: char.description || char.scenario,
      metrics: JSON.parse(JSON.stringify(m))
    })
  } else {
    existing.metrics = JSON.parse(JSON.stringify(m))
  }
}

// Unbind a character from this world
function handleUnbindCharacter(charId: string) {
  form.character_ids = form.character_ids.filter((id) => id !== charId)
  form.npcs = form.npcs.filter((n) => n.id !== 'npc_' + charId)
}

// Update bound character's assigned location
function handleUpdateCharacterLocation(char: Character, locName: string) {
  char.location = locName
  const npc = form.npcs.find((n) => n.name === char.name || n.id === 'npc_' + char.id)
  if (npc) {
    npc.location = locName
  }
}

// Locations & Commercial management
const currentShopLocation = computed<WorldLocation>(() => {
  return form.locations.find((l) => l.id === selectedShopLocationId.value) || form.locations[0]
})

const totalShopItemsCount = computed(() => {
  let count = 0
  for (const loc of form.locations) {
    count += (loc.shop_items || []).length
  }
  return count
})

function addLocation() {
  const newId = 'loc_' + Date.now()
  form.locations.push({
    id: newId,
    name: '新探索区域 ' + (form.locations.length + 1),
    description: '此处的场景与环境风貌...',
    connected: form.locations.length > 0 ? [form.locations[0].name] : [],
    npcs: [],
    shop_items: [],
    has_bank: false
  })
  if (!selectedShopLocationId.value) {
    selectedShopLocationId.value = newId
  }
}

function removeLocation(index: number) {
  if (form.locations.length <= 1) {
    showModalToast('大世界至少需要保留一个探索地点！')
    return
  }
  const removed = form.locations[index]
  form.locations.splice(index, 1)
  if (form.current_location === removed.name) {
    form.current_location = form.locations[0].name
  }
  if (selectedShopLocationId.value === removed.id) {
    selectedShopLocationId.value = form.locations[0].id
  }
}

// Shop items operations for current location
function addShopItem(locId: string) {
  const loc = form.locations.find((l) => l.id === locId)
  if (!loc) return
  if (!loc.shop_items) loc.shop_items = []
  loc.shop_items.push({
    id: 'item_' + Date.now() + '_' + Math.random().toString(36).substring(2, 6),
    name: '新商品 ' + (loc.shop_items.length + 1),
    price: 15,
    stock: -1,
    type: 'consumable',
    description: '道具功能说明与描述...',
    effect: 'heal:20',
    merchant: '当地商贩'
  })
}

function removeShopItem(locId: string, itemIdx: number) {
  const loc = form.locations.find((l) => l.id === locId)
  if (!loc || !loc.shop_items) return
  loc.shop_items.splice(itemIdx, 1)
}

function applyPresetGoods(locId: string, presetType: 'tavern' | 'outpost' | 'magic') {
  const loc = form.locations.find((l) => l.id === locId)
  if (!loc) return
  if (!loc.shop_items) loc.shop_items = []

  const presets: Record<string, ShopItem[]> = {
    tavern: [
      {
        id: 'item_' + Date.now() + '_1',
        name: '滚烫麦芽酒',
        price: 5,
        stock: -1,
        type: 'consumable',
        description: '翻滚着白泡沫的热麦酒，暖胃驱寒，恢复15点生命值',
        effect: 'heal:15',
        merchant: '酒馆老板'
      },
      {
        id: 'item_' + Date.now() + '_2',
        name: '烟熏雪鹿肉干',
        price: 12,
        stock: -1,
        type: 'consumable',
        description: '极北耐嚼的腌熏鹿肉，补充大量冒险体力，恢复25点生命值',
        effect: 'heal:25',
        merchant: '酒馆老板'
      },
      {
        id: 'item_' + Date.now() + '_3',
        name: '厚实熊皮防寒斗篷',
        price: 35,
        stock: 1,
        type: 'armor',
        description: '耐磨保暖的厚重大衣，隔绝刺骨寒风与失温效果',
        effect: 'buff:防寒护佑',
        merchant: '皮毛商人'
      }
    ],
    outpost: [
      {
        id: 'item_' + Date.now() + '_4',
        name: '军规止血绷带',
        price: 15,
        stock: -1,
        type: 'consumable',
        description: '快速包扎深层创口，恢复20点生命值',
        effect: 'heal:20',
        merchant: '哨所补给箱'
      },
      {
        id: 'item_' + Date.now() + '_5',
        name: '精钢防身短匕',
        price: 30,
        stock: 2,
        type: 'weapon',
        description: '军部退役的锋利精钢短匕，便于近身突刺',
        effect: 'equip:attack_3',
        merchant: '退役铁匠'
      },
      {
        id: 'item_' + Date.now() + '_6',
        name: '防风松脂火把',
        price: 8,
        stock: -1,
        type: 'misc',
        description: '长效照明火把，能在暴风雪和地下深渊中稳定燃烧',
        effect: 'buff:破暗光明',
        merchant: '向导货袋'
      }
    ],
    magic: [
      {
        id: 'item_' + Date.now() + '_7',
        name: '以太抗侵蚀合剂',
        price: 40,
        stock: 3,
        type: 'consumable',
        description: '星辰学士特调魔药，恢复30点生命并赋予以太灵流护盾',
        effect: 'heal:30;buff:以太护盾',
        merchant: '神秘学士'
      },
      {
        id: 'item_' + Date.now() + '_8',
        name: '星辰庇佑护符',
        price: 60,
        stock: 1,
        type: 'armor',
        description: '刻有古星辰符文的护符，抵御暗影侵蚀',
        effect: 'buff:星辰护佑',
        merchant: '星象学者'
      }
    ]
  }

  loc.shop_items.push(...(presets[presetType] || []))
}

function handleSave() {
  if (!form.title.trim()) {
    showModalToast('请输入世界标题！')
    return
  }
  if (!form.current_location.trim() && form.locations.length > 0) {
    form.current_location = form.locations[0].name
  }

  // Parse tags
  const tags = form.tagsInput
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)

  // Parse player inventory & quests
  const inventory = playerInventoryInput.value
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)

  const quests = playerQuestsInput.value
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)

  // Normalize locations & shop_items
  const locations: WorldLocation[] = form.locations.map((loc) => ({
    ...loc,
    has_bank: !!loc.has_bank,
    shop_items: (loc.shop_items || []).map((si) => ({
      id: si.id || 'item_' + Date.now(),
      name: si.name.trim() || '未命名商品',
      price: Math.max(0, Number(si.price) || 0),
      stock: si.stock !== undefined ? Number(si.stock) : -1,
      type: si.type || 'misc',
      description: si.description || '',
      effect: si.effect || '',
      merchant: si.merchant || ''
    }))
  }))

  const finalPlayer: PlayerState = {
    ...form.player,
    gold: Number(form.player.gold) || 0,
    bank_gold: Number(form.player.bank_gold) || 0,
    inventory,
    quests
  }

  // Make sure all bound characters are in npcs for backward compatibility and metrics sync
  for (const c of boundCharacters.value) {
    const m = ensureCharMetrics(c)
    const existing = form.npcs.find((n) => n.name === c.name || n.id === 'npc_' + c.id)
    if (!existing) {
      form.npcs.push({
        id: 'npc_' + c.id,
        name: c.name,
        avatar: c.avatar,
        title: c.scenario_title || '入驻角色',
        personality: c.personality,
        location: c.location || form.current_location,
        description: c.description || c.scenario,
        metrics: JSON.parse(JSON.stringify(m))
      })
    } else {
      existing.metrics = JSON.parse(JSON.stringify(m))
    }
  }

  const result: World = {
    id: form.id,
    title: form.title.trim(),
    model: form.model ? form.model.trim() : '',
    cover_image: form.cover_image.trim(),
    description: form.description.trim(),
    worldview: form.worldview.trim(),
    tags,
    current_location: form.current_location.trim(),
    locations,
    npcs: form.npcs,
    character_ids: form.character_ids,
    player: finalPlayer,
    created_at: form.created_at || new Date().toISOString(),
    updated_at: new Date().toISOString()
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
        <AlertOutlined class="text-[NaNpx] text-rose-400 flex-shrink-0" />
        <span>{{ modalToast }}</span>
        <button @click="modalToast = null" class="ml-2 p-1 hover:bg-white/10 rounded-lg transition-colors">
          <CloseOutlined class="text-[NaNpx]" />
        </button>
      </div>
    </transition>

    <div class="bg-[#0f1a22] border border-gray-800 rounded-3xl w-full max-w-4xl max-h-[92vh] flex flex-col shadow-2xl overflow-hidden text-gray-100">
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-gray-800 flex items-center justify-between bg-[#151928]">
        <div class="flex items-center space-x-3">
          <div class="p-2 rounded-xl bg-teal-950/70 border border-teal-800/50 text-teal-300">
            <ReadOutlined class="text-[NaNpx]" />
          </div>
          <div>
            <h2 class="text-base font-bold text-white">
              {{ world?.id ? `大世界设定与角色绑定: 《${world.title}》` : '新建开放大世界' }}
            </h2>
            <p class="text-xs text-gray-400">
              设置大世界背景故事法则、绑定多个入驻角色、规划探索区域与玩家初始状态
            </p>
          </div>
        </div>

        <button
          @click="emit('close')"
          class="p-2 rounded-xl text-gray-400 hover:text-white hover:bg-gray-800/80 transition-colors"
        >
          <CloseOutlined class="text-[NaNpx]" />
        </button>
      </div>

      <!-- Navigation Tabs -->
      <div class="px-6 py-2 border-b border-gray-800/80 bg-[#0d1a22] flex items-center space-x-2 text-xs overflow-x-auto">
        <button
          @click="activeTab = 'characters'"
          :class="activeTab === 'characters' ? 'bg-teal-600 text-white font-bold shadow-md shadow-teal-900/30' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
          class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl transition-all whitespace-nowrap"
        >
          <TeamOutlined class="text-[NaNpx]" />
          <span>绑定角色群 ({{ boundCharacters.length }})</span>
        </button>

        <button
          @click="activeTab = 'lore'"
          :class="activeTab === 'lore' ? 'bg-teal-600 text-white font-bold shadow-md shadow-teal-900/30' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
          class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl transition-all whitespace-nowrap"
        >
          <BulbOutlined class="text-[NaNpx]" />
          <span>基础与世界背景故事</span>
        </button>

        <button
          @click="activeTab = 'locations'"
          :class="activeTab === 'locations' ? 'bg-teal-600 text-white font-bold shadow-md shadow-teal-900/30' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
          class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl transition-all whitespace-nowrap"
        >
          <EnvironmentOutlined class="text-[NaNpx]" />
          <span>探索区域 ({{ form.locations.length }})</span>
        </button>

        <button
          @click="activeTab = 'shops'"
          :class="activeTab === 'shops' ? 'bg-amber-600 text-white font-bold shadow-md shadow-amber-900/30' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
          class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl transition-all whitespace-nowrap"
        >
          <ShoppingCartOutlined class="text-[NaNpx] text-amber-300" />
          <span>区域货铺与钱庄 ({{ totalShopItemsCount }})</span>
        </button>

        <button
          @click="activeTab = 'player'"
          :class="activeTab === 'player' ? 'bg-teal-600 text-white font-bold shadow-md shadow-teal-900/30' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/60'"
          class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl transition-all whitespace-nowrap"
        >
          <InboxOutlined class="text-[NaNpx]" />
          <span>玩家初始状态</span>
        </button>
      </div>

      <!-- Tab Content Area -->
      <div class="flex-1 overflow-y-auto p-6 select-text space-y-6">
        <!-- TAB 1: Bound Characters in this Big World -->
        <div v-show="activeTab === 'characters'" class="space-y-4">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-teal-950/20 p-4 rounded-2xl border border-teal-900/40">
            <div>
              <h3 class="text-sm font-bold text-white flex items-center gap-1.5">
                <TeamOutlined class="text-[NaNpx] text-teal-400" />
                本大世界已入驻角色 ({{ boundCharacters.length }})
              </h3>
              <p class="text-xs text-gray-400 mt-0.5">
                你可以将多个角色绑定至此世界，并指定他们在世界各地的驻留区域。进入大世界即可与他们同场交互！
              </p>
            </div>

            <div class="flex items-center space-x-2">
              <button
                @click="showCharacterPicker = !showCharacterPicker"
                class="flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-md transition-all whitespace-nowrap"
              >
                <LinkOutlined class="text-[NaNpx]" />
                <span>{{ showCharacterPicker ? '收起角色库' : '+ 从角色库绑定角色' }}</span>
              </button>

              <button
                @click="emit('create-character')"
                class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-gray-800 hover:bg-gray-700 text-gray-200 text-xs font-medium border border-gray-700 transition-all whitespace-nowrap"
                title="新建角色并添加到角色库"
              >
                <PlusOutlined class="text-[NaNpx]" />
                <span>新建角色卡</span>
              </button>
            </div>
          </div>

          <!-- Character Picker Dropdown Panel -->
          <div
            v-if="showCharacterPicker"
            class="p-4 rounded-2xl bg-[#12212b] border border-teal-500/40 space-y-3 transition-all"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold text-teal-300">选择要绑定至本大世界的角色：</span>
              <span class="text-[11px] text-gray-400">点击角色一键入驻</span>
            </div>

            <div v-if="unbondedCharacters.length > 0" class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
              <div
                v-for="char in unbondedCharacters"
                :key="char.id"
                @click="handleBindCharacter(char)"
                class="p-2.5 rounded-xl bg-gray-900 border border-gray-800 hover:border-teal-500 hover:bg-teal-950/30 cursor-pointer flex items-center space-x-2.5 transition-all group"
              >
                <img
                  :src="char.avatar"
                  :alt="char.name"
                  class="w-10 h-10 rounded-xl object-cover ring-1 ring-gray-700 group-hover:ring-teal-400 flex-shrink-0"
                />
                <div class="min-w-0 flex-1">
                  <span class="text-xs font-bold text-white group-hover:text-teal-300 truncate block">
                    {{ char.name }}
                  </span>
                  <span class="text-[10px] text-gray-400 truncate block">
                    {{ char.personality || char.scenario_title }}
                  </span>
                </div>
                <div class="w-6 h-6 rounded-lg bg-teal-950 border border-teal-800 flex items-center justify-center text-teal-300 group-hover:bg-teal-600 group-hover:text-white transition-colors">
                  <PlusOutlined class="text-[NaNpx]" />
                </div>
              </div>
            </div>
            <div v-else class="text-xs text-gray-500 italic py-2 text-center">
              所有角色库中的角色均已绑定至本大世界！如需更多角色，可点击右上角「新建角色卡」。
            </div>
          </div>

          <!-- Bound Characters List -->
          <div v-if="boundCharacters.length > 0" class="space-y-3">
            <div
              v-for="char in boundCharacters"
              :key="char.id"
              class="p-4 rounded-2xl bg-gray-900/80 border border-gray-800 flex flex-col space-y-3.5 group hover:border-teal-500/40 transition-all shadow-md"
            >
              <!-- Top Row: Avatar, Info, Location dropdown, Unbind button -->
              <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
                <div class="flex items-center space-x-3.5 min-w-0">
                  <img
                    :src="char.avatar"
                    :alt="char.name"
                    class="w-12 h-12 rounded-2xl object-cover ring-2 ring-teal-500/40 shadow-md flex-shrink-0"
                  />
                  <div class="min-w-0">
                    <div class="flex items-center space-x-2">
                      <span class="text-sm font-bold text-white group-hover:text-teal-300 transition-colors truncate">
                        {{ char.name }}
                      </span>
                      <span class="text-[10px] px-2 py-0.5 rounded-full bg-teal-950 text-teal-300 border border-teal-800/40">
                        {{ char.scenario_title || '入驻角色' }}
                      </span>
                    </div>
                    <p class="text-xs text-gray-400 mt-0.5 line-clamp-1">
                      {{ char.personality || char.description }}
                    </p>
                  </div>
                </div>

                <!-- Location Assignment & Actions -->
                <div class="flex items-center space-x-3 self-end md:self-auto">
                  <div class="flex items-center space-x-1.5 bg-gray-950/80 px-2.5 py-1.5 rounded-xl border border-gray-800">
                    <EnvironmentOutlined class="text-[NaNpx] text-rose-400" />
                    <span class="text-[11px] text-gray-400">驻留区域:</span>
                    <select
                      :value="char.location || form.current_location"
                      @change="(e: any) => handleUpdateCharacterLocation(char, e.target.value)"
                      class="bg-transparent text-xs text-teal-300 font-semibold focus:outline-none"
                    >
                      <option v-for="l in form.locations" :key="l.name" :value="l.name" class="bg-gray-900 text-gray-200">
                        {{ l.name }}
                      </option>
                    </select>
                  </div>

                  <button
                    @click="handleUnbindCharacter(char.id)"
                    class="p-2 rounded-xl text-gray-500 hover:text-rose-400 hover:bg-gray-800/80 transition-colors"
                    title="从本大世界移出此角色"
                  >
                    <DeleteOutlined class="text-[NaNpx]" />
                  </button>
                </div>
              </div>

              <!-- Psychological & Relationship Quantitative Settings -->
              <div class="p-3 bg-gray-950/70 rounded-xl border border-gray-800/70 space-y-2.5 text-xs">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <span class="text-[11px] font-bold text-teal-300 flex items-center gap-1.5">
                    <DashboardOutlined class="text-[NaNpx] text-teal-400" />
                    <span>心理与量化属性初始设定</span>
                  </span>

                  <!-- Archetype Quick Presets -->
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-[10px] text-gray-500">原型预设:</span>
                    <button
                      @click="applyArchetypePreset(char, 'servant')"
                      type="button"
                      class="px-2 py-0.5 rounded-lg bg-pink-950/50 hover:bg-pink-900/60 border border-pink-800/40 text-[10px] text-pink-300 transition-colors"
                      title="好感:70 | 恐惧:5 | 服从:80 | 信任:75"
                    >
                      温顺侍从
                    </button>
                    <button
                      @click="applyArchetypePreset(char, 'scholar')"
                      type="button"
                      class="px-2 py-0.5 rounded-lg bg-blue-950/50 hover:bg-blue-900/60 border border-blue-800/40 text-[10px] text-blue-300 transition-colors"
                      title="好感:25 | 恐惧:0 | 服从:10 | 信任:35"
                    >
                      高傲学者
                    </button>
                    <button
                      @click="applyArchetypePreset(char, 'ranger')"
                      type="button"
                      class="px-2 py-0.5 rounded-lg bg-amber-950/50 hover:bg-amber-900/60 border border-amber-800/40 text-[10px] text-amber-300 transition-colors"
                      title="好感:30 | 恐惧:10 | 服从:20 | 信任:30"
                    >
                      戒备游侠
                    </button>
                    <button
                      @click="applyArchetypePreset(char, 'captive')"
                      type="button"
                      class="px-2 py-0.5 rounded-lg bg-teal-950/50 hover:bg-teal-900/60 border border-teal-800/40 text-[10px] text-teal-300 transition-colors"
                      title="好感:10 | 恐惧:75 | 服从:65 | 信任:15"
                    >
                      畏缩俘虏
                    </button>
                    <button
                      @click="applyArchetypePreset(char, 'enemy')"
                      type="button"
                      class="px-2 py-0.5 rounded-lg bg-rose-950/50 hover:bg-rose-900/60 border border-rose-800/40 text-[10px] text-rose-300 transition-colors"
                      title="好感:5 | 恐惧:5 | 服从:0 | 信任:0"
                    >
                      狂妄仇敌
                    </button>
                  </div>
                </div>

                <!-- 6 Quantitative Fields Grid -->
                <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-6 gap-2">
                  <!-- Affection -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-rose-300 flex items-center gap-1">
                      <HeartOutlined class="text-[NaNpx] text-rose-400" /> 好感度
                    </label>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      :value="ensureCharMetrics(char).affection"
                      @input="(e: any) => handleUpdateCharMetric(char, 'affection', Number(e.target.value))"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-rose-200 font-mono text-xs focus:border-rose-500 focus:outline-none"
                    />
                  </div>

                  <!-- Fear -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-teal-300 flex items-center gap-1">
                      <EyeOutlined class="text-[NaNpx] text-teal-400" /> 恐惧度
                    </label>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      :value="ensureCharMetrics(char).fear"
                      @input="(e: any) => handleUpdateCharMetric(char, 'fear', Number(e.target.value))"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-teal-200 font-mono text-xs focus:border-teal-500 focus:outline-none"
                    />
                  </div>

                  <!-- Obedience -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-amber-300 flex items-center gap-1">
                      <LockOutlined class="text-[NaNpx] text-amber-400" /> 服从度
                    </label>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      :value="ensureCharMetrics(char).obedience"
                      @input="(e: any) => handleUpdateCharMetric(char, 'obedience', Number(e.target.value))"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-amber-200 font-mono text-xs focus:border-amber-500 focus:outline-none"
                    />
                  </div>

                  <!-- Trust -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-teal-300 flex items-center gap-1">
                      <SafetyOutlined class="text-[NaNpx] text-teal-400" /> 信任度
                    </label>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      :value="ensureCharMetrics(char).trust"
                      @input="(e: any) => handleUpdateCharMetric(char, 'trust', Number(e.target.value))"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-teal-200 font-mono text-xs focus:border-teal-500 focus:outline-none"
                    />
                  </div>

                  <!-- HP -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-emerald-300 flex items-center gap-1">
                      <DashboardOutlined class="text-[NaNpx] text-emerald-400" /> 生命 (HP)
                    </label>
                    <input
                      type="number"
                      min="1"
                      max="9999"
                      :value="ensureCharMetrics(char).hp"
                      @input="(e: any) => { const v = Number(e.target.value); handleUpdateCharMetric(char, 'hp', v); handleUpdateCharMetric(char, 'max_hp', v); }"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-emerald-200 font-mono text-xs focus:border-emerald-500 focus:outline-none"
                    />
                  </div>

                  <!-- Mood -->
                  <div class="space-y-1">
                    <label class="text-[10px] font-semibold text-gray-300 flex items-center gap-1">
                      <SmileOutlined class="text-[NaNpx] text-gray-400" /> 初始心境
                    </label>
                    <input
                      type="text"
                      :value="ensureCharMetrics(char).mood || '平静'"
                      @input="(e: any) => handleUpdateCharMetric(char, 'mood', e.target.value)"
                      class="w-full bg-[#12212b] border border-gray-800 rounded-xl px-2.5 py-1 text-white text-xs focus:border-teal-500 focus:outline-none"
                      placeholder="平静/戒备"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>
          <div v-else class="p-8 text-center rounded-2xl border border-dashed border-gray-800 space-y-2">
            <TeamOutlined class="text-[NaNpx] text-gray-600 mx-auto" />
            <p class="text-xs text-gray-400">当前大世界尚未绑定任何角色卡</p>
            <button
              @click="showCharacterPicker = true"
              class="px-3.5 py-1.5 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold inline-flex items-center gap-1.5 shadow-md mt-2"
            >
              <LinkOutlined class="text-[NaNpx]" />
              <span>立即从角色库挑选角色绑定入驻</span>
            </button>
          </div>

          <!-- World NPCs without a character card -->
          <div v-if="standaloneNPCs.length > 0" class="p-4 rounded-2xl bg-gray-900/60 border border-gray-800 space-y-3">
            <div>
              <h3 class="text-sm font-bold text-white flex items-center gap-1.5">
                <TeamOutlined class="text-[NaNpx] text-indigo-400" />
                其他世界 NPC（无角色卡）({{ standaloneNPCs.length }})
              </h3>
              <p class="text-xs text-gray-400 mt-0.5">
                这些人物只存在于本世界，不占用角色库；其中可能包含你在游玩中要求新增的常驻人物。
              </p>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
              <div
                v-for="npc in standaloneNPCs"
                :key="npc.id"
                class="flex items-center justify-between gap-3 p-3 rounded-xl bg-[#12212b] border border-gray-800"
              >
                <div class="min-w-0">
                  <span class="text-xs font-bold text-white truncate block">{{ npc.name }}</span>
                  <span class="text-[10px] text-gray-400 truncate block">
                    {{ npc.title || npc.personality || '世界 NPC' }}
                  </span>
                  <span v-if="npc.current_look" class="text-[10px] text-rose-300/80 truncate block" :title="npc.current_look">
                    当前外观：{{ npc.current_look }}
                  </span>
                </div>

                <div class="flex items-center gap-2 shrink-0">
                  <select
                    :value="npc.location || form.current_location"
                    @change="(e: any) => handleUpdateNPCLocation(npc, e.target.value)"
                    class="bg-gray-950/80 text-[11px] text-indigo-300 font-semibold border border-gray-800 rounded-lg px-2 py-1 focus:outline-none"
                  >
                    <option v-for="l in form.locations" :key="l.name" :value="l.name" class="bg-gray-900 text-gray-200">
                      {{ l.name }}
                    </option>
                  </select>
                  <button
                    @click="handleDeleteNPC(npc)"
                    class="p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800/80 transition-colors"
                    title="从世界移除该 NPC"
                  >
                    <DeleteOutlined class="text-[NaNpx]" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: World Lore & Basic Info -->
        <div v-show="activeTab === 'lore'" class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5">
                世界名称 / 剧本主标题 <span class="text-rose-400">*</span>
              </label>
              <input
                v-model="form.title"
                type="text"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="例如：边境风雪：老橡木避难所与迷失古矿"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5">
                封面壁纸图片 URL
              </label>
              <div class="flex space-x-2">
                <input
                  v-model="form.cover_image"
                  type="text"
                  class="flex-1 bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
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
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
              placeholder="奇幻大世界, TRPG跑团, 地下城探索, 赛博朋克"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              世界简介与开场引言 (大厅展示与整体氛围)
            </label>
            <textarea
              v-model="form.description"
              rows="3"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
              placeholder="极北寒冬，一场百年不遇的暴风雪封锁了大地..."
            ></textarea>
          </div>

          <!-- Story AI Model Selection -->
          <div class="p-4 rounded-2xl bg-[#12212b] border border-teal-900/50 space-y-2.5">
            <div class="flex items-center justify-between">
              <div>
                <label class="block text-xs font-semibold text-teal-200 flex items-center gap-1.5">
                  <ApiOutlined class="text-[NaNpx] text-teal-400" />
                  本故事独立执行模型 (Story AI Model)
                </label>
                <p class="text-[11px] text-gray-400 mt-0.5">
                  为本故事单独指定 AI 模型，不同故事可选择不同的底层模型（如 deepseek-chat、gpt-4o 等）
                </p>
              </div>
              <button
                type="button"
                @click="fetchModels"
                :disabled="fetchingModels"
                class="px-2.5 py-1 rounded-lg bg-teal-950 hover:bg-teal-900 border border-teal-700/60 text-xs text-teal-300 flex items-center gap-1 transition-all disabled:opacity-50"
                title="向当前配置的 AI 平台获取模型列表"
              >
                <ReloadOutlined class="text-[NaNpx]" :class="{ 'animate-spin': fetchingModels }" />
                <span>{{ fetchingModels ? '拉取中...' : '拉取平台模型' }}</span>
              </button>
            </div>

            <div v-if="availableModels.length > 0 && !customModelMode" class="flex gap-2">
              <select
                v-model="form.model"
                class="flex-1 bg-gray-900 border border-gray-700 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 focus:outline-none"
              >
                <option value="">跟随全局默认 (当前设置: {{ defaultGlobalModel }})</option>
                <option v-for="m in availableModels" :key="m" :value="m">{{ m }}</option>
              </select>
              <button
                type="button"
                @click="customModelMode = true"
                class="px-3 py-2 rounded-xl text-xs bg-gray-800 hover:bg-gray-700 text-gray-300 border border-gray-700 whitespace-nowrap"
              >
                手动指定
              </button>
            </div>
            <div v-else class="flex gap-2">
              <input
                v-model="form.model"
                type="text"
                class="flex-1 bg-gray-900 border border-gray-700 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="留空则跟随全局默认；或输入特定模型名称如 gpt-4o、deepseek-reasoner"
              />
              <button
                v-if="availableModels.length > 0"
                type="button"
                @click="customModelMode = false"
                class="px-3 py-2 rounded-xl text-xs bg-teal-950 hover:bg-teal-900 border border-teal-700 text-teal-300 whitespace-nowrap"
              >
                下拉选择
              </button>
            </div>
            <p v-if="fetchError" class="text-xs text-rose-400 flex items-center gap-1">
              <AlertOutlined class="text-[NaNpx] flex-shrink-0" />
              <span>{{ fetchError }}</span>
            </p>
          </div>

          <div>
            <div class="flex items-center justify-between mb-1.5">
              <label class="text-xs font-semibold text-teal-300 flex items-center gap-1.5">
                <BulbOutlined class="text-[NaNpx] text-teal-400" />
                核心世界背景故事与自然法则 (World Lore)
              </label>
              <span class="text-[11px] text-gray-400">地下城主 (DM) 推演世界事件的核心准则</span>
            </div>
            <textarea
              v-model="form.worldview"
              rows="8"
              class="w-full bg-gray-900/90 border border-teal-900/40 focus:border-teal-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed font-mono text-xs"
              placeholder="请在此详细阐述本大世界的背景设定，例如：
1. 力量与魔法法则：魔法由以太构成，外界暴风雪具有以太侵蚀效果。
2. 历史渊源与传说：三千年前地下曾存在远古矮人矿坑，如今被封印的地窖隐隐发出龙吟。
3. 势力与阵营冲突：酒馆内受古老符文庇护属于绝对中立区，外界则有野兽与盗贼横行。
4. 禁忌与未知危机：凡深入地底未佩戴护符者将受到心智蛊惑..."
            ></textarea>
          </div>
        </div>

        <!-- TAB 3: Locations & Connected Places -->
        <div v-show="activeTab === 'locations'" class="space-y-4">
          <div class="flex items-center justify-between bg-gray-900/60 p-3 rounded-2xl border border-gray-800">
            <div class="flex items-center space-x-2">
              <span class="text-xs font-semibold text-gray-300">当前初始驻留地点:</span>
              <select
                v-model="form.current_location"
                class="bg-gray-800 border border-gray-700 text-teal-300 text-xs font-bold rounded-lg px-2.5 py-1.5 focus:outline-none"
              >
                <option v-for="loc in form.locations" :key="loc.id" :value="loc.name">
                  {{ loc.name }}
                </option>
              </select>
            </div>

            <button
              @click="addLocation"
              class="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold shadow-md transition-all"
            >
              <PlusOutlined class="text-[NaNpx]" />
              <span>添加探索地点</span>
            </button>
          </div>

          <div class="space-y-4">
            <div
              v-for="(loc, idx) in form.locations"
              :key="loc.id || idx"
              class="p-4 rounded-2xl bg-gray-900/70 border border-gray-800 space-y-3 relative group"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-2 flex-1 max-w-md">
                  <span class="text-xs text-teal-400 font-bold">#{{ idx + 1 }}</span>
                  <input
                    v-model="loc.name"
                    type="text"
                    class="bg-gray-800/90 border border-gray-700 focus:border-teal-500 rounded-lg px-2.5 py-1 text-xs font-bold text-white placeholder-gray-500 focus:outline-none flex-1"
                    placeholder="地点名称，如：酒馆大堂 / 古老矿道"
                  />
                  <span
                    v-if="form.current_location === loc.name"
                    class="text-[10px] px-2 py-0.5 rounded bg-rose-950/80 text-rose-300 border border-rose-800/50"
                  >
                    初始驻足
                  </span>
                </div>

                <button
                  @click="removeLocation(idx)"
                  class="p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800 transition-colors"
                  title="删除该区域"
                >
                  <DeleteOutlined class="text-[NaNpx]" />
                </button>
              </div>

              <div>
                <label class="block text-[11px] font-medium text-gray-400 mb-1">
                  区域环境与氛围描写 (当玩家进入该区域时 DM 会进行场景渲染)
                </label>
                <textarea
                  v-model="loc.description"
                  rows="2"
                  class="w-full bg-gray-800/60 border border-gray-700 focus:border-teal-500 rounded-lg p-2 text-xs text-gray-200 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
                  placeholder="壁炉烧得噼啪作响，空气中弥漫着麦酒香气..."
                ></textarea>
              </div>

              <div>
                <label class="block text-[11px] font-medium text-gray-400 mb-1">
                  连通的其他区域 (逗号分隔，玩家可直接转移至这些地点)
                </label>
                <input
                  :value="(loc.connected || []).join(', ')"
                  @input="(e: any) => loc.connected = e.target.value.split(/[,，]/).map((s: string) => s.trim()).filter(Boolean)"
                  type="text"
                  class="w-full bg-gray-800/60 border border-gray-700 focus:border-teal-500 rounded-lg px-2.5 py-1 text-xs text-gray-200 placeholder-gray-500 focus:outline-none"
                  placeholder="例如：酒馆地窖密道, 风雪小镇广场"
                />
              </div>

              <!-- Commercial facilities preview for this location -->
              <div class="pt-2 border-t border-gray-800/80 flex flex-wrap items-center justify-between gap-2 text-xs">
                <label class="flex items-center space-x-2 cursor-pointer select-none">
                  <input
                    type="checkbox"
                    v-model="loc.has_bank"
                    class="rounded border-gray-700 bg-gray-800 text-blue-600 focus:ring-0 focus:ring-offset-0"
                  />
                  <span class="text-[11px] text-gray-300 flex items-center gap-1 font-medium">
                    <BankOutlined class="text-[NaNpx] text-blue-400" />
                    <span>设立帝国钱庄分号 (允许存取款避险)</span>
                  </span>
                </label>

                <button
                  type="button"
                  @click="selectedShopLocationId = loc.id; activeTab = 'shops'"
                  class="flex items-center space-x-1.5 px-2.5 py-1 rounded-lg bg-amber-950/40 hover:bg-amber-900/60 border border-amber-800/40 text-amber-300 text-[11px] font-semibold transition-colors"
                >
                  <ShoppingCartOutlined class="text-[NaNpx] text-amber-400" />
                  <span>货架商品 ({{ (loc.shop_items || []).length }} 件) · 前往配置 →</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB: 区域货铺与商品配置 (Shops & Economy) -->
        <div v-show="activeTab === 'shops'" class="space-y-5">
          <!-- Top Location Selector Bar -->
          <div class="space-y-2">
            <label class="block text-xs font-semibold text-gray-300">
              选择要配置货铺与金融设施的探索地点:
            </label>
            <div class="flex items-center space-x-2 overflow-x-auto pb-1">
              <button
                v-for="loc in form.locations"
                :key="loc.id"
                @click="selectedShopLocationId = loc.id"
                :class="selectedShopLocationId === loc.id ? 'bg-amber-500/20 text-amber-300 border-amber-500/60 shadow-md' : 'bg-gray-900/80 text-gray-400 border-gray-800 hover:text-gray-200'"
                class="px-3.5 py-2 rounded-xl border text-xs font-semibold flex items-center space-x-2 transition-all whitespace-nowrap"
              >
                <EnvironmentOutlined class="text-[NaNpx] text-rose-400 flex-shrink-0" />
                <span class="font-bold">{{ loc.name }}</span>
                <span class="px-1.5 py-0.2 rounded-full bg-amber-950 text-amber-300 text-[10px] border border-amber-800/40">
                  {{ (loc.shop_items || []).length }} 商品
                </span>
                <span v-if="loc.has_bank" class="px-1.5 py-0.2 rounded-full bg-blue-950 text-blue-300 text-[10px] border border-blue-800/40">
                  设有钱庄
                </span>
              </button>
            </div>
          </div>

          <div v-if="currentShopLocation" class="space-y-4 bg-gray-900/60 p-4 md:p-5 rounded-2xl border border-gray-800">
            <!-- 1. Header & Bank Toggle Card -->
            <div class="p-3.5 rounded-2xl bg-[#151928] border border-gray-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="flex items-center space-x-3">
                <div class="w-9 h-9 rounded-xl bg-blue-950/80 border border-blue-800/40 flex items-center justify-center text-blue-300 flex-shrink-0">
                  <BankOutlined class="text-[NaNpx]" />
                </div>
                <div>
                  <div class="text-xs font-bold text-white flex items-center gap-2">
                    <span>设立帝国钱庄分号 · 保险库</span>
                    <span v-if="currentShopLocation.has_bank" class="text-[9px] px-1.5 py-0.2 rounded bg-blue-950 text-blue-300 border border-blue-800/40 font-semibold">已开设</span>
                    <span v-else class="text-[9px] px-1.5 py-0.2 rounded bg-gray-800 text-gray-400 font-semibold">未开设</span>
                  </div>
                  <p class="text-[11px] text-gray-400 mt-0.5">
                    开启后，玩家身处【{{ currentShopLocation.name }}】时可在钱庄保险库存入或取出资金，免遭野外劫掠或遗失。
                  </p>
                </div>
              </div>

              <label class="relative inline-flex items-center cursor-pointer flex-shrink-0">
                <input type="checkbox" v-model="currentShopLocation.has_bank" class="sr-only peer" />
                <div class="w-11 h-6 bg-gray-800 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
              </label>
            </div>

            <!-- 2. Commercial Goods Management Bar -->
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-gray-800">
              <div class="flex items-center space-x-2">
                <div class="w-7 h-7 rounded-lg bg-amber-950/80 border border-amber-800/40 flex items-center justify-center text-amber-300">
                  <ShoppingCartOutlined class="text-[NaNpx]" />
                </div>
                <div>
                  <h4 class="text-xs font-bold text-white">
                    【{{ currentShopLocation.name }}】在售商品清单 ({{ (currentShopLocation.shop_items || []).length }})
                  </h4>
                  <p class="text-[10px] text-gray-400">确定性商店数据 · 玩家探索时可在此直接花费随身金币购买</p>
                </div>
              </div>

              <!-- Action buttons: Presets + Add New Item -->
              <div class="flex items-center space-x-1.5 flex-wrap gap-y-1">
                <div class="flex items-center space-x-1 text-[11px] text-gray-400 mr-1">
                  <span>快速导入模板:</span>
                  <button
                    @click="applyPresetGoods(currentShopLocation.id, 'tavern')"
                    type="button"
                    class="px-2 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 hover:text-white transition-colors"
                    title="导入麦芽酒、烤鹿肉、熊皮斗篷"
                  >
                    + 酒馆饮食
                  </button>
                  <button
                    @click="applyPresetGoods(currentShopLocation.id, 'outpost')"
                    type="button"
                    class="px-2 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 hover:text-white transition-colors"
                    title="导入绷带、短匕、火把"
                  >
                    + 哨所军备
                  </button>
                  <button
                    @click="applyPresetGoods(currentShopLocation.id, 'magic')"
                    type="button"
                    class="px-2 py-1 rounded-lg bg-gray-800 hover:bg-gray-700 text-gray-300 hover:text-white transition-colors"
                    title="导入以太合剂、星辰水晶"
                  >
                    + 高阶魔药
                  </button>
                </div>

                <button
                  @click="addShopItem(currentShopLocation.id)"
                  type="button"
                  class="flex items-center space-x-1 px-3 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold shadow-md transition-all"
                >
                  <PlusOutlined class="text-[NaNpx]" />
                  <span>添加商品</span>
                </button>
              </div>
            </div>

            <!-- 3. Goods Items List -->
            <div v-if="(currentShopLocation.shop_items || []).length > 0" class="space-y-3">
              <div
                v-for="(item, itemIdx) in currentShopLocation.shop_items"
                :key="item.id || itemIdx"
                class="p-3.5 rounded-2xl bg-[#161926] border border-gray-800/90 hover:border-amber-600/40 transition-all space-y-3"
              >
                <!-- Row 1: Name, Price, Type, Merchant, Delete -->
                <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-center">
                  <!-- Name (4 cols) -->
                  <div class="sm:col-span-4">
                    <label class="block text-[10px] font-semibold text-gray-400 mb-0.5">商品名称</label>
                    <input
                      v-model="item.name"
                      type="text"
                      class="w-full bg-gray-900 border border-gray-700 focus:border-amber-500 rounded-lg px-2.5 py-1.5 text-xs font-bold text-white placeholder-gray-500 focus:outline-none"
                      placeholder="商品名称，如：滚烫麦芽酒"
                    />
                  </div>

                  <!-- Price in Gold (2 cols) -->
                  <div class="sm:col-span-2">
                    <label class="block text-[10px] font-semibold text-gray-400 mb-0.5">价格 (金币 G)</label>
                    <div class="relative">
                      <input
                        v-model.number="item.price"
                        type="number"
                        min="0"
                        class="w-full bg-gray-900 border border-gray-700 focus:border-amber-500 rounded-lg px-2.5 py-1.5 text-xs font-mono font-bold text-amber-300 placeholder-gray-500 focus:outline-none pr-6"
                      />
                      <span class="absolute right-2 top-1.5 text-[10px] text-amber-400/80 font-mono">G</span>
                    </div>
                  </div>

                  <!-- Type (2 cols) -->
                  <div class="sm:col-span-2">
                    <label class="block text-[10px] font-semibold text-gray-400 mb-0.5">道具分类</label>
                    <select
                      v-model="item.type"
                      class="w-full bg-gray-900 border border-gray-700 focus:border-amber-500 rounded-lg px-2 py-1.5 text-xs text-gray-200 focus:outline-none"
                    >
                      <option value="consumable">消耗品</option>
                      <option value="weapon">武器装备</option>
                      <option value="armor">防具服饰</option>
                      <option value="misc">杂物工具</option>
                    </select>
                  </div>

                  <!-- Merchant (3 cols) -->
                  <div class="sm:col-span-3">
                    <label class="block text-[10px] font-semibold text-gray-400 mb-0.5">所属商贩 / 货柜</label>
                    <input
                      v-model="item.merchant"
                      type="text"
                      class="w-full bg-gray-900 border border-gray-700 focus:border-amber-500 rounded-lg px-2.5 py-1.5 text-xs text-gray-300 placeholder-gray-500 focus:outline-none"
                      placeholder="如：麦格老板 / 补给箱"
                    />
                  </div>

                  <!-- Delete button (1 col) -->
                  <div class="sm:col-span-1 flex justify-end items-end sm:pt-4">
                    <button
                      @click="removeShopItem(currentShopLocation.id, itemIdx)"
                      type="button"
                      class="p-1.5 rounded-lg text-gray-500 hover:text-rose-400 hover:bg-gray-800 transition-colors"
                      title="删除该商品"
                    >
                      <DeleteOutlined class="text-[NaNpx]" />
                    </button>
                  </div>
                </div>

                <!-- Row 2: Effect and Description -->
                <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 pt-1 border-t border-gray-800/60">
                  <!-- Effect code with quick click chips (5 cols) -->
                  <div class="sm:col-span-5 space-y-1">
                    <div class="flex items-center justify-between">
                      <label class="text-[10px] font-semibold text-emerald-400 flex items-center gap-1">
                        <BulbOutlined class="text-[NaNpx]" />
                        <span>效果指令代码 (Effect)</span>
                      </label>
                    </div>
                    <input
                      v-model="item.effect"
                      type="text"
                      class="w-full bg-gray-900 border border-gray-700 focus:border-emerald-500 rounded-lg px-2.5 py-1.5 text-xs text-emerald-300 font-mono placeholder-gray-600 focus:outline-none"
                      placeholder="如: heal:20 或 buff:防寒护佑"
                    />
                    <div class="flex items-center space-x-1.5 text-[9px] text-gray-400 pt-0.5 flex-wrap gap-y-1">
                      <span>快捷填入:</span>
                      <button
                        @click="item.effect = 'heal:20'"
                        type="button"
                        class="px-1.5 py-0.5 rounded bg-gray-800 hover:bg-emerald-950 text-gray-300 hover:text-emerald-300 border border-gray-700 transition-colors"
                      >
                        + 回血20
                      </button>
                      <button
                        @click="item.effect = 'heal:35'"
                        type="button"
                        class="px-1.5 py-0.5 rounded bg-gray-800 hover:bg-emerald-950 text-gray-300 hover:text-emerald-300 border border-gray-700 transition-colors"
                      >
                        + 回血35
                      </button>
                      <button
                        @click="item.effect = 'buff:防寒护佑'"
                        type="button"
                        class="px-1.5 py-0.5 rounded bg-gray-800 hover:bg-blue-950 text-gray-300 hover:text-blue-300 border border-gray-700 transition-colors"
                      >
                        + 状态护佑
                      </button>
                      <button
                        @click="item.effect = 'equip:attack_3'"
                        type="button"
                        class="px-1.5 py-0.5 rounded bg-gray-800 hover:bg-rose-950 text-gray-300 hover:text-rose-300 border border-gray-700 transition-colors"
                      >
                        + 武器增攻
                      </button>
                    </div>
                  </div>

                  <!-- Description (7 cols) -->
                  <div class="sm:col-span-7 space-y-1">
                    <label class="block text-[10px] font-semibold text-gray-400">商品风味描写与说明 (DM 场景互动参考)</label>
                    <textarea
                      v-model="item.description"
                      rows="2"
                      class="w-full bg-gray-900 border border-gray-700 focus:border-amber-500 rounded-lg p-2 text-xs text-gray-200 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
                      placeholder="描述道具外观、气味、品质或战斗实用价值..."
                    ></textarea>
                  </div>
                </div>
              </div>
            </div>

            <!-- Empty State for this Location -->
            <div v-else class="text-center py-8 space-y-2 bg-[#141724] rounded-2xl border border-dashed border-gray-800">
              <ShopOutlined class="text-[NaNpx] text-gray-600 mx-auto" />
              <p class="text-xs text-gray-400">当前区域【{{ currentShopLocation.name }}】尚未配置商品货架</p>
              <div class="pt-2 flex justify-center space-x-2">
                <button
                  @click="addShopItem(currentShopLocation.id)"
                  type="button"
                  class="px-3.5 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold transition-colors inline-flex items-center gap-1 shadow-sm"
                >
                  <PlusOutlined class="text-[NaNpx]" />
                  <span>添加第一件商品</span>
                </button>
                <button
                  @click="applyPresetGoods(currentShopLocation.id, 'tavern')"
                  type="button"
                  class="px-3.5 py-1.5 rounded-xl bg-gray-800 hover:bg-gray-700 text-gray-200 text-xs font-semibold transition-colors"
                >
                  导入酒馆补给包
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 5: Player State -->
        <div v-show="activeTab === 'player'" class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5">
                玩家角色名
              </label>
              <input
                v-model="form.player.name"
                type="text"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="你的称呼"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5">
                身份 / 职业称号
              </label>
              <input
                v-model="form.player.title"
                type="text"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="初出茅庐的探求者"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5">
                状态简述
              </label>
              <input
                v-model="form.player.status"
                type="text"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-100 placeholder-gray-500 focus:outline-none"
                placeholder="健康 / 饥饿 / 受到以太轻微侵蚀"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5 flex items-center justify-between">
                <span>生命值 (HP)</span>
                <span class="text-[10px] text-emerald-400">初始 / 上限</span>
              </label>
              <div class="flex items-center space-x-2">
                <input
                  v-model.number="form.player.hp"
                  type="number"
                  class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-emerald-400 font-bold focus:outline-none"
                />
                <span class="text-gray-500">/</span>
                <input
                  v-model.number="form.player.max_hp"
                  type="number"
                  class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-gray-400 focus:outline-none"
                />
              </div>
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5 flex items-center justify-between">
                <span>随身金币 (Gold)</span>
                <span class="text-[10px] text-amber-400">现金 (有遗失风险)</span>
              </label>
              <input
                v-model.number="form.player.gold"
                type="number"
                min="0"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-amber-400 font-bold focus:outline-none"
                placeholder="随身携带现金"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-300 mb-1.5 flex items-center justify-between">
                <span>钱庄储蓄 (Bank Gold)</span>
                <span class="text-[10px] text-blue-400">安全金库 (契约保护)</span>
              </label>
              <input
                v-model.number="form.player.bank_gold"
                type="number"
                min="0"
                class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl px-3.5 py-2 text-sm text-blue-400 font-bold focus:outline-none"
                placeholder="钱庄保险库储蓄"
              />
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              初始行囊道具 (以逗号分隔，DM 在探索时会参考玩家现有道具)
            </label>
            <textarea
              v-model="playerInventoryInput"
              rows="3"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
              placeholder="精钢短剑, 冒险者火把, 行军干粮 x3, 治愈药膏"
            ></textarea>
          </div>

          <div>
            <label class="block text-xs font-semibold text-gray-300 mb-1.5">
              初始任务与目标 (以逗号分隔)
            </label>
            <textarea
              v-model="playerQuestsInput"
              rows="2"
              class="w-full bg-gray-900/90 border border-gray-800 focus:border-teal-500 rounded-xl p-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none resize-none leading-relaxed"
              placeholder="向麦格老板打听地下矿道的入口, 寻找避难所的秘密"
            ></textarea>
          </div>
        </div>
      </div>

      <!-- Modal Footer -->
      <div class="px-6 py-4 border-t border-gray-800 flex items-center justify-between bg-[#151928]">
        <span class="text-xs text-gray-500">
          修改将保存至本地数据库，并在进入大世界探索时由世界意志 (DM) 实时运用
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
            <SaveOutlined class="text-[NaNpx]" />
            <span>保存大世界与角色设定</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>