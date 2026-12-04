<script lang="ts">
  import { drag } from '../lib/dnd.svelte'
  import type { DropTarget } from '../lib/reorder'

  interface Props {
    /** The drop zone this line belongs to. */
    zone: string
    /** The item the line sits before, or DROP_END. */
    before: DropTarget
    /** The direction the zone's items run in. */
    axis?: 'x' | 'y'
  }
  let { zone, before, axis = 'y' }: Props = $props()

  const here = $derived(drag.target?.zone === zone && drag.target.before === before)
</script>

<!-- Where a dragged item would land. It takes no room, so nothing shifts. -->
{#if here}
  <div class="drop-line {axis}" class:copy={drag.copy} data-testid="drop-line"></div>
{/if}

<style>
  .drop-line {
    position: relative;
    flex: none;
    pointer-events: none;
  }
  .drop-line::after {
    content: '';
    position: absolute;
    background: var(--accent);
    border-radius: 2px;
  }
  .drop-line.y {
    height: 0;
  }
  .drop-line.y::after {
    inset: -2px 0 auto 0;
    height: 3px;
  }
  .drop-line.x {
    width: 0;
    align-self: stretch;
  }
  .drop-line.x::after {
    inset: 0 auto 0 -2px;
    width: 3px;
  }
  /* Colour is not the only signal: a copy also shows the copy cursor. */
  .drop-line.copy::after {
    background: var(--success);
  }
</style>
