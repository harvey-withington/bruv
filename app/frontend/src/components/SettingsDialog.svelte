<script lang="ts">
  import { X } from 'lucide-svelte'
  import { onDestroy, untrack } from 'svelte'
  import type { ServerApi, ShellApi } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { SettingsForm } from '../lib/settingsForm.svelte'
  import { fieldVisibility, matchSettings, tabsMatching } from '../lib/settingsSearch'
  import { showToast } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'
  import SettingsSearchBox from './SettingsSearchBox.svelte'
  import { settingsTabs } from './settingsTabs'

  // The settings, in tabs (see settingsTabs.ts), laid out as 1.0's: a
  // header with the search, the tab bar, the tab, and Cancel and Save.
  // Nothing is saved until Save, which saves every tab's changes and
  // closes; Cancel, Escape and the X throw the changes away. The settings
  // are read afresh each time the dialog opens.
  interface Props {
    server: ServerApi
    /** The desktop shell, which keeps this device's own settings; null in a browser. */
    shell: ShellApi | null
    onclose: () => void
    /** The tab to open on; the first when absent. */
    initialTab?: string
  }
  let { server, shell, onclose, initialTab }: Props = $props()

  const form = untrack(() => new SettingsForm(server, shell))
  void form.load()
  onDestroy(session.onSettingsChanged((kind) => form.changedElsewhere(kind)))

  let active = $state(untrack(() => initialTab) ?? '')
  let query = $state('')

  // The search, as 1.0's: tabs with nothing that matches are dimmed, and
  // the dialog moves to the first tab that has something.
  const matching = $derived(matchSettings(query))
  const matchingTabs = $derived(tabsMatching(matching))
  const visible = $derived(fieldVisibility(matching))
  const tab = $derived(settingsTabs.find((candidate) => candidate.id === active) ?? settingsTabs[0]!)
  $effect(() => {
    if (!matchingTabs || matchingTabs.has(untrack(() => tab.id))) return
    const first = settingsTabs.find((candidate) => matchingTabs.has(candidate.id))
    if (first) active = first.id
  })

  const needed = $derived('needs' in tab ? tab.needs.map((id) => form.section(id)) : [])
  const failed = $derived(needed.filter((section) => section.state === 'error'))
  const loading = $derived(needed.some((section) => section.state === 'loading'))
  const busy = $derived(form.saving || form.loading)

  async function save(): Promise<void> {
    if (busy) return
    const failures = await form.save()
    if (failures.length === 0) return onclose()
    showToast(t('settings.error.save', { sections: failures.map((failure) => t(failure.nameKey)).join(', '), error: failures[0]!.error }), 'error')
  }

  const submit = submitOnEnter(() => void save())
  /** Enter in a field of a tab that saves for itself is that tab's, as is Enter in the search; Ctrl+Enter still saves the dialog. */
  function onenter(event: KeyboardEvent): boolean | void {
    if (event.ctrlKey || event.metaKey) return submit(event)
    if ('panel' in tab || (event.target instanceof HTMLElement && event.target.hasAttribute('data-settings-search'))) return false
    return submit(event)
  }
</script>

<Dialog title={t('settings.title')} {onclose} {onenter} bare>
  <header class="dialog-header">
    <h2>{t('settings.title')}</h2>
    <SettingsSearchBox bind:value={query} />
    <button class="close-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={18} /></button>
  </header>

  <div class="tab-bar" role="tablist" aria-label={t('settings.title')}>
    {#each settingsTabs as each (each.id)}
      <button class="tab-btn" class:active={each.id === tab.id} class:dimmed={matchingTabs !== null && !matchingTabs.has(each.id)} role="tab" aria-selected={each.id === tab.id} onclick={() => (active = each.id)}>{t(each.labelKey)}</button>
    {/each}
  </div>

  <div class="dialog-body settings-form" role="tabpanel" aria-label={t(tab.labelKey)}>
    {#if failed.length > 0}
      <!-- None of the tab's fields are shown: a section that couldn't be read is never saved. -->
      {#each failed as section (section.nameKey)}
        <div class="section-error" role="alert">
          <p class="section-error-text">{t('settings.error.load', { section: t(section.nameKey) })}</p>
          {#if section.error}<p class="section-error-detail">{section.error}</p>{/if}
          <button class="btn" onclick={() => void section.load()}>{t('common.retry')}</button>
        </div>
      {/each}
    {:else if loading}
      <p class="section-loading">{t('common.loading')}</p>
    {:else if 'panel' in tab}
      <tab.panel {visible} />
    {:else}
      <tab.component {form} {visible} />
    {/if}
  </div>

  <footer class="dialog-footer">
    {#if 'panel' in tab && !form.dirty}
      <!-- A tab that saves for itself, and nothing waiting on the others: there is nothing to save or throw away. -->
      <button class="action ghost" onclick={onclose}>{t('common.close')}</button>
    {:else}
      <button class="action ghost" onclick={onclose}>{t('common.cancel')}</button>
      <button class="action primary" disabled={busy} onclick={() => void save()}>{t('common.save')}</button>
    {/if}
  </footer>
</Dialog>

<style>
  .dialog-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid var(--border-muted);
    flex-shrink: 0;
  }
  h2 {
    margin: 0;
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--text-primary);
    white-space: nowrap;
  }
  .close-btn {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .close-btn:hover {
    color: var(--text-primary);
  }

  .tab-bar {
    display: flex;
    flex-shrink: 0;
    padding: 0 1.25rem;
    overflow-x: auto;
    border-bottom: 1px solid var(--border-muted);
  }
  .tab-btn {
    flex: none;
    padding: 0.6rem 1rem;
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-secondary);
    font-size: 0.82rem;
    font-weight: 500;
    white-space: nowrap;
    cursor: pointer;
    transition: color var(--duration-normal), border-color var(--duration-normal);
  }
  .tab-btn:hover {
    color: var(--text-primary);
  }
  .tab-btn.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }
  .tab-btn.dimmed {
    opacity: 0.35;
  }

  .dialog-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.85rem;
    min-height: 0;
    padding: 1.25rem;
    overflow-y: auto;
    color: var(--text-body);
  }
  .section-error {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.4rem;
    padding: 0.65rem 0.75rem;
    border: 1px solid color-mix(in srgb, var(--danger) 45%, var(--border));
    border-radius: 6px;
    background: color-mix(in srgb, var(--danger) 8%, transparent);
  }
  .section-error-text {
    margin: 0;
    font-size: 0.82rem;
    color: var(--text-primary);
  }
  .section-error-detail {
    margin: 0;
    font-size: 0.72rem;
    color: var(--text-muted);
    font-family: monospace;
    overflow-wrap: anywhere;
  }
  .section-loading {
    margin: 0;
    font-size: 0.82rem;
    color: var(--text-muted);
  }

  .dialog-footer {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: flex-end;
    gap: 0.5rem;
    padding: 0.75rem 1.25rem;
    border-top: 1px solid var(--border-muted);
  }
  .action {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.45rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.85rem;
    font-weight: 500;
    cursor: pointer;
  }
  .primary {
    background: var(--accent);
    color: var(--on-color);
  }
  .primary:hover:not(:disabled) {
    background: var(--accent-hover);
  }
  .primary:disabled {
    opacity: 0.55;
    cursor: default;
  }
  .ghost {
    background: transparent;
    color: var(--text-secondary);
  }
  .ghost:hover {
    color: var(--text-primary);
  }
</style>
