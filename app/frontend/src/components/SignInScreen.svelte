<script lang="ts">
  import { untrack } from 'svelte'
  import { t } from '../lib/i18n'
  import { SignInFlow } from '../lib/signInFlow.svelte'
  import PairingCodeField from './PairingCodeField.svelte'
  import ScreenCard from './ScreenCard.svelte'
  import Spinner from './Spinner.svelte'
  import WaitingForApproval from './WaitingForApproval.svelte'

  // Where an assistant's sign-in (OAuth, decision 0013) is approved: what
  // asks, for which vault, and where the browser goes after. A paired
  // browser approves with Allow; any other asks a paired device with a
  // pairing code. Shown in place of the app.
  interface Props {
    /** The sign-in's id, from the approval link. */
    id: string
    /** Stands in for the server in a test. */
    flow?: SignInFlow
  }
  let { id, flow: given }: Props = $props()

  const field = $props.id()
  const flow = untrack(() => given ?? new SignInFlow(location.origin, id))
  const busy = $derived(flow.phase === 'busy')
  $effect(() => {
    if (flow.phase === 'loading') void untrack(() => flow.load())
  })
</script>

<ScreenCard>
    {#if flow.phase === 'loading'}
      <p class="form-hint">{t('sign_in.loading')}</p>
    {:else if flow.phase === 'missing' || !flow.request}
      <h1>{t('sign_in.missing_title')}</h1>
      <p class="form-hint">{t('sign_in.missing', { error: flow.failure })}</p>
    {:else if flow.phase === 'done'}
      {@const request = flow.request}
      <h1>{t(flow.allowed ? 'sign_in.allowed_title' : 'sign_in.denied_title')}</h1>
      <p class="form-hint">{flow.allowed ? t('sign_in.allowed', { client: request.client, vault: request.vault_name }) : t('sign_in.denied', { client: request.client })}</p>
    {:else}
      {@const request = flow.request}
      <h1>{t('sign_in.title', { client: request.client })}</h1>
      <p>{t('sign_in.asks', { client: request.client, vault: request.vault_name })}</p>
      <p class="form-hint">{t('sign_in.returns', { place: request.returns_to })}</p>

      {#if flow.phase === 'waiting'}
        <WaitingForApproval hint={t('sign_in.waiting_hint', { name: flow.name.trim() })} />
        <div class="buttons">
          <button class="btn" onclick={() => flow.cancel()}>{t('common.cancel')}</button>
        </div>
      {:else}
        <form
          class="form"
          onsubmit={(event) => {
            event.preventDefault()
            void (flow.paired ? flow.allow() : flow.submit())
          }}
        >
          <label class="form-label" for="{field}-name">{t('sign_in.name')}</label>
          <input id="{field}-name" class="field" type="text" maxlength="40" autocomplete="off" disabled={busy} bind:value={flow.name} />
          <p class="form-hint">{t('sign_in.name_hint')}</p>

          {#if !flow.paired}
            <PairingCodeField bind:value={flow.code} disabled={busy} hint={t('sign_in.code_hint')} />
          {/if}

          {#if flow.failure}
            <p class="form-failure" role="alert">{t('sign_in.error', { error: flow.failure })}</p>
          {/if}

          <div class="buttons">
            <button type="button" class="btn" disabled={busy} onclick={() => void flow.deny()}>{t('pairing.deny')}</button>
            <button type="submit" class="btn primary" disabled={busy || flow.name.trim() === '' || (!flow.paired && !flow.ready)}>
              {#if busy}<Spinner />{/if}{t(flow.paired ? 'pairing.allow' : 'sign_in.ask')}
            </button>
          </div>
        </form>
      {/if}
    {/if}
</ScreenCard>

<style>
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    justify-content: flex-end;
    margin-top: var(--space-3);
  }
</style>
