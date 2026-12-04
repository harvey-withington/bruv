<script lang="ts">
  import { untrack } from 'svelte'
  import type { LLMAccount, LLMAccountDraft, LLMAccountEdit, ProviderInfo } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { accountDraft, accountEdit, accountProblem, blankFields, fieldsOf, forgetsKey } from '../../lib/llm/account'
  import SecretField from '../SecretField.svelte'
  import Spinner from '../Spinner.svelte'

  // A provider account's fields: for a new one (with `oncreate`) or a saved
  // one (with `account` and `onupdate`). Its own button saves it, at once.
  // The API key is write-only: a saved one is never shown, only said to be
  // there, and one is sent only when it has been typed.
  interface Props {
    kinds: readonly ProviderInfo[]
    /** The saved account being changed; absent for a new one. */
    account?: LLMAccount
    /** Resolves whether the account was made; the form then closes itself. */
    oncreate?: (draft: LLMAccountDraft) => Promise<boolean>
    /** Resolves whether the change was saved. */
    onupdate?: (edit: LLMAccountEdit) => Promise<boolean>
    oncancel?: () => void
  }
  let { kinds, account, oncreate, onupdate, oncancel }: Props = $props()

  const id = $props.id()
  let fields = $state(untrack(() => (account ? fieldsOf(account) : blankFields(kinds[0]?.kind ?? 'anthropic'))))
  let busy = $state(false)
  let inside = $state(false)

  const kind = $derived(kinds.find((candidate) => candidate.kind === fields.provider))
  const edit = $derived(account ? accountEdit(account, fields) : null)
  const changed = $derived(edit === null || Object.keys(edit).length > 0)
  const problem = $derived(accountProblem(fields, kind, account !== undefined))
  const keyState = $derived.by(() => {
    if (!account?.has_key) return t('llm.provider.key_none')
    return account.key_hint ? t('llm.provider.key_set_hint', { hint: account.key_hint }) : t('llm.provider.key_set')
  })

  // The saved account changed (saved here, or on another device): show it. A read that brings nothing new leaves what is being typed alone.
  const savedState = $derived(account ? JSON.stringify([fieldsOf(account), account.has_key, account.key_hint]) : '')
  let seen = untrack(() => savedState)
  $effect(() => {
    if (!account || savedState === seen) return
    seen = savedState
    fields = fieldsOf(account)
  })

  /** Enter in one of the fields saves the account, not the dialog around it. */
  function onEnter(event: KeyboardEvent): boolean | void {
    if (!(event.target instanceof HTMLInputElement)) return false
    void save()
  }

  async function save(): Promise<void> {
    if (busy || problem || !changed) return
    busy = true
    if (account && edit) await onupdate?.(edit)
    else if (!account) await oncreate?.(accountDraft(fields, kind))
    busy = false
  }

  async function forget(): Promise<void> {
    if (!account) return
    const confirmed = await askConfirm({ title: t('llm.provider.forget_title', { name: account.label }), message: t('llm.provider.forget_message'), confirmLabel: t('llm.provider.forget') })
    if (!confirmed) return
    busy = true
    await onupdate?.({ api_key: '' })
    busy = false
  }
</script>

<div class="form" onfocusin={() => (inside = true)} onfocusout={() => (inside = false)} use:layer={{ enabled: inside, onEscape: () => false, onEnter }}>
  <label class="form-label" for="{id}-label">{t('llm.provider.label')}</label>
  <input id="{id}-label" class="field" type="text" autocomplete="off" placeholder={t('llm.provider.label_placeholder')} bind:value={fields.label} />

  <label class="form-label" for="{id}-kind">{t('llm.provider.kind')}</label>
  <select id="{id}-kind" class="field" disabled={account !== undefined} bind:value={fields.provider}>
    {#each kinds as option (option.kind)}
      <option value={option.kind}>{t(`llm.kind.${option.kind}`)}</option>
    {/each}
  </select>
  {#if account}<p class="form-hint">{t('llm.provider.kind_fixed')}</p>{/if}

  <label class="form-label" for="{id}-address">{t('llm.provider.address')}</label>
  <input id="{id}-address" class="field" type="url" autocomplete="off" spellcheck="false" placeholder={kind?.default_base_url || t('llm.provider.address_placeholder')} bind:value={fields.base_url} />
  <p class="form-hint">{t(kind?.default_base_url ? 'llm.provider.address_hint' : 'llm.provider.address_needed')}</p>
  {#if account && forgetsKey(account, fields)}
    <p class="form-warning" role="status">{t('llm.provider.address_forgets_key')}</p>
  {/if}

  {#if kind?.uses_key !== false}
    <label class="form-label" for="{id}-key">{t(kind?.default_base_url ? 'llm.provider.key' : 'llm.provider.key_optional')}</label>
    <SecretField id="{id}-key" placeholder={t(account?.has_key ? 'llm.provider.key_replace' : 'llm.provider.key_placeholder')} bind:value={fields.api_key} />
    {#if account}
      <p class="form-hint key-state">
        <span>{keyState}</span>
        <button class="btn" type="button" disabled={!account.has_key || busy} title={t(account.has_key ? 'llm.provider.forget_hint' : 'llm.provider.key_none')} onclick={() => void forget()}>{t('llm.provider.forget')}</button>
      </p>
    {/if}
  {/if}

  <div class="actions">
    {#if problem}<span class="form-hint">{t(problem)}</span>{/if}
    {#if oncancel}<button class="btn" type="button" onclick={oncancel}>{t('common.cancel')}</button>{/if}
    <button class="btn primary" type="button" disabled={busy || problem !== '' || !changed} onclick={() => void save()}>
      {#if busy}<Spinner />{/if}{t(account ? 'llm.provider.save' : 'common.add')}
    </button>
  </div>
</div>

<style>
  .key-state {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }
  .actions .form-hint {
    margin-right: auto;
  }
</style>
