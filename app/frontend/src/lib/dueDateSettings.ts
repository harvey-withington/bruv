// The due-date reminder settings as the server keeps them: when to notify
// is a list of thresholds, and how is a comma-separated list of channels
// that always starts with the app itself.

/** When a reminder can be sent, in the order they are offered. */
export const THRESHOLDS = ['24h', '1h', '0', 'overdue'] as const
export type Threshold = (typeof THRESHOLDS)[number]

export const IN_APP = 'in-app'
/** How a reminder can be sent besides in the app, in the order they are offered. */
export const CHANNELS = ['system', 'email', 'webhook'] as const
export type Channel = (typeof CHANNELS)[number]

/** Lists `known` entries first, in their own order, then whatever else was there. */
function ordered(entries: readonly string[], known: readonly string[]): string[] {
  const unique = [...new Set(entries)]
  return [...known.filter((entry) => unique.includes(entry)), ...unique.filter((entry) => !known.includes(entry))]
}

/** The thresholds with one switched on or off. */
export function withThreshold(thresholds: readonly string[], threshold: Threshold, on: boolean): string[] {
  const rest = thresholds.filter((entry) => entry !== threshold)
  return ordered(on ? [...rest, threshold] : rest, THRESHOLDS)
}

/** The channels a stored setting names, the app itself left out. */
export function parseChannels(stored: string): string[] {
  return stored
    .split(',')
    .map((entry) => entry.trim())
    .filter((entry) => entry !== '' && entry !== IN_APP)
}

/** The stored setting with one channel switched on or off. */
export function withChannel(stored: string, channel: Channel, on: boolean): string {
  const rest = parseChannels(stored).filter((entry) => entry !== channel)
  return [IN_APP, ...ordered(on ? [...rest, channel] : rest, CHANNELS)].join(',')
}
