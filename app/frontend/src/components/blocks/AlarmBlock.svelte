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
      <button class="reset" title={t('block.alarm.reset')} aria-label={t('block.alarm.reset')} onclick={reset}><RotateCcw size={12} /></button>
    {:else if time}
      <Bell size={16} />
      <span class="set">{alarmWhen(time) || time}</span>
      <button class="clear" aria-label={t('block.alarm.clear')} onclick={clear}><BellOff size={12} /></button>
    {:else}
      <BellOff size={16} />
      <span class="unset">{t('block.alarm.none')}</span>
    {/if}
  </p>
  <input class="when" type="datetime-local" aria-label={t('block.alarm.time')} value={isoToLocalInput(time)} onchange={(event) => set(event.currentTarget.value)} />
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
  /* 1.0's alarm block. */
  .alarm {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  .status {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: 0.9em;
  }
  .set {
    color: var(--accent);
  }
  .fired {
    color: var(--danger);
  }
  .unset {
    color: var(--text-muted);
    font-style: italic;
  }
  .clear,
  .reset {
    display: flex;
    padding: 2px;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .clear:hover {
    color: var(--danger);
  }
  .reset:hover {
    color: var(--accent);
  }
  .when {
    padding: 4px 8px;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.9em;
  }
  .when:focus {
    border-color: var(--accent);
    outline: none;
  }
  .channels {
    display: flex;
    gap: 12px;
  }
  label {
    display: flex;
    align-items: center;
    gap: 4px;
    color: var(--text-muted);
    font-size: 0.8em;
    cursor: pointer;
  }
</style>
