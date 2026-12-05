<script module lang="ts">
  import type { Paperclip } from 'lucide-svelte'

  export interface CardTab {
    id: string
    label: string
    icon: typeof Paperclip
    count?: number
    dot?: 'set' | 'running'
  }
</script>

<script lang="ts">
  import { t } from '../lib/i18n'

  // 1.0's card tabs: small uppercase labels with an icon, the active one
  // in the accent colour and underlined. A tab can carry a count, or a dot
  // saying something is set up (or running) there.
  interface Props {
    tabs: readonly CardTab[]
    active: string
    /** What the tabs choose between, for assistive tech. */
    label: string
    onselect: (id: string) => void
  }
  let { tabs, active, label, onselect }: Props = $props()
</script>

<div class="tabs" role="tablist" aria-label={label}>
  {#each tabs as tab (tab.id)}
    <button class="tab" class:active={tab.id === active} role="tab" aria-selected={tab.id === active} onclick={() => onselect(tab.id)}>
      <tab.icon size={13} />
      <span>{tab.label}</span>
      {#if tab.count}<span class="count">{tab.count}</span>{/if}
      {#if tab.dot === 'running'}
        <span class="dot running" role="status" title={t('agent.status.running')} aria-label={t('agent.status.running')}></span>
      {:else if tab.dot === 'set'}
        <span class="dot"></span>
      {/if}
    </button>
  {/each}
</div>

<style>
  .tabs {
    display: flex;
    gap: 0.25rem;
  }
  .tab {
    position: relative;
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.5rem 0.6rem;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 0.75rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    cursor: pointer;
    transition: color var(--duration-fast);
  }
  .tab::after {
    content: '';
    position: absolute;
    right: 0;
    bottom: -1px;
    left: 0;
    height: 2px;
    background: transparent;
    transition: background var(--duration-fast);
  }
  .tab:hover {
    color: var(--text-primary);
  }
  .tab.active {
    color: var(--accent);
  }
  .tab.active::after {
    background: var(--accent);
  }
  .count {
    margin-left: 0.15rem;
    padding: 0 0.3rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.65rem;
    font-weight: 600;
  }
  .tab.active .count {
    border-color: var(--accent);
    color: var(--accent);
  }
  .dot {
    flex-shrink: 0;
    width: 6px;
    height: 6px;
    background: var(--accent);
    border-radius: 50%;
  }
  .dot.running {
    background: var(--success);
    animation: pulse 1.2s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      opacity: 0.35;
    }
  }
</style>
