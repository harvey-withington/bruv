<script lang="ts">
  import { CHANNELS, parseChannels, THRESHOLDS, withChannel, withThreshold, type Channel } from '../lib/dueDateSettings'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { dueSummary } from '../lib/settingsSummary'
  import SettingsFold from './SettingsFold.svelte'

  // Due-date reminders, as 1.0's: whether the server sends them, how long
  // before a card is due and how. While they are off, when and how stay on
  // show, disabled, saying what turns them on. The app itself always shows
  // them. A channel that can't send yet says what it needs.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const preferences = $derived(form.preferences.draft)
  const notify = $derived(form.notify.draft)
  const off = $derived(!preferences?.due_date_notify)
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
  <SettingsFold id="due_date" title={t('settings.due.title')} summary={dueSummary(preferences)}>
    <label class="field-row">
      <span class="field-label">{t('settings.due.enable')}</span>
      <span class="field-value"><input type="checkbox" bind:checked={preferences.due_date_notify} /></span>
    </label>
    <!-- While reminders are off, when and how stay on show, disabled. -->
    {#if off}<span class="field-hint">{t('settings.due.off_hint')}</span>{/if}
    <div class="field-row" role="group" aria-label={t('settings.due.when')}>
      <span class="field-label">{t('settings.due.when')}</span>
      <div class="field-value checkbox-group">
        {#each THRESHOLDS as threshold (threshold)}
          <label class="toggle">
            <input type="checkbox" disabled={off} checked={preferences.due_date_thresholds.includes(threshold)} onchange={(event) => (preferences.due_date_thresholds = withThreshold(preferences.due_date_thresholds, threshold, event.currentTarget.checked))} />
            {t(`settings.due.threshold.${threshold}`)}
          </label>
        {/each}
      </div>
    </div>
    <div class="field-row" role="group" aria-label={t('settings.due.how')}>
      <span class="field-label">{t('settings.due.how')}</span>
      <div class="field-value checkbox-group">
        <label class="toggle"><input type="checkbox" checked disabled /> {t('settings.due.channel.in_app')}</label>
        {#each CHANNELS as channel (channel)}
          {@const need = missing(channel)}
          <label class="toggle">
            <input type="checkbox" disabled={off || (channel === 'system' && !systemReady)} checked={channels.includes(channel)} onchange={(event) => (preferences.due_date_channels = withChannel(preferences.due_date_channels, channel, event.currentTarget.checked))} />
            {t(`settings.due.channel.${channel}`)}
          </label>
          {#if need}<span class="field-hint need">{need}</span>{/if}
        {/each}
        <span class="field-hint">{t('settings.due.in_app_hint')}</span>
      </div>
    </div>
  </SettingsFold>
{/if}

<style>
  .need {
    padding-left: 1.4rem;
  }
</style>
