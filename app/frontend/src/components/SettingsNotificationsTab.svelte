<script lang="ts">
  import { Eye, EyeOff } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import DeviceNotifications from './DeviceNotifications.svelte'
  import { emailSummary, webhookSummary } from '../lib/settingsSummary'
  import DueDateSettings from './DueDateSettings.svelte'
  import SettingsFold from './SettingsFold.svelte'

  // Settings, Notifications, as 1.0's: whether this device hears of them
  // with BRUV closed (where 1.0 tested the desktop's own), email (SMTP)
  // and webhook delivery, and the due-date reminders.
  interface Props {
    form: SettingsForm
    /** Which fields the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const id = $props.id()
  const notify = $derived(form.notify.draft)
  let showPassword = $state(false)
</script>

{#if visible('push')}
  <DeviceNotifications />
{/if}

{#if notify}
  {#if visible('smtp')}
    <SettingsFold id="email" title={t('settings.email.title')} summary={emailSummary(notify)}>
      <label class="field-row">
        <span class="field-label">{t('settings.email.host')}</span>
        <span class="field-value"><input type="text" autocomplete="off" spellcheck="false" placeholder={t('settings.email.host_placeholder')} bind:value={notify.smtp_host} /></span>
      </label>
      <label class="field-row">
        <span class="field-label">{t('settings.email.port')}</span>
        <span class="field-value"><input type="number" class="field-input-short" min="1" max="65535" bind:value={notify.smtp_port} /></span>
      </label>
      <label class="field-row">
        <span class="field-label">{t('settings.email.username')}</span>
        <span class="field-value"><input type="text" autocomplete="off" spellcheck="false" bind:value={notify.smtp_username} /></span>
      </label>
      <div class="field-row">
        <label class="field-label" for="{id}-password">{t('settings.email.password')}</label>
        <div class="field-value">
          <div class="key-row">
            <input id="{id}-password" type={showPassword ? 'text' : 'password'} autocomplete="off" spellcheck="false" bind:value={notify.smtp_password} />
            <button class="icon-toggle" type="button" aria-pressed={showPassword} title={t(showPassword ? 'settings.email.hide_password' : 'settings.email.show_password')} aria-label={t(showPassword ? 'settings.email.hide_password' : 'settings.email.show_password')} onclick={() => (showPassword = !showPassword)}>
              {#if showPassword}<EyeOff size={14} />{:else}<Eye size={14} />{/if}
            </button>
          </div>
        </div>
      </div>
      <label class="field-row">
        <span class="field-label">{t('settings.email.from')}</span>
        <span class="field-value"><input type="email" autocomplete="off" placeholder={t('settings.email.from_placeholder')} bind:value={notify.smtp_from_addr} /></span>
      </label>
      <label class="field-row">
        <span class="field-label">{t('settings.email.to')}</span>
        <span class="field-value"><input type="email" autocomplete="off" placeholder={t('settings.email.to_placeholder')} bind:value={notify.smtp_to_addr} /></span>
      </label>
      <label class="field-row">
        <span class="field-label">{t('settings.email.tls')}</span>
        <span class="field-value"><input type="checkbox" bind:checked={notify.smtp_tls} /></span>
      </label>
    </SettingsFold>
  {/if}

  {#if visible('webhook')}
    <SettingsFold id="webhook" title={t('settings.webhook.title')} summary={webhookSummary(notify)}>
      <label class="field-row">
        <span class="field-label">{t('settings.webhook.url')}</span>
        <span class="field-value"><input type="url" autocomplete="off" spellcheck="false" placeholder={t('settings.webhook.url_placeholder')} bind:value={notify.webhook_url} /></span>
      </label>
      <label class="field-row">
        <span class="field-label">{t('settings.webhook.auth')}</span>
        <span class="field-value"><input type="text" autocomplete="off" spellcheck="false" placeholder={t('settings.webhook.auth_placeholder')} bind:value={notify.webhook_auth_header} /></span>
      </label>
    </SettingsFold>
  {/if}
{/if}

{#if visible('due_date')}
  <DueDateSettings {form} />
{/if}

<style>
  .icon-toggle {
    display: flex;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .icon-toggle:hover {
    color: var(--text-primary);
  }
</style>
