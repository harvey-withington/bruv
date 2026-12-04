<script lang="ts">
  import { untrack } from 'svelte'
  import { isLoopback, saveDevice } from '../lib/api/connection'
  import { ConnectFlow } from '../lib/connectFlow.svelte'
  import { t } from '../lib/i18n'
  import Spinner from './Spinner.svelte'

  // What a browser that is not a paired device sees in place of the app:
  // pair with a code shown on a paired device (and wait to be allowed),
  // or with the server's connection token, or, on the server's own
  // machine, just ask. The server is always the one the page came from.
  interface Props {
    /** The code a pairing link brought, if one did. */
    code?: string
    /** This browser is a paired device now: start the app. */
    onpaired: () => void
  }
  let { code = '', onpaired }: Props = $props()

  const server = location.origin
  const local = isLoopback(server)
  const flow = new ConnectFlow(
    server,
    (device) => {
      saveDevice(device)
      onpaired()
    },
    untrack(() => code), // the form starts from it and is then the user's
  )
  const id = $props.id()
  const busy = $derived(flow.phase === 'busy')
</script>

<main class="connect">
  <div class="card">
    <h1>{t('connect.title')}</h1>
    <p class="form-hint">{t('connect.intro', { server })}</p>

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
          <button type="button" class="btn" disabled={busy} onclick={() => flow.setMode(flow.mode === 'code' ? 'token' : 'code')}>
            {t(flow.mode === 'code' ? 'connect.use_token' : 'connect.use_code')}
          </button>
          <button type="submit" class="btn primary" disabled={!flow.ready}>
            {#if busy}<Spinner />{/if}{t(flow.mode === 'code' ? 'connect.pair' : 'connect.enrol')}
          </button>
        </div>
      </form>

      <div class="local">
        <button class="btn" disabled={!local || busy || flow.name.trim() === ''} onclick={() => void flow.pairLocal()}>{t('connect.local')}</button>
        <p class="form-hint">{t(local ? 'connect.local_hint' : 'connect.local_unavailable')}</p>
      </div>
    {/if}
  </div>
</main>

<style>
  .connect {
    display: grid;
    place-items: center;
    min-height: 100%;
    padding: var(--space-4);
    overflow: auto;
  }
  .card {
    display: grid;
    gap: var(--space-3);
    width: 100%;
    max-width: 440px;
    padding: var(--space-6);
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  h1 {
    margin: 0;
    font-size: var(--text-lg);
  }
  p {
    margin: 0;
  }
  .code {
    font-family: ui-monospace, monospace;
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
  .local {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
  @media (max-width: 640px) {
    .card {
      padding: var(--space-4);
      border: none;
      background: none;
    }
  }
</style>
