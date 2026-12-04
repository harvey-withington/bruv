// The colours the colour picker offers. These are data a user picks from
// and stores on an entity (an icon's colour), not theme colours, which is
// why they may be written down outside app.css (rules.test.ts names this
// file).

export interface PaletteRow {
  /** The hue family, darkest shade first. */
  id: string
  shades: readonly string[]
}

export const PALETTE: readonly PaletteRow[] = [
  { id: 'grey', shades: ['#000000', '#1f2937', '#374151', '#6b7280', '#9ca3af', '#d1d5db', '#f3f4f6', '#ffffff'] },
  { id: 'red', shades: ['#7f1d1d', '#b91c1c', '#dc2626', '#ef4444', '#f87171', '#fca5a5', '#fecaca', '#fee2e2'] },
  { id: 'orange', shades: ['#7c2d12', '#c2410c', '#ea580c', '#f97316', '#fb923c', '#fdba74', '#fed7aa', '#ffedd5'] },
  { id: 'amber', shades: ['#78350f', '#b45309', '#d97706', '#f59e0b', '#fbbf24', '#fcd34d', '#fde68a', '#fef3c7'] },
  { id: 'lime', shades: ['#365314', '#4d7c0f', '#65a30d', '#84cc16', '#a3e635', '#bef264', '#d9f99d', '#ecfccb'] },
  { id: 'green', shades: ['#14532d', '#15803d', '#16a34a', '#22c55e', '#4ade80', '#86efac', '#bbf7d0', '#dcfce7'] },
  { id: 'teal', shades: ['#134e4a', '#0f766e', '#0d9488', '#14b8a6', '#2dd4bf', '#5eead4', '#99f6e4', '#ccfbf1'] },
  { id: 'cyan', shades: ['#164e63', '#0e7490', '#0891b2', '#06b6d4', '#22d3ee', '#67e8f9', '#a5f3fc', '#cffafe'] },
  { id: 'blue', shades: ['#1e3a8a', '#1d4ed8', '#2563eb', '#3b82f6', '#60a5fa', '#93c5fd', '#bfdbfe', '#dbeafe'] },
  { id: 'indigo', shades: ['#312e81', '#4338ca', '#4f46e5', '#6366f1', '#818cf8', '#a5b4fc', '#c7d2fe', '#e0e7ff'] },
  { id: 'purple', shades: ['#581c87', '#7e22ce', '#9333ea', '#a855f7', '#c084fc', '#d8b4fe', '#e9d5ff', '#f3e8ff'] },
  { id: 'pink', shades: ['#831843', '#be185d', '#db2777', '#ec4899', '#f472b6', '#f9a8d4', '#fbcfe8', '#fce7f3'] },
]

/** Where the colour picker starts for something that has no colour yet. */
export const DEFAULT_PICK = '#3b82f6'
