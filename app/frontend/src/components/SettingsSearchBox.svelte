<script lang="ts">
  import { Search, X } from 'lucide-svelte'
  import { t } from '../lib/i18n'

  // The Settings dialog's search field, in its header as in 1.0, with an
  // X that clears it once something is typed. The dialog leaves Enter in
  // it alone (data-settings-search).
  interface Props {
    value: string
  }
  let { value = $bindable() }: Props = $props()

  let field = $state<HTMLInputElement | null>(null)

  function clear(): void {
    value = ''
    field?.focus()
  }
</script>

<div class="search-box">
  <Search size={14} />
  <input bind:this={field} bind:value type="text" class="search-input" placeholder={t('settings.search_placeholder')} aria-label={t('settings.search_placeholder')} data-settings-search />
  {#if value}
    <button class="search-clear" title={t('search.clear')} aria-label={t('search.clear')} onclick={clear}><X size={12} /></button>
  {/if}
</div>

<style>
  .search-box {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0 0.6rem;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--bg-elevated);
    color: var(--text-muted);
  }
  .search-box:focus-within {
    border-color: var(--accent);
  }
  .search-input {
    flex: 1;
    min-width: 0;
    padding: 0.45rem 0;
    border: none;
    background: transparent;
    color: var(--text-primary);
    font-size: 0.8rem;
    outline: none;
  }
  .search-input::placeholder {
    color: var(--text-muted);
  }
  .search-clear {
    display: flex;
    align-items: center;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .search-clear:hover {
    color: var(--text-primary);
  }
</style>
