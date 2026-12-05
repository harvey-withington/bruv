<script lang="ts">
  import { untrack } from 'svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { wallClock } from '../../lib/agents/runs'
  import type { SchedulePreview } from '../../lib/api/contract.gen'
  import { isoToLocalInput, localInputToIso } from '../../lib/dateTimeInput'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'

  // 1.0's second step: how often the agent runs (with its preset chips),
  // between which dates and hours, once or again, and in which timezone.
  // The next runs are worked out by the server as the schedule is typed.
  interface Props {
    editor: AgentEditor
    preview: (schedule: SchedulePreview) => Promise<string[]>
    /** How long typing must rest before the next runs are asked for. */
    delay?: number
  }
  let { editor, preview, delay = 400 }: Props = $props()

  const PRESETS: readonly string[] = ['@hourly', '@daily', '@weekly', '30m']
  const draft = $derived(editor.draft)
  const zones: readonly string[] = typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : []

  let upcoming = $state<string[]>([])
  let failure = $state('')
  let asked = 0

  const asking = $derived<SchedulePreview>({ schedule: draft.schedule.trim(), start_date: draft.start_date ?? null, end_date: draft.end_date ?? null, active_window_start: draft.active_window_start ?? '', active_window_end: draft.active_window_end ?? '', timezone: draft.timezone ?? '' })

  $effect(() => {
    const schedule = asking
    const mine = ++asked
    if (!schedule.schedule) {
      untrack(() => ((upcoming = []), (failure = '')))
      return
    }
    const timer = setTimeout(() => {
      preview(schedule).then(
        (runs) => mine === asked && ((upcoming = runs), (failure = '')),
        (error: unknown) => mine === asked && ((upcoming = []), (failure = errorMessage(error))),
      )
    }, delay)
    return () => clearTimeout(timer)
  })
</script>

<div class="config-card">
  <label class="config-label" for="agent-schedule">{t('agent.schedule')}</label>
  <input id="agent-schedule" class="agent-input" placeholder={t('agent.schedule_placeholder')} aria-invalid={failure !== ''} bind:value={editor.draft.schedule} />
  <div class="preset-chips">
    {#each PRESETS as preset (preset)}
      <button type="button" class="preset-chip" class:active={draft.schedule === preset} aria-pressed={draft.schedule === preset} onclick={() => (editor.draft.schedule = preset)}>{preset}</button>
    {/each}
  </div>
  {#if asking.schedule}
    {#if failure}
      <p class="schedule-preview invalid" role="alert" title={failure}>{t('agent.schedule_invalid')}</p>
    {:else if upcoming.length === 0}
      <p class="schedule-preview">{t('agent.upcoming_none')}</p>
    {:else}
      <div class="schedule-preview">
        <span class="schedule-preview-label">{t('agent.upcoming')}</span>
        <ul class="schedule-preview-list" aria-label={t('agent.upcoming')}>
          {#each upcoming as time (time)}
            <li>{wallClock(time)}</li>
          {/each}
        </ul>
        <span class="zone">{draft.timezone ? t('agent.upcoming_zone', { zone: draft.timezone }) : t('agent.upcoming_server')}</span>
      </div>
    {/if}
  {/if}
</div>

<div class="config-row">
  <label class="config-card"><span class="config-label">{t('agent.start_date')}</span><input class="agent-input" type="datetime-local" value={isoToLocalInput(draft.start_date)} onchange={(event) => (editor.draft.start_date = localInputToIso(event.currentTarget.value))} /></label>
  <label class="config-card"><span class="config-label">{t('agent.end_date')}</span><input class="agent-input" type="datetime-local" value={isoToLocalInput(draft.end_date)} onchange={(event) => (editor.draft.end_date = localInputToIso(event.currentTarget.value))} /></label>
</div>

<div class="config-row">
  <label class="config-card"><span class="config-label">{t('agent.window_start')}</span><input class="agent-input" type="time" value={draft.active_window_start ?? ''} onchange={(event) => (editor.draft.active_window_start = event.currentTarget.value)} /></label>
  <label class="config-card"><span class="config-label">{t('agent.window_end')}</span><input class="agent-input" type="time" value={draft.active_window_end ?? ''} onchange={(event) => (editor.draft.active_window_end = event.currentTarget.value)} /></label>
</div>

<div class="config-row">
  <div class="config-card">
    <label class="one-shot"><input type="checkbox" checked={draft.one_shot ?? false} onchange={(event) => (editor.draft.one_shot = event.currentTarget.checked)} />{t('agent.one_shot')}</label>
  </div>
  <div class="config-card">
    <label class="config-label" for="agent-timezone">{t('agent.timezone')}</label>
    <select id="agent-timezone" class="agent-input" value={draft.timezone ?? ''} onchange={(event) => (editor.draft.timezone = event.currentTarget.value)}>
      <option value="">{t('agent.timezone_server')}</option>
      {#if draft.timezone && !zones.includes(draft.timezone)}
        <option value={draft.timezone}>{draft.timezone}</option>
      {/if}
      {#each zones as zone (zone)}
        <option value={zone}>{zone}</option>
      {/each}
    </select>
  </div>
</div>

<style>
  .preset-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.3rem;
    margin-top: 0.2rem;
  }
  .preset-chip {
    padding: 0.15rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 999px;
    color: var(--text-muted);
    font-family: monospace;
    font-size: 0.7rem;
    cursor: pointer;
    transition: border-color var(--duration-fast), color var(--duration-fast), background var(--duration-fast);
  }
  .preset-chip:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
  .preset-chip.active {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .schedule-preview {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    margin: 0.3rem 0 0;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .schedule-preview.invalid {
    color: var(--danger);
  }
  .schedule-preview-label {
    color: var(--text-muted);
    font-size: 0.62rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .schedule-preview-list {
    margin: 0;
    padding-left: 1.1rem;
    font-family: monospace;
  }
  .zone {
    color: var(--text-faint);
  }
  .one-shot {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.75rem;
    cursor: pointer;
  }
  .one-shot input {
    width: 13px;
    height: 13px;
  }
</style>
