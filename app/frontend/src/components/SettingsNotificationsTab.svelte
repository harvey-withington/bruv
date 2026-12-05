<script lang="ts">
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import DeviceNotifications from './DeviceNotifications.svelte'
  import DueDateSettings from './DueDateSettings.svelte'
  import SecretField from './SecretField.svelte'
  import Toggle from './Toggle.svelte'

  // Settings, Notifications: whether this device hears of them with BRUV
  // closed, how the server reaches you beyond the app itself (email, a
  // webhook), and the due-date reminders it sends.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const id = $props.id()
  const notify = $derived(form.notify.draft)
</script>

<section aria-labelledby="{id}-device">
  <h3 id="{id}-device">{t('push.title')}</h3>
  <DeviceNotifications />
</section>

<section aria-labelledby="{id}-due">
  <h3 id="{id}-due">{t('settings.due.title')}</h3>
  <DueDateSettings {form} />
</section>

{#if notify}
  <section aria-labelledby="{id}-email">
    <h3 id="{id}-email">{t('settings.email.title')}</h3>
    <div class="form">
      <label class="form-label" for="{id}-host">{t('settings.email.host')}</label>
      <input id="{id}-host" class="field" type="text" autocomplete="off" spellcheck="false" placeholder={t('settings.email.host_placeholder')} bind:value={notify.smtp_host} />

      <label class="form-label" for="{id}-port">{t('settings.email.port')}</label>
      <input id="{id}-port" class="field short" type="number" min="1" max="65535" bind:value={notify.smtp_port} />

      <label class="form-label" for="{id}-user">{t('settings.email.username')}</label>
      <input id="{id}-user" class="field" type="text" autocomplete="off" spellcheck="false" bind:value={notify.smtp_username} />

      <label class="form-label" for="{id}-password">{t('settings.email.password')}</label>
      <SecretField id="{id}-password" bind:value={notify.smtp_password} />

      <label class="form-label" for="{id}-from">{t('settings.email.from')}</label>
      <input id="{id}-from" class="field" type="email" autocomplete="off" placeholder={t('settings.email.from_placeholder')} bind:value={notify.smtp_from_addr} />

      <label class="form-label" for="{id}-to">{t('settings.email.to')}</label>
      <input id="{id}-to" class="field" type="email" autocomplete="off" placeholder={t('settings.email.to_placeholder')} bind:value={notify.smtp_to_addr} />

      <Toggle checked={notify.smtp_tls} label={t('settings.email.tls')} text={t('settings.email.tls')} onchange={(checked) => (notify.smtp_tls = checked)} />
    </div>
  </section>

  <section aria-labelledby="{id}-webhook">
    <h3 id="{id}-webhook">{t('settings.webhook.title')}</h3>
    <div class="form">
      <label class="form-label" for="{id}-url">{t('settings.webhook.url')}</label>
      <input id="{id}-url" class="field" type="url" autocomplete="off" spellcheck="false" placeholder={t('settings.webhook.url_placeholder')} bind:value={notify.webhook_url} />

      <label class="form-label" for="{id}-auth">{t('settings.webhook.auth')}</label>
      <SecretField id="{id}-auth" placeholder={t('settings.webhook.auth_placeholder')} bind:value={notify.webhook_auth_header} />
      <p class="form-hint">{t('settings.webhook.auth_hint')}</p>
    </div>
  </section>
{/if}

<style>
  section + section {
    margin-top: var(--space-5);
    padding-top: var(--space-4);
    border-top: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0 0 var(--space-1);
    color: var(--text-primary);
    font-size: var(--text-md);
    font-weight: 600;
  }
  .short {
    max-width: 8rem;
  }
</style>
