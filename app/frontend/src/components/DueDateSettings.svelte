<script lang="ts">
  import { CHANNELS, parseChannels, THRESHOLDS, withChannel, withThreshold, type Channel } from '../lib/dueDateSettings'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import Toggle from './Toggle.svelte'

  // Due-date reminders: whether the server sends them, how long before a
  // card is due, and how. The app itself always shows them.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const preferences = $derived(form.preferences.draft)
  const notify = $derived(form.notify.draft)
  const channels = $derived(parseChannels(preferences?.due_date_channels ?? ''))

  // The system's own notifications are shown by the server's computer, so
  // only a server that is the desktop app has somewhere to show them.
  const systemReady = $derived(session.build?.desktop ?? false)

  /** What a channel still needs before anything can be sent through it; '' when it is ready. */
  function missing(channel: Channel): string {
    if (channel === 'system') return systemReady ? '' : t('settings.due.system_missing')
    if (!channels.includes(channel)) return ''
    if (channel === 'email' && !(notify?.smtp_host && notify.smtp_to_addr)) return t('settings.due.email_missing')
    if (channel === 'webhook' && !notify?.webhook_url) return t('settings.due.webhook_missing')
    return ''
  }
</script>

{#if preferences}
  {@const on = preferences.due_date_notify}
  <Toggle checked={on} label={t('settings.due.enable')} text={t('settings.due.enable')} onchange={(checked) => (preferences.due_date_notify = checked)} />
  {#if !on}<p class="form-hint">{t('settings.due.off_hint')}</p>{/if}

  <fieldset disabled={!on}>
    <legend>{t('settings.due.when')}</legend>
    {#each THRESHOLDS as threshold (threshold)}
      <label>
        <input type="checkbox" checked={preferences.due_date_thresholds.includes(threshold)} onchange={(event) => (preferences.due_date_thresholds = withThreshold(preferences.due_date_thresholds, threshold, event.currentTarget.checked))} />
        {t(`settings.due.threshold.${threshold}`)}
      </label>
    {/each}
  </fieldset>

  <fieldset disabled={!on}>
    <legend>{t('settings.due.how')}</legend>
    <label><input type="checkbox" checked disabled />{t('settings.due.channel.in_app')}</label>
    {#each CHANNELS as channel (channel)}
      {@const need = missing(channel)}
      <label>
        <input type="checkbox" disabled={channel === 'system' && !systemReady} checked={channels.includes(channel)} onchange={(event) => (preferences.due_date_channels = withChannel(preferences.due_date_channels, channel, event.currentTarget.checked))} />
        {t(`settings.due.channel.${channel}`)}
        {#if need}<span class="need">{need}</span>{/if}
      </label>
    {/each}
    <p class="form-hint">{t('settings.due.in_app_hint')}</p>
  </fieldset>
{/if}

<style>
  fieldset {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
    margin: var(--space-2) 0 0;
    padding: 0;
    border: none;
  }
  fieldset:disabled {
    opacity: 0.5;
  }
  legend {
    padding: 0;
    color: var(--text-body);
    font-weight: 500;
  }
  label {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
  }
  input {
    flex: none;
    width: 16px;
    height: 16px;
    accent-color: var(--accent);
  }
  .need {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
