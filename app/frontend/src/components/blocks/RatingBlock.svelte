<script lang="ts">
  import { asNumber, maxStars, metaNumber } from '../../lib/blocks/values'
  import Stars from '../Stars.svelte'
  import type { BlockEditorProps } from './types'

  // A rating in stars: five unless the block says otherwise.
  let { block, onchange }: BlockEditorProps = $props()

  const max = $derived(maxStars(metaNumber(block.meta, 'max')))
</script>

<Stars value={asNumber(block.value)} {max} onrate={(value) => onchange({ value })} />
