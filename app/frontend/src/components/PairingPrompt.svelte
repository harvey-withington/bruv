<script lang="ts">
  import { access } from '../lib/access.svelte'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'
  import PairingRequestInfo from './PairingRequestInfo.svelte'

  // Asks, on a paired device, whether a device that gave the pairing code
  // may come in: one question at a time, soonest to expire first. Closing
  // it answers nothing; the request stays in the devices list until it is
  // answered or runs out. Enter presses the focused button and nothing
  // else, so a stray Enter never lets a device in.
  let later = $state<string[]>([])
  let answering = $state(false)
  const request = $derived(access.requests.find((waiting) => !later.includes(waiting.id)) ?? null)

  async function answer(id: string, allow: boolean): Promise<void> {
    answering = true
    await (allow ? access.allow(id) : access.deny(id))
    answering = false
  }
</script>

{#if request}
  {@const id = request.id}
  <Dialog title={t(request.for ? 'pairing.prompt_title_tools' : 'pairing.prompt_title')} role="alertdialog" size="small" onclose={() => (later = [...later, id])}>
    <PairingRequestInfo {request} onexpire={() => void access.loadRequests()} />
    <p class="form-hint advice">{request.for ? t('pairing.prompt_advice_tools', { vault: request.for.vault_name }) : t('pairing.prompt_advice')}</p>
    {#snippet footer()}
      <button class="btn" disabled={answering} title={t('pairing.deny_hint')} onclick={() => void answer(id, false)}>{t('pairing.deny')}</button>
      <button class="btn primary" disabled={answering} title={t('pairing.allow_hint')} onclick={() => void answer(id, true)}>{t('pairing.allow')}</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .advice {
    margin-top: var(--space-3);
  }
</style>
