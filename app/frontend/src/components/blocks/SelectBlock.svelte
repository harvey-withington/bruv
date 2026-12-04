<script lang="ts">
  import { ChevronDown, X } from 'lucide-svelte'
  import { blockName } from '../../lib/blocks/kinds'
  import { asStrings, metaFlag, metaOptions } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import Popover from '../Popover.svelte'
  import type { BlockEditorProps } from './types'

  // A pick from the block's options: one, or with `meta.multi` any number,
  // shown as chips. A value that is no longer among the options stays as
  // it is: editing the options never changes what was picked.
  let { block, onchange }: BlockEditorProps = $props()

  let open = $state(false)
  let trigger = $state<HTMLElement | null>(null)

  const options = $derived([...new Set(metaOptions(block.meta))])
  const multi = $derived(metaFlag(block.meta, 'multi'))
  const chosen = $derived([...new Set(asStrings(block.value))])

  function pick(option: string): void {
    if (multi) {
      onchange({ value: chosen.includes(option) ? chosen.filter((other) => other !== option) : [...chosen, option] })
      return
    }
    open = false
    onchange({ value: option })
  }
</script>

{#if multi && chosen.length > 0}
  <ul class="chips">
    {#each chosen as option (option)}
      <li>
        {option}
        <button class="icon-btn small" title={t('block.select.remove', { option })} aria-label={t('block.select.remove', { option })} onclick={() => pick(option)}><X size={12} /></button>
      </li>
    {/each}
  </ul>
{/if}

<div class="control">
  <button class="field trigger" bind:this={trigger} aria-haspopup="listbox" aria-expanded={open} onclick={() => (open = !open)}>
    {#if !multi && chosen.length > 0}
      <span class="value">{chosen.join(', ')}</span>
    {:else}
      <span class="value placeholder">{t('block.select.placeholder')}</span>
    {/if}
    <ChevronDown size={14} />
  </button>
  {#if chosen.length > 0}
    <button class="icon-btn small" title={t('block.select.clear')} aria-label={t('block.select.clear')} onclick={() => onchange({ value: multi ? [] : '' })}><X size={14} /></button>
  {/if}
</div>

{#if open}
  <Popover anchor={trigger} label={blockName(block)} role="listbox" matchWidth onclose={() => (open = false)}>
    {#each options as option (option)}
      <button class="menu-item" class:selected={chosen.includes(option)} role="option" aria-selected={chosen.includes(option)} onclick={() => pick(option)}>{option}</button>
    {:else}
      <p class="empty-note">{t('block.no_options')}</p>
    {/each}
  </Popover>
{/if}

<style>
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: 0 0 var(--space-1);
    padding: 0;
    list-style: none;
  }
  .chips li {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding-left: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
  }
  .control {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }
  .trigger {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    text-align: left;
    cursor: pointer;
  }
  .value {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .placeholder {
    color: var(--text-faint);
  }
  .empty-note {
    padding: var(--space-2);
  }
</style>
