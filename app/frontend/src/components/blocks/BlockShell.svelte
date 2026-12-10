<script lang="ts">
  import { ChevronDown, ChevronRight, ChevronsUp, ListTree, Pencil, SlidersHorizontal, Trash2, X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockBadge, blockName, hasOptions, isCollapsible, isEmpty, type BlockType } from '../../lib/blocks/kinds'
  import { promoteTargets } from '../../lib/blocks/ops'
  import { hasSettings } from '../../lib/blocks/settings'
  import { revealWhen } from '../../lib/actions'
  import { draggable } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import InlineEdit from '../InlineEdit.svelte'
  import Popover from '../Popover.svelte'

  // 1.0's block: a label row (fold chevron, the name to click and rename,
  // a count, the actions shown on hover) over the block's editor. The
  // whole block is dragged; a press in a field types instead.
  interface Props {
    block: Block
    folded: boolean
    children: Snippet
    ontogglefold: () => void
    onrename: (label: string) => void
    onclear: () => void
    ondelete: () => void
    onpromote: (target: BlockType) => void
    /** Open the block's options or settings, whichever its type has. */
    onoptions: () => void
    /** Added a moment ago: scrolled into view, since it lands at the end. */
    fresh?: boolean
  }
  let { block, folded, children, ontogglefold, onrename, onclear, ondelete, onpromote, onoptions, fresh = false }: Props = $props()

  let renaming = $state(false)
  let promoting = $state(false)
  let promoteButton = $state<HTMLElement | null>(null)

  const name = $derived(blockName(block))
  const badge = $derived(blockBadge(block))
  const collapsible = $derived(isCollapsible(block))
  const targets = $derived(promoteTargets(block.type))

  function rename(label: string): void {
    renaming = false
    onrename(label)
  }

  function promote(target: BlockType): void {
    promoting = false
    onpromote(target)
  }
</script>

<section class="block" aria-label={name} data-block-id={block.id} use:revealWhen={fresh} use:draggable={{ kind: 'block', id: block.id, zone: 'blocks', ghost: '.head' }}>
  {#if renaming}
    <span class="label-edit">
      <InlineEdit value={block.label} label={t('block.name')} oncommit={rename} oncancel={() => (renaming = false)} />
    </span>
  {:else}
    <header class="head">
      {#if collapsible}
        <button class="collapse" aria-expanded={!folded} title={t(folded ? 'block.expand' : 'block.collapse')} aria-label={t(folded ? 'block.expand' : 'block.collapse')} onclick={ontogglefold}>
          {#if folded}<ChevronRight size={14} />{:else}<ChevronDown size={14} />{/if}
        </button>
      {/if}
      <button class="name" onclick={() => (renaming = true)}>{name}</button>
      {#if badge}<span class="count">{badge}</span>{/if}
      <span class="actions">
        {#if targets.length > 0}
          <button class="act" bind:this={promoteButton} aria-haspopup="menu" aria-expanded={promoting} title={t('block.promote')} aria-label={t('block.promote')} onclick={() => (promoting = !promoting)}>
            <ChevronsUp size={11} />
          </button>
        {/if}
        {#if hasOptions(block.type)}
          <button class="act edit" title={t('block.edit_options')} aria-label={t('block.edit_options')} onclick={onoptions}><ListTree size={11} /></button>
        {:else if hasSettings(block.type)}
          <button class="act edit" title={t('block.settings.open')} aria-label={t('block.settings.open')} onclick={onoptions}><SlidersHorizontal size={11} /></button>
        {/if}
        {#if collapsible && !isEmpty(block.value)}
          <button class="act" title={t('block.clear')} aria-label={t('block.clear')} onclick={onclear}><X size={11} /></button>
        {/if}
        <button class="act edit" title={t('block.rename')} aria-label={t('block.rename')} onclick={() => (renaming = true)}><Pencil size={11} /></button>
        <button class="act danger" title={t('block.delete')} aria-label={t('block.delete')} onclick={ondelete}><Trash2 size={11} /></button>
      </span>
    </header>
  {/if}
  {#if !folded || !collapsible}
    <div class="body">{@render children()}</div>
  {/if}
</section>

{#if promoting}
  <Popover anchor={promoteButton} label={t('block.promote')} role="menu" onclose={() => (promoting = false)}>
    {#each targets as target (target)}
      <button class="promote-item" role="menuitem" onclick={() => promote(target)}>{t(`block.type.${target}`)}</button>
    {/each}
  </Popover>
{/if}

<style>
  .block {
    position: relative;
    min-width: 0;
    border-radius: 6px;
    /* Revealed clear of the "Add a block" button riding on the strip below. */
    scroll-margin-bottom: 1.5rem;
    transition: opacity var(--duration-normal);
  }
  /* 1.0's gap between blocks, as a margin so a drop line between them adds none. */
  :global(section[data-block-id] ~ section[data-block-id]) {
    margin-top: 0.75rem;
  }
  .block:focus-within {
    outline: 1px solid color-mix(in srgb, var(--accent) 30%, transparent);
    outline-offset: 2px;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    margin: 0 0 0.5rem;
    color: var(--text-secondary);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .collapse {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    margin: -0.25rem 0;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
    transition: background var(--duration-fast), color var(--duration-fast);
  }
  .collapse:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  .name {
    min-width: 0;
    overflow: hidden;
    padding: 0.1rem 0.2rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: inherit;
    font: inherit;
    letter-spacing: inherit;
    text-overflow: ellipsis;
    text-transform: inherit;
    white-space: nowrap;
    cursor: text;
  }
  .name:hover {
    background: var(--bg-elevated);
    color: var(--accent-light);
  }
  .count {
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 500;
    letter-spacing: normal;
    text-transform: none;
  }
  .actions {
    display: flex;
    gap: 0.15rem;
    margin-left: auto;
    opacity: 0;
    transition: opacity var(--duration-fast);
  }
  .block:hover .actions,
  .actions:focus-within {
    opacity: 1;
  }
  /* 1.0's .action-reveal: an icon that shows while its row is hovered. */
  .act {
    display: flex;
    align-items: center;
    padding: 0.15rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: transparent;
    line-height: 1;
    cursor: pointer;
    transition: color var(--duration-fast), background var(--duration-fast);
  }
  .head:hover .act,
  .act:focus-visible {
    color: var(--text-muted);
  }
  .act:hover {
    background: var(--bg-elevated);
    color: var(--text-primary) !important;
  }
  .act.edit:hover,
  .act.edit:focus-visible {
    color: var(--accent-light) !important;
  }
  .act.danger:hover {
    background: var(--danger-hover-bg);
    color: var(--danger-light) !important;
  }
  .act.danger:focus-visible {
    color: var(--danger-light);
  }
  /* 1.0's rename field: the label's own type, outlined in the accent. */
  .label-edit {
    display: flex;
    margin-bottom: 0.5rem;
  }
  .label-edit :global(.field) {
    min-height: 0;
    padding: 0.15rem 0.4rem;
    background: var(--bg-elevated);
    color: var(--text-secondary);
    font-size: 0.8rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .body {
    padding-left: 8px;
  }
  .promote-item {
    display: block;
    width: 100%;
    min-width: 8rem;
    padding: 5px 8px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 12px;
    text-align: left;
    cursor: pointer;
  }
  .promote-item:hover,
  .promote-item:focus-visible {
    background: var(--bg-hover);
    outline: none;
  }
  /* A dragged block is a stack of label rows: the bodies get out of the way. */
  :global(body[data-dragging='block']) .body {
    display: none;
  }
  /* Touch has no hover: the actions show, muted, all the time. */
  @media (pointer: coarse) {
    .actions {
      opacity: 1;
    }
    .act {
      color: var(--text-muted);
    }
  }
</style>
