// Pure narrative formatting helpers for the open-world novel/script renderer.
// Extracted from WorldAdventure.vue so the parsing rules live in one testable place.

export function escapeHtml(text: string): string {
  if (!text) return ''
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;')
}

// Render one narrative paragraph (prose or a dialogue line) as HTML.
export function formatNovelParagraph(text: string, playerName: string): string {
  let clean = text.replace(/^\*+|\*+$/g, '').trim()
  if (!clean) return ''

  // 1. Robust dialogue extraction: handles **贾探春**：, 贾探春**：, 贾探春*：, 贾探春：, etc.
  const m = clean.match(/^[*#\s]*([^：:\s*「“『"（(]{1,10})[*#\s]*[：:]\s*(.*)$/)
  if (m) {
    const rawSpeaker = m[1].replace(/^\*+|\*+$/g, '').trim()
    let rest = m[2].replace(/^\*+\s+(?=\*)/, '').trim()

    let stage = ''
    const stageMatch = rest.match(/^(?:[\*（(]([^*）)]+)[\*）)]|\*([^*]+)\*)\s*(.*)$/)
    if (stageMatch) {
      stage = (stageMatch[1] || stageMatch[2]).trim()
      rest = stageMatch[3].trim()
    } else {
      // Check for orphan closing asterisk before quotes (e.g. 贾探春*：神态动作* “台词”)
      const orphanStage = rest.match(/^([^*「“『"（()]+)\*\s*([「“『"][\s\S]*)$/)
      if (orphanStage) {
        stage = orphanStage[1].trim()
        rest = orphanStage[2].trim()
      }
    }

    if (rest || stage) {
      const isPlayer = rawSpeaker === '你' || rawSpeaker === playerName
      const speakerClass = isPlayer ? 'text-amber-300 font-bold' : 'text-purple-300 font-bold'
      const badgeText = escapeHtml(rawSpeaker)

      let html = `<div class="my-2.5 text-[15px] md:text-base leading-[1.85] select-text">`
      html += `<span class="${speakerClass}">${badgeText}${rest ? '：' : ''}</span>`
      if (stage) {
        html += `<span class="text-gray-400 text-xs sm:text-sm italic ${rest ? 'mr-1.5' : 'ml-1.5'}">(${escapeHtml(stage)})</span>`
      }
      if (rest) {
        let formattedSpeech = escapeHtml(rest)
        formattedSpeech = formattedSpeech.replace(
          /([「“『][^」”』]+[」”』]|"[^"]+"|'[^']+')/g,
          '<span class="text-amber-100 font-medium">$1</span>'
        )
        html += `<span class="text-gray-100 font-normal tracking-wide">${formattedSpeech}</span>`
      }
      html += `</div>`
      return html
    }
  }

  // 2. Normal prose paragraph (clean up rogue asterisks around colons)
  clean = clean.replace(/\*{1,3}([：:])\*{0,3}/g, '$1')
  let formatted = escapeHtml(clean)
  formatted = formatted.replace(
    /\*\*([^*]+)\*\*/g,
    '<strong class="text-purple-200 font-semibold">$1</strong>'
  )
  formatted = formatted.replace(
    /\*([^*]+)\*/g,
    '<span class="text-gray-400 text-xs sm:text-sm italic">($1)</span>'
  )
  formatted = formatted.replace(
    /([「“『][^」”』]+[」”』]|"[^"]+"|'[^']+')/g,
    '<span class="text-amber-100 font-medium">$1</span>'
  )

  return `<p class="my-2.5 text-[15px] md:text-base text-gray-200 leading-[1.85] tracking-wide select-text font-normal">${formatted}</p>`
}

// Convert narrative into clean, immersive novel / script reading text
export function formatNarrative(text: string, playerName: string): string {
  if (!text) return ''

  // 1. Strip system/choices/state tags
  let cleanText = text
    .replace(/<choices>[\s\S]*?<\/choices>/g, '')
    .replace(/<state_update>[\s\S]*?<\/state_update>/g, '')

  // 2. Strip artificial meta-headers e.g. 【分镜 · 蕉阴暗处·导演旁观】, 【幕后暗涌】, 【隔帘私语】
  cleanText = cleanText.replace(/【(?:分镜|镜头|导演|幕后|隔帘|离场|场外|配角|不在场|暗中|调度)[^】\n]*】/g, '')

  // 3. Split by newlines into paragraphs
  const rawSections = cleanText
    .split(/\n{2,}/)
    .map((s) => s.trim())
    .filter(Boolean)

  const renderedBlocks: string[] = []

  for (let i = 0; i < rawSections.length; i++) {
    const sec = rawSections[i]
    const nextSec = i + 1 < rawSections.length ? rawSections[i + 1] : null

    // Filter choices or metadata
    if (
      sec.startsWith('**当前可行动选项') ||
      sec.startsWith('当前可行动选项') ||
      sec.startsWith('**行动选项') ||
      sec.startsWith('---') ||
      sec === '***'
    ) {
      continue
    }

    // Clean location / scene indicator (format like screenplay scene heading)
    if (sec.startsWith('【地点') || sec.startsWith('【场景') || sec.startsWith('【时间')) {
      const sceneTitle = sec.replace(/[【】]/g, '').trim()
      renderedBlocks.push(
        `<div class="text-xs text-purple-300/80 font-mono my-3 tracking-wider flex items-center gap-1.5"><span class="w-1.5 h-1.5 rounded-full bg-purple-400"></span><span>${escapeHtml(sceneTitle)}</span></div>`
      )
      continue
    }

    // Lead-in followed by quote in next paragraph (e.g. 林黛玉轻叹道： \n\n “宝玉...”)
    const cleanSec = sec.replace(/^\*+|\*+$/g, '').trim()
    const isLeadIn =
      /(?:说道|道|笑问|喝道|冷笑|颤声|急道|轻叹|柔声|正色|怒道|忙道|接口|笑道|问|：|:)[：:，,]?\s*\*?$/.test(
        cleanSec
      )
    const nextIsQuote = nextSec && /^[「“『"]/.test(nextSec.trim())

    if (isLeadIn && nextIsQuote) {
      renderedBlocks.push(formatNovelParagraph(`${cleanSec} ${nextSec.trim()}`, playerName))
      i++
      continue
    }

    // Standard novel paragraph
    renderedBlocks.push(formatNovelParagraph(sec, playerName))
  }

  return renderedBlocks.join('')
}

// Find the player's latest action message preceding index `idx` (used to label
// DM messages with the action they resolve).
export function getUserActionForDM(
  messages: { role: string; content: string }[],
  idx: number
): string | null {
  for (let i = idx - 1; i >= 0; i--) {
    if (messages[i].role === 'user') {
      return messages[i].content
    }
  }
  return null
}
