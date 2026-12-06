<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { ConnectFlow } from '../lib/connectFlow.svelte'
  import { t } from '../lib/i18n'
  import Spinner from './Spinner.svelte'

  // Pairing this device with a server: a name for the device, then a
  // pairing code shown on a paired device or by bruv pair (and a wait to
  // be allowed). The server's connection token is the fallback for a
  // server with nothing paired, behind Other ways to connect at the
  // bottom. The connect screen and the desktop app's Add a server both
  // show it.
  interface Props {
    flow: ConnectFlow
    /** Leaves the form: shown beside its buttons where there is somewhere to go back to. */
    oncancel?: () => void
    /** Another way in, shown under the form and above the fallback. */
    children?: Snippet
  }
  let { flow, oncancel, children }: Props = $props()

  const id = $props.id()
  const busy = $derived(flow.phase === 'busy')
  /** Other ways to connect is open. */
  let others = $state(false)
</script>

{#if flow.phase === 'waiting'}
  <div class="waiting" role="status">
    <p class="headline"><Spinner size={16} />{t('connect.waiting')}</p>
    <p class="form-hint">{t('connect.waiting_hint', { name: flow.name.trim() })}</p>
  </div>
  <div class="buttons">
    <button class="btn" onclick={() => flow.cancel()}>{t('common.cancel')}</button>
  </div>
{:else}
  <form
    class="form"
    onsubmit={(event) => {
      event.preventDefault()
      void flow.submit()
    }}
  >
    <label class="form-label" for="{id}-name">{t('connect.name')}</label>
    <input id="{id}-name" class="field" type="text" maxlength="40" autocomplete="off" disabled={busy} bind:value={flow.name} />
    <p class="form-hint">{t('connect.name_hint')}</p>

    {#if flow.mode === 'code'}
      <label class="form-label" for="{id}-code">{t('connect.code')}</label>
      <input id="{id}-code" class="field code" type="text" autocomplete="off" autocapitalize="characters" spellcheck="false" disabled={busy} bind:value={flow.code} />
      <p class="form-hint">{t('connect.code_hint')}</p>
    {:else}
      <label class="form-label" for="{id}-token">{t('connect.token')}</label>
      <input id="{id}-token" class="field" type="password" autocomplete="off" spellcheck="false" disabled={busy} bind:value={flow.token} />
      <p class="form-hint">{t('connect.token_hint')}</p>
    {/if}

    {#if flow.failure}
      <p class="form-failure" role="alert">{t('connect.error', { error: flow.failure })}</p>
    {/if}

    <div class="buttons">
      {#if oncancel}
        <button type="button" class="btn" disabled={busy} onclick={oncancel}>{t('common.back')}</button>
      {/if}
      {#if flow.mode === 'token'}
        <button type="button" class="btn" disabled={busy} onclick={() => flow.setMode('code')}>{t('connect.use_code')}</button>
      {/if}
      <button type="submit" class="btn primary" disabled={!flow.ready}>
        {#if busy}<Spinner />{/if}{t(flow.mode === 'code' ? 'connect.pair' : 'connect.enrol')}
      </button>
    </div>
  </form>
  {@render children?.()}
  {#if flow.mode === 'code'}
    <div class="others">
      {#if others}
        <button type="button" class="quiet" disabled={busy} onclick={() => flow.setMode('token')}>{t('connect.use_token')}</button>
      {:else}
        <button type="button" class="quiet" onclick={() => (others = true)}>{t('connect.other')}</button>
      {/if}
    </div>
  {/if}
{/if}

<style>
  p {
    margin: 0;
  }
  .code {
    font-family: var(--font-mono);
    letter-spacing: 0.15em;
    text-transform: uppercase;
  }
  .waiting {
    display: grid;
    gap: var(--space-2);
  }
  .headline {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    color: var(--text-primary);
    font-weight: 500;
  }
  .others {
    display: flex;
    justify-content: center;
  }
  .quiet {
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .quiet:hover:not(:disabled) {
    color: var(--text-primary);
    text-decoration: underline;
  }
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    justify-content: flex-end;
    margin-top: var(--space-3);
  }
</style>
