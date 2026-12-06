<script lang="ts">
  import type { ConnectionInfo } from '../lib/api/contract.gen'
  import { ConnectFlow } from '../lib/connectFlow.svelte'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { cleanServerUrl, type ServerList } from '../lib/servers.svelte'
  import { errorMessage } from '../lib/toast.svelte'
  import ConnectForm from './ConnectForm.svelte'
  import Dialog from './Dialog.svelte'
  import Spinner from './Spinner.svelte'

  // Pairs the desktop app with another BRUV Server: its address first
  // (the server is asked what it is before anything else is typed), then
  // the same pairing a browser does: a pairing code, with the server's
  // connection token as the fallback. The server is saved once it has let
  // this device in.
  interface Props {
    servers: ServerList
    onadded: (server: ConnectionInfo) => void
    onclose: () => void
  }
  let { servers, onadded, onclose }: Props = $props()

  const id = $props.id()
  let address = $state('')
  let checking = $state(false)
  let failure = $state('')
  /** The pairing with the server at the address, once it has answered. */
  let flow = $state<ConnectFlow | null>(null)
  let url = $state('')
  const cleaned = $derived(cleanServerUrl(address))

  async function next(): Promise<void> {
    if (!cleaned || checking) return
    checking = true
    failure = ''
    const target = cleaned
    try {
      await servers.check(target)
      url = target
      flow = new ConnectFlow(target, (device) => void paired(target, device))
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      checking = false
    }
  }

  async function paired(target: string, device: Parameters<ServerList['add']>[1]): Promise<void> {
    const saved = await servers.add(target, device)
    if (!saved) return back() // the failure is a toast; the address is still there to try again
    onadded(saved)
    onclose()
  }

  function back(): void {
    flow?.cancel()
    flow = null
  }

  function close(): void {
    flow?.cancel()
    onclose()
  }

  const onenter = submitOnEnter(() => void next())
</script>

<Dialog title={t('servers.add_title')} size="small" onclose={close} onenter={flow ? undefined : onenter}>
  {#if flow}
    <p class="form-hint">{t('servers.pair_intro', { url })}</p>
    <ConnectForm {flow} oncancel={back} />
  {:else}
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <label class="form-label" for="{id}-address">{t('servers.address')}</label>
      <input id="{id}-address" class="field" type="text" autocomplete="off" spellcheck="false" data-autofocus disabled={checking} placeholder={t('servers.address_placeholder')} bind:value={address} />
      <p class="form-hint">{t('servers.address_hint')}</p>
      {#if failure}
        <p class="form-failure" role="alert">{t('servers.error.reach', { error: failure })}</p>
      {/if}
    </form>
  {/if}
  {#snippet footer()}
    {#if !flow}
      <button class="btn" onclick={close}>{t('common.cancel')}</button>
      <button class="btn primary" disabled={!cleaned || checking} onclick={() => void next()}>{#if checking}<Spinner />{/if}{t('servers.next')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0;
  }
</style>
