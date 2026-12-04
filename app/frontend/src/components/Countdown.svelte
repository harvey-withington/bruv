<script lang="ts">
  import { remaining } from '../lib/countdown'

  // The time left until a moment, as minutes and seconds, ticking. Says
  // when the moment comes, once.
  interface Props {
    /** The moment, as the server gives it (an ISO date). */
    until: string
    onexpire?: () => void
  }
  let { until, onexpire }: Props = $props()

  let now = $state(Date.now())
  const left = $derived(Math.max(0, new Date(until).getTime() - now))

  $effect(() => {
    const end = new Date(until).getTime()
    const timer = setInterval(() => {
      now = Date.now()
      if (now < end) return
      clearInterval(timer)
      onexpire?.()
    }, 1000)
    return () => clearInterval(timer)
  })
</script>

<time class="countdown" datetime={until}>{remaining(left)}</time>

<style>
  .countdown {
    font-variant-numeric: tabular-nums;
  }
</style>
