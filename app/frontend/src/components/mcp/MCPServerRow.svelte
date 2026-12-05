<script lang="ts">
  import { Pencil, Trash2 } from 'lucide-svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { commandLine } from '../../lib/mcp/spec'
  import Toggle from '../Toggle.svelte'

  // One MCP server: what it is, the exact command it runs, how it is
  // doing on this machine and the tools it offers. A server this machine
  // has not approved does not run: its command is shown, with the names
  // of the secrets it would be given, beside the button that approves it.
  interface Props {
    server: MCPServerView
    /** True while a change to the servers is being made. */
    busy?: boolean
    onedit: () => void
    ontoggle: (enabled: boolean) => void
    onapprove: () => void
    ondelete: () => void
  }
  let { server, busy = false, onedit, ontoggle, onapprove, ondelete }: Props = $props()

  const spec = $derived(server.spec)
  const status = $derived(server.health.status)
  const variables = $derived(spec.env_names ?? [])
  const missing = $derived(variables.filter((name) => !server.secrets[name]))
</script>

<li>
  <header>
    <span class="name">{spec.name}</span>
    <span class="status {status}" role="status">{t(`mcp.status.${status}`)}</span>
    <span class="actions">
      <Toggle checked={spec.enabled} label={t('mcp.enabled_named', { name: spec.name })} disabled={busy} onchange={ontoggle} />
      <button class="icon-btn" disabled={busy} title={t('mcp.edit')} aria-label={t('mcp.edit_named', { name: spec.name })} onclick={onedit}><Pencil size={16} /></button>
      <button class="icon-btn danger" disabled={busy} title={t('common.delete')} aria-label={t('mcp.delete_named', { name: spec.name })} onclick={ondelete}><Trash2 size={16} /></button>
    </span>
  </header>
  {#if spec.description}<p class="form-hint">{spec.description}</p>{/if}
  <code class="command" aria-label={t('mcp.command')}>{commandLine(spec)}</code>
  {#if status === 'unapproved'}
    <div class="form-warning" role="note">
      <p>{t('mcp.unapproved')}</p>
      {#if variables.length > 0}<p>{t('mcp.unapproved_secrets', { names: variables.join(', ') })}</p>{/if}
      <button class="btn" disabled={busy} aria-label={t('mcp.approve_named', { name: spec.name })} onclick={onapprove}>{t('mcp.approve')}</button>
    </div>
  {:else if status === 'failed'}
    <p class="form-failure" role="alert">{server.health.last_error ? t('mcp.failed_because', { error: server.health.last_error }) : t('mcp.failed')}</p>
  {/if}
  {#if spec.enabled && missing.length > 0}
    <p class="form-hint">{t('mcp.secrets_missing', { names: missing.join(', ') })}</p>
  {/if}
  {#if server.tools.length > 0}
    <details>
      <summary>{t('mcp.tools_count', { count: server.tools.length })}</summary>
      <ul>
        {#each server.tools as tool (tool.id)}
          <li class="tool"><span class="tool-name">{tool.name}</span>{#if tool.description}<span class="form-hint">{tool.description}</span>{/if}</li>
        {/each}
      </ul>
    </details>
  {:else if status === 'ready'}
    <p class="form-hint">{t('mcp.tools_none')}</p>
  {/if}
</li>

<style>
  li {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .name {
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .status {
    flex: none;
    padding: 0 var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .status.ready {
    border-color: var(--success-border);
    color: var(--success);
  }
  .status.failed {
    border-color: var(--danger-border);
    color: var(--danger);
  }
  .status.unapproved {
    border-color: var(--warning-border);
    color: var(--warning);
  }
  .actions {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-left: auto;
  }
  .command {
    padding: var(--space-2);
    overflow-wrap: anywhere;
    background: var(--bg-base);
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
  .form-warning {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
  }
  .form-warning p {
    margin: 0;
  }
  .form-failure {
    margin-top: 0;
    overflow-wrap: anywhere;
  }
  summary {
    color: var(--text-muted);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: var(--space-2) 0 0;
    padding: 0;
    list-style: none;
  }
  .tool {
    display: grid;
    padding: 0;
    background: none;
    border: none;
    gap: 0;
  }
  .tool-name {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
</style>
