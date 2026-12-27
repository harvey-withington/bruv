<script lang="ts">
  import { t } from '../lib/i18n'
  import { viewport } from '../lib/viewport.svelte'

  // The settings' tabs: down the left of the dialog, and along its top on a
  // phone. They are one tab stop; the arrows, Home and End move between them.
  interface Tab {
    id: string
    labelKey: string
  }
  interface Props {
    tabs: readonly Tab[]
    active: string
    /** The tabs a search left something in; null when nothing is searched. */
    matching: ReadonlySet<string> | null
    onselect: (id: string) => void
  }
  let { tabs, active, matching, onselect }: Props = $props()

  const STEPS: Readonly<Record<string, number>> = { ArrowUp: -1, ArrowLeft: -1, ArrowDown: 1, ArrowRight: 1 }
  const across = $derived(viewport.layout === 'phone')
  let list: HTMLElement

  // Along the top they can be wider than the phone: the active one is scrolled to.
  $effect(() => {
    if (across) list.querySelector(`[data-tab="${active}"]`)?.scrollIntoView?.({ inline: 'center', block: 'nearest' })
  })

  function target(key: string): Tab | undefined {
    if (key === 'Home') return tabs[0]
    if (key === 'End') return tabs.at(-1)
    const step = STEPS[key]
    if (step === undefined) return undefined
    const index = tabs.findIndex((tab) => tab.id === active)
    return tabs[(index + step + tabs.length) % tabs.length]
  }

  function onkeydown(event: KeyboardEvent): void {
    const next = target(event.key)
    if (!next) return
    event.preventDefault()
    onselect(next.id)
    list.querySelector<HTMLElement>(`[data-tab="${next.id}"]`)?.focus()
  }
</script>

<div class="tabs" role="tablist" aria-label={t('settings.title')} aria-orientation={across ? 'horizontal' : 'vertical'} tabindex="-1" bind:this={list} {onkeydown}>
  {#each tabs as tab (tab.id)}
    <button class:active={tab.id === active} class:dimmed={matching !== null && !matching.has(tab.id)} role="tab" data-tab={tab.id} aria-selected={tab.id === active} tabindex={tab.id === active ? 0 : -1} onclick={() => onselect(tab.id)}>{t(tab.labelKey)}</button>
  {/each}
</div>

<style>
  .tabs {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: 2px;
    width: 168px;
    overflow-y: auto;
    outline: none;
  }
  button {
    flex: none;
    min-height: var(--hit);
    padding: var(--space-1) var(--space-3);
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--text-secondary);
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
    transition:
      background var(--duration-fast),
      color var(--duration-fast);
  }
  button:hover {
    background: var(--bg-subtle);
    color: var(--text-primary);
  }
  .active,
  .active:hover {
    background: color-mix(in srgb, var(--accent) 14%, transparent);
    color: var(--link);
    font-weight: 600;
  }
  .dimmed {
    opacity: 0.35;
  }
  button:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
  @media (max-width: 640px) {
    .tabs {
      flex-direction: row;
      gap: 0;
      width: auto;
      padding: 0 var(--space-3);
      overflow: auto hidden;
      border-bottom: 1px solid var(--border-muted);
      scrollbar-width: none;
    }
    button,
    .active,
    .active:hover {
      background: none;
      border-bottom: 2px solid transparent;
      border-radius: 0;
      white-space: nowrap;
    }
    .active,
    .active:hover {
      border-bottom-color: var(--accent);
    }
  }
</style>
