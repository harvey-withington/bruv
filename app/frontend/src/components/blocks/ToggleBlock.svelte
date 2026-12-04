<script lang="ts">
  import { blockName } from '../../lib/blocks/kinds'
  import { t } from '../../lib/i18n'
  import Toggle from '../Toggle.svelte'
  import type { BlockEditorProps } from './types'

  // Yes or no, as a switch. (The type is called `checkbox` in a vault.)
  let { block, onchange }: BlockEditorProps = $props()

  const on = $derived(block.value === true)
</script>

<Toggle checked={on} label={blockName(block)} text={t(on ? 'block.checkbox.yes' : 'block.checkbox.no')} onchange={(value) => onchange({ value })} />
