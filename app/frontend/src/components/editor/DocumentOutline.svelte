<script lang="ts">
  import type { OutlineNode } from '../../lib/editor/formats'
  import { t } from '../../lib/i18n'

  // 1.0's outline beside the editor: the headings, scenes or sections of
  // the document. A click takes the editor there, and the one the cursor
  // is under is marked, so it also says where you are in a long document.
  interface Props {
    nodes: OutlineNode[]
    cursorLine: number
    onselect: (line: number) => void
  }
  let { nodes, cursorLine, onselect }: Props = $props()

  /** The last entry at or above the cursor. */
  const activeId = $derived(nodes.filter((node) => node.line <= cursorLine).at(-1)?.id ?? null)
</script>

<nav class="outline" aria-label={t('document.outline')}>
  {#if nodes.length === 0}
    <p class="empty">{t('document.outline_empty')}</p>
  {:else}
    <ul>
      {#each nodes as node (node.id)}
        <li>
          <button class="node" class:active={node.id === activeId} aria-current={node.id === activeId ? 'location' : undefined} style:padding-left="{0.5 + (node.level - 1) * 0.7}rem" title={node.description ?? node.title} onclick={() => onselect(node.line)}>
            <span class="title">{node.title}</span>
            {#if node.description}<span class="desc">{node.description}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</nav>

<style>
  .outline {
    height: 100%;
    overflow: auto;
    padding: 0.5rem 0.35rem;
    background: var(--bg-surface);
    border-right: 1px solid var(--border-muted);
    font-size: 0.8rem;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .node {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.1rem;
    width: 100%;
    padding: 0.3rem 0.5rem;
    background: none;
    border: none;
    border-radius: 5px;
    color: var(--text-secondary);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .node:hover,
  .node:focus-visible {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
    outline: none;
  }
  .node.active {
    background: var(--accent-glow-3);
    color: var(--text-primary);
  }
  .title,
  .desc {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .desc {
    color: var(--text-muted);
    font-size: 0.72rem;
  }
  .empty {
    margin: 0.5rem;
    color: var(--text-faint);
    font-size: 0.78rem;
  }
</style>
