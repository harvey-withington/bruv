<script lang="ts">
  // The edge between two panes that drags to resize them. A slider is what
  // a splitter is: it has a value, limits, and takes the arrow keys when
  // focused. Dragging is done here rather than by the slider's own track,
  // since the strip is thinner than one. It sits over the left edge of the
  // pane it is placed in (absolutely, so that pane is position: relative),
  // `at` from it; a horizontal one sits over its top edge and drags up and
  // down.
  interface Props {
    /** What it resizes, for assistive tech. */
    label: string
    value: number
    min: number
    max: number
    /** Arrow keys move the edge by this. */
    step?: number
    /** Dragging left makes the value bigger: it sizes the pane to its right. */
    reversed?: boolean
    /** Where it sits from the pane's left edge, or its top one when horizontal (CSS length). */
    at?: string
    /** It lies across, between a pane and the one below it: dragging up makes the value bigger. */
    horizontal?: boolean
    /** The arrow keys asked for this value. */
    onresize: (value: number) => void
    /** The pointer is here while dragging (its clientY when horizontal). */
    ondrag: (client: number) => void
    /** A drag or a key press has ended: keep the size. */
    onkeep: () => void
  }
  let { label, value, min, max, step = 16, reversed = false, at = '-4px', horizontal = false, onresize, ondrag, onkeep }: Props = $props()

  let dragging = $state(false)

  // While it is dragged nothing selects and the pointer says what it does, wherever it goes (app.css).
  $effect(() => {
    if (!dragging) return
    document.body.dataset.resizing = 'true'
    window.getSelection()?.removeAllRanges()
    return () => delete document.body.dataset.resizing
  })

  function onpointerdown(event: PointerEvent & { currentTarget: HTMLElement }): void {
    event.preventDefault() // the slider's own drag would jump to where its track says
    event.currentTarget.focus()
    event.currentTarget.setPointerCapture(event.pointerId)
    dragging = true
  }

  function onpointermove(event: PointerEvent): void {
    if (dragging) ondrag(horizontal ? event.clientY : event.clientX)
  }

  function onpointerup(): void {
    if (!dragging) return
    dragging = false
    onkeep()
  }
</script>

<input
  class="splitter"
  class:reversed
  class:dragging
  class:horizontal
  type="range"
  aria-label={label}
  aria-orientation={horizontal ? 'horizontal' : 'vertical'}
  {min}
  {max}
  {step}
  {value}
  style:left={horizontal ? undefined : at}
  style:top={horizontal ? at : undefined}
  oninput={(event) => onresize(event.currentTarget.valueAsNumber)}
  onchange={onkeep}
  {onpointerdown}
  {onpointermove}
  {onpointerup}
  onpointercancel={onpointerup}
/>

<style>
  .splitter {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 5;
    width: 7px;
    height: 100%;
    margin: 0;
    padding: 0;
    appearance: none;
    background: none;
    border: none;
    cursor: col-resize;
    touch-action: none;
  }
  .horizontal {
    bottom: auto;
    left: 0;
    width: 100%;
    height: 7px;
    cursor: row-resize;
  }
  /* The track runs the other way: dragging left makes the value bigger. */
  .reversed {
    direction: rtl;
  }
  .splitter::-webkit-slider-thumb {
    appearance: none;
  }
  .splitter::-moz-range-thumb {
    visibility: hidden;
  }
  .splitter:hover,
  .splitter:focus-visible,
  .dragging {
    background: linear-gradient(to right, transparent 3px, var(--accent) 3px, var(--accent) 4px, transparent 4px);
    outline: none;
  }
  .horizontal:hover,
  .horizontal:focus-visible,
  .horizontal.dragging {
    background: linear-gradient(to bottom, transparent 3px, var(--accent) 3px, var(--accent) 4px, transparent 4px);
  }
</style>
