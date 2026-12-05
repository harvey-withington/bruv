<script lang="ts">
  import type { Place } from '../lib/api/contract.gen'
  import { placeLabel } from '../lib/activityText'

  // Where a card is (or was) filed, as one small line: 1.0's card path.
  // It goes to the project when the project is still there; otherwise it
  // is only words.
  interface Props {
    place: Place
    /** Shows the place's project; absent when the project no longer exists. */
    onshow?: () => void
  }
  let { place, onshow }: Props = $props()

  const label = $derived(placeLabel(place))
</script>

{#if onshow}
  <button class="card-path" title={label} onclick={onshow}>{label}</button>
{:else}
  <span class="card-path" title={label}>{label}</span>
{/if}

<style>
  .card-path {
    display: block;
    width: 100%;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-secondary);
    font-family: inherit;
    font-size: 0.67rem;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    transition: color var(--duration-fast);
  }
  button.card-path {
    cursor: pointer;
  }
  button.card-path:hover {
    color: var(--accent);
  }
</style>
