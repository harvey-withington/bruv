<script lang="ts">
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import LoadError from './components/LoadError.svelte'
  import Toasts from './components/Toasts.svelte'
  import { connect } from './lib/api/connection'
  import { t } from './lib/i18n'
  import { session } from './lib/session.svelte'
  import { errorMessage } from './lib/toast.svelte'
  import Workspace from './Workspace.svelte'

  async function load(): Promise<void> {
    await session.start(await connect())
  }

  let loading = $state(load())
</script>

{#await loading}
  <p class="connecting">{t('connect.loading')}</p>
{:then}
  <Workspace />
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
