<script lang="ts">
  import { untrack } from 'svelte'
  import { asText } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import MarkdownField from '../MarkdownField.svelte'
  import type { BlockEditorProps } from './types'

  // Prose, as Markdown. A text block just added opens ready to type in.
  interface Props extends BlockEditorProps {
    fresh?: boolean
  }
  let { block, onchange, fresh = false }: Props = $props()

  let editing = $state(untrack(() => fresh))
</script>

<MarkdownField value={asText(block.value)} label={block.label || t('block.type.text')} placeholder={t('block.text_placeholder')} bind:editing onsave={(value) => onchange({ value })} />
