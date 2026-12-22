<script lang="ts">
  import { untrack } from 'svelte'
  import { isLoopback, saveDevice } from '../lib/api/connection'
  import { ConnectFlow } from '../lib/connectFlow.svelte'
  import { t } from '../lib/i18n'
  import ConnectForm from './ConnectForm.svelte'
  import ScreenCard from './ScreenCard.svelte'

  // What a browser that is not a paired device sees in place of the app:
  // pair with a code shown on a paired device or by bruv pair (and wait to
  // be allowed), or, on the server's own machine, just ask; the server's
  // connection token is a fallback kept out of the way. The server is
  // always the one the page came from.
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
  const busy = $derived(flow.phase === 'busy')
</script>

<ScreenCard>
  <h1>{t('connect.title')}</h1>
  <p class="form-hint">{t('connect.intro', { server })}</p>

  <ConnectForm {flow}>
    <div class="local">
      <button class="btn" disabled={!local || busy || flow.name.trim() === ''} onclick={() => void flow.pairLocal()}>{t('connect.local')}</button>
      <p class="form-hint">{t(local ? 'connect.local_hint' : 'connect.local_unavailable')}</p>
    </div>
  </ConnectForm>
</ScreenCard>

<style>
  .local {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
</style>
