<script lang="ts">
  import { Layers } from 'lucide-svelte'
  import type { CardTypeInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import Popover from './Popover.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // Which card types a category takes: none ticked means any. A category
  // that takes only some refuses the others when they are dropped on it.
  interface Props {
    cardTypes: readonly CardTypeInfo[]
    /** The type ids accepted; empty for any. */
    accepted: readonly string[]
    onchange: (accepted: string[]) => void
  }
  let { cardTypes, accepted, onchange }: Props = $props()

  let open = $state(false)
  let button = $state<HTMLElement | null>(null)
  const limited = $derived(accepted.length > 0)

  function toggle(id: string, on: boolean): void {
    // Kept in the order the types are listed, whatever order they were ticked in.
    onchange(cardTypes.map((type) => type.id).filter((other) => (other === id ? on : accepted.includes(other))))
  }
</script>

<button class="icon-btn" class:limited bind:this={button} aria-haspopup="dialog" aria-expanded={open} title={t(limited ? 'category.types_some' : 'category.types_any', { count: accepted.length })} aria-label={t('category.types')} onclick={() => (open = !open)}><Layers size={13} /></button>

{#if open}
  <Popover anchor={button} label={t('category.types')} onclose={() => (open = false)}>
    <p class="hint">{t('category.types_hint')}</p>
    {#each cardTypes as type (type.id)}
      <label class="menu-item">
        <input type="checkbox" checked={accepted.includes(type.id)} onchange={(event) => toggle(type.id, event.currentTarget.checked)} />
        <TypeBadge id={type.id} {type} />
      </label>
    {/each}
    <button class="menu-item" disabled={!limited} onclick={() => onchange([])}>{t('category.types_clear')}</button>
  </Popover>
{/if}

<style>
  .limited {
    color: var(--accent);
  }
  .hint {
    max-width: 240px;
    margin: 0;
    padding: var(--space-1) var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  input {
    accent-color: var(--accent);
  }
</style>
