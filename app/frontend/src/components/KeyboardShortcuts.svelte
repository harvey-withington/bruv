<script lang="ts">
  import { Search, X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

  // 1.0's list of keyboard shortcuts, opened with ? anywhere but a field:
  // the keys BRUV answers to, by where they work, narrowed by what is
  // typed in its search.
  interface Props {
    onclose: () => void
  }
  let { onclose }: Props = $props()

  interface Shortcut {
    keys: string[]
    descKey: string
  }
  interface ShortcutGroup {
    titleKey: string
    shortcuts: Shortcut[]
  }

  /** The key named by a word rather than printed on a key. */
  const DRAG = 'Drag'

  const groups: ShortcutGroup[] = [
    {
      titleKey: 'shortcuts.group_global',
      shortcuts: [
        { keys: ['?'], descKey: 'shortcuts.show_shortcuts' },
        { keys: ['Esc'], descKey: 'shortcuts.close_dialog' },
      ],
    },
    {
      titleKey: 'shortcuts.group_board',
      shortcuts: [
        { keys: ['P'], descKey: 'shortcuts.toggle_project_chat' },
        { keys: ['W'], descKey: 'shortcuts.toggle_workspace' },
        { keys: ['Ctrl', DRAG], descKey: 'shortcuts.duplicate_card' },
      ],
    },
    {
      titleKey: 'shortcuts.group_card',
      shortcuts: [
        { keys: ['Esc'], descKey: 'shortcuts.close_card' },
        { keys: ['Enter'], descKey: 'shortcuts.save_field' },
        { keys: ['Ctrl', 'Enter'], descKey: 'shortcuts.save_close_card' },
      ],
    },
    {
      titleKey: 'shortcuts.group_chat',
      shortcuts: [
        { keys: ['Enter'], descKey: 'shortcuts.send_message' },
        { keys: ['Shift', 'Enter'], descKey: 'shortcuts.newline' },
      ],
    },
  ]

  let filter = $state('')

  const keyLabel = (key: string): string => (key === DRAG ? t('shortcuts.key_drag') : key)

  const shown = $derived.by(() => {
    const query = filter.trim().toLowerCase()
    if (!query) return groups
    return groups
      .map((group) => ({
        ...group,
        shortcuts: group.shortcuts.filter((s) => t(s.descKey).toLowerCase().includes(query) || s.keys.map(keyLabel).join('+').toLowerCase().includes(query)),
      }))
      .filter((group) => group.shortcuts.length > 0)
  })
</script>

<Dialog title={t('shortcuts.title')} bare {onclose}>
  <div class="shortcuts-panel">
    <header class="shortcuts-header">
      <h2>{t('shortcuts.title')}</h2>
      <div class="search-box">
        <Search size={14} />
        <input type="text" aria-label={t('shortcuts.search_placeholder')} placeholder={t('shortcuts.search_placeholder')} bind:value={filter} data-autofocus />
      </div>
      <button class="close-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
    </header>

    <div class="shortcuts-body">
      {#each shown as group (group.titleKey)}
        <div class="shortcut-group">
          <h3>{t(group.titleKey)}</h3>
          {#each group.shortcuts as shortcut (shortcut.descKey)}
            <div class="shortcut-row">
              <span class="shortcut-desc">{t(shortcut.descKey)}</span>
              <span class="shortcut-keys">
                {#each shortcut.keys as key, i (key)}
                  {#if i > 0}<span class="key-sep">+</span>{/if}
                  <kbd>{keyLabel(key)}</kbd>
                {/each}
              </span>
            </div>
          {/each}
        </div>
      {/each}
      {#if shown.length === 0}
        <p class="no-results">{t('shortcuts.no_results')}</p>
      {/if}
    </div>
  </div>
</Dialog>

<style>
  /* 1.0's panel is its own size and colour; the shared Dialog holds it. */
  @media (min-width: 641px) {
    :global(.overlay > .dialog:has(> .shortcuts-panel)) {
      width: min(520px, 90vw);
      max-height: 70vh;
      background: var(--bg-base);
      border-color: var(--border-muted);
      box-shadow: 0 8px 32px var(--shadow);
    }
  }
  .shortcuts-panel {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .shortcuts-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .shortcuts-header h2 {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text-strong);
    white-space: nowrap;
  }
  .search-box {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    flex: 1;
    padding: 0.3rem 0.5rem;
    border: 1px solid var(--border-muted);
    border-radius: 5px;
    background: var(--bg-surface);
    color: var(--text-muted);
    transition: border-color var(--duration-normal);
  }
  .search-box:focus-within {
    border-color: var(--accent);
  }
  .search-box input {
    width: 100%;
    border: none;
    background: none;
    outline: none;
    color: var(--text-body);
    font-size: 0.8rem;
  }
  .close-btn {
    display: flex;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
    transition: color var(--duration-normal), background var(--duration-normal);
  }
  .close-btn:hover {
    color: var(--text-strong);
    background: var(--bg-subtle-hover);
  }
  .shortcuts-body {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    min-height: 0;
    padding: 0.75rem 1rem;
    overflow-y: auto;
  }
  .shortcut-group h3 {
    margin: 0 0 0.4rem 0;
    font-size: 0.7rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
  }
  .shortcut-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.3rem 0;
  }
  .shortcut-desc {
    font-size: 0.8rem;
    color: var(--text-body);
  }
  .shortcut-keys {
    display: flex;
    align-items: center;
    gap: 0.2rem;
  }
  kbd {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 24px;
    height: 22px;
    padding: 0 0.4rem;
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 0.68rem;
    font-family: inherit;
    font-weight: 500;
    box-shadow: 0 1px 0 var(--border-muted);
  }
  .key-sep {
    font-size: 0.65rem;
    color: var(--text-faint);
  }
  .no-results {
    margin: 0;
    padding: 1rem;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
</style>
