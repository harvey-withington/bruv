// Where an alarm rings. `meta.alarm_channels` is a comma list; "in-app"
// is always in it, and the others are the user's choice.

/** The channel every alarm has: it cannot be turned off. */
export const ALWAYS_CHANNEL = 'in-app'

/** The channels a user can turn on and off. */
export const OPTIONAL_CHANNELS = ['system', 'email'] as const
export type OptionalChannel = (typeof OPTIONAL_CHANNELS)[number]

/** Reads a comma list of channels: in-app first, then the rest once each, in the order written. */
export function alarmChannels(list: string): string[] {
  const named = list.split(',').map((channel) => channel.trim()).filter((channel) => channel !== '' && channel !== ALWAYS_CHANNEL)
  return [ALWAYS_CHANNEL, ...new Set(named)]
}

/** The comma list with one channel turned on or off. */
export function withChannel(list: string, channel: OptionalChannel, on: boolean): string {
  const others = alarmChannels(list).filter((name) => name !== channel)
  return (on ? [...others, channel] : others).join(',')
}

const WHEN = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' })

/** When an alarm is set for, in the reader's own format; '' for a time that cannot be read. */
export function alarmWhen(iso: string): string {
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '' : WHEN.format(date)
}
