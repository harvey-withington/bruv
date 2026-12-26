<script lang="ts">
  import { untrack } from 'svelte'
  import type { Sharing } from '../lib/api/contract.gen'
  import { access } from '../lib/access.svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { SharingState } from '../lib/sharing.svelte'
  import SharingHttps from './SharingHttps.svelte'
  import SettingsFold from './SettingsFold.svelte'

  // Settings, Devices, in the desktop app: whether this computer's BRUV
  // lets the user's other devices connect while it runs, kept awake
  // meanwhile and started at sign-in, saved with Save; and, beside that,
  // how it stands now and whether Tailscale can give it https. While the
  // window uses another server it is shown disabled, saying why.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const AWAKE = ['never', 'plugged_in', 'always'] as const

  const id = $props.id()
  const draft = $derived(form.sharing.draft)
  const own = $derived(session.local)
  const state = $derived(session.shell ? new SharingState(session.shell) : null)
  const status = $derived(state?.status ?? null)

  // Read again whenever what is saved changes: a save opens or closes the
  // network, so the addresses devices can use change with it.
  $effect(() => {
    const saved: Sharing | null = form.sharing.loaded
    if (!saved || !state) return
    untrack(() => {
      void state.load()
      void access.loadAddresses()
    })
  })
</script>

{#if draft}
  <SettingsFold id="sharing" title={t('sharing.title')} summary={t(draft.enabled ? 'settings.summary.sharing_on' : 'settings.summary.sharing_off')}>
    <div class="settings-field">
      <label class="settings-field toggle-field">
        <span class="field-label">{t('sharing.toggle')}</span>
        <input type="checkbox" bind:checked={draft.enabled} disabled={!own} />
      </label>
      <span class="field-hint">{own ? t('sharing.hint') : t('sharing.hint_elsewhere', { server: session.serverLabel })}</span>
      {#if status?.error}
        <span class="field-hint failed" role="alert">{t('sharing.error', { error: status.error })}</span>
      {:else if status?.listening}
        <span class="field-hint">{t('sharing.listening', { port: status.port })}</span>
      {/if}
    </div>

    {#if state}
      <SharingHttps {state} listening={status?.listening ?? false} />
    {/if}

    <div class="settings-field">
      <label class="field-label" for="{id}-awake">{t('sharing.awake')}</label>
      <select id="{id}-awake" bind:value={draft.keep_awake} disabled={!own || !draft.enabled}>
        {#each AWAKE as choice (choice)}
          <option value={choice}>{t(`sharing.awake.${choice}`)}</option>
        {/each}
      </select>
      <span class="field-hint">{t('sharing.awake_hint')}</span>
    </div>

    <div class="settings-field">
      <label class="settings-field toggle-field">
        <span class="field-label">{t('sharing.sign_in')}</span>
        <input type="checkbox" bind:checked={draft.start_at_sign_in} />
      </label>
      <span class="field-hint">{t('sharing.sign_in_hint')}</span>
    </div>
  </SettingsFold>
{/if}

<style>
  .failed {
    color: var(--danger);
  }
</style>
