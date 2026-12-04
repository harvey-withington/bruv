<script lang="ts">
  import LoadError from './components/LoadError.svelte'
  import ServerStatus from './components/ServerStatus.svelte'
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import Toasts from './components/Toasts.svelte'
  import DesktopShell from './desktop/DesktopShell.svelte'
  import { connect } from './lib/api/connection'
  import type { BuildInfo } from './lib/api/contract.gen'
  import { t } from './lib/i18n'
  import { errorMessage } from './lib/toast.svelte'
  import { viewport } from './lib/viewport.svelte'
  import MobileShell from './mobile/MobileShell.svelte'

  async function load(): Promise<BuildInfo> {
    const backend = await connect()
    return backend.server.getBuildInfo()
  }

  let loading = $state(load())
  const Shell = $derived(viewport.layout === 'phone' ? MobileShell : DesktopShell)
</script>

{#await loading}
  <p class="connecting">{t('connect.loading')}</p>
{:then build}
  <Shell>
    <ServerStatus {build} />
  </Shell>
{:catch error}
  <LoadError message={t('error.api', { error: errorMessage(error) })} onretry={() => (loading = load())} />
{/await}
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
