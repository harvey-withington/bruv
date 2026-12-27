<script lang="ts">
  import { X } from 'lucide-svelte'
  import { onDestroy, type Snippet } from 'svelte'
  import { fade } from 'svelte/transition'
  import { focusTrap, movable, portal } from '../lib/actions'
  import { t } from '../lib/i18n'
  import { pushLayer } from '../lib/layers'

  interface Props {
    title: string
    onclose: () => void
    children: Snippet
    /**
     * Shown in the header instead of the title, for a dialog whose content
     * already says what it is (an open card shows its own title). The
     * title is still the dialog's name for assistive tech.
     */
    heading?: Snippet
    /** Buttons, right-aligned under the content. */
    footer?: Snippet
    /** Enter while nothing in the dialog handles it. Return false to decline. */
    onenter?: (event: KeyboardEvent) => void | boolean
    /** card: 1.0's card dialog, most of the window tall, near the top, as wide as its content (the card, and the chat when it slides out beside it). tabbed: one size whatever tab is on show (Settings). */
    size?: 'small' | 'medium' | 'large' | 'wide' | 'tabbed' | 'card' | 'picker'
    /** The content lays out the whole dialog, header and close button included (the open card does). */
    bare?: boolean
    /** alertdialog for a question that must be answered. */
    role?: 'dialog' | 'alertdialog'
  }
  let { title, onclose, children, heading, footer, onenter, size = 'medium', bare = false, role = 'dialog' }: Props = $props()

  const titleId = $props.id()
  /** 1.0's fade out. */
  const OUT_MS = 150

  // Escape always ends here, whatever onclose happens to return
  // (`() => (open = false)` returns false, which a layer reads as "not mine").
  function onEscape(): void {
    onclose()
  }

  // The dialog's layer goes on the stack before anything inside it is
  // made, so a field in the dialog (whose layer comes after) is always
  // above it: Escape in the field ends the field's edit, not the dialog.
  const keys = pushLayer({
    onEscape,
    get onEnter() {
      return onenter
    },
  })
  onDestroy(keys.remove)
</script>

<!-- Fades in and out as 1.0's did; moved by its title bar (the open card's own header, for a bare one). -->
<div class="overlay" use:portal out:fade|global={{ duration: OUT_MS }}>
  <button class="backdrop" tabindex="-1" aria-label={t('common.close')} onclick={onclose}></button>
  <div class="dialog {size}" {role} aria-modal="true" aria-label={heading || bare ? title : undefined} aria-labelledby={heading || bare ? undefined : titleId} tabindex="-1" use:focusTrap use:movable={'header'}>
    {#if bare}
      {@render children()}
    {:else}
    <header>
      {#if heading}
        <div class="heading">{@render heading()}</div>
      {:else}
        <h2 id={titleId}>{title}</h2>
      {/if}
      <button class="close" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}>
        <X size={18} />
      </button>
    </header>
    <div class="body">{@render children()}</div>
    {#if footer}
      <footer>{@render footer()}</footer>
    {/if}
    {/if}
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 1000;
    display: grid;
    /* One cell the size of the window, so a tall dialog scrolls inside itself. */
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
    place-items: center;
    padding: var(--space-4);
  }
  .backdrop {
    position: absolute;
    inset: 0;
    background: var(--bg-overlay);
    border: none;
    cursor: default;
    animation: fade-in var(--duration-normal) var(--ease-out);
  }
  .dialog {
    position: relative;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-height: 100%;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    box-shadow: 0 8px 32px var(--shadow-lg);
    outline: none;
    animation: fade-in-scale var(--duration-moderate) var(--ease-out);
  }
  .small {
    max-width: 420px;
  }
  .medium {
    max-width: 640px;
  }
  .large {
    max-width: 960px;
  }
  .wide {
    max-width: 1320px;
  }
  .tabbed {
    max-width: 820px;
    height: 710px;
    border-radius: 12px;
  }
  /* picker: 1.0's icon and colour pickers, as wide as their own content, with 1.0's corners and shadow. */
  .picker {
    width: auto;
    max-width: 95vw;
    border-radius: 8px;
    box-shadow: 0 8px 24px var(--shadow);
  }
  .card {
    align-self: start;
    width: auto;
    max-width: 95vw;
    height: 85vh;
    margin-top: calc(3rem - var(--space-4));
    overflow: hidden;
    animation-duration: var(--duration-slow);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
  }
  .heading {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }
  h2 {
    flex: 1;
    margin: 0;
    font-size: var(--text-lg);
    font-weight: 600;
    color: var(--text-primary);
  }
  .close {
    display: grid;
    place-items: center;
    width: var(--hit);
    height: var(--hit);
    background: none;
    border: none;
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    cursor: pointer;
  }
  .close:hover {
    background: var(--bg-subtle-hover);
  }
  .body {
    min-height: 0;
    overflow: auto;
    padding: 0 var(--space-4) var(--space-4);
    color: var(--text-body);
  }
  footer {
    display: flex;
    /* A footer with more buttons than a phone is wide puts the rest on a second row. */
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
    border-top: 1px solid var(--border-muted);
  }

  /* On a phone a dialog is the whole screen. */
  @media (max-width: 640px) {
    .overlay {
      padding: 0;
    }
    .dialog {
      max-width: none;
      height: 100%;
      border: none;
      border-radius: 0;
    }
    .card {
      width: 100%;
      margin-top: 0;
    }
    .picker {
      width: 100%;
    }
  }
</style>
