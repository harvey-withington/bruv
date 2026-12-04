<script lang="ts">
  import { Bell, BellOff, BellRing, RotateCcw } from 'lucide-svelte'
  import { alarmChannels, alarmWhen, OPTIONAL_CHANNELS, withChannel, type OptionalChannel } from '../../lib/blocks/alarm'
  import { metaFlag, metaText } from '../../lib/blocks/values'
  import { isoToLocalInput, localInputToIso } from '../../lib/dateTimeInput'
  import { t } from '../../lib/i18n'
  import type { BlockEditorProps } from './types'

  // A time to be reminded at, and where the reminder goes. It is all kept
  // in the block's settings: `alarm_time` (UTC), `alarm_channels` (a comma
  // list that always has in-app) and `alarm_fired`, which the backend sets
  // once it has rung.
  let { block, onchange }: BlockEditorProps = $props()

  const time = $derived(metaText(block.meta, 'alarm_time'))
  const fired = $derived(metaFlag(block.meta, 'alarm_fired'))
  const channelList = $derived(metaText(block.meta, 'alarm_channels'))
  const channels = $derived(alarmChannels(channelList))

  /** Sets the time. An emptied field changes nothing: clearing is its own button. */
  function set(entered: string): void {
    const iso = localInputToIso(entered)
    if (iso) onchange({ value: entered, meta: { alarm_time: iso, alarm_fired: undefined, alarm_channels: channels.join(',') } })
  }

  const clear = () => onchange({ value: null, meta: { alarm_time: undefined, alarm_fired: undefined } })
  const reset = () => onchange({ meta: { alarm_fired: undefined } })
  const ring = (channel: OptionalChannel, on: boolean) => onchange({ meta: { alarm_channels: withChannel(channelList, channel, on) } })
</script>

<div class="alarm">
  <p class="status" role="status">
    {#if fired}
      <BellRing size={16} />
      <span class="fired">{t('block.alarm.fired')}</span>
      <button class="btn" title={t('block.alarm.reset_hint')} onclick={reset}><RotateCcw size={14} />{t('block.alarm.reset')}</button>
    {:else if time}
      <Bell size={16} />
      <span>{alarmWhen(time) || time}</span>
      <button class="icon-btn small" title={t('block.alarm.clear')} aria-label={t('block.alarm.clear')} onclick={clear}><BellOff size={14} /></button>
    {:else}
      <BellOff size={16} />
      <span class="unset">{t('block.alarm.none')}</span>
    {/if}
  </p>
  <input class="field" type="datetime-local" aria-label={t('block.alarm.time')} value={isoToLocalInput(time)} onchange={(event) => set(event.currentTarget.value)} />
  <div class="channels" role="group" aria-label={t('block.alarm.channels')}>
    {#each OPTIONAL_CHANNELS as channel (channel)}
      <label>
        <input type="checkbox" checked={channels.includes(channel)} onchange={(event) => ring(channel, event.currentTarget.checked)} />
        {t(`block.alarm.channel.${channel}`)}
      </label>
    {/each}
  </div>
</div>

<style>
  .alarm {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .status {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    margin: 0;
  }
  .fired {
    color: var(--warning);
    font-weight: 600;
  }
  .unset {
    color: var(--text-faint);
  }
  .field {
    width: auto;
  }
  .channels {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
  }
  label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    cursor: pointer;
  }
  label input {
    margin: 0;
    accent-color: var(--accent);
  }
</style>
