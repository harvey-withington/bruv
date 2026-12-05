<script lang="ts">
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import ConnectionNotice from './components/ConnectionNotice.svelte'
  import ConnectScreen from './components/ConnectScreen.svelte'
  import LoadError from './components/LoadError.svelte'
  import PairingPrompt from './components/PairingPrompt.svelte'
  import Toasts from './components/Toasts.svelte'
  import type { Backend } from './lib/api/client'
  import { connect } from './lib/api/connection'
  import { takePairingCode } from './lib/connectFlow.svelte'
  import { t } from './lib/i18n'
  import { session } from './lib/session.svelte'
  import { errorMessage } from './lib/toast.svelte'
  import Workspace from './Workspace.svelte'

  // What the window shows: the app once it is connected; the connect
  // screen in a browser that is not a paired device (it has no token, or
  // the server no longer knows the one it has); or why the server could
  // not be reached, with a way to try again. The desktop app using
  // another server is also offered its own: a server that is out of
  // reach, or has unpaired this device, must not lock it out.
  type Stage = 'loading' | 'ready' | 'failed'

  // A pairing link's code is read once and taken out of the address,
  // whether or not this browser turns out to need it.
  const code = takePairingCode()

  let stage = $state<Stage>('loading')
  let failure = $state('')
  /** What the window is connected to, or was trying to be. */
  let backend = $state.raw<Backend | null>(null)
  /** The desktop app, using a server other than its own. */
  const elsewhere = $derived(backend?.shell != null && !backend.local)

  function fail(message: string): void {
    failure = message
    stage = 'failed'
  }

  /** The server no longer knows this device. A browser pairs again; the desktop app says so. */
  function unpaired(): void {
    if (!backend?.shell) return session.signOut()
    session.close()
    fail(t('servers.error.unpaired', { name: backend.serverName }))
  }

  async function load(): Promise<void> {
    stage = 'loading'
    try {
      backend = await connect(unpaired)
      if (!backend) {
        session.signOut()
        return
      }
      await session.start(backend)
      stage = 'ready'
    } catch (error) {
      fail(t('error.api', { error: errorMessage(error) }))
    }
  }

  /** Goes back to the desktop app's own server. */
  async function useThisComputer(): Promise<void> {
    try {
      await backend?.shell?.updateActiveConnection('')
    } catch (error) {
      return fail(t('servers.error.use', { error: errorMessage(error) }))
    }
    await load()
  }

  session.restart = load
  void load()
</script>

{#if session.unpaired}
  <ConnectScreen {code} onpaired={() => void load()} />
{:else if stage === 'loading'}
  <p class="connecting">{t('connect.loading')}</p>
{:else if stage === 'ready'}
  <Workspace />
  <PairingPrompt />
  <ConnectionNotice />
{:else}
  <LoadError message={failure} onretry={() => void load()} otherLabel={elsewhere ? t('servers.use_this_computer') : undefined} onother={() => void useThisComputer()} />
{/if}
<ConfirmDialog />
<Toasts />

<style>
  .connecting {
    display: grid;
    place-content: center;
    height: 100%;
    margin: 0;
    color: var(--text-muted);
  }
</style>
