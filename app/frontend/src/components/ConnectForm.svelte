<script lang="ts">
  import type { ConnectFlow } from '../lib/connectFlow.svelte'
  import { t } from '../lib/i18n'
  import Spinner from './Spinner.svelte'

  // Pairing this device with a server: a name for the device, then a
  // pairing code shown on a paired device (and a wait to be allowed) or
  // the server's connection token. The connect screen and the desktop
  // app's Add a server both show it.
  interface Props {
    flow: ConnectFlow
    /** Leaves the form: shown beside its buttons where there is somewhere to go back to. */
    oncancel?: () => void
  }
  let { flow, oncancel }: Props = $props()

  const id = $props.id()
  const busy = $derived(flow.phase === 'busy')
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
      <button type="button" class="btn" disabled={busy} onclick={() => flow.setMode(flow.mode === 'code' ? 'token' : 'code')}>
        {t(flow.mode === 'code' ? 'connect.use_token' : 'connect.use_code')}
      </button>
      <button type="submit" class="btn primary" disabled={!flow.ready}>
        {#if busy}<Spinner />{/if}{t(flow.mode === 'code' ? 'connect.pair' : 'connect.enrol')}
      </button>
    </div>
  </form>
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
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    justify-content: flex-end;
    margin-top: var(--space-3);
  }
</style>
