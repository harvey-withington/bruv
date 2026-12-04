<script lang="ts">
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import ConnectionNotice from './components/ConnectionNotice.svelte'
  import ConnectScreen from './components/ConnectScreen.svelte'
  import LoadError from './components/LoadError.svelte'
  import PairingPrompt from './components/PairingPrompt.svelte'
  import Toasts from './components/Toasts.svelte'
  import { connect } from './lib/api/connection'
  import { takePairingCode } from './lib/connectFlow.svelte'
  import { t } from './lib/i18n'
  import { session } from './lib/session.svelte'
  import { errorMessage } from './lib/toast.svelte'
  import Workspace from './Workspace.svelte'

  // What the window shows: the app once it is connected; the connect
  // screen in a browser that is not a paired device (it has no token, or
  // the server no longer knows the one it has); or why the server could
  // not be reached, with a way to try again.
  type Stage = 'loading' | 'ready' | 'failed'

  // A pairing link's code is read once and taken out of the address,
  // whether or not this browser turns out to need it.
  const code = takePairingCode()

  let stage = $state<Stage>('loading')
  let failure = $state('')

  async function load(): Promise<void> {
    stage = 'loading'
    try {
      const backend = await connect(() => session.signOut())
      if (!backend) {
        session.signOut()
        return
      }
      await session.start(backend)
      stage = 'ready'
    } catch (error) {
      failure = errorMessage(error)
      stage = 'failed'
    }
  }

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
  <LoadError message={t('error.api', { error: failure })} onretry={() => void load()} />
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
