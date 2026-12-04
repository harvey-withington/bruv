// The icon picker's shelves: every icon in lib/icons.ts, once, under a
// heading. A category's name is the string `icon.category.<id>`.

export interface IconCategory {
  id: string
  icons: readonly string[]
}

export const ICON_CATEGORIES: readonly IconCategory[] = [
  { id: 'general', icons: ['folder', 'folder-open', 'star', 'heart', 'zap', 'rocket', 'globe', 'home', 'flag', 'bookmark', 'tag', 'tags', 'lightbulb', 'puzzle', 'circle-dot', 'crown', 'trophy', 'diamond', 'gem', 'sparkles'] },
  { id: 'people', icons: ['user', 'users', 'hand-metal', 'thumbs-up', 'thumbs-down', 'smile', 'frown', 'meh', 'angry', 'laugh'] },
  { id: 'communication', icons: ['bell', 'mail', 'message-square', 'message-circle', 'megaphone', 'phone', 'smartphone', 'send', 'inbox'] },
  { id: 'media', icons: ['image', 'video', 'music', 'music-2', 'camera', 'mic', 'tv', 'tv-2', 'radio', 'podcast', 'headphones', 'gamepad2', 'film', 'clapperboard', 'popcorn', 'drama', 'newspaper', 'disc', 'monitor-play', 'play-circle', 'pause-circle', 'stop-circle', 'volume-2', 'volume-x'] },
  { id: 'files', icons: ['file-text', 'file', 'book', 'book-open', 'library', 'pen', 'pen-tool', 'brush', 'scissors', 'palette', 'edit', 'copy', 'save', 'archive', 'box', 'package', 'boxes'] },
  { id: 'dev', icons: ['code', 'terminal', 'database', 'server', 'cloud', 'hash', 'at-sign', 'binary', 'github', 'gitlab', 'layers'] },
  { id: 'business', icons: ['briefcase', 'building', 'shopping-cart', 'dollar-sign', 'credit-card', 'bar-chart', 'pie-chart', 'award', 'target', 'crosshair', 'circle-dollar-sign', 'wallet', 'piggy-bank', 'banknote', 'receipt', 'calculator', 'medal'] },
  { id: 'time', icons: ['calendar', 'calendar-days', 'calendar-clock', 'calendar-check', 'clock', 'timer', 'alarm-clock', 'hourglass', 'history'] },
  { id: 'nature', icons: ['sun', 'moon', 'flame', 'leaf', 'tree-pine', 'tree-deciduous', 'mountain', 'cloud-rain', 'cloud-snow', 'cloud-lightning', 'snowflake', 'wind', 'rainbow', 'sunrise', 'sunset'] },
  { id: 'animals', icons: ['dog', 'cat', 'bird', 'fish', 'rabbit', 'squirrel', 'bug', 'turtle'] },
  { id: 'food', icons: ['coffee', 'pizza', 'utensils', 'wine', 'apple', 'cookie', 'ice-cream', 'soup', 'beer'] },
  { id: 'transport', icons: ['plane', 'car', 'bus', 'train', 'bike', 'ship', 'truck', 'fuel'] },
  { id: 'science', icons: ['microscope', 'atom', 'flask-conical', 'beaker', 'dna', 'brain', 'brain-circuit', 'graduation-cap', 'school'] },
  { id: 'health', icons: ['activity', 'heart-pulse', 'stethoscope', 'pill', 'syringe', 'bandage', 'dumbbell'] },
  { id: 'tools', icons: ['wrench', 'hammer', 'drill', 'pickaxe', 'ruler', 'hardhat', 'plug'] },
  { id: 'navigation', icons: ['map', 'map-pin', 'compass', 'navigation', 'arrow-right', 'arrow-up', 'link', 'external-link'] },
  { id: 'security', icons: ['lock', 'unlock', 'key', 'shield', 'shield-check', 'shield-alert', 'eye'] },
  { id: 'devices', icons: ['monitor', 'laptop', 'settings'] },
  { id: 'status', icons: ['alert-circle', 'check-circle', 'alert-triangle', 'info', 'help-circle', 'badge-check', 'badge-alert'] },
  { id: 'lists', icons: ['list-checks', 'list-todo', 'list-filter', 'filter'] },
  { id: 'search', icons: ['search', 'zoom-in', 'zoom-out'] },
  { id: 'social', icons: ['twitter', 'youtube', 'twitch', 'linkedin', 'facebook', 'instagram', 'slack'] },
  { id: 'shapes', icons: ['circle', 'triangle', 'octagon', 'hexagon', 'pentagon'] },
  { id: 'editing', icons: ['refresh-cw', 'check', 'plus', 'minus'] },
  { id: 'fun', icons: ['gift', 'party-popper', 'percent'] },
]

/**
 * The categories narrowed to what was typed: an icon stays when its name
 * holds the text, and a whole category stays when its heading does.
 * `label` gives a category's heading in the user's language. A category
 * left with no icons is dropped.
 */
export function searchIcons(categories: readonly IconCategory[], query: string, label: (id: string) => string): IconCategory[] {
  const wanted = query.trim().toLowerCase()
  if (!wanted) return [...categories]
  return categories
    .map((category) => (label(category.id).toLowerCase().includes(wanted) ? category : { id: category.id, icons: category.icons.filter((icon) => icon.includes(wanted)) }))
    .filter((category) => category.icons.length > 0)
}
