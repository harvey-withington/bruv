// The colours a card type or a project's tag can be: a fixed dozen each,
// so they stay easy to tell apart. Data a user picks from, not theme colours (rules.test.ts
// lets hex literals live here for that reason).

export const TYPE_COLORS = ['#6366f1', '#22c55e', '#f59e0b', '#ec4899', '#06b6d4', '#ef4444', '#8b5cf6', '#f97316', '#10b981', '#3b82f6', '#e11d48', '#84cc16'] as const

/** The colour a new card type starts with. */
export const DEFAULT_TYPE_COLOR = TYPE_COLORS[0]

/** The colours a project's tag can be. */
export const TAG_COLORS = ['#61bd4f', '#f2d600', '#ff9f1a', '#eb5a46', '#c377e0', '#0079bf', '#00c2e0', '#51e898', '#ff78cb', '#344563', '#b3bac5', '#096dd9'] as const
