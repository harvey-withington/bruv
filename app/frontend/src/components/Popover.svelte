<script lang="ts">
  import { onDestroy, type Snippet } from 'svelte'
  import { anchorTo, clickOutside, portal } from '../lib/actions'
  import { pushLayer } from '../lib/layers'

  // Something that opens beside the control that opened it: a menu, a
  // picker, a dropdown. It sits over everything (dialogs included), keeps
  // beside its anchor as the page moves, and closes on Escape or a press
  // anywhere else. Whoever opens it owns whether it is open.
  interface Props {
    /** The control it belongs to. A press on it is left for it to handle. */
    anchor: HTMLElement | null
    /** What it is, for assistive tech. */
    label: string
    onclose: () => void
    children: Snippet
    /** Take the anchor's width: a dropdown under its field. */
    matchWidth?: boolean
    role?: 'menu' | 'listbox' | 'dialog'
    /** Enter while it is open, for one whose choices are driven from a field. Return false to decline. */
    onenter?: (event: KeyboardEvent) => void | boolean
  }
  let { anchor, label, onclose, children, matchWidth = false, role = 'dialog', onenter }: Props = $props()

  // Escape always ends here, whatever onclose happens to return
  // (`() => (open = false)` returns false, which a layer reads as "not mine").
  function onEscape(): void {
    onclose()
  }

  // On the stack before anything inside is made, so a field in the
  // popover (whose layer comes after) is above it.
  const keys = pushLayer({
    onEscape,
    get onEnter() {
      return onenter
    },
  })
  onDestroy(keys.remove)
</script>

<div class="popover" {role} aria-label={label} use:portal use:anchorTo={{ anchor, matchWidth }} use:clickOutside={{ onOutside: onclose, exclude: [anchor] }}>
  {@render children()}
</div>

<style>
  .popover {
    position: fixed;
    z-index: 1100;
    max-width: calc(100vw - 16px);
    max-height: calc(100vh - 16px);
    /* A phone's 100vh reaches behind its browser bar; this is what shows. */
    max-height: calc(100dvh - 16px);
    overflow: auto;
    overscroll-behavior: contain;
    padding: var(--space-1);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px var(--shadow-lg);
  }
</style>
