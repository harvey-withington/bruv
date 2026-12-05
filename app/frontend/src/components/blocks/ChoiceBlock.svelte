<script lang="ts">
  import { blockName } from '../../lib/blocks/kinds'
  import { asStrings, metaOptions, metaOrientation } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import type { BlockEditorProps } from './types'

  // Every option on show: one to pick (a radio group, whose value is the
  // option) or any number (a checkbox group, whose value lists them in the
  // order they were ticked). A radio cannot be unpicked here; Clear value
  // on the block does that.
  let { block, onchange }: BlockEditorProps = $props()

  const single = $derived(block.type === 'radio')
  const options = $derived([...new Set(metaOptions(block.meta))])
  const chosen = $derived(asStrings(block.value))

  function pick(option: string): void {
    if (single) onchange({ value: option })
    else onchange({ value: chosen.includes(option) ? chosen.filter((other) => other !== option) : [...chosen, option] })
  }
</script>

{#if options.length === 0}
  <span class="empty">{t('block.no_options')}</span>
{:else}
  <div class="choices {metaOrientation(block.meta)}" role={single ? 'radiogroup' : 'group'} aria-label={blockName(block)}>
    {#each options as option (option)}
      <label>
        <input class="visually-hidden" type={single ? 'radio' : 'checkbox'} name={block.id} checked={chosen.includes(option)} onchange={() => pick(option)} />
        <span class={single ? 'dot' : 'box'} aria-hidden="true"></span>
        <span class="text">{option}</span>
      </label>
    {/each}
  </div>
{/if}

<style>
  /* 1.0's RadioBlock and CheckboxGroupBlock: a small drawn dot or box. */
  .choices {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .choices.horizontal {
    flex-flow: row wrap;
    gap: 4px 12px;
  }
  label {
    position: relative;
    display: flex;
    align-items: center;
    gap: 5px;
    cursor: pointer;
  }
  .dot,
  .box {
    position: relative;
    flex-shrink: 0;
    width: 12px;
    height: 12px;
    border: 1.5px solid var(--border);
    transition: background var(--duration-normal), border-color var(--duration-normal);
  }
  .dot {
    border-radius: 50%;
  }
  .dot::after {
    content: '';
    position: absolute;
    inset: 0;
    width: 4px;
    height: 4px;
    margin: auto;
    background: var(--accent);
    border-radius: 50%;
    transform: scale(0);
    transition: transform var(--duration-normal);
  }
  .box {
    border-radius: 2px;
  }
  .box::after {
    content: '';
    position: absolute;
    top: 0.5px;
    left: 3px;
    width: 3px;
    height: 6px;
    border: solid var(--on-color);
    border-width: 0 1.5px 1.5px 0;
    transform: rotate(45deg) scale(0);
    transition: transform var(--duration-normal);
  }
  input:checked + .dot {
    border-color: var(--accent);
  }
  input:checked + .dot::after {
    transform: scale(1);
  }
  input:checked + .box {
    background: var(--accent);
    border-color: var(--accent);
  }
  input:checked + .box::after {
    transform: rotate(45deg) scale(1);
  }
  input:focus-visible + .dot,
  input:focus-visible + .box {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .text {
    color: var(--text-primary);
    font-size: 0.8em;
  }
  .empty {
    color: var(--text-muted);
    font-size: 0.85em;
    font-style: italic;
  }
</style>
