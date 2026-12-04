<script lang="ts">
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import ChipsField from './ChipsField.svelte'

  // Settings, Profile: who uses this server. The name signs activity and
  // comments in every vault it serves.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const id = $props.id()
  const profile = $derived(form.profile.draft)
</script>

{#if profile}
  <div class="form">
    <label class="form-label" for="{id}-name">{t('settings.profile.name')}</label>
    <input id="{id}-name" class="field" type="text" autocomplete="off" placeholder={t('settings.profile.name_placeholder')} bind:value={profile.display_name} />
    <p class="form-hint">{t('settings.profile.name_hint')}</p>

    <label class="form-label" for="{id}-role">{t('settings.profile.role')}</label>
    <input id="{id}-role" class="field" type="text" autocomplete="off" placeholder={t('settings.profile.role_placeholder')} bind:value={profile.role} />

    <label class="form-label" for="{id}-bio">{t('settings.profile.bio')}</label>
    <textarea id="{id}-bio" class="field" rows="3" placeholder={t('settings.profile.bio_placeholder')} bind:value={profile.bio}></textarea>

    <span class="form-label">{t('settings.profile.expertise')}</span>
    <ChipsField values={profile.expertise} label={t('settings.profile.expertise_add')} placeholder={t('settings.profile.expertise_placeholder')} onchange={(values) => (profile.expertise = values)} />
  </div>
{/if}
