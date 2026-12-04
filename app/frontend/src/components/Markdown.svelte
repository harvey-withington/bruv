<script lang="ts">
  import { renderInline, renderMarkdown } from '../lib/markdown'
  import { taskToggleFromClick } from '../lib/markdownTasks'
  import { route } from '../lib/route.svelte'
  import { session } from '../lib/session.svelte'

  // Text a user (or an agent, an import, the clipper) wrote, shown as
  // Markdown. The HTML is sanitized by lib/markdown before it gets here.
  // Links inside it work: a card link opens the card, a web link opens in
  // a new window, and neither counts as a click on whatever is around it.
  interface Props {
    text: string
    /** Emphasis, code and links only: for one line among others. */
    inline?: boolean
    /** Makes "- [ ]" tasks tickable; called with the text after a tick. */
    ontoggle?: (text: string) => void
  }
  let { text, inline = false, ontoggle }: Props = $props()

  const html = $derived(inline ? renderInline(text) : renderMarkdown(text, { tasks: ontoggle !== undefined }))

  // A link to a card says what the card is called now, not what it was
  // called when the link was written.
  let root = $state<HTMLElement | null>(null)
  $effect(() => {
    void html
    const labels = session.vault?.labels
    if (!root || !labels) return
    for (const link of root.querySelectorAll<HTMLAnchorElement>('a[data-bruv^="card:"]')) {
      const label = labels.get((link.dataset.bruv ?? '').slice('card:'.length))
      if (!label) continue
      link.textContent = label.title
      if (label.context) link.title = label.context
    }
  })

  function follow(link: HTMLAnchorElement): void {
    const [kind, id] = (link.dataset.bruv ?? '').split(/:(.*)/)
    if (kind === 'card' && id) route.openCard(id)
    else if (kind === 'project' && id) route.showProject(id)
    else if (link.href) window.open(link.href, '_blank', 'noopener')
  }

  function onClick(event: MouseEvent): void {
    if (ontoggle) {
      const toggled = taskToggleFromClick(event, text)
      if (toggled !== null) ontoggle(toggled)
    }
    const target = event.target instanceof Element ? event.target : null
    const link = target?.closest('a')
    if (link) {
      event.preventDefault()
      follow(link)
    }
    // A press on a link or a tick box is not a press on what surrounds it.
    if (link || target?.closest('input')) event.stopPropagation()
  }

  /** Listens for clicks on what the Markdown rendered: the links and boxes are the controls. */
  function clicks(node: HTMLElement) {
    node.addEventListener('click', onClick)
    return { destroy: () => node.removeEventListener('click', onClick) }
  }
</script>

{#if inline}
  <span class="markdown" bind:this={root} use:clicks>{@html html}</span>
{:else}
  <div class="markdown" bind:this={root} use:clicks>{@html html}</div>
{/if}

<style>
  .markdown {
    min-width: 0;
    overflow-wrap: anywhere;
    line-height: 1.5;
  }
  .markdown :global(:first-child) {
    margin-top: 0;
  }
  .markdown :global(:last-child) {
    margin-bottom: 0;
  }
  .markdown :global(p),
  .markdown :global(ul),
  .markdown :global(ol),
  .markdown :global(pre),
  .markdown :global(blockquote),
  .markdown :global(table) {
    margin: 0 0 var(--space-2);
  }
  .markdown :global(h1),
  .markdown :global(h2),
  .markdown :global(h3),
  .markdown :global(h4) {
    margin: var(--space-3) 0 var(--space-1);
    color: var(--text-primary);
    font-size: var(--text-md);
    font-weight: 600;
  }
  .markdown :global(h1) {
    font-size: var(--text-lg);
  }
  .markdown :global(ul),
  .markdown :global(ol) {
    padding-left: var(--space-6);
  }
  .markdown :global(li:has(> input[type='checkbox'])) {
    list-style: none;
    margin-left: calc(-1 * var(--space-6));
  }
  .markdown :global(a) {
    color: var(--link);
    cursor: pointer;
    text-decoration: underline;
  }
  .markdown :global(code) {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
    font-size: 0.9em;
  }
  .markdown :global(pre) {
    overflow: auto;
    padding: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
  .markdown :global(pre code) {
    padding: 0;
    background: none;
  }
  .markdown :global(blockquote) {
    padding-left: var(--space-3);
    border-left: 3px solid var(--border);
    color: var(--text-secondary);
  }
  .markdown :global(img) {
    max-width: 100%;
  }
  .markdown :global(th),
  .markdown :global(td) {
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border-muted);
  }
  .markdown :global(input.md-task) {
    cursor: pointer;
  }
</style>
