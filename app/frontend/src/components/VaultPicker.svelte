<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { onMount, untrack } from 'svelte'
  import type { ConnectionInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { ServerList } from '../lib/servers.svelte'
  import { serverLabel } from '../lib/serverLabel'
  import { session } from '../lib/session.svelte'
  import { showToast } from '../lib/toast.svelte'
  import AddServerDialog from './AddServerDialog.svelte'
  import AddVaultDialog from './AddVaultDialog.svelte'
  import Dialog from './Dialog.svelte'
  import PickerServer from './PickerServer.svelte'
  import PickerVaultRow from './PickerVaultRow.svelte'

  // 1.0's connection & repo picker, with vaults: every server this app
  // knows, and under the one in use its vaults, to open, turn off or on,
  // rename and remove (the folder stays). A saved server can be used,
  // renamed and forgotten, and another added. In a browser there is only
  // the server whose address it has open; Add a server stays, disabled,
  // saying why.
  interface Props {
    onclose: () => void
    /** Opens straight onto adding a vault or a server (the first-run welcome's buttons). */
    start?: 'vault' | 'server'
  }
  let { onclose, start }: Props = $props()

  const servers = new ServerList(session.shell, () => session.restart())
  let addingVault = $state(untrack(() => start === 'vault'))
  let addingServer = $state(untrack(() => start === 'server') && servers.available)

  onMount(() => void servers.load())

  const here = $derived(serverLabel())

  async function forget(server: ConnectionInfo): Promise<void> {
    const sure = await askConfirm({
      title: t('servers.remove_title', { name: server.name }),
      message: t(servers.active === server.id ? 'servers.remove_active' : 'servers.remove_message'),
      confirmLabel: t('servers.remove'),
    })
    if (sure) await servers.remove(server.id)
  }
</script>

{#snippet vaults()}
  {#each session.repos as repo (repo.id)}
    <PickerVaultRow {repo} onopened={onclose} />
  {:else}
    <p class="empty">{t('picker.none')}</p>
  {/each}
{/snippet}

{#snippet elsewhere()}
  <p class="empty">{t('picker.other_server')}</p>
{/snippet}

<Dialog title={t('picker.title')} size="small" {onclose}>
  <div class="tree">
    {#if servers.available}
      <PickerServer name={t('servers.local')} local active={servers.active === ''} count={servers.active === '' ? session.repos.length : null} onadd={servers.active === '' ? () => (addingVault = true) : undefined} onuse={() => void servers.use('')} switching={servers.switching === ''}>
        {@render (servers.active === '' ? vaults : elsewhere)()}
      </PickerServer>
      {#each servers.servers as server (server.id)}
        {@const active = servers.active === server.id}
        <PickerServer
          name={server.name}
          local={false}
          {active}
          count={active ? session.repos.length : null}
          onadd={active ? () => (addingVault = true) : undefined}
          onuse={() => void servers.use(server.id)}
          switching={servers.switching === server.id}
          onrename={(name) => void servers.rename(server.id, name)}
          onremove={() => void forget(server)}
        >
          {@render (active ? vaults : elsewhere)()}
        </PickerServer>
      {/each}
    {:else}
      <PickerServer name={here} local={false} active count={session.repos.length} onadd={() => (addingVault = true)}>
        {@render vaults()}
      </PickerServer>
    {/if}
    <button class="add-server" disabled={!servers.available} title={servers.available ? undefined : t('servers.browser_only', { url: session.serverUrl })} onclick={() => (addingServer = true)}>
      <Plus size={14} />{t('picker.add_server')}
    </button>
    {#if !servers.available}
      <p class="form-hint">{t('servers.browser_only', { url: session.serverUrl })}</p>
    {/if}
  </div>
</Dialog>

{#if addingVault}
  <AddVaultDialog
    local={session.local}
    oncreate={async (draft) => {
      const repo = await session.createRepo(draft)
      showToast(t('vault.added', { name: repo.name }), 'success')
      return repo
    }}
    onclose={() => (addingVault = false)}
  />
{/if}

{#if addingServer}
  <AddServerDialog {servers} onadded={(server) => showToast(t('servers.added', { name: server.name }), 'success')} onclose={() => (addingServer = false)} />
{/if}

<style>
  .tree {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .empty {
    margin: 0;
    padding: 0.4rem;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .add-server {
    display: inline-flex;
    align-self: flex-start;
    align-items: center;
    gap: 0.4rem;
    margin-top: 0.5rem;
    padding: 0.55rem 0.95rem;
    background: transparent;
    border: 1px dashed var(--accent);
    border-radius: 8px;
    color: var(--accent);
    font-weight: 500;
    cursor: pointer;
  }
  .add-server:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent) 8%, transparent);
  }
  .add-server:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .form-hint {
    margin: 0;
  }
</style>
