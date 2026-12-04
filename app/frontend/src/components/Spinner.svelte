<script lang="ts">
  import { LoaderCircle } from 'lucide-svelte'

  // Something is under way: the turning circle a button shows in place of
  // its icon while its work runs. Say what is under way in words beside it
  // or in the button's tooltip; this is decoration.
  interface Props {
    size?: number
  }
  let { size = 14 }: Props = $props()
</script>

<span class="spinner" aria-hidden="true"><LoaderCircle {size} /></span>

<style>
  .spinner {
    display: inline-grid;
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
