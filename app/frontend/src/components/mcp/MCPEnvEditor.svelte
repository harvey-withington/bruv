<script lang="ts">
  import { Plus, X } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import { showToast } from '../../lib/toast.svelte'

  // An MCP server's environment variables, as 1.0 edits them: each name
  // with whether a value is kept, a value field (never filled in: a kept
  // value is never shown), and a field to add another name. Values are
  // sent only on Save. Forget is 2.0's: it removes a kept value at once.
  interface Props {
    names: string[]
    /** The values typed, by name; sent on Save. */
    values: Record<string, string>
    /** Whether a value is kept for the name. */
    kept: (name: string) => boolean
    busy?: boolean
    onforget: (name: string) => void
  }
  let { names = $bindable(), values = $bindable(), kept, busy = false, onforget }: Props = $props()

  let adding = $state('')

  function add(): void {
    const name = adding.trim()
    if (!name) return
    if (names.includes(name)) {
      showToast(t('mcp.error_duplicate_env'), 'error')
      return
    }
    names = [...names, name]
    adding = ''
  }

  function remove(name: string): void {
    names = names.filter((each) => each !== name)
    const { [name]: _dropped, ...rest } = values
    values = rest
  }
</script>

<div class="env-list">
  {#each names as name (name)}
    <div class="env-row">
      <div class="env-name-group">
        <code class="env-name">{name}</code>
        {#if values[name]}
          <span class="secret-status pending">{t('mcp.secret_pending')}</span>
        {:else if kept(name)}
          <span class="secret-status set">{t('mcp.secret_set')}</span>
          <button class="forget" type="button" disabled={busy} title={t('mcp.secret_forget_hint')} aria-label={t('mcp.secret_forget_named', { name })} onclick={() => onforget(name)}>{t('mcp.secret_forget')}</button>
        {:else}
          <span class="secret-status unset">{t('mcp.secret_unset')}</span>
        {/if}
        <button class="row-btn danger" type="button" aria-label={t('mcp.remove_env')} onclick={() => remove(name)}><X size={11} /></button>
      </div>
      <input type="password" class="field-input mono" autocomplete="off" aria-label={t('mcp.secret_value', { name })} placeholder={t(kept(name) ? 'mcp.secret_placeholder_set' : 'mcp.secret_placeholder_empty')} bind:value={values[name]} />
    </div>
  {/each}
  <div class="add-row">
    <input
      class="field-input mono"
      type="text"
      autocomplete="off"
      spellcheck="false"
      aria-label={t('mcp.field_env_names')}
      placeholder={t('mcp.env_name_placeholder')}
      bind:value={adding}
      data-enter-adds
      onkeydown={(event) => {
        if (event.key !== 'Enter') return
        event.preventDefault()
        add()
      }}
    />
    <button class="small-btn" type="button" onclick={add}><Plus size={12} /> {t('common.add')}</button>
  </div>
</div>

<style>
  .env-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .env-row {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .env-name-group {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .env-name {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text-primary);
  }
  .secret-status {
    font-size: 9px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    padding: 1px 5px;
    border-radius: 3px;
    margin-left: auto;
    margin-right: 2px;
  }
  .secret-status.set {
    color: var(--text-primary);
    background: color-mix(in srgb, var(--accent) 20%, transparent);
  }
  .secret-status.unset {
    color: var(--text-muted);
    background: var(--bg-elevated);
  }
  .secret-status.pending {
    color: var(--on-color);
    background: var(--warning);
  }
  .forget {
    background: none;
    border: none;
    color: var(--accent);
    font-size: 11px;
    cursor: pointer;
    padding: 0 2px;
  }
  .forget:disabled {
    opacity: 0.6;
    cursor: default;
  }
  .add-row {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  .field-input {
    width: 100%;
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-primary);
    font-size: 13px;
    min-width: 0;
  }
  .add-row .field-input {
    flex: 1;
  }
  .field-input:focus {
    outline: none;
    border-color: var(--accent);
  }
  .mono {
    font-family: var(--font-mono);
    font-size: 12px;
  }
  .row-btn {
    background: none;
    border: none;
    cursor: pointer;
    color: var(--text-muted);
    padding: 2px;
    border-radius: 4px;
    line-height: 1;
    display: flex;
    align-items: center;
  }
  .row-btn.danger:hover {
    color: var(--danger);
    background: var(--bg-hover);
  }
  .small-btn {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    gap: 5px;
    padding: 4px 10px;
    font-size: 11px;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-primary);
    cursor: pointer;
  }
  .small-btn:hover {
    background: var(--bg-hover);
  }
</style>
