<script lang="ts">
  import { untrack } from 'svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { wallClock } from '../../lib/agents/runs'
  import type { SchedulePreview } from '../../lib/api/contract.gen'
  import { isoToLocalInput, localInputToIso } from '../../lib/dateTimeInput'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'

  // When the agent runs: how often, between which dates and hours, and in
  // which timezone. The next few runs are worked out by the server as the
  // schedule is typed, so what is shown is what will happen.
  interface Props {
    editor: AgentEditor
    preview: (schedule: SchedulePreview) => Promise<string[]>
    /** How long typing must rest before the next runs are asked for. */
    delay?: number
  }
  let { editor, preview, delay = 400 }: Props = $props()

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

<div class="form">
  <label class="form-label" for="agent-schedule">{t('agent.schedule')}</label>
  <input id="agent-schedule" class="field" placeholder={t('agent.schedule_placeholder')} aria-invalid={failure !== ''} bind:value={editor.draft.schedule} />
  <p class="form-hint">{t('agent.schedule_hint')}</p>

  {#if failure}
    <p class="form-failure" role="alert">{t('agent.schedule_invalid', { error: failure })}</p>
  {:else if !asking.schedule}
    <p class="empty-note">{t('agent.schedule_none')}</p>
  {:else}
    <span class="form-label">{t('agent.upcoming')}</span>
    {#if upcoming.length === 0}
      <p class="empty-note">{t('agent.upcoming_none')}</p>
    {:else}
      <ol class="upcoming" aria-label={t('agent.upcoming')}>
        {#each upcoming as time (time)}
          <li>{wallClock(time)}</li>
        {/each}
      </ol>
      <p class="form-hint">{draft.timezone ? t('agent.upcoming_zone', { zone: draft.timezone }) : t('agent.upcoming_server')}</p>
    {/if}
  {/if}

  <div class="pair">
    <label class="form-label">{t('agent.start_date')}<input class="field" type="datetime-local" value={isoToLocalInput(draft.start_date)} onchange={(event) => (editor.draft.start_date = localInputToIso(event.currentTarget.value))} /></label>
    <label class="form-label">{t('agent.end_date')}<input class="field" type="datetime-local" value={isoToLocalInput(draft.end_date)} onchange={(event) => (editor.draft.end_date = localInputToIso(event.currentTarget.value))} /></label>
  </div>
  <p class="form-hint">{t('agent.dates_hint')}</p>

  <div class="pair">
    <label class="form-label">{t('agent.window_start')}<input class="field" type="time" value={draft.active_window_start ?? ''} onchange={(event) => (editor.draft.active_window_start = event.currentTarget.value)} /></label>
    <label class="form-label">{t('agent.window_end')}<input class="field" type="time" value={draft.active_window_end ?? ''} onchange={(event) => (editor.draft.active_window_end = event.currentTarget.value)} /></label>
  </div>
  <p class="form-hint">{t('agent.window_hint')}</p>

  <label class="form-label" for="agent-timezone">{t('agent.timezone')}</label>
  <select id="agent-timezone" class="field" value={draft.timezone ?? ''} onchange={(event) => (editor.draft.timezone = event.currentTarget.value)}>
    <option value="">{t('agent.timezone_server')}</option>
    {#if draft.timezone && !zones.includes(draft.timezone)}
      <option value={draft.timezone}>{draft.timezone}</option>
    {/if}
    {#each zones as zone (zone)}
      <option value={zone}>{zone}</option>
    {/each}
  </select>

  <label class="check"><input type="checkbox" checked={draft.one_shot ?? false} onchange={(event) => (editor.draft.one_shot = event.currentTarget.checked)} />{t('agent.one_shot')}</label>
</div>

<style>
  .pair {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
    gap: var(--space-3);
  }
  .pair label {
    display: grid;
    gap: var(--space-1);
  }
  .upcoming {
    margin: 0;
    padding-left: var(--space-5);
    color: var(--text-body);
    font-size: var(--text-sm);
  }
  .check {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    margin-top: var(--space-2);
  }
</style>
