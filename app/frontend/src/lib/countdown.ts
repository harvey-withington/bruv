// Times as the devices and pairing screens show them.

const WHEN = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' })

/** Milliseconds left, as minutes and seconds: 4:05. Part of a second counts as one. */
export function remaining(ms: number): string {
  const seconds = Math.max(0, Math.ceil(ms / 1000))
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

/** A moment in the reader's own format; '' for one that was never set or cannot be read. */
export function formatWhen(iso: string): string {
  const date = new Date(iso)
  // Go's zero time (year 1) is how the server says "never".
  return Number.isNaN(date.getTime()) || date.getFullYear() < 1970 ? '' : WHEN.format(date)
}
