<script lang="ts">
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import ConnectionNotice from './components/ConnectionNotice.svelte'
  import ConnectScreen from './components/ConnectScreen.svelte'
  import LoadError, { type Way } from './components/LoadError.svelte'
  import PairingPrompt from './components/PairingPrompt.svelte'
  import SignInScreen from './components/SignInScreen.svelte'
  import Toasts from './components/Toasts.svelte'
  import { access } from './lib/access.svelte'
  import type { Backend } from './lib/api/client'
  import { connect } from './lib/api/connection'
  import { appScreens } from './lib/appScreens.svelte'
  import { takePairingCode } from './lib/connectFlow.svelte'
  import { t } from './lib/i18n'
  import { thisPC } from './lib/serverNames'
  import { keepsCards } from './lib/offline.svelte'
  import { takeSettingsLink } from './lib/route.svelte'
  import { LAST_REPO_KEY, session } from './lib/session.svelte'
  import { signInLink } from './lib/signInFlow.svelte'
  import { errorMessage } from './lib/toast.svelte'
  import Workspace from './Workspace.svelte'

  // What the window shows: the app once it is connected; the connect
  // screen in a browser that is not a paired device (it has no token, or
  // the server no longer knows the one it has); or why the server could
  // not be reached, with a way to try again. The desktop app using
  // another server is also offered its own: a server that is out of
  // reach, or has unpaired this device, must not lock it out. And a device
  // that keeps cards of the vault it used last is offered those: Work
  // offline.
  type Stage = 'loading' | 'ready' | 'failed'

  // An assistant's sign-in (the server sent the browser here) is approved
  // on a page of its own, in place of the app, which isn't started.
  const signIn = signInLink()
  // A pairing link's code is read once and taken out of the address,
  // whether or not this browser turns out to need it.
  const code = takePairingCode()
  // A settings link (BRUV Server's tray: Pair a phone…) is followed once
  // the app has loaded, after pairing this browser if it must.
  let settingsLink = takeSettingsLink()

  let stage = $state<Stage>('loading')
  let failure = $state('')
  /** What the window is connected to, or was trying to be. */
  let backend = $state.raw<Backend | null>(null)
  /** The desktop app, using a server other than its own. */
  const elsewhere = $derived(backend?.shell != null && !backend.local)
  /** The vault used last, when this device keeps cards of it to work on with the server out of reach. */
  let keptVault = $state<string | null>(null)
  const ways = $derived<Way[]>([
    ...(elsewhere ? [{ label: t('servers.use_this_computer', { name: thisPC(backend?.localName ?? '') }), run: () => void useThisComputer() }] : []),
    ...(keptVault ? [{ label: t('offline.work'), run: () => void workOffline() }] : []),
  ])

  function fail(message: string): void {
    failure = message
    stage = 'failed'
  }

  /** The server no longer knows this device. A browser pairs again; the desktop app says so. */
  function unpaired(): void {
    if (!backend?.shell) return session.signOut()
    session.close()
    fail(t('servers.error.unpaired', { name: backend.serverName, local: thisPC(backend.localName) }))
  }

  async function load(): Promise<void> {
    stage = 'loading'
    keptVault = null
    try {
      backend = await connect(unpaired)
      if (!backend) {
        session.signOut()
        return
      }
      await session.start(backend)
      stage = 'ready'
      followSettingsLink()
    } catch (error) {
      const last = localStorage.getItem(LAST_REPO_KEY)
      if (backend && (await keepsCards(backend, last))) keptVault = last
      fail(t('error.api', { error: errorMessage(error) }))
    }
  }

  function followSettingsLink(): void {
    if (!settingsLink) return
    appScreens.openSettings(settingsLink.tab)
    if (settingsLink.pair) void access.beginPairing()
    settingsLink = null
  }

  /** Opens the cards this device keeps, the server being out of reach. */
  async function workOffline(): Promise<void> {
    if (!backend || !keptVault) return
    try {
      await session.startOffline(backend, keptVault)
      stage = 'ready'
    } catch (error) {
      fail(t('offline.error.start', { error: errorMessage(error) }))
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
  if (!signIn) void load()
</script>

{#if signIn}
  <SignInScreen id={signIn} />
{:else if session.unpaired}
  <ConnectScreen {code} onpaired={() => void load()} />
{:else if stage === 'loading'}
  <p class="connecting">{t('connect.loading')}</p>
{:else if stage === 'ready'}
  <Workspace />
  <PairingPrompt />
  <ConnectionNotice />
{:else}
  <LoadError message={failure} onretry={() => void load()} {ways} />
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
