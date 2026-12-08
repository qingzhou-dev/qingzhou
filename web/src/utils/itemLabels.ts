// Item type display helpers shared by the backpack and shop modals.

export function getItemTypeLabel(type: string): string {
  switch (type) {
    case 'consumable': return '消耗品'
    case 'weapon': return '武器'
    case 'armor': return '防具'
    default: return '杂物'
  }
}

export function getItemTypeBadgeClass(type: string): string {
  switch (type) {
    case 'consumable': return 'bg-emerald-950/80 text-emerald-300 border-emerald-800/40'
    case 'weapon': return 'bg-rose-950/80 text-rose-300 border-rose-800/40'
    case 'armor': return 'bg-blue-950/80 text-blue-300 border-blue-800/40'
    default: return 'bg-gray-800 text-gray-300 border-gray-700/50'
  }
}
