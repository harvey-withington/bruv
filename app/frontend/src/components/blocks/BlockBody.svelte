<script lang="ts">
  import DividerBlock from './DividerBlock.svelte'
  import ItemsBlock from './ItemsBlock.svelte'
  import RawBlock from './RawBlock.svelte'
  import TextBlock from './TextBlock.svelte'
  import UrlBlock from './UrlBlock.svelte'
  import type { BlockEditorProps } from './types'

  // The editor for a block, by its type. A type with no editor here (a
  // newer one, or a retired one) is shown as it is stored.
  interface Props extends BlockEditorProps {
    /** The block was added a moment ago: start where the user will type. */
    fresh?: boolean
    onpromoteitem?: (text: string) => Promise<boolean>
  }
  let { block, onchange, fresh = false, onpromoteitem }: Props = $props()
</script>

{#if block.type === 'text'}
  <TextBlock {block} {onchange} {fresh} />
{:else if block.type === 'checklist' || block.type === 'list'}
  <ItemsBlock {block} {onchange} onpromote={onpromoteitem} />
{:else if block.type === 'url'}
  <UrlBlock {block} {onchange} />
{:else if block.type === 'divider'}
  <DividerBlock />
{:else}
  <RawBlock {block} />
{/if}
