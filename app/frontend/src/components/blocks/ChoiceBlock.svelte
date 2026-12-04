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
  <p class="empty-note">{t('block.no_options')}</p>
{:else}
  <div class="choices {metaOrientation(block.meta)}" role={single ? 'radiogroup' : 'group'} aria-label={blockName(block)}>
    {#each options as option (option)}
      <label>
        <input type={single ? 'radio' : 'checkbox'} name={block.id} checked={chosen.includes(option)} onchange={() => pick(option)} />
        {option}
      </label>
    {/each}
  </div>
{/if}

<style>
  .choices {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .choices.horizontal {
    flex-flow: row wrap;
    gap: var(--space-1) var(--space-4);
  }
  label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 24px;
    cursor: pointer;
  }
  input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--accent);
    cursor: pointer;
  }
</style>
