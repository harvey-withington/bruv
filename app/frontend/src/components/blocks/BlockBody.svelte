<script lang="ts">
  import { t } from '../../lib/i18n'
  import AlarmBlock from './AlarmBlock.svelte'
  import ChoiceBlock from './ChoiceBlock.svelte'
  import DateBlock from './DateBlock.svelte'
  import DividerBlock from './DividerBlock.svelte'
  import ImageBlock from './ImageBlock.svelte'
  import ItemsBlock from './ItemsBlock.svelte'
  import MediaBlock from './MediaBlock.svelte'
  import NumberBlock from './NumberBlock.svelte'
  import ProgressBlock from './ProgressBlock.svelte'
  import RatingBlock from './RatingBlock.svelte'
  import RawBlock from './RawBlock.svelte'
  import SelectBlock from './SelectBlock.svelte'
  import SurveyBlock from './SurveyBlock.svelte'
  import TextBlock from './TextBlock.svelte'
  import ToggleBlock from './ToggleBlock.svelte'
  import UrlBlock from './UrlBlock.svelte'
  import SlideDeckBlock from '../slides/SlideDeckBlock.svelte'
  import WorkspaceFilesBlock from '../workspace/WorkspaceFilesBlock.svelte'
  import type { BlockEditorProps, BlockHost } from './types'

  // The editor for a block, by its type. A type with no editor here (a
  // newer one, a retired one, or one whose editor is not built yet) is
  // shown as it is stored.
  interface Props extends BlockEditorProps {
    /** The block was added a moment ago: start where the user will type. */
    fresh?: boolean
    onpromoteitem?: (text: string) => Promise<boolean>
    /** The card the block is on. Left out in a template. */
    host?: BlockHost
  }
  let { block, onchange, fresh = false, onpromoteitem, host }: Props = $props()
</script>

{#if block.type === 'text'}
  <TextBlock {block} {onchange} {fresh} />
{:else if block.type === 'checklist' || block.type === 'list'}
  <ItemsBlock {block} {onchange} onpromote={onpromoteitem} />
{:else if block.type === 'url'}
  <UrlBlock {block} {onchange} />
{:else if block.type === 'divider'}
  <DividerBlock />
{:else if block.type === 'media'}
  <MediaBlock {block} {onchange} {host} />
{:else if block.type === 'select'}
  <SelectBlock {block} {onchange} />
{:else if block.type === 'number'}
  <NumberBlock {block} {onchange} />
{:else if block.type === 'date'}
  <DateBlock {block} {onchange} />
{:else if block.type === 'rating'}
  <RatingBlock {block} {onchange} />
{:else if block.type === 'checkbox'}
  <ToggleBlock {block} {onchange} />
{:else if block.type === 'radio' || block.type === 'checkbox_group'}
  <ChoiceBlock {block} {onchange} />
{:else if block.type === 'image'}
  <ImageBlock {block} {onchange} {host} />
{:else if block.type === 'progress'}
  <ProgressBlock {block} {onchange} />
{:else if block.type === 'alarm'}
  <AlarmBlock {block} {onchange} />
{:else if block.type === 'survey'}
  <SurveyBlock {block} {onchange} />
{:else if block.type === 'workspace_files'}
  {#if host}
    <WorkspaceFilesBlock {block} {onchange} {host} />
  {:else}
    <p class="empty-note">{t('block.files.template_note')}</p>
  {/if}
{:else if block.type === 'slide_deck'}
  {#if host}
    <SlideDeckBlock {block} {onchange} {host} />
  {:else}
    <p class="empty-note">{t('slide.template_note')}</p>
  {/if}
{:else}
  <RawBlock {block} />
{/if}
