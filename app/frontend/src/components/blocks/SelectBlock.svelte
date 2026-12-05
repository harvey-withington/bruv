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
        <button class="chip-remove" aria-label={t('block.select.remove', { option })} onclick={() => pick(option)}><X size={12} /></button>
      </li>
    {/each}
  </ul>
{/if}

<!-- 1.0's select control: the value (or placeholder), then clear and the chevron, in one box. -->
<div class="control">
  <button class="trigger" bind:this={trigger} aria-haspopup="listbox" aria-expanded={open} onclick={() => (open = !open)}>
    {#if !multi && chosen.length > 0}
      <span class="value">{chosen.join(', ')}</span>
    {:else}
      <span class="value placeholder">{multi ? '' : t('block.select.placeholder')}</span>
    {/if}
  </button>
  <span class="controls">
    {#if chosen.length > 0}
      <button class="clear" title={t('common.cancel')} aria-label={t('common.cancel')} onclick={() => onchange({ value: multi ? [] : '' })}><X size={14} /></button>
    {/if}
    <button class="chevron" tabindex="-1" aria-hidden="true" onclick={() => (open = !open)}><ChevronDown size={16} /></button>
  </span>
</div>

{#if open}
  <Popover anchor={trigger?.parentElement ?? trigger} label={blockName(block)} role="listbox" matchWidth onclose={() => (open = false)}>
    {#each options as option (option)}
      <button class="option" class:selected={chosen.includes(option)} role="option" aria-selected={chosen.includes(option)} onclick={() => pick(option)}>{option}</button>
    {:else}
      <p class="none">{t('block.no_options')}</p>
    {/each}
  </Popover>
{/if}

<style>
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin: 0 0 4px;
    padding: 0;
    list-style: none;
  }
  /* 1.0's chip: the accent's text on no fill (its --accent-bg was never defined). */
  .chips li {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px;
    border-radius: 12px;
    color: var(--accent);
    font-size: 0.85em;
  }
  .chip-remove {
    display: inline-flex;
    padding: 0;
    background: none;
    border: none;
    color: var(--accent);
    cursor: pointer;
  }
  .control {
    display: flex;
    align-items: center;
    min-height: 34px;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    cursor: pointer;
  }
  .control:hover {
    border-color: var(--accent);
  }
  .trigger {
    display: flex;
    flex: 1;
    align-self: stretch;
    align-items: center;
    min-width: 0;
    padding: 6px 0 6px 10px;
    background: none;
    border: none;
    color: var(--text-primary);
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
    color: var(--text-muted);
  }
  .controls {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 2px;
    padding-right: 10px;
  }
  .clear {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 2px;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .clear:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .chevron {
    display: flex;
    padding: 0;
    background: none;
    border: none;
    color: inherit;
    cursor: pointer;
  }
  .option {
    display: block;
    width: 100%;
    padding: 8px 12px;
    background: none;
    border: none;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .option:hover,
  .option:focus-visible {
    background: var(--bg-hover);
    outline: none;
  }
  .option.selected {
    color: var(--accent);
  }
  .none {
    margin: 0;
    padding: 8px 12px;
    color: var(--text-muted);
    font-style: italic;
  }
</style>
