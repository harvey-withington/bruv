<script lang="ts">
  import { ChevronDown, ChevronRight, GripVertical, Plus, Trash2, TriangleAlert } from 'lucide-svelte'
  import type { LLMAccount, LLMAccountDraft } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import { DROP_END } from '../../lib/reorder'
  import DropLine from '../DropLine.svelte'
  import LLMModelsList from './LLMModelsList.svelte'
  import LLMProviderForm from './LLMProviderForm.svelte'

  // The provider accounts, as 1.0's: in order of preference (drag to
  // change it), one open at a time showing its fields and its models.
  // Everything here takes effect at once.
  interface Props {
    llm: LLMSettings
  }
  let { llm }: Props = $props()

  const ZONE = 'llm-providers'
  let open = $state<string | null>(null)
  let adding = $state(false)
  /** The provider added a moment ago, which opens on Find models. */
  let fresh = $state<string | null>(null)

  const accepts = (item: DragItem) => item.kind === 'llm-provider'

  async function create(draft: LLMAccountDraft): Promise<boolean> {
    const account = await llm.createAccount(draft)
    if (!account) return false
    adding = false
    fresh = account.id
    open = account.id
    return true
  }

  async function remove(account: LLMAccount): Promise<void> {
    const count = llm.modelsOf(account.id).length
    const confirmed = await askConfirm({
      title: t('llm.provider.delete_title', { name: account.label }),
      message: t(count === 1 ? 'llm.provider.delete_message_one' : 'llm.provider.delete_message_many', { count }),
      confirmLabel: t('common.delete'),
    })
    if (confirmed) void llm.deleteAccount(account.id)
  }
</script>

<div class="providers">
  {#if llm.accounts.length === 0 && !adding}
    <p class="providers-empty">{t('llm.provider.empty')}</p>
  {/if}

  <ul class="providers-list" use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => void llm.moveAccount(item.id, before) }}>
    {#each llm.accounts as account (account.id)}
      {@const count = llm.modelsOf(account.id).length}
      {@const expanded = open === account.id}
      <DropLine zone={ZONE} before={account.id} />
      <li class="provider-row" class:expanded use:draggable={{ kind: 'llm-provider', id: account.id, zone: ZONE, handle: '.drag-handle', ghost: '.provider-header-row' }}>
        <div class="provider-header-row">
          <span class="grip drag-handle" title={t('common.drag')}><GripVertical size={14} /></span>
          <button class="provider-header" aria-expanded={expanded} onclick={() => (open = expanded ? null : account.id)}>
            <span class="expand-icon">{#if expanded}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}</span>
            <span class="provider-label">{account.label}</span>
            <span class="provider-badge">{t(`llm.kind.${account.provider}`)}</span>
            {#if count === 0}
              <span class="provider-warning" title={t('llm.provider.no_models_hint')}><TriangleAlert size={12} /> {t('llm.provider.no_models')}</span>
            {:else}
              <span class="provider-count">{t('llm.provider.model_count', { count })}</span>
            {/if}
          </button>
        </div>
        {#if expanded}
          <div class="provider-detail">
            <LLMProviderForm kinds={llm.kinds} {account} onupdate={(edit) => llm.updateAccount(account.id, edit)} />
            <LLMModelsList {llm} {account} discover={fresh === account.id} />
            <div class="provider-actions">
              <button class="btn subtle provider-delete" title={t('llm.provider.delete_hint')} onclick={() => void remove(account)}><Trash2 size={12} /> {t('common.delete')}</button>
            </div>
          </div>
        {/if}
      </li>
    {/each}
    <DropLine zone={ZONE} before={DROP_END} />
  </ul>

  {#if adding}
    <div class="provider-row expanded" role="group" aria-label={t('llm.provider.add')}>
      <div class="provider-detail">
        <LLMProviderForm kinds={llm.kinds} oncreate={create} oncancel={() => (adding = false)} />
      </div>
    </div>
  {:else}
    <button class="add-btn" onclick={() => (adding = true)}><Plus size={14} /> {t('llm.provider.add')}</button>
  {/if}
</div>

<style>
  .providers {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .providers-empty {
    margin: 0;
    font-size: 0.8rem;
    font-style: italic;
    color: var(--text-muted);
  }
  .providers-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .providers-list:empty {
    display: none;
  }
  .provider-row {
    border: 1px solid var(--border);
    border-radius: 6px;
    overflow: hidden;
    transition: border-color var(--duration-normal);
  }
  .provider-row.expanded {
    border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  }
  .provider-header-row {
    display: flex;
    align-items: stretch;
  }
  /* The grip shows on the row's hover, as 1.0's: pressing the row opens it. */
  .drag-handle {
    width: 22px;
    min-height: 0;
    opacity: 0;
    transition: opacity var(--duration-fast) var(--ease-out);
  }
  .provider-row:hover .drag-handle,
  .drag-handle:focus-visible {
    opacity: 1;
  }
  .provider-header {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    width: 100%;
    min-width: 0;
    padding: 0.5rem 0.65rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
    transition: background var(--duration-fast);
  }
  .provider-header:hover {
    background: var(--bg-subtle-hover);
  }
  .expand-icon {
    display: flex;
    color: var(--text-muted);
  }
  .provider-label {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
  .provider-badge {
    padding: 0.05rem 0.35rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.65rem;
    font-weight: 600;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }
  .provider-count {
    margin-left: auto;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .provider-warning {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    margin-left: auto;
    color: var(--warning);
    font-size: 0.7rem;
    font-weight: 600;
  }
  .provider-detail {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 0.65rem;
    background: var(--bg-elevated);
    border-top: 1px solid var(--border-muted);
  }
  .provider-row.expanded:not(:has(.provider-header-row)) .provider-detail {
    border-top: none;
  }
  .provider-actions {
    display: flex;
    gap: 0.4rem;
  }
  .provider-delete {
    margin-left: auto;
  }
  .provider-delete:hover:not(:disabled) {
    color: var(--danger);
  }
  .btn.subtle {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: none;
    border-color: transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .add-btn {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.65rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
    transition: border-color var(--duration-normal), color var(--duration-normal);
  }
  .add-btn:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
