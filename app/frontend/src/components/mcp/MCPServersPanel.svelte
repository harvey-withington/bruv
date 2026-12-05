<script lang="ts">
  import { Plus, RefreshCw } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { commandLine } from '../../lib/mcp/spec'
  import { session } from '../../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import LoadError from '../LoadError.svelte'
  import Spinner from '../Spinner.svelte'
  import MCPServerDialog from './MCPServerDialog.svelte'
  import MCPServerRow from './MCPServerRow.svelte'

  // Settings, MCP servers: 1.0's MCP servers dialog, as a tab. The list is
  // the vault's and travels with it; whether each may run is decided
  // where BRUV runs, by approving the exact command. 1.0's header (title,
  // the add button, close) is the tab's top row here; Restart all is 2.0's
  // (the server restarts every server at once, not one).
  interface Props {
    /** The dialog's search. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()

  const list = $derived(session.vault?.mcp ?? null)
  let busy = $state(false)
  /** The name of the server being changed, '' for a new one; null while the editor is shut. */
  let editing = $state<string | null>(null)
  const edited = $derived(list?.servers.find((each) => each.spec.name === editing))

  $effect(() => {
    const store = list
    untrack(() => void store?.load())
  })

  /** Makes a change to the servers, saying so, or saying it could not be made. */
  async function change(successKey: string | null, failureKey: string, work: () => Promise<void>): Promise<void> {
    busy = true
    try {
      await work()
      if (successKey) showToast(t(successKey), 'success')
    } catch (error) {
      showToast(t(failureKey, { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }

  /** Switching a server on runs its command, so the command is shown first (1.0's one-message confirm); switching it off is one click. */
  async function toggle(server: MCPServerView, enabled: boolean): Promise<void> {
    if (!list) return
    const { name } = server.spec
    if (enabled && !(await askConfirm({ message: t('mcp.enable_confirm', { name, command: commandLine(server.spec) }) }))) return
    await change(null, 'mcp.error.save', () => list.save({ ...server.spec, enabled }, false))
  }

  async function approve(server: MCPServerView): Promise<void> {
    if (!list) return
    const names = server.spec.env_names ?? []
    const env = names.length > 0 ? t('mcp.approve_env', { names: names.join(', ') }) : ''
    if (!(await askConfirm({ message: t('mcp.approve_confirm', { name: server.spec.name, command: commandLine(server.spec), env }) }))) return
    await change('mcp.approve_success', 'mcp.error.approve', () => list.approve(server))
  }

  async function remove(server: MCPServerView): Promise<void> {
    if (!list) return
    if (!(await askConfirm({ message: t('mcp.delete_confirm', { name: server.spec.name }) }))) return
    await change('mcp.delete_success', 'mcp.error.delete', () => list.remove(server.spec.name))
  }
</script>

{#if visible('mcp_servers')}
  {#if !list}
    <p class="intro">{t('mcp.no_vault')}</p>
  {:else if list.state === 'error'}
    <LoadError message={t('mcp.error.load', { error: list.error })} onretry={() => void list.load()} />
  {:else}
    <div class="mcp">
      <div class="header-actions">
        {#if list.starting}<span class="muted starting" role="status"><Spinner />{t('mcp.starting')}</span>{/if}
        <button class="small-btn" disabled={busy || list.starting || list.servers.length === 0} title={t(list.servers.length === 0 ? 'mcp.restart_none' : 'mcp.restart_hint')} onclick={() => void change('mcp.restart_success', 'mcp.error.restart', () => list.restart())}><RefreshCw size={12} />{t('mcp.restart_all')}</button>
        <button class="icon-btn" disabled={busy} title={t('mcp.add')} aria-label={t('mcp.add')} onclick={() => (editing = '')}><Plus size={16} /></button>
      </div>
      <p class="intro">{t('mcp.intro')}</p>
      {#if !list.secretsAvailable}
        <p class="form-warning" role="note">{t('mcp.secrets_unavailable')}</p>
      {/if}

      {#if list.state !== 'ready'}
        <p class="muted">{t('common.loading')}</p>
      {:else if list.servers.length === 0}
        <div class="empty-state">
          <p>{t('mcp.empty_title')}</p>
          <p class="muted">{t('mcp.empty_subtitle')}</p>
          <button class="primary-btn" disabled={busy} onclick={() => (editing = '')}><Plus size={14} /> {t('mcp.add_first')}</button>
        </div>
      {:else}
        <ul class="server-list" aria-label={t('mcp.title')}>
          {#each list.servers as server (server.spec.name)}
            <MCPServerRow {server} {busy} onedit={() => (editing = server.spec.name)} ontoggle={(enabled) => void toggle(server, enabled)} onapprove={() => void approve(server)} ondelete={() => void remove(server)} />
          {/each}
        </ul>
      {/if}
    </div>
    {#if editing !== null && (editing === '' || edited)}
      <MCPServerDialog {list} server={edited} onclose={() => (editing = null)} />
    {/if}
  {/if}
{/if}

<style>
  .mcp {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .header-actions {
    display: flex;
    gap: 4px;
    align-items: center;
    justify-content: flex-end;
  }
  .intro {
    font-size: 12px;
    color: var(--text-muted);
    margin: 0;
    line-height: 1.5;
  }
  .muted {
    color: var(--text-muted);
    font-size: 12px;
    margin: 0;
  }
  .starting {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-right: auto;
  }
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 24px 0;
    text-align: center;
  }
  .empty-state p {
    margin: 0;
    font-size: 13px;
  }
  .server-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .small-btn,
  .primary-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    color: var(--text-primary);
    cursor: pointer;
  }
  .small-btn {
    padding: 4px 10px;
    font-size: 11px;
    background: transparent;
  }
  .small-btn:hover:not(:disabled) {
    background: var(--bg-hover);
  }
  .primary-btn {
    padding: 6px 14px;
    font-size: 12px;
    background: var(--accent);
    color: var(--on-color);
    border-color: var(--accent);
  }
  .primary-btn:hover:not(:disabled) {
    filter: brightness(1.1);
  }
  .small-btn:disabled,
  .primary-btn:disabled {
    opacity: 0.6;
    cursor: default;
  }
</style>
