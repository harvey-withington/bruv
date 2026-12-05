<script lang="ts">
  import { Plus, RotateCw } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { commandLine } from '../../lib/mcp/spec'
  import { session } from '../../lib/session.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import LoadError from '../LoadError.svelte'
  import Spinner from '../Spinner.svelte'
  import MCPServerDialog from './MCPServerDialog.svelte'
  import MCPServerRow from './MCPServerRow.svelte'

  // Settings, MCP servers: the programs whose tools the open vault's
  // agents may be given. The list is the vault's, and travels with it;
  // whether each may run is this machine's own decision, made by
  // approving the exact command it runs.
  const list = $derived(session.vault?.mcp ?? null)
  let busy = $state(false)
  /** The name of the server being changed, '' for a new one; null while the editor is shut. */
  let editing = $state<string | null>(null)
  const edited = $derived(list?.servers.find((each) => each.spec.name === editing))

  $effect(() => {
    const store = list
    untrack(() => void store?.load())
  })

  /** Makes a change to the servers, saying so if it could not be made. */
  async function change(failureKey: string, work: () => Promise<void>): Promise<void> {
    busy = true
    try {
      await work()
    } catch (error) {
      showToast(t(failureKey, { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }

  /** Switching a server on approves its command here, so the command is shown first. */
  async function toggle(server: MCPServerView, enabled: boolean): Promise<void> {
    if (!list) return
    if (enabled && !(await askConfirm({ title: t('mcp.enable_title', { name: server.spec.name }), message: t('mcp.enable_message', { command: commandLine(server.spec) }), confirmLabel: t('mcp.enable'), danger: false }))) return
    await change('mcp.error.save', () => list.save({ ...server.spec, enabled }, false))
  }

  async function approve(server: MCPServerView): Promise<void> {
    if (!list) return
    const names = (server.spec.env_names ?? []).join(', ')
    const message = t(names ? 'mcp.approve_message_secrets' : 'mcp.approve_message', { command: commandLine(server.spec), names })
    if (!(await askConfirm({ title: t('mcp.approve_title', { name: server.spec.name }), message, confirmLabel: t('mcp.approve'), danger: false }))) return
    await change('mcp.error.approve', () => list.approve(server))
  }

  async function remove(server: MCPServerView): Promise<void> {
    if (!list) return
    if (!(await askConfirm({ title: t('mcp.delete_title', { name: server.spec.name }), message: t('mcp.delete_message'), confirmLabel: t('common.delete') }))) return
    await change('mcp.error.delete', () => list.remove(server.spec.name))
  }
</script>

{#if !list}
  <p class="empty-note">{t('mcp.no_vault')}</p>
{:else if list.state === 'error'}
  <LoadError message={t('mcp.error.load', { error: list.error })} onretry={() => void list.load()} />
{:else if list.state !== 'ready'}
  <p class="empty-note">{t('common.loading')}</p>
{:else}
  <p class="form-hint">{t('mcp.intro')}</p>
  {#if !list.secretsAvailable}
    <p class="form-warning" role="note">{t('mcp.secrets_unavailable')}</p>
  {/if}
  <div class="bar">
    <button class="btn" disabled={busy} onclick={() => (editing = '')}><Plus size={16} />{t('mcp.add')}</button>
    <button class="btn" disabled={busy || list.starting || list.servers.length === 0} title={t(list.servers.length === 0 ? 'mcp.restart_none' : 'mcp.restart_hint')} onclick={() => void change('mcp.error.restart', () => list.restart())}><RotateCw size={16} />{t('mcp.restart')}</button>
    {#if list.starting}<span class="form-hint starting" role="status"><Spinner />{t('mcp.starting')}</span>{/if}
  </div>
  {#if list.servers.length === 0}
    <p class="empty-note">{t('mcp.none')}</p>
  {:else}
    <ul aria-label={t('mcp.title')}>
      {#each list.servers as server (server.spec.name)}
        <MCPServerRow {server} {busy} onedit={() => (editing = server.spec.name)} ontoggle={(enabled) => void toggle(server, enabled)} onapprove={() => void approve(server)} ondelete={() => void remove(server)} />
      {/each}
    </ul>
  {/if}
  {#if editing !== null && (editing === '' || edited)}
    <MCPServerDialog {list} server={edited} onclose={() => (editing = null)} />
  {/if}
{/if}

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-3) 0;
  }
  .starting {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
  }
  ul {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
