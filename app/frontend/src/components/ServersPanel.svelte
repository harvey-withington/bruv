<script lang="ts">
  import { Monitor, Pencil, Plus, Server, Trash2 } from 'lucide-svelte'
  import { onMount } from 'svelte'
  import type { ConnectionInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { ServerList } from '../lib/servers.svelte'
  import { session } from '../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import { showToast } from '../lib/toast.svelte'
  import AddServerDialog from './AddServerDialog.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import LoadError from './LoadError.svelte'
  import Spinner from './Spinner.svelte'

  // Which BRUV the desktop app is using: the one inside it, with the
  // vaults on this computer, or another BRUV Server it has been paired
  // with. Self-contained, like the other panels: it reads and changes
  // the list through the desktop shell. A browser has no list (it uses
  // the server whose address it has open), so there the panel says so and
  // its Add stays, disabled.
  interface Props {
    /** Whether the settings dialog's search leaves the panel on show. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()
  const servers = new ServerList(session.shell, () => session.restart(), undefined, (id, name) => session.renamed(id, name))
  let adding = $state(false)
  let renaming = $state<string | null>(null)

  onMount(() => void servers.load())

  function rename(server: ConnectionInfo, name: string): void {
    renaming = null
    if (name && name !== server.name) void servers.rename(server.id, name)
  }

  async function remove(server: ConnectionInfo): Promise<void> {
    const sure = await askConfirm({
      title: t('servers.remove_title', { name: server.name }),
      message: t(servers.active === server.id ? 'servers.remove_active' : 'servers.remove_message'),
      confirmLabel: t('servers.remove'),
    })
    if (sure) await servers.remove(server.id)
  }

  function added(server: ConnectionInfo): void {
    showToast(t('servers.added', { name: server.name }), 'success')
  }
</script>

{#snippet useButton(id: string, name: string)}
  {#if servers.active === id}
    <span class="mark">{t('servers.in_use')}</span>
  {:else}
    <button class="btn" disabled={servers.switching !== null} aria-label={t('servers.use_named', { name })} onclick={() => void servers.use(id)}>
      {#if servers.switching === id}<Spinner />{/if}{t('servers.use')}
    </button>
  {/if}
{/snippet}

{#if visible('servers')}
<div class="servers">
  <div class="top">
    <p class="form-hint">{t(servers.available ? 'servers.intro' : 'servers.browser_only', { url: session.serverUrl })}</p>
    <button class="btn primary" disabled={!servers.available} onclick={() => (adding = true)}><Plus size={16} />{t('servers.add')}</button>
  </div>

  {#if servers.state === 'failed'}
    <LoadError message={t('servers.error.load', { error: servers.error })} onretry={() => void servers.load()} />
  {:else if servers.state === 'loading'}
    <p class="form-hint">{t('common.loading')}</p>
  {:else if servers.state === 'ready'}
    <ul>
      <li>
        <Monitor size={18} />
        <div class="grow">
          <strong>{session.localPlace}</strong>
          <span class="where">{t('servers.this_computer_hint')}</span>
        </div>
        {@render useButton('', session.localPlace)}
      </li>
      {#each servers.servers as server (server.id)}
        <li>
          <Server size={18} />
          <div class="grow">
            {#if renaming === server.id}
              <InlineEdit value={server.name} label={t('servers.name')} oncommit={(name) => rename(server, name)} oncancel={() => (renaming = null)} />
            {:else}
              <strong>{server.name}</strong>
            {/if}
            <span class="where">{server.url}</span>
          </div>
          {@render useButton(server.id, server.name)}
          <button class="icon-btn" title={t('servers.rename')} aria-label={t('servers.rename_named', { name: server.name })} onclick={() => (renaming = server.id)}><Pencil size={16} /></button>
          <button class="icon-btn danger" title={t('servers.remove_hint')} aria-label={t('servers.remove_named', { name: server.name })} onclick={() => void remove(server)}><Trash2 size={16} /></button>
        </li>
      {/each}
    </ul>
    {#if servers.servers.length === 0}
      <p class="form-hint">{t('servers.none')}</p>
    {/if}
  {/if}
</div>
{/if}

{#if adding}
  <AddServerDialog {servers} onadded={added} onclose={() => (adding = false)} />
{/if}

<style>
  .servers {
    display: grid;
    gap: var(--space-3);
  }
  .top {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    align-items: center;
    justify-content: space-between;
  }
  .top .form-hint {
    flex: 1;
    min-width: 200px;
  }
  p {
    margin: 0;
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
  }
  .grow {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
  }
  strong {
    color: var(--text-primary);
    overflow-wrap: anywhere;
  }
  .where {
    overflow: hidden;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mark {
    padding: 0 var(--space-2);
    background: var(--accent-glow-3);
    border-radius: 999px;
    color: var(--text-primary);
    font-size: var(--text-sm);
  }
</style>
