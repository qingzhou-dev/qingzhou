// One-shot: swap lucide-vue-next for @ant-design/icons-vue across web/src.
import { readFileSync, writeFileSync, readdirSync } from 'node:fs'

const MAP = {
  Activity: 'DashboardOutlined', AlertCircle: 'AlertOutlined', AlertTriangle: 'WarningOutlined', ArrowLeft: 'LeftOutlined',
  ArrowRight: 'RightOutlined', ArrowRightLeft: 'SwapOutlined', Backpack: 'InboxOutlined',
  BookOpen: 'ReadOutlined', Bot: 'ApiOutlined', Check: 'CheckOutlined',
  ChevronDown: 'DownOutlined', ChevronLeft: 'LeftOutlined', ChevronRight: 'RightOutlined',
  Clapperboard: 'VideoCameraOutlined', Clock: 'ClockCircleOutlined', Coins: 'DollarOutlined',
  Compass: 'CompassOutlined', Cpu: 'ApiOutlined', Download: 'DownloadOutlined',
  Edit2: 'EditOutlined', Eye: 'EyeOutlined', Flame: 'FireOutlined',
  FlaskConical: 'ExperimentOutlined', Footprints: 'EnvironmentOutlined', Globe: 'GlobalOutlined',
  Heart: 'HeartOutlined', HeartHandshake: 'TeamOutlined', HelpCircle: 'QuestionCircleOutlined',
  History: 'ClockCircleOutlined', Key: 'KeyOutlined', KeyRound: 'KeyOutlined', Landmark: 'BankOutlined',
  Link2: 'LinkOutlined', Lock: 'LockOutlined', MapPin: 'EnvironmentOutlined',
  MessageCircle: 'MessageOutlined', MessageSquare: 'MessageOutlined',
  MoreVertical: 'EllipsisOutlined', Package: 'InboxOutlined',
  PanelLeftClose: 'MenuFoldOutlined', PanelLeftOpen: 'MenuUnfoldOutlined',
  Pencil: 'EditOutlined', Play: 'PlayCircleOutlined', Plus: 'PlusOutlined',
  RefreshCw: 'ReloadOutlined', RotateCcw: 'ReloadOutlined', Save: 'SaveOutlined',
  Scroll: 'ProfileOutlined', Send: 'SendOutlined', Settings: 'SettingOutlined',
  SettingsIcon: 'SettingOutlined',
  Shield: 'SafetyOutlined', ShieldCheck: 'SafetyCertificateOutlined', ShoppingCart: 'ShoppingCartOutlined', Sliders: 'SlidersOutlined',
  Smile: 'SmileOutlined', Sparkles: 'BulbOutlined', Square: 'PoweroffOutlined',
  Store: 'ShopOutlined', Sword: 'ThunderboltOutlined', Tag: 'TagOutlined',
  Trash2: 'DeleteOutlined', Upload: 'UploadOutlined', User: 'UserOutlined',
  UserCheck: 'CheckCircleOutlined', Users: 'TeamOutlined', X: 'CloseOutlined',
}

const px = (v) => `${Math.round(parseFloat(v) * 16)}px`

const files = readdirSync('src/components').filter((f) => f.endsWith('.vue')).map((f) => `src/components/${f}`)
files.push('src/App.vue')

for (const rel of files) {
  let src = readFileSync(rel, 'utf8')
  const importRe = /^import \{([^}]*)\} from 'lucide-vue-next'/m
  const m = src.match(importRe)
  if (!m) continue
  const block = m[1]
  const names = [...block.replace(/([A-Z][A-Za-z0-9]*) as ([A-Z][A-Za-z0-9]*)/g, '$2').matchAll(/\b([A-Z][A-Za-z0-9]*)\b/g)].map((x) => x[1])
  // auto-map aliases (X as Y) to the same ant icon as X
  for (const a of block.matchAll(/([A-Z][A-Za-z0-9]*) as ([A-Z][A-Za-z0-9]*)/g)) {
    if (MAP[a[1]]) MAP[a[2]] = MAP[a[1]]
  }
  const antNames = [...new Set(names.map((n) => MAP[n]))]
  const missing = names.filter((n) => !MAP[n])
  if (missing.length) throw new Error(`${rel}: unmapped lucide icons: ${missing.join(', ')}`)
  const antSet = new Set(antNames)

  // 1) swap the import block
  src = src.replace(importRe, `import { ${antNames.join(', ')} } from '@ant-design/icons-vue'`)

  // 2) swap component usages + fix size classes INSIDE icon tags only
  //    (ant icons size via font-size: 1em, so w-N h-N -> text-[Npx])
  src = src.replace(/<[A-Za-z][^<>]*>/g, (tag) => {
    const isIconTag = names.includes(tag.match(/^<([A-Z][A-Za-z0-9]*)/)?.[1])
    const isDynamic = /^<component\b/.test(tag) && names.some((n) => tag.includes(n))
    if (!isIconTag && !isDynamic) return tag
    let out = tag
    for (const n of names) out = out.replace(new RegExp(`\\b${n}\\b`, 'g'), MAP[n])
    out = out.replace(/(w-\d+(?:\.\d+)?) (h-\d+(?:\.\d+)?)/g, (_a, w, h) => `text-[${px(w)}]`)
    const leftover = out.match(/(?:^|\s)[wh]-\d+(?:\.\d+)?/g)
    if (leftover) console.warn(`  ${rel}: leftover size class in icon tag: ${leftover.join(',')}`)
    return out
  })

  writeFileSync(rel, src)
  console.log(`${rel}: ${names.length} lucide → ${antNames.length} ant`)
}
