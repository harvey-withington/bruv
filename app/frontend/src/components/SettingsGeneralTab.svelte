<script lang="ts">
  import { DEFAULT_ACTIVITY_LIMIT, DEFAULT_RECENT_LIMIT, MAX_ACTIVITY_LIMIT, MAX_RECENT_LIMIT } from '../lib/devicePreferences.svelte'
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { MAX_WIDTH, MIN_WIDTH } from '../lib/sidebarLayout.svelte'
  import { theme, type ThemeChoice } from '../lib/theme.svelte'

  // Settings, General: how the app looks on this device, and what the
  // server gives a new project, and what it does about a newer BRUV. The
  // theme applies at once; the rest on Save.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const THEMES: readonly ThemeChoice[] = ['system', 'dark', 'light']
  const UPDATES = ['auto', 'notify', 'off'] as const
  const WIDTH_STEP = 10
  const MAX_PORT = 65535

  const id = $props.id()
  const preferences = $derived(form.preferences.draft)
  // This device's own settings: kept by the desktop app, so absent in a browser.
  const ui = $derived(form.ui.draft)
</script>

<div class="form">
  <label class="form-label" for="{id}-theme">{t('settings.theme')}</label>
  <select id="{id}-theme" class="field" value={theme.choice} onchange={(event) => theme.set(event.currentTarget.value as ThemeChoice)}>
    {#each THEMES as choice (choice)}
      <option value={choice}>{t(`settings.theme.${choice}`)}</option>
    {/each}
  </select>
  <p class="form-hint">{t('settings.theme_hint')}</p>

  <label class="form-label" for="{id}-width">{t('settings.sidebar_width')}</label>
  <div class="slider">
    <input id="{id}-width" type="range" min={MIN_WIDTH} max={MAX_WIDTH} step={WIDTH_STEP} bind:value={form.sidebarWidth} />
    <output for="{id}-width">{t('settings.pixels', { count: form.sidebarWidth })}</output>
  </div>
  <p class="form-hint">{t('settings.sidebar_width_hint')}</p>

  {#if preferences}
    <label class="form-label" for="{id}-category">{t('settings.default_category')}</label>
    <input id="{id}-category" class="field" type="text" autocomplete="off" placeholder={t('settings.default_category_placeholder')} bind:value={preferences.default_category_name} />
    <p class="form-hint">{t('settings.default_category_hint')}</p>

    <label class="form-label" for="{id}-updates">{t('settings.updates')}</label>
    <select id="{id}-updates" class="field" bind:value={preferences.updates}>
      {#each UPDATES as choice (choice)}
        <option value={choice}>{t(`settings.updates.${choice}`)}</option>
      {/each}
    </select>
    <p class="form-hint">{t('settings.updates_hint')}</p>
  {/if}

  <label class="form-label" for="{id}-recent">{t('settings.recent_limit')}</label>
  {#if ui}
    <input id="{id}-recent" class="field short" type="number" min="1" max={MAX_RECENT_LIMIT} bind:value={ui.inbox_recent_cards_limit} />
  {:else}
    <input id="{id}-recent" class="field short" type="number" value={DEFAULT_RECENT_LIMIT} disabled />
  {/if}
  <p class="form-hint">{t(ui ? 'settings.recent_limit_hint' : 'settings.desktop_only')}</p>

  <label class="form-label" for="{id}-activity">{t('settings.activity_limit')}</label>
  {#if ui}
    <input id="{id}-activity" class="field short" type="number" min="1" max={MAX_ACTIVITY_LIMIT} bind:value={ui.inbox_activity_limit} />
  {:else}
    <input id="{id}-activity" class="field short" type="number" value={DEFAULT_ACTIVITY_LIMIT} disabled />
  {/if}
  <p class="form-hint">{t(ui ? 'settings.activity_limit_hint' : 'settings.desktop_only')}</p>

  <label class="form-label" for="{id}-port">{t('settings.local_port')}</label>
  {#if ui}
    <input id="{id}-port" class="field short" type="number" min="0" max={MAX_PORT} bind:value={ui.local_server_port} />
  {:else}
    <input id="{id}-port" class="field short" type="number" value="0" disabled />
  {/if}
  <p class="form-hint">{t(ui ? 'settings.local_port_hint' : 'settings.desktop_only')}</p>
</div>

<style>
  .slider {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .slider input {
    flex: 1;
    min-width: 0;
    accent-color: var(--accent);
  }
  output {
    flex: none;
    min-width: 4.5em;
    color: var(--text-secondary);
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .short {
    max-width: 8rem;
  }
  .field:disabled {
    opacity: 0.5;
  }
</style>
