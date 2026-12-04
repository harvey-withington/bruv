<script lang="ts">
  // A row of tabs: one is active, and pressing another asks for it. What
  // each tab shows is the caller's to render.
  interface Tab {
    id: string
    label: string
  }
  interface Props {
    tabs: readonly Tab[]
    active: string
    /** What the tabs choose between, for assistive tech. */
    label: string
    onselect: (id: string) => void
  }
  let { tabs, active, label, onselect }: Props = $props()
</script>

<div class="tabs" role="tablist" aria-label={label}>
  {#each tabs as tab (tab.id)}
    <button class="tab" class:active={tab.id === active} role="tab" aria-selected={tab.id === active} onclick={() => onselect(tab.id)}>{tab.label}</button>
  {/each}
</div>

<style>
  .tabs {
    display: flex;
    flex: none;
    gap: var(--space-1);
    overflow-x: auto;
    border-bottom: 1px solid var(--border-muted);
  }
  .tab {
    flex: none;
    min-height: var(--hit);
    padding: 0 var(--space-3);
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-muted);
    font-weight: 500;
    white-space: nowrap;
    cursor: pointer;
  }
  .tab:hover {
    color: var(--text-primary);
  }
  .tab.active {
    border-bottom-color: var(--accent);
    color: var(--accent);
  }
</style>
