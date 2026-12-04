// How long ago something happened, in a few characters: "just now",
// "5m ago", "2h ago", "3d ago", and the date once it is over a week.
import { t } from './i18n'

const MINUTE = 60_000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR
const DATE = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' })

export function relativeTime(timestamp: string, now: number = Date.now()): string {
  const then = Date.parse(timestamp)
  if (Number.isNaN(then)) return ''
  const elapsed = Math.max(0, now - then)
  if (elapsed < MINUTE) return t('time.just_now')
  if (elapsed < HOUR) return t('time.minutes_ago', { count: Math.floor(elapsed / MINUTE) })
  if (elapsed < DAY) return t('time.hours_ago', { count: Math.floor(elapsed / HOUR) })
  if (elapsed < 7 * DAY) return t('time.days_ago', { count: Math.floor(elapsed / DAY) })
  return DATE.format(then)
}

/** The whole date and time, for a tooltip. */
export function fullTime(timestamp: string): string {
  const then = Date.parse(timestamp)
  return Number.isNaN(then) ? '' : new Date(then).toLocaleString()
}
