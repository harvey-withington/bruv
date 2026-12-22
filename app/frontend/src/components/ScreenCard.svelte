<script lang="ts">
  import type { Snippet } from 'svelte'

  // A screen shown in place of the app, its content on one card in the
  // middle: connecting a browser, an assistant's sign-in. Its heading
  // (h1) and paragraphs are styled here. On a phone the card is the
  // screen.
  interface Props {
    children: Snippet
  }
  let { children }: Props = $props()
</script>

<main class="screen">
  <div class="card">
    {@render children()}
  </div>
</main>

<style>
  .screen {
    display: grid;
    place-items: center;
    min-height: 100%;
    padding: var(--space-4);
    overflow: auto;
  }
  .card {
    display: grid;
    gap: var(--space-3);
    width: 100%;
    max-width: 440px;
    padding: var(--space-6);
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .card :global(h1) {
    margin: 0;
    font-size: var(--text-lg);
    overflow-wrap: anywhere;
  }
  .card :global(p) {
    margin: 0;
  }
  @media (max-width: 640px) {
    .card {
      padding: var(--space-4);
      border: none;
      background: none;
    }
  }
</style>
