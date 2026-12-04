<script lang="ts">
  import type { Snippet } from 'svelte'

  // The wide layout: the sidebar always beside the content.
  interface Props {
    /** The sidebar; it is handed a function to call when it has navigated. */
    sidebar: Snippet<[() => void]>
    /** What the top bar says about the content. */
    header: Snippet
    children: Snippet
  }
  let { sidebar, header, children }: Props = $props()
</script>

<div class="shell">
  <aside>{@render sidebar(() => {})}</aside>
  <div class="content">
    <header>{@render header()}</header>
    <main>{@render children()}</main>
  </div>
</div>

<style>
  .shell {
    display: grid;
    grid-template-columns: var(--sidebar-width) 1fr;
    height: 100%;
  }
  aside {
    min-height: 0;
    border-right: 1px solid var(--border);
  }
  .content {
    display: grid;
    grid-template-rows: auto 1fr;
    min-width: 0;
    min-height: 0;
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--topbar-height);
    padding: 0 var(--space-4);
    border-bottom: 1px solid var(--border);
  }
  main {
    min-height: 0;
    overflow: auto;
  }
</style>
