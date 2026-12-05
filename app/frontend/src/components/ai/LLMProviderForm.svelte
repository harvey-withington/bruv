<script lang="ts">
  import { untrack } from 'svelte'
  import type { ProviderInfo } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { accountProblem, blankFields, forgetsKey, type AccountFields } from '../../lib/llm/account'
  import type { ProviderDraft } from '../../lib/llm/settings.svelte'
  import SecretField from '../SecretField.svelte'

  // A provider account's fields, as 1.0's: for a new one (with `oncreate`,
  // and Add and Cancel) or one in the list (`account`), whose fields are
  // the settings' working copy and are saved with the dialog. The API key
  // is write-only: a saved one is never shown, only said to be there, and
  // one is sent only when it has been typed.
  interface Props {
    kinds: readonly ProviderInfo[]
    /** The provider being changed; absent for a new one. */
    account?: ProviderDraft
    /** Forgets the saved key on Save. */
    onforget?: () => void
    /** Adds the new provider to the list; the form then closes itself. */
    oncreate?: (fields: AccountFields) => void
    oncancel?: () => void
  }
  let { kinds, account, onforget, oncreate, oncancel }: Props = $props()

  const id = $props.id()
  let blank = $state(untrack(() => blankFields(kinds[0]?.kind ?? 'anthropic')))
  const fields = $derived(account?.fields ?? blank)
  let inside = $state(false)

  const kind = $derived(kinds.find((candidate) => candidate.kind === fields.provider))
  const saved = $derived(account?.saved ?? null)
  const problem = $derived(accountProblem(fields, kind, account !== undefined))
  const keyState = $derived.by(() => {
    if (account?.forgetKey) return t('llm.provider.key_forgotten')
    if (!saved?.has_key) return t('llm.provider.key_none')
    return saved.key_hint ? t('llm.provider.key_set_hint', { hint: saved.key_hint }) : t('llm.provider.key_set')
  })

  function add(): void {
    if (problem || !oncreate) return
    oncreate($state.snapshot(blank))
  }
</script>

<!-- 1.0's provider fields: label, kind, key, base URL, each a small label over its field. -->
<!-- Enter in a new provider's fields adds it, rather than saving the dialog around it. -->
<div class="provider-fields" onfocusin={() => (inside = true)} onfocusout={() => (inside = false)} use:layer={{ enabled: inside && !account, onEscape: () => false, onEnter: (event) => (event.target instanceof HTMLInputElement ? add() : false) }}>
  <div class="acct-field">
    <label class="acct-field-label" for="{id}-label">{t('llm.provider.label')}</label>
    <input id="{id}-label" type="text" autocomplete="off" placeholder={t('llm.provider.label_placeholder')} bind:value={fields.label} />
  </div>

  <div class="acct-field">
    <label class="acct-field-label" for="{id}-kind">{t('llm.provider.kind')}</label>
    <select id="{id}-kind" disabled={account !== undefined} bind:value={fields.provider}>
      {#each kinds as option (option.kind)}
        <option value={option.kind}>{t(`llm.kind.${option.kind}`)}</option>
      {/each}
    </select>
    {#if account}<span class="acct-field-hint">{t('llm.provider.kind_fixed')}</span>{/if}
  </div>

  {#if kind?.uses_key !== false}
    <div class="acct-field">
      <label class="acct-field-label" for="{id}-key">{t(kind?.default_base_url ? 'llm.provider.key' : 'llm.provider.key_optional')}</label>
      <SecretField id="{id}-key" placeholder={t(saved?.has_key ? 'llm.provider.key_replace' : 'llm.provider.key_placeholder')} bind:value={fields.api_key} />
      {#if account}
        <span class="acct-field-hint key-state">
          <span>{keyState}</span>
          <button class="btn subtle" type="button" disabled={!saved?.has_key || account.forgetKey} title={t(saved?.has_key ? 'llm.provider.forget_hint' : 'llm.provider.key_none')} onclick={onforget}>{t('llm.provider.forget')}</button>
        </span>
      {/if}
    </div>
  {/if}

  <div class="acct-field">
    <label class="acct-field-label" for="{id}-address">{t('llm.provider.address')}</label>
    <input id="{id}-address" type="url" autocomplete="off" spellcheck="false" placeholder={t(kind?.default_base_url ? 'llm.provider.address_default' : 'llm.provider.address_placeholder')} bind:value={fields.base_url} />
    {#if !kind?.default_base_url}<span class="acct-field-hint">{t('llm.provider.address_needed')}</span>{/if}
  </div>
  {#if saved && forgetsKey(saved, fields)}
    <p class="form-warning" role="status">{t('llm.provider.address_forgets_key')}</p>
  {/if}

  {#if !account}
    <div class="provider-actions">
      <button class="btn primary" type="button" disabled={problem !== ''} onclick={add}>{t('common.add')}</button>
      {#if oncancel}<button class="btn subtle" type="button" onclick={oncancel}>{t('common.cancel')}</button>{/if}
      {#if problem}<span class="acct-field-hint">{t(problem)}</span>{/if}
    </div>
  {:else if problem}
    <span class="acct-field-hint">{t(problem)}</span>
  {/if}
</div>

<style>
  .provider-fields {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .acct-field {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .acct-field-label {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .acct-field-hint {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .acct-field input,
  .acct-field select,
  .acct-field :global(.secret .field) {
    min-height: 0;
    padding: 0.35rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.82rem;
    outline: none;
  }
  .acct-field input:focus,
  .acct-field select:focus {
    border-color: var(--accent);
  }
  .acct-field :global(.secret .icon-btn) {
    width: 32px;
    height: auto;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .key-state {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.4rem;
  }
  .provider-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.4rem;
  }
  .btn.primary,
  .btn.subtle {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    border-radius: 6px;
    font-size: 0.78rem;
  }
  .btn.subtle {
    background: none;
    border-color: transparent;
    color: var(--text-muted);
  }
</style>
