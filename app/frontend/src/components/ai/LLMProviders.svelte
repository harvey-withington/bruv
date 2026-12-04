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

  // The provider accounts, in order of preference (drag to change it): one
  // open at a time, showing its fields and its models. Everything here
  // takes effect at once.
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

{#if llm.accounts.length === 0 && !adding}
  <p class="empty-note">{t('llm.provider.empty')}</p>
{/if}
<ul use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => void llm.moveAccount(item.id, before) }}>
  {#each llm.accounts as account (account.id)}
    {@const count = llm.modelsOf(account.id).length}
    {@const expanded = open === account.id}
    <DropLine zone={ZONE} before={account.id} />
    <li use:draggable={{ kind: 'llm-provider', id: account.id, zone: ZONE, handle: '.grip', ghost: '.head' }}>
      <div class="head">
        <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
        <button class="toggle" aria-expanded={expanded} onclick={() => (open = expanded ? null : account.id)}>
          {#if expanded}<ChevronDown size={16} />{:else}<ChevronRight size={16} />{/if}
          <span class="name">{account.label}</span>
          <span class="kind">{t(`llm.kind.${account.provider}`)}</span>
          {#if count === 0}
            <span class="count none" title={t('llm.provider.no_models_hint')}><TriangleAlert size={14} />{t('llm.provider.no_models')}</span>
          {:else}
            <span class="count">{t('llm.provider.model_count', { count })}</span>
          {/if}
        </button>
      </div>
      {#if expanded}
        <div class="body">
          <LLMProviderForm kinds={llm.kinds} {account} onupdate={(edit) => llm.updateAccount(account.id, edit)} />
          <LLMModelsList {llm} {account} discover={fresh === account.id} />
          <div class="foot">
            <button class="btn danger" title={t('llm.provider.delete_hint')} onclick={() => void remove(account)}><Trash2 size={14} />{t('llm.provider.delete')}</button>
          </div>
        </div>
      {/if}
    </li>
  {/each}
  <DropLine zone={ZONE} before={DROP_END} />
</ul>

{#if adding}
  <div class="body new" role="group" aria-label={t('llm.provider.add')}>
    <LLMProviderForm kinds={llm.kinds} oncreate={create} oncancel={() => (adding = false)} />
  </div>
{:else}
  <button class="btn" onclick={() => (adding = true)}><Plus size={16} />{t('llm.provider.add')}</button>
{/if}

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  ul:empty {
    display: none;
  }
  li,
  .new {
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-left: var(--space-1);
  }
  .toggle {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    min-height: var(--hit);
    padding: var(--space-1) var(--space-2) var(--space-1) 0;
    background: none;
    border: none;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .name {
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .kind {
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .count {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    margin-left: auto;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .count.none {
    color: var(--warning);
  }
  .body {
    padding: 0 var(--space-3) var(--space-3);
  }
  li .body {
    border-top: 1px solid var(--border-muted);
  }
  .new {
    margin-bottom: var(--space-2);
  }
  .foot {
    display: flex;
    justify-content: flex-end;
    margin-top: var(--space-3);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
</style>
