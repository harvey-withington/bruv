<script lang="ts">
  import type { Snippet } from 'svelte'

  // 1.0's card chat slide: the panel grows out of the edge of what is
  // beside it as it opens and shrinks back into it as it closes, while
  // what is inside keeps its final width (so it does not reflow on every
  // frame). Width and opacity only: a transform would break the scroll
  // container inside on WebView2. Without a width it simply fills its
  // place, with no slide (a phone, where it takes the whole screen).
  interface Props {
    /** The panel's width when open, in px; null to fill. */
    width: number | null
    children: Snippet
  }
  let { width, children }: Props = $props()

  const DURATION = 240
  const easing = (p: number) => 1 - Math.pow(1 - p, 4) // ≈ cubic-bezier(0.16, 1, 0.3, 1)
  const still = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches

  function slideOut(node: HTMLElement) {
    const from = node.clientWidth
    return { duration: width === null || still ? 0 : DURATION - 20, easing, css: (p: number) => `width: ${from * p}px; opacity: ${p}; overflow: hidden; min-width: 0;` }
  }
</script>

<div class="panel" class:fill={width === null} style:--panel-width={width === null ? undefined : `${width}px`} out:slideOut>
  <div class="inner">{@render children()}</div>
</div>

<style>
  .panel {
    position: relative;
    display: flex;
    flex: none;
    flex-direction: column;
    width: var(--panel-width);
    max-width: 60vw;
    min-height: 0;
    overflow: hidden;
    animation: slide-in 240ms cubic-bezier(0.16, 1, 0.3, 1) backwards;
  }
  @keyframes slide-in {
    from {
      width: 0;
      opacity: 0;
    }
  }
  .inner {
    display: flex;
    flex: 1;
    flex-direction: column;
    width: var(--panel-width);
    max-width: 60vw;
    min-height: 0;
  }
  .panel.fill {
    flex: 1;
    width: auto;
    max-width: none;
    animation: none;
  }
  .panel.fill .inner {
    width: auto;
    max-width: none;
  }
  @media (prefers-reduced-motion: reduce) {
    .panel {
      animation: none;
    }
  }
</style>
