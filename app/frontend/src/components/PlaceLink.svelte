<script lang="ts">
  import type { Place } from '../lib/api/contract.gen'
  import { placeLabel } from '../lib/activityText'
  import { t } from '../lib/i18n'

  // Where a card is (or was) filed, as one line. It goes to the project
  // when the project is still there; otherwise it is only words.
  interface Props {
    place: Place
    /** Shows the place's project; absent when the project no longer exists. */
    onshow?: () => void
  }
  let { place, onshow }: Props = $props()

  const label = $derived(placeLabel(place))
</script>

{#if onshow}
  <button class="place" title={t('place.show', { name: place.project_name })} onclick={onshow}>{label}</button>
{:else}
  <span class="place">{label}</span>
{/if}

<style>
  .place {
    display: block;
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  button.place {
    cursor: pointer;
  }
  button.place:hover,
  button.place:focus-visible {
    color: var(--accent);
    text-decoration: underline;
  }
</style>
