<script lang="ts">
  import { ChevronsDownUp, ChevronsUpDown, ListCollapse, ListTree } from 'lucide-svelte'

  // Expand all, collapse all, and one-open-at-a-time or many, for a list of
  // things that fold (the vault's tree, a card's blocks, a
  // project's categories, the sections of a settings tab): 1.0's small boxed
  // group that sits on a dividing line. It sits on the top edge of its
  // container, at the right, so that container is position: relative and
  // draws the line along its top.
  interface Props {
    /** What the group is, for assistive tech. */
    label: string
    expandLabel: string
    collapseLabel: string
    /** Only one open at a time. */
    single: boolean
    /** Names the mode button whichever way it is set. */
    modeLabel: string
    /** Says what the mode button does now. */
    modeHint: string
    onexpand: () => void
    oncollapse: () => void
    ontogglemode: () => void
  }
  let { label, expandLabel, collapseLabel, single, modeLabel, modeHint, onexpand, oncollapse, ontogglemode }: Props = $props()
</script>

<div class="group" role="toolbar" aria-label={label}>
  <button title={expandLabel} aria-label={expandLabel} onclick={onexpand}><ChevronsUpDown size={12} /></button>
  <button title={collapseLabel} aria-label={collapseLabel} onclick={oncollapse}><ChevronsDownUp size={12} /></button>
  <button title={modeHint} aria-label={modeLabel} aria-pressed={single} onclick={ontogglemode}>
    {#if single}<ListCollapse size={12} />{:else}<ListTree size={12} />{/if}
  </button>
</div>

<style>
  .group {
    position: absolute;
    top: 0;
    right: 0.5rem;
    z-index: 1;
    display: flex;
    align-items: center;
    gap: 0.15rem;
    padding: 0 0.1rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    transform: translateY(-50%);
  }
  button {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0.1rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-fast),
      background var(--duration-fast);
  }
  @media (pointer: coarse) {
    button {
      padding: 0.35rem 0.45rem;
    }
  }
  button:hover {
    background: var(--bg-elevated);
    color: var(--text-strong);
  }
</style>
