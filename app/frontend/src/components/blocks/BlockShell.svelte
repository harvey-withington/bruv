<script lang="ts">
  import { ChevronRight, ChevronsUp, GripVertical, ListTree, Pencil, SlidersHorizontal, Trash2, X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockBadge, blockName, hasOptions, isCollapsible, isEmpty, type BlockType } from '../../lib/blocks/kinds'
  import { promoteTargets } from '../../lib/blocks/ops'
  import { hasSettings } from '../../lib/blocks/settings'
  import { draggable } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import InlineEdit from '../InlineEdit.svelte'
  import Popover from '../Popover.svelte'

  // What every block has around its editor: the grip it is dragged by, a
  // chevron to fold it, its name (click to rename), a count, and the
  // actions that apply to it. The grip is the one drag handle in the app:
  // a block's body is somewhere to type, so it cannot be the drag surface.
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
  }
  let { block, folded, children, ontogglefold, onrename, onclear, ondelete, onpromote, onoptions }: Props = $props()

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

<section class="block" aria-label={name} use:draggable={{ kind: 'block', id: block.id, zone: 'blocks', handle: '.grip', ghost: '.head' }}>
  <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
  <div class="main">
    <header class="head">
      {#if collapsible}
        <button class="icon-btn small" aria-expanded={!folded} title={t(folded ? 'block.expand' : 'block.collapse')} aria-label={t(folded ? 'block.expand' : 'block.collapse')} onclick={ontogglefold}>
          <span class="chevron" class:open={!folded}><ChevronRight size={14} /></span>
        </button>
      {/if}
      {#if renaming}
        <InlineEdit value={block.label} label={t('block.name')} oncommit={rename} oncancel={() => (renaming = false)} />
      {:else}
        <button class="name" title={t('block.rename')} onclick={() => (renaming = true)}>{name}</button>
        {#if badge}<span class="badge">{badge}</span>{/if}
        <span class="actions">
          {#if targets.length > 0}
            <button class="icon-btn small" bind:this={promoteButton} aria-haspopup="menu" aria-expanded={promoting} title={t('block.promote')} aria-label={t('block.promote')} onclick={() => (promoting = !promoting)}>
              <ChevronsUp size={14} />
            </button>
          {/if}
          {#if hasOptions(block.type)}
            <button class="icon-btn small" title={t('block.edit_options')} aria-label={t('block.edit_options')} onclick={onoptions}><ListTree size={14} /></button>
          {:else if hasSettings(block.type)}
            <button class="icon-btn small" title={t('block.settings.open')} aria-label={t('block.settings.open')} onclick={onoptions}><SlidersHorizontal size={14} /></button>
          {/if}
          {#if collapsible && !isEmpty(block.value)}
            <button class="icon-btn small" title={t('block.clear')} aria-label={t('block.clear')} onclick={onclear}><X size={14} /></button>
          {/if}
          <button class="icon-btn small" title={t('block.rename')} aria-label={t('block.rename')} onclick={() => (renaming = true)}><Pencil size={14} /></button>
          <button class="icon-btn small danger" title={t('block.delete')} aria-label={t('block.delete')} onclick={ondelete}><Trash2 size={14} /></button>
        </span>
      {/if}
    </header>
    {#if !folded || !collapsible}
      <div class="body">{@render children()}</div>
    {/if}
  </div>
</section>

{#if promoting}
  <Popover anchor={promoteButton} label={t('block.promote')} role="menu" onclose={() => (promoting = false)}>
    {#each targets as target (target)}
      <button class="menu-item" role="menuitem" onclick={() => promote(target)}>{t(`block.type.${target}`)}</button>
    {/each}
  </Popover>
{/if}

<style>
  .block {
    display: flex;
    gap: var(--space-1);
    padding: var(--space-1) 0;
    border-radius: var(--radius-sm);
  }
  .block:focus-within {
    outline: 1px solid var(--accent-light);
  }
  .main {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
    background: var(--bg-surface);
  }
  .chevron {
    display: grid;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .name {
    min-width: 0;
    overflow: hidden;
    padding: 0 var(--space-1);
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 700;
    letter-spacing: 0.04em;
    text-overflow: ellipsis;
    text-transform: uppercase;
    white-space: nowrap;
    cursor: text;
  }
  .name:hover {
    color: var(--text-primary);
  }
  .badge {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .actions {
    display: flex;
    margin-left: auto;
    opacity: 0;
    transition: opacity var(--duration-fast);
  }
  .grip {
    opacity: 0;
    margin-top: var(--space-1);
    transition: opacity var(--duration-fast);
  }
  .block:hover .actions,
  .block:focus-within .actions,
  .block:hover .grip {
    opacity: 1;
  }
  .body {
    padding-left: var(--space-2);
  }
  /* A dragged block is a stack of headers: the bodies get out of the way. */
  :global(body[data-dragging='block']) .body {
    display: none;
  }
  /* Where nothing hovers, everything a block offers is on show. */
  @media (hover: none) {
    .actions,
    .grip {
      opacity: 1;
    }
  }
</style>
