<script lang="ts">
  import { untrack } from 'svelte'
  import '../../lib/editor/fountain.css'
  import type { DocumentFormatId } from '../../lib/editor/formats'
  import { renderFountain } from '../../lib/editor/formats/fountainRender'
  import { t } from '../../lib/i18n'
  import Markdown from '../Markdown.svelte'

  // The document as it reads: Markdown as the app shows it anywhere, a
  // Fountain script as pages, anything else as its text. It follows the
  // typing a beat behind, so a long script isn't drawn again on every
  // key; the first showing is at once, so Preview never opens blank.
  interface Props {
    text: string
    format: DocumentFormatId
  }
  let { text, format }: Props = $props()

  let body = $state(untrack(() => text))
  $effect(() => {
    const next = text
    const timer = setTimeout(() => (body = next), 150)
    return () => clearTimeout(timer)
  })
  const script = $derived(format === 'fountain' ? renderFountain(body) : '')
</script>

<section class="preview-pane" aria-label={t('document.preview')}>
  <div class="doc-preview {format}">
    {#if format === 'markdown'}
      <Markdown text={body} />
    {:else if format === 'fountain'}
      <!-- renderFountain escapes every bit of the script's text. -->
      {@html script}
    {:else}
      <pre class="doc-plain">{body}</pre>
    {/if}
  </div>
</section>

<style>
  .preview-pane {
    height: 100%;
    min-width: 0;
    min-height: 0;
    padding: 1rem 1.5rem 3rem;
    overflow: auto;
    background: var(--bg-surface);
  }
  .doc-preview {
    max-width: 46rem;
    margin: 0 auto;
  }
  /* A script is its own page width (lib/editor/fountain.css). */
  .doc-preview.fountain {
    max-width: none;
  }
  .doc-plain {
    margin: 0;
    color: var(--text-body);
    font-family: inherit;
    font-size: 0.85rem;
    white-space: pre-wrap;
    word-break: break-word;
  }
</style>
