<script lang="ts">
  import { Star } from 'lucide-svelte'
  import { t } from '../lib/i18n'

  // A rating in whole stars. Hovering previews it; pressing the star it is
  // already at clears it.
  interface Props {
    value: number
    max: number
    onrate: (value: number) => void
  }
  let { value, max, onrate }: Props = $props()

  let hovered = $state(0)
  const shown = $derived(hovered || value)
  const stars = $derived(Array.from({ length: max }, (_, index) => index + 1))
</script>

<span class="stars" role="group" aria-label={t('rating.value', { value, max })} onmouseleave={() => (hovered = 0)}>
  {#each stars as star (star)}
    <button class="star" class:lit={star <= shown} aria-label={t('rating.rate', { value: star, max })} aria-pressed={star === value} onmouseenter={() => (hovered = star)} onclick={() => onrate(star === value ? 0 : star)}>
      <Star size={20} fill={star <= shown ? 'currentColor' : 'none'} />
    </button>
  {/each}
  <span class="count">{value}/{max}</span>
</span>

<style>
  /* 1.0's RatingBlock. */
  .stars {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }
  .star {
    display: grid;
    place-items: center;
    padding: 2px;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    transition: color var(--duration-normal), transform var(--duration-normal);
  }
  .star.lit {
    color: var(--accent);
  }
  .star:hover {
    transform: scale(1.2);
  }
  .count {
    margin-left: 8px;
    color: var(--text-muted);
    font-size: 0.85em;
  }
</style>
