// Quantitative psychological status helpers (affection / fear / obedience /
// trust) shared by the world HUD, the mobile drawer and the dossier modal.

export interface MetricInfo {
  label: string
  color: string
  barColor: string
  badgeBg?: string
}

export function getAffectionInfo(val?: number): MetricInfo {
  const v = Math.min(100, Math.max(0, val ?? 35))
  if (v >= 80) return { label: '倾心誓约', color: 'text-rose-400', barColor: 'bg-rose-500', badgeBg: 'bg-rose-950/80 border-rose-700/60 text-rose-300' }
  if (v >= 60) return { label: '信赖亲密', color: 'text-pink-400', barColor: 'bg-pink-500', badgeBg: 'bg-pink-950/60 border-pink-700/40 text-pink-300' }
  if (v >= 40) return { label: '友善相知', color: 'text-amber-300', barColor: 'bg-amber-400', badgeBg: 'bg-amber-950/60 border-amber-700/40 text-amber-300' }
  if (v >= 20) return { label: '客套疏离', color: 'text-gray-400', barColor: 'bg-gray-500', badgeBg: 'bg-gray-900 border-gray-700/50 text-gray-400' }
  return { label: '戒备敌意', color: 'text-red-400', barColor: 'bg-red-500', badgeBg: 'bg-red-950/80 border-red-700/60 text-red-300' }
}

export function getFearInfo(val?: number): MetricInfo {
  const v = Math.min(100, Math.max(0, val ?? 5))
  if (v >= 70) return { label: '恐慌崩溃', color: 'text-purple-300', barColor: 'bg-purple-600', badgeBg: 'bg-purple-950/90 border-purple-700 text-purple-200' }
  if (v >= 40) return { label: '畏惧忌惮', color: 'text-violet-400', barColor: 'bg-violet-500', badgeBg: 'bg-violet-950/60 border-violet-700/40 text-violet-300' }
  if (v >= 20) return { label: '心存防备', color: 'text-indigo-400', barColor: 'bg-indigo-500', badgeBg: 'bg-indigo-950/60 border-indigo-700/40 text-indigo-300' }
  return { label: '从容镇定', color: 'text-emerald-400', barColor: 'bg-emerald-500', badgeBg: 'bg-emerald-950/60 border-emerald-700/40 text-emerald-300' }
}

export function getObedienceInfo(val?: number): MetricInfo {
  const v = Math.min(100, Math.max(0, val ?? 15))
  if (v >= 70) return { label: '唯命是从', color: 'text-yellow-400', barColor: 'bg-yellow-400', badgeBg: 'bg-yellow-950/80 border-yellow-700/60 text-yellow-300' }
  if (v >= 40) return { label: '顺从听令', color: 'text-amber-400', barColor: 'bg-amber-500', badgeBg: 'bg-amber-950/60 border-amber-700/40 text-amber-300' }
  if (v >= 20) return { label: '独立自主', color: 'text-sky-400', barColor: 'bg-sky-500', badgeBg: 'bg-sky-950/60 border-sky-700/40 text-sky-300' }
  return { label: '桀骜不驯', color: 'text-rose-400', barColor: 'bg-rose-500', badgeBg: 'bg-rose-950/60 border-rose-700/40 text-rose-300' }
}

export function getTrustInfo(val?: number): MetricInfo {
  const v = Math.min(100, Math.max(0, val ?? 30))
  if (v >= 75) return { label: '推心置腹', color: 'text-teal-300', barColor: 'bg-teal-400' }
  if (v >= 50) return { label: '深切认可', color: 'text-emerald-400', barColor: 'bg-emerald-500' }
  if (v >= 25) return { label: '试探观察', color: 'text-blue-400', barColor: 'bg-blue-500' }
  return { label: '深怀猜忌', color: 'text-zinc-400', barColor: 'bg-zinc-500' }
}
