<script lang="ts">
  import { ChevronDown, CopyPlus, RefreshCw } from 'lucide-svelte'
  import type { CardDetail, CardTypeInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CreateTypeFromCardDialog from './CreateTypeFromCardDialog.svelte'
  import Popover from './Popover.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // The open card's type: a badge that opens the list of types to change
  // to. Changing type adds the new type's fields and keeps what the card
  // already holds. Where the card sits in categories that take only some
  // types, only those are offered.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  let open = $state(false)
  let creating = $state(false)
  let button = $state<HTMLElement | null>(null)

  const current = $derived(vault.cardType(detail.card.type))
  const allowed = $derived.by(() => {
    const limits = detail.category_ids.map((id) => vault.categoryPath(id)?.category.accepted_types ?? []).filter((types) => types.length > 0)
    return vault.cardTypes.filter((type) => limits.every((types) => types.includes(type.id)))
  })

  function pick(type: CardTypeInfo | null): void {
    open = false
    const id = type?.id ?? ''
    if (id !== detail.card.type) void vault.applyCardType(id)
  }
</script>

<button class="picker" bind:this={button} aria-haspopup="menu" aria-expanded={open} title={t('card.type.change')} aria-label={t('card.type.change')} onclick={() => (open = !open)}>
  <TypeBadge id={detail.card.type} type={current} /><ChevronDown size={12} />
</button>
{#if detail.card.type}
  <button class="icon-btn small" title={t('card.type.reapply_hint')} aria-label={t('card.type.reapply')} onclick={() => void vault.applyCardType(detail.card.type)}><RefreshCw size={12} /></button>
{/if}

{#if open}
  <Popover anchor={button} label={t('card.type.change')} role="menu" onclose={() => (open = false)}>
    <button class="menu-item" class:selected={!detail.card.type} role="menuitem" onclick={() => pick(null)}><TypeBadge id="" /></button>
    {#each allowed as type (type.id)}
      <button class="menu-item" class:selected={type.id === detail.card.type} role="menuitem" title={type.description} onclick={() => pick(type)}><TypeBadge id={type.id} {type} /></button>
    {/each}
    <hr />
    <button class="menu-item" role="menuitem" title={t('types.from_card_hint')} onclick={() => ((open = false), (creating = true))}><CopyPlus size={14} />{t('types.from_card')}</button>
  </Popover>
{/if}

{#if creating}
  <CreateTypeFromCardDialog {vault} {detail} onclose={() => (creating = false)} />
{/if}

<style>
  .picker {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    min-height: 24px;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  hr {
    margin: var(--space-1) 0;
    border: none;
    border-top: 1px solid var(--border-muted);
  }
</style>
