<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { BLOCK_TYPES, blockIcon, type BlockType } from '../../lib/blocks/kinds'
  import { t } from '../../lib/i18n'
  import Popover from '../Popover.svelte'

  // "Add a block": 1.0's green button, and the types to choose from.
  interface Props {
    onpick: (type: BlockType) => void
  }
  let { onpick }: Props = $props()

  let open = $state(false)
  let button = $state<HTMLElement | null>(null)

  function pick(type: BlockType): void {
    open = false
    onpick(type)
  }
</script>

<button class="add" bind:this={button} aria-haspopup="menu" aria-expanded={open} title={t('block.add')} onclick={() => (open = !open)}><Plus size={12} />{t('block.add')}</button>

{#if open}
  <Popover anchor={button} label={t('block.add')} role="menu" onclose={() => (open = false)}>
    <div class="types">
      {#each BLOCK_TYPES as type (type)}
        {@const TypeIcon = blockIcon(type)}
        <button class="type" role="menuitem" title={t(`block.type.${type}`)} onclick={() => pick(type)}><TypeIcon size={14} /><span>{t(`block.type.${type}`)}</span></button>
      {/each}
    </div>
  </Popover>
{/if}

<style>
  .add {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.15rem 0.55rem 0.15rem 0.35rem;
    background: var(--success);
    border: 1px solid var(--success);
    border-radius: 4px;
    color: var(--on-color);
    font-size: 0.75rem;
    font-weight: 500;
    white-space: nowrap;
    cursor: pointer;
    transition: background var(--duration-normal);
  }
  .add:hover,
  .add:focus-visible {
    background: var(--success-hover);
    border-color: var(--success-hover);
  }
  /* 1.0's .dropdown-menu--grid of .dropdown-menu-item. */
  .types {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 2px;
    min-width: 220px;
  }
  .type {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.4rem 0.6rem;
    background: transparent;
    border: none;
    border-radius: 5px;
    color: var(--text-body);
    font-size: 0.8rem;
    text-align: left;
    white-space: nowrap;
    cursor: pointer;
  }
  .type:hover,
  .type:focus-visible {
    background: var(--bg-elevated);
    color: var(--text-primary);
    outline: none;
  }
  @media (max-width: 400px) {
    .types {
      grid-template-columns: 1fr;
    }
  }
</style>
