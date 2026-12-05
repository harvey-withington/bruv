<script lang="ts">
  import { ArrowLeftRight, ChevronDown, Plus } from 'lucide-svelte'
  import type { CardDetail, CardTypeInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CreateTypeFromCardDialog from './CreateTypeFromCardDialog.svelte'
  import Popover from './Popover.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // The open card's type, as 1.0 showed it: a badge in the type's colour
  // that opens the list of types to change to, with a button in it that
  // re-applies the type. Changing type adds the new type's fields and
  // keeps what the card already holds. Only the types every category the
  // card is pinned in takes are offered (one that names none takes any);
  // the type it has is always listed, so it can be seen and kept.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  let open = $state(false)
  let creating = $state(false)
  let badge = $state<HTMLElement | null>(null)

  const current = $derived(vault.cardType(detail.card.type))
  const allowed = $derived.by(() => {
    const limits = detail.category_ids.map((id) => vault.categoryPath(id)?.category.accepted_types ?? []).filter((accepted) => accepted.length > 0)
    return vault.cardTypes.filter((type) => type.id === detail.card.type || limits.every((accepted) => accepted.includes(type.id)))
  })

  function pick(type: CardTypeInfo | null): void {
    open = false
    const id = type?.id ?? ''
    if (id !== detail.card.type) void vault.applyCardType(id)
  }
</script>

<span class="badge" class:colored={detail.card.type !== ''} style:--type={detail.card.type ? (current?.color ?? 'var(--text-muted)') : undefined} bind:this={badge}>
  <button class="open" aria-haspopup="menu" aria-expanded={open} title={t('card.type.change')} aria-label={t('card.type.change')} onclick={() => (open = !open)}></button>
  <span class="label" aria-hidden="true">{current?.label ?? (detail.card.type || t('card.no_type'))}</span>
  {#if detail.card.type}
    <button class="reapply" title={t('card.type.reapply_hint')} aria-label={t('card.type.reapply')} onclick={() => void vault.applyCardType(detail.card.type)}><ArrowLeftRight size={10} /></button>
  {/if}
  <span class="chevron" aria-hidden="true"><ChevronDown size={10} /></span>
</span>

{#if open}
  <Popover anchor={badge} label={t('card.type.change')} role="menu" onclose={() => (open = false)}>
    <div class="options">
      <button class="option" class:active={!detail.card.type} role="menuitem" onclick={() => pick(null)}><TypeBadge id="" /></button>
      {#each allowed as type (type.id)}
        <button class="option" class:active={type.id === detail.card.type} role="menuitem" title={type.description} onclick={() => pick(type)}><TypeBadge id={type.id} {type} /></button>
      {/each}
      <hr />
      <button class="option action" role="menuitem" title={t('types.from_card_hint')} onclick={() => ((open = false), (creating = true))}><Plus size={12} />{t('types.from_card')}</button>
    </div>
  </Popover>
{/if}

{#if creating}
  <CreateTypeFromCardDialog {vault} {detail} onclose={() => (creating = false)} />
{/if}

<style>
  /* 1.0's type badge button: white on the type's colour; no type is muted. */
  .badge {
    position: relative;
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.35rem;
    padding: 0.2rem 0.55rem;
    background: var(--bg-elevated);
    border: 1px solid transparent;
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    transition:
      opacity var(--duration-normal),
      border-color var(--duration-normal);
  }
  .badge.colored {
    background: var(--type);
    color: var(--on-color);
  }
  .badge:hover {
    border-color: var(--border);
    opacity: 0.85;
  }
  /* The whole badge opens the list; the re-apply button sits above it. */
  .open {
    position: absolute;
    inset: 0;
    padding: 0;
    background: none;
    border: none;
    border-radius: inherit;
    cursor: pointer;
  }
  .label,
  .chevron {
    pointer-events: none;
  }
  .chevron {
    display: inline-flex;
    margin-left: -0.1rem;
    color: var(--on-color-faint);
  }
  .reapply {
    position: relative;
    display: inline-flex;
    align-items: center;
    margin: -0.1rem 0;
    padding: 0.1rem 0.2rem;
    background: transparent;
    border: none;
    border-radius: 2px;
    color: var(--on-color-muted);
    cursor: pointer;
    transition:
      color var(--duration-normal),
      background var(--duration-normal);
  }
  .reapply:hover {
    background: var(--on-color-hover-bg);
    color: var(--on-color);
  }
  .options {
    display: flex;
    flex-direction: column;
    min-width: 120px;
  }
  .option {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 0.4rem 0.6rem;
    background: none;
    border: none;
    cursor: pointer;
    transition: background var(--duration-fast);
  }
  .option:hover,
  .option.active {
    background: var(--bg-hover);
  }
  .action {
    gap: 0.4rem;
    color: var(--text-muted);
    font-size: 0.75rem;
    white-space: nowrap;
  }
  .action:hover {
    color: var(--text-primary);
  }
  hr {
    margin: 0.25rem 0;
    border: none;
    border-top: 1px solid var(--border-muted);
  }
</style>
