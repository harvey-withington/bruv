<script lang="ts">
  import { Plus, X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'

  // Settings, Profile: 1.0's User Profile, who uses this server. The name
  // signs activity and comments in every vault it serves.
  interface Props {
    form: SettingsForm
    /** Which fields the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const id = $props.id()
  const profile = $derived(form.profile.draft)
  let adding = $state('')

  function addExpertise(): void {
    const value = adding.trim()
    adding = ''
    if (!profile || !value || profile.expertise.includes(value)) return
    profile.expertise = [...profile.expertise, value]
  }

  function removeExpertise(item: string): void {
    if (profile) profile.expertise = profile.expertise.filter((entry) => entry !== item)
  }

  /** Enter adds the area, rather than saving the dialog. */
  function onkeydown(event: KeyboardEvent): void {
    if (event.key !== 'Enter' || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    event.stopPropagation()
    addExpertise()
  }
</script>

{#if profile && visible('profile')}
  <div class="profile">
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
        <input type="text" autocomplete="off" aria-label={t('settings.profile.expertise_add')} placeholder={t('settings.profile.expertise_placeholder')} bind:value={adding} {onkeydown} />
        <button class="btn-add" title={t('settings.profile.expertise_add')} aria-label={t('settings.profile.expertise_add')} onclick={addExpertise}><Plus size={14} /></button>
      </div>
    </div>
  </div>
{/if}

<style>
  /* 1.0's profile dialog spaced its fields a little wider than the settings. */
  .profile {
    display: flex;
    flex-direction: column;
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
