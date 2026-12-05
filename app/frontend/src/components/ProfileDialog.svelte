<script lang="ts">
  import { Plus, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Profile, ServerApi } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { profile as profileStatus } from '../lib/profile.svelte'
  import { SettingsSection } from '../lib/settingsForm.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import FormDialog from './FormDialog.svelte'
  import LoadError from './LoadError.svelte'

  // 1.0's User Profile, a dialog of its own opened from the sidebar's
  // footer: who uses this server. The name signs activity and comments in
  // every vault it serves. Nothing is saved until Save, which sends only
  // what changed and closes; Cancel, Escape and the X throw it away.
  interface Props {
    server: ServerApi
    onclose: () => void
  }
  let { server, onclose }: Props = $props()

  const id = $props.id()
  const section = untrack(() => new SettingsSection<Profile>('settings.section.profile', { read: () => server.getProfile(), write: (edit) => server.updateProfile(edit) }))
  void section.load()
  const profile = $derived(section.draft)
  let saving = $state(false)
  let adding = $state('')

  async function save(): Promise<void> {
    if (saving || section.state !== 'ready') return
    saving = true
    try {
      if (await section.save()) void profileStatus.load()
      onclose()
    } catch (error) {
      showToast(t('profile.error.save', { error: errorMessage(error) }), 'error')
    } finally {
      saving = false
    }
  }

  function addExpertise(): void {
    const value = adding.trim()
    adding = ''
    if (!profile || !value || profile.expertise.includes(value)) return
    profile.expertise = [...profile.expertise, value]
  }

  function removeExpertise(item: string): void {
    if (profile) profile.expertise = profile.expertise.filter((entry) => entry !== item)
  }

  const submit = submitOnEnter(() => void save())
  let expertiseField = $state<HTMLInputElement | null>(null)
  /** Enter in the expertise field adds the area, rather than saving the dialog; Ctrl+Enter still saves. */
  function onenter(event: KeyboardEvent): boolean | void {
    if (event.target !== expertiseField || event.ctrlKey || event.metaKey) return submit(event)
    addExpertise()
  }
</script>

<FormDialog title={t('profile.title')} size="small" {onclose} {onenter} onsave={profile ? () => void save() : undefined} saveDisabled={saving} bodyClass="settings-form profile">
  {#if section.state === 'error'}
    <LoadError message={t('profile.error.load', { error: section.error })} onretry={() => void section.load()} />
  {:else if !profile}
    <p class="field-hint">{t('common.loading')}</p>
  {:else}
    <div class="settings-field">
      <label class="field-label" for="{id}-name">{t('settings.profile.name')}</label>
      <input id="{id}-name" type="text" autocomplete="off" placeholder={t('settings.profile.name_placeholder')} bind:value={profile.display_name} />
      <span class="field-hint">{t('settings.profile.name_hint')}</span>
    </div>

    <label class="settings-field">
      <span class="field-label">{t('settings.profile.role')}</span>
      <input type="text" autocomplete="off" placeholder={t('settings.profile.role_placeholder')} bind:value={profile.role} />
    </label>

    <label class="settings-field">
      <span class="field-label">{t('settings.profile.bio')}</span>
      <textarea rows="3" placeholder={t('settings.profile.bio_placeholder')} bind:value={profile.bio}></textarea>
    </label>

    <div class="settings-field" role="group" aria-label={t('settings.profile.expertise')}>
      <span class="field-label">{t('settings.profile.expertise')}</span>
      <div class="tags-list">
        {#each profile.expertise as item (item)}
          <span class="tag-chip">
            <span>{item}</span>
            <button class="tag-remove" title={t('settings.profile.expertise_remove', { name: item })} aria-label={t('settings.profile.expertise_remove', { name: item })} onclick={() => removeExpertise(item)}><X size={10} /></button>
          </span>
        {/each}
      </div>
      <div class="add-row">
        <input type="text" autocomplete="off" aria-label={t('settings.profile.expertise_add')} placeholder={t('settings.profile.expertise_placeholder')} bind:this={expertiseField} bind:value={adding} />
        <button class="btn-add" title={t('settings.profile.expertise_add')} aria-label={t('settings.profile.expertise_add')} onclick={addExpertise}><Plus size={14} /></button>
      </div>
    </div>
  {/if}
</FormDialog>

<style>
  /* 1.0's profile dialog spaced its fields a little wider than the settings. */
  :global(.dialog-body.profile) {
    gap: 1rem;
  }
  .tags-list {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }
  .tags-list:empty {
    display: none;
  }
  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0.5rem;
    border-radius: 4px;
    background: var(--accent);
    color: var(--on-color);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .tag-remove {
    display: flex;
    align-items: center;
    padding: 0;
    background: none;
    border: none;
    color: var(--on-color-muted);
    line-height: 1;
    cursor: pointer;
  }
  .tag-remove:hover {
    color: var(--on-color);
  }
  .add-row {
    display: flex;
    gap: 0.35rem;
  }
  .add-row input {
    flex: 1;
    min-width: 0;
  }
  .btn-add {
    display: flex;
    align-items: center;
    padding: 0.4rem 0.5rem;
    background: var(--border);
    border: none;
    border-radius: 6px;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .btn-add:hover {
    background: var(--border-hover);
    color: var(--text-primary);
  }
</style>
