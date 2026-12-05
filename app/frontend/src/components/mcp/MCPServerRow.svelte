<script lang="ts">
  import { Check, CircleAlert, Pencil, Power, PowerOff, Trash2 } from 'lucide-svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import MCPUnapprovedNotice from './MCPUnapprovedNotice.svelte'

  // One MCP server, as 1.0's row: its name, health and tool count, what it
  // is for, why it isn't running, and the tools it offers; switch it on or
  // off, edit or delete it. A switched-on server with an environment
  // variable that has no value kept says so (1.0 didn't).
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
  const missing = $derived((spec.env_names ?? []).filter((name) => !server.secrets[name]))
</script>

<li class="server-row" class:disabled={!spec.enabled}>
  <div class="server-main">
    <div class="server-name-row">
      <span class="server-name">{spec.name}</span>
      <span class="health-badge health-{status}" role="status">
        {#if status === 'ready'}
          <Check size={10} />
        {:else if status === 'failed'}
          <CircleAlert size={10} />
        {/if}
        {t(`mcp.health.${status}`)}
      </span>
      {#if server.health.tool_count > 0}
        <span class="tool-count">{t('mcp.tool_count', { count: server.health.tool_count })}</span>
      {/if}
    </div>
    {#if spec.description}
      <p class="server-description">{spec.description}</p>
    {/if}
    {#if status === 'unapproved'}
      <MCPUnapprovedNotice name={spec.name} {busy} {onapprove} />
    {/if}
    {#if server.health.last_error}
      <p class="server-error">{server.health.last_error}</p>
    {/if}
    {#if spec.enabled && missing.length > 0}
      <p class="server-description">{t('mcp.secrets_missing', { names: missing.join(', ') })}</p>
    {/if}
    {#if server.tools.length > 0}
      <details class="tools-disclosure">
        <summary>{t('mcp.show_tools')}</summary>
        <ul class="tool-list">
          {#each server.tools as tool (tool.id)}
            <li>
              <code>{tool.name}</code>
              {#if tool.description}
                <span class="tool-description">— {tool.description}</span>
              {/if}
            </li>
          {/each}
        </ul>
      </details>
    {/if}
  </div>
  <div class="server-actions">
    <button class="row-btn" disabled={busy} title={t(spec.enabled ? 'mcp.disable' : 'mcp.enable')} aria-label={t(spec.enabled ? 'mcp.disable_named' : 'mcp.enable_named', { name: spec.name })} onclick={() => ontoggle(!spec.enabled)}>
      {#if spec.enabled}<Power size={13} />{:else}<PowerOff size={13} />{/if}
    </button>
    <button class="row-btn" disabled={busy} title={t('mcp.edit')} aria-label={t('mcp.edit_named', { name: spec.name })} onclick={onedit}><Pencil size={13} /></button>
    <button class="row-btn danger" disabled={busy} title={t('common.delete')} aria-label={t('mcp.delete_named', { name: spec.name })} onclick={ondelete}><Trash2 size={13} /></button>
  </div>
</li>

<style>
  .server-row {
    display: flex;
    gap: 10px;
    align-items: flex-start;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .server-row.disabled {
    opacity: 0.6;
  }
  .server-main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .server-name-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .server-name {
    font-size: 13px;
    font-weight: 600;
  }
  .server-description {
    font-size: 11px;
    color: var(--text-muted);
    margin: 0;
    line-height: 1.4;
  }
  .server-error {
    font-size: 11px;
    color: var(--danger);
    margin: 2px 0 0;
    font-family: var(--font-mono);
    word-break: break-word;
  }
  .tool-count {
    font-size: 10px;
    color: var(--text-muted);
    padding: 1px 6px;
    background: var(--bg-elevated);
    border-radius: 4px;
  }
  .health-badge {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 10px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    padding: 1px 6px;
    border-radius: 4px;
  }
  .health-ready {
    color: var(--text-primary);
    background: color-mix(in srgb, var(--accent) 20%, transparent);
  }
  .health-starting,
  .health-restarting,
  .health-disabled {
    color: var(--text-muted);
    background: var(--bg-elevated);
  }
  .health-failed {
    color: var(--on-color);
    background: var(--danger);
  }
  .health-unapproved {
    color: var(--on-color);
    background: var(--warning);
  }
  .tools-disclosure {
    margin-top: 6px;
    font-size: 11px;
    color: var(--text-muted);
  }
  .tools-disclosure summary {
    cursor: pointer;
    user-select: none;
    padding: 2px 0;
  }
  .tool-list {
    list-style: none;
    margin: 4px 0 0 8px;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 160px;
    overflow-y: auto;
  }
  .tool-list li {
    font-size: 11px;
    line-height: 1.4;
  }
  .tool-list code {
    font-family: var(--font-mono);
    color: var(--text-primary);
  }
  .tool-description {
    color: var(--text-muted);
  }
  .server-actions {
    display: flex;
    gap: 3px;
    flex-shrink: 0;
  }
  .row-btn {
    background: none;
    border: none;
    cursor: pointer;
    color: var(--text-muted);
    padding: 4px;
    border-radius: 4px;
    line-height: 1;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .row-btn:hover:not(:disabled) {
    color: var(--text-primary);
    background: var(--bg-hover);
  }
  .row-btn.danger:hover:not(:disabled) {
    color: var(--danger);
  }
  .row-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
