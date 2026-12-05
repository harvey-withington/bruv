<script lang="ts">
  import { ChevronDown, ChevronRight, type Icon as IconType } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { workspacePanel, type PanelSection } from '../../lib/workspace/panel.svelte'

  // 1.0's fold under the Workspace panel's files: a small uppercase
  // heading with a word beside it, and what it holds once unfolded.
  // Whether it is open is kept on the device.
  interface Props {
    section: PanelSection
    title: string
    /** Before the title (On this device's device icon). */
    icon?: typeof IconType
    /** A word beside the title: the kind of folder, where the files are. */
    badge?: string
    /** The badge in the accent, as 1.0's where-the-files-are. */
    accent?: boolean
    children: Snippet
  }
  let { section, title, icon: Icon, badge = '', accent = false, children }: Props = $props()

  const open = $derived(workspacePanel.shows(section))
</script>

<section class="expando">
  <button class="section-toggle" aria-expanded={open} onclick={() => workspacePanel.setSection(section, !open)}>
    {#if open}<ChevronDown size={13} />{:else}<ChevronRight size={13} />{/if}
    {#if Icon}<Icon size={12} />{/if}
    <span class="label">{title}</span>
    {#if badge}<span class="badge" class:accent>{badge}</span>{/if}
  </button>
  {#if open}
    {@render children()}
  {/if}
</section>

<style>
  .expando {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    gap: 0.45rem;
    max-height: 45%;
    padding: 0.5rem 0.75rem;
    overflow: auto;
    border-top: 1px solid var(--border-muted);
  }
  .section-toggle {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.1rem 0;
    background: none;
    border: none;
    color: var(--text-muted);
    text-align: left;
    cursor: pointer;
  }
  .label {
    flex: 1;
    color: var(--text-faint);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .section-toggle:hover .label,
  .section-toggle:focus-visible .label {
    color: var(--text-primary);
  }
  .badge {
    padding: 0.15rem 0.45rem;
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .badge.accent {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
