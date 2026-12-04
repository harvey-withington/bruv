<script lang="ts">
  import type { Snippet } from 'svelte'
  import { anchorTo, clickOutside, portal } from '../lib/actions'
  import { layer } from '../lib/layers'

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
  }
  let { anchor, label, onclose, children, matchWidth = false, role = 'dialog' }: Props = $props()
</script>

<div class="popover" {role} aria-label={label} use:portal use:anchorTo={{ anchor, matchWidth }} use:clickOutside={{ onOutside: onclose, exclude: [anchor] }} use:layer={{ onEscape: onclose }}>
  {@render children()}
</div>

<style>
  .popover {
    position: fixed;
    z-index: 1100;
    max-width: calc(100vw - 16px);
    max-height: calc(100vh - 16px);
    overflow: auto;
    padding: var(--space-1);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px var(--shadow-lg);
  }
</style>
