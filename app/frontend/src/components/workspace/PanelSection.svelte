<script lang="ts">
  import { ChevronRight } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { workspacePanel, type PanelSection } from '../../lib/workspace/panel.svelte'

  // A section of the Workspace panel that folds away under its heading.
  // Whether it is open is kept on the device.
  interface Props {
    section: PanelSection
    title: string
    /** A word beside the title: the kind of workspace, how far publishing is. */
    badge?: string
    children: Snippet
  }
  let { section, title, badge = '', children }: Props = $props()

  const open = $derived(workspacePanel.shows(section))
</script>

<section>
  <h3>
    <button aria-expanded={open} onclick={() => workspacePanel.setSection(section, !open)}>
      <span class="chevron" class:open><ChevronRight size={14} /></span>
      <span class="title">{title}</span>
      {#if badge}<span class="badge">{badge}</span>{/if}
    </button>
  </h3>
  {#if open}
    <div class="body">{@render children()}</div>
  {/if}
</section>

<style>
  section {
    flex: none;
    border-top: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0;
    font-size: inherit;
  }
  button {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    min-height: var(--hit);
    padding: 0 var(--space-3);
    background: none;
    border: none;
    color: var(--text-secondary);
    font-weight: 600;
    text-align: left;
    cursor: pointer;
  }
  button:hover {
    color: var(--text-primary);
  }
  .title {
    flex: 1;
  }
  .chevron {
    display: grid;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .badge {
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
    font-weight: 400;
  }
  .body {
    max-height: 45vh;
    padding: 0 var(--space-3) var(--space-3);
    overflow: auto;
  }
</style>
