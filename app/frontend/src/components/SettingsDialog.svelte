<script lang="ts">
  import { onDestroy, untrack } from 'svelte'
  import type { ServerApi, ShellApi } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { SettingsForm } from '../lib/settingsForm.svelte'
  import { showToast } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'
  import { settingsTabs } from './settingsTabs'
  import Tabs from './Tabs.svelte'

  // The settings, in tabs (see settingsTabs.ts). Nothing is saved until
  // Save, which saves every tab's changes and closes; Cancel, Escape and
  // the X throw the changes away. The settings are read afresh each time
  // the dialog opens.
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
  const tab = $derived(settingsTabs.find((candidate) => candidate.id === active) ?? settingsTabs[0]!)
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
  /** Enter in a field of a tab that saves for itself is that tab's; Ctrl+Enter still saves the dialog. */
  function onenter(event: KeyboardEvent): boolean | void {
    if ('panel' in tab && !event.ctrlKey && !event.metaKey) return false
    return submit(event)
  }
</script>

<Dialog title={t('settings.title')} {onclose} {onenter}>
  <Tabs tabs={settingsTabs.map(({ id, labelKey }) => ({ id, label: t(labelKey) }))} active={tab.id} label={t('settings.title')} onselect={(id) => (active = id)} />
  <div class="tab-body" role="tabpanel" aria-label={t(tab.labelKey)}>
    {#if failed.length > 0}
      <!-- None of the tab's fields are shown: a section that couldn't be read is never saved. -->
      {#each failed as section (section.nameKey)}
        <div class="form-failure" role="alert">
          <p>{t('settings.error.load', { section: t(section.nameKey) })}</p>
          <p class="reason">{section.error}</p>
          <button class="btn" onclick={() => void section.load()}>{t('common.retry')}</button>
        </div>
      {/each}
    {:else if loading}
      <p class="note">{t('common.loading')}</p>
    {:else if 'panel' in tab}
      <tab.panel />
    {:else}
      <tab.component {form} />
    {/if}
  </div>
  {#snippet footer()}
    {#if 'panel' in tab && !form.dirty}
      <!-- A tab that saves for itself, and nothing waiting on the others: there is nothing to save or throw away. -->
      <button class="btn" onclick={onclose}>{t('common.close')}</button>
    {:else}
      <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" disabled={busy} onclick={() => void save()}>{t('common.save')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .tab-body {
    min-height: min(26rem, 60vh);
    padding-top: var(--space-3);
  }
  .form-failure {
    display: grid;
    justify-items: start;
    gap: var(--space-2);
  }
  .form-failure p {
    margin: 0;
  }
  .reason {
    font-family: monospace;
    overflow-wrap: anywhere;
  }
  .note {
    margin: 0;
    padding: var(--space-6) 0;
    color: var(--text-muted);
    text-align: center;
  }
</style>
