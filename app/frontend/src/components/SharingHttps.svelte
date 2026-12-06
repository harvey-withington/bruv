<script lang="ts">
  import { access } from '../lib/access.svelte'
  import { t } from '../lib/i18n'
  import type { SharingState } from '../lib/sharing.svelte'
  import Spinner from './Spinner.svelte'

  // What a phone needs https for, and how this computer can have it: the
  // address Tailscale Serve already gives it, a button that has Tailscale
  // set one up (once other devices can connect), or what else would do.
  // Nothing is trusted for coming over Tailscale: devices are still paired.
  interface Props {
    state: SharingState
    /** Other devices can connect now. */
    listening: boolean
  }
  let { state, listening }: Props = $props()

  const tailscale = $derived(state.status?.tailscale ?? null)

  // Pairing codes use the new address: the list of addresses has it first.
  async function setup(): Promise<void> {
    if (await state.setupTailscale()) await access.loadAddresses()
  }
</script>

<div class="settings-field">
  <span class="field-label">{t('sharing.https_label')}</span>
  <span class="field-hint">{t('sharing.https')}</span>
  {#if tailscale?.url}
    <span class="field-hint">{t('sharing.https_tailscale', { url: tailscale.url })}</span>
  {:else if tailscale?.running}
    <div>
      <button class="btn" disabled={!listening || state.busy} onclick={() => void setup()}>{#if state.busy}<Spinner />{/if}{t('sharing.https_setup')}</button>
    </div>
    {#if !listening}<span class="field-hint">{t('sharing.https_setup_first')}</span>{/if}
  {:else if tailscale?.installed}
    <span class="field-hint">{t('sharing.https_signed_out')}</span>
  {:else}
    <span class="field-hint">{t('sharing.https_other')}</span>
  {/if}
  {#if state.status?.tailscale_error}
    <span class="field-hint">{t('sharing.error.tailscale', { error: state.status.tailscale_error })}</span>
  {/if}
</div>
