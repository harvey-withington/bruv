<script lang="ts">
  import { untrack } from 'svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { uuid } from '../../lib/ids'
  import type { MCPServerList } from '../../lib/mcp/servers.svelte'
  import { blankSpec, cleaned, commandLine, specProblem } from '../../lib/mcp/spec'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import Dialog from '../Dialog.svelte'
  import MCPArgsEditor, { type ArgRow } from './MCPArgsEditor.svelte'
  import MCPEnvEditor from './MCPEnvEditor.svelte'

  // Adding an MCP server, or changing one, as 1.0's editor. The settings
  // go in the vault; the values of its environment variables never do:
  // each is kept in the keychain where BRUV runs and is sent only when
  // one has been typed. Saving approves the command, as it is shown, to
  // run there (2.0 says so under the form).
  interface Props {
    list: MCPServerList
    /** The server being changed; absent for a new one. */
    server?: MCPServerView
    onclose: () => void
  }
  let { list, server, onclose }: Props = $props()

  const id = $props.id()
  let spec = $state(untrack(() => (server ? { ...server.spec, description: server.spec.description ?? '' } : blankSpec())))
  let argRows = $state<ArgRow[]>(untrack(() => (server?.spec.args ?? []).map((value) => ({ id: uuid(), value }))))
  let names = $state<string[]>(untrack(() => [...(server?.spec.env_names ?? [])]))
  let values = $state<Record<string, string>>({})
  let busy = $state(false)

  const taken = $derived(list.servers.map((each) => each.spec.name).filter((name) => name !== server?.spec.name))
  const next = $derived(cleaned({ ...spec, args: argRows.map((row) => row.value), env_names: names }))
  const kept = (name: string): boolean => list.servers.find((each) => each.spec.name === server?.spec.name)?.secrets[name] === true

  async function save(): Promise<void> {
    if (busy) return
    const problem = specProblem(next, taken)
    if (problem) {
      showToast(t(problem), 'error')
      return
    }
    busy = true
    try {
      await list.save(next, server === undefined)
      await list.saveSecrets(next.name, Object.fromEntries(names.map((name) => [name, values[name] ?? ''])))
      showToast(t('mcp.save_success'), 'success')
      onclose()
    } catch (error) {
      showToast(t('mcp.error.save', { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }

  async function forget(name: string): Promise<void> {
    busy = true
    try {
      await list.clearSecret(next.name, name)
    } catch (error) {
      showToast(t('mcp.error.secret', { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t(server ? 'mcp.edit_title' : 'mcp.add_title')} size="medium" {onclose} onenter={(event) => (event.target instanceof HTMLElement && event.target.dataset.enterAdds !== undefined ? false : void save())}>
  <div class="editor">
    <div class="field-row">
      <label class="field-label" for="{id}-name">{t('mcp.field_name')}</label>
      <input id="{id}-name" class="field-input" type="text" autocomplete="off" spellcheck="false" placeholder={t('mcp.field_name_placeholder')} disabled={server !== undefined} bind:value={spec.name} data-autofocus />
      {#if server}<span class="field-hint">{t('mcp.field_name_locked')}</span>{/if}
    </div>

    <div class="field-row">
      <label class="field-label" for="{id}-description">{t('mcp.field_description')}</label>
      <input id="{id}-description" class="field-input" type="text" autocomplete="off" placeholder={t('mcp.field_description_placeholder')} bind:value={spec.description} />
    </div>

    <div class="field-row">
      <label class="field-label" for="{id}-command">{t('mcp.field_command')}</label>
      <input id="{id}-command" class="field-input mono" type="text" autocomplete="off" spellcheck="false" placeholder="npx" bind:value={spec.command} />
      <span class="field-hint">{t('mcp.field_command_hint')}</span>
    </div>

    <div class="field-row">
      <span class="field-label">{t('mcp.field_args')}</span>
      <MCPArgsEditor bind:rows={argRows} />
    </div>

    <div class="field-row">
      <span class="field-label">{t('mcp.field_env_names')}</span>
      <MCPEnvEditor bind:names bind:values {kept} {busy} onforget={(name) => void forget(name)} />
      <span class="field-hint">{t('mcp.field_env_hint')}</span>
      {#if names.length > 0 && !list.secretsAvailable}
        <p class="form-warning" role="note">{t('mcp.secrets_unavailable')}</p>
      {/if}
    </div>

    <div class="field-row">
      <label class="toggle-row">
        <input type="checkbox" bind:checked={spec.enabled} />
        <span>{t('mcp.field_enabled')}</span>
      </label>
    </div>

    {#if commandLine(next)}
      <p class="form-warning approves" role="note">{t('mcp.save_approves')} <code>{commandLine(next)}</code></p>
    {/if}
  </div>
  {#snippet footer()}
    <button class="foot-btn ghost" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="foot-btn primary" type="button" disabled={busy} onclick={() => void save()}>{t('common.save')}</button>
  {/snippet}
</Dialog>

<style>
  .editor {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .field-row {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .field-label {
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-muted);
  }
  .field-input {
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-primary);
    font-size: 13px;
    width: 100%;
  }
  .field-input:focus {
    outline: none;
    border-color: var(--accent);
  }
  .field-input.mono {
    font-family: var(--font-mono);
    font-size: 12px;
  }
  .field-input:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .field-hint {
    font-size: 10px;
    color: var(--text-muted);
    font-style: italic;
  }
  .toggle-row {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    cursor: pointer;
  }
  .approves code {
    overflow-wrap: anywhere;
    font-family: var(--font-mono);
  }
  .foot-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 6px 14px;
    font-size: 12px;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    color: var(--text-primary);
    cursor: pointer;
  }
  .foot-btn.ghost {
    background: transparent;
  }
  .foot-btn.ghost:hover {
    background: var(--bg-hover);
  }
  .foot-btn.primary {
    background: var(--accent);
    color: var(--on-color);
    border-color: var(--accent);
  }
  .foot-btn.primary:hover:not(:disabled) {
    filter: brightness(1.1);
  }
  .foot-btn:disabled {
    opacity: 0.6;
    cursor: default;
  }
</style>
