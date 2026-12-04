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
      <Star size={18} fill={star <= shown ? 'currentColor' : 'none'} />
    </button>
  {/each}
  <span class="count">{value}/{max}</span>
</span>

<style>
  .stars {
    display: inline-flex;
    align-items: center;
  }
  .star {
    display: grid;
    place-items: center;
    width: 26px;
    height: var(--hit);
    padding: 0;
    background: none;
    border: none;
    color: var(--text-faint);
    cursor: pointer;
  }
  .star.lit {
    color: var(--warning);
  }
  .count {
    margin-left: var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
