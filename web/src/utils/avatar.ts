// Deterministic ink-jade avatar placeholder for characters without a custom image.
// Replaces the old stock-photo default (every character looked like the same mask).
const TINTS = [
  'rgba(45,212,191,0.10)', 'rgba(244,114,182,0.10)', 'rgba(251,191,36,0.10)',
  'rgba(96,165,250,0.10)', 'rgba(167,139,250,0.10)', 'rgba(52,211,153,0.10)',
  'rgba(251,146,60,0.10)', 'rgba(148,163,184,0.10)',
]

function esc (s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
}

export function avatarFor (avatar?: string, name = '角色'): string {
  if (avatar && /^https?:|^data:image|^blob:/i.test(avatar)) return avatar
  const ch = (name.trim()[0] || '舟').replace(/[^\p{L}\p{N}]/u, '')
  const glyph = esc(ch || '舟')
  const tint = TINTS[[...name].reduce((a, c) => a + c.charCodeAt(0), 0) % TINTS.length]
  return `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120" viewBox="0 0 120 120"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#0d1a22"/><stop offset="1" stop-color="#0b1219"/></linearGradient></defs><rect width="120" height="120" rx="26" fill="url(#g)"/><rect x="1.5" y="1.5" width="117" height="117" rx="24.5" fill="none" stroke="#2dd4bf" stroke-opacity="0.45" stroke-width="1.5"/><circle cx="60" cy="60" r="34" fill="${tint}"/><circle cx="60" cy="60" r="34" fill="none" stroke="#2dd4bf" stroke-opacity="0.35" stroke-width="1"/><text x="60" y="60" text-anchor="middle" dominant-baseline="central" font-family="Songti SC, SimSun, serif" font-size="46" fill="#e8f7f4">${glyph}</text></svg>`)}`
}
