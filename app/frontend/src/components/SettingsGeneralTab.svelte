<script lang="ts">
  import { DEFAULT_ACTIVITY_LIMIT, DEFAULT_RECENT_LIMIT, MAX_ACTIVITY_LIMIT, MAX_RECENT_LIMIT } from '../lib/devicePreferences.svelte'
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import { MAX_WIDTH, MIN_WIDTH } from '../lib/sidebarLayout.svelte'
  import { ENTER_KEYS, enterKey } from '../lib/chat/enterKey.svelte'
  import { session } from '../lib/session.svelte'
  import { appearanceSummary, inboxSummary, serverSummary, writingSummary } from '../lib/settingsSummary'
  import ServerNameField from './ServerNameField.svelte'
  import SettingsFold from './SettingsFold.svelte'
  import { theme, type ThemeChoice } from '../lib/theme.svelte'

  // Settings, General, 1.0's fields in sections that fold: how the app
  // looks on this device; what Enter does in a chat's message box and the
  // category a new project starts with; the Inbox's limits; then what the
  // server is called, what it does about a newer BRUV, and the local
  // port. The theme and Enter apply at once and are this browser's or
  // window's own; the rest on Save. In a browser the desktop app's own
  // settings are shown disabled, saying why.
  interface Props {
    form: SettingsForm
    /** Which fields the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const THEMES: readonly ThemeChoice[] = ['dark', 'light', 'system']
  const BADGES = ['text', 'color', 'hidden'] as const
  const UPDATES = ['auto', 'notify', 'off'] as const
  const WIDTH_STEP = 10
  const MAX_PORT = 65535

  const id = $props.id()
  const preferences = $derived(form.preferences.draft)
  // This device's own settings: kept by the desktop app, so absent in a browser.
  const ui = $derived(form.ui.draft)
</script>

{#snippet desktopOnly()}
  {#if !ui}<span class="field-hint">{t('settings.desktop_only')}</span>{/if}
{/snippet}

{#if ['theme', 'sidebar_width', 'type_badge_display'].some(visible)}
  <SettingsFold id="appearance" title={t('settings.fold.appearance')} summary={appearanceSummary(theme.choice, form.sidebarWidth)}>
    {#if visible('theme')}
      <div class="settings-field">
        <label class="field-label" for="{id}-theme">{t('settings.theme')}</label>
        <select id="{id}-theme" value={theme.choice} onchange={(event) => theme.set(event.currentTarget.value as ThemeChoice)}>
          {#each THEMES as choice (choice)}
            <option value={choice}>{t(`settings.theme.${choice}`)}</option>
          {/each}
        </select>
      </div>
    {/if}
    {#if visible('sidebar_width')}
      <div class="settings-field">
        <label class="field-label" for="{id}-width">{t('settings.sidebar_width')}</label>
        <div class="range-row">
          <input id="{id}-width" type="range" min={MIN_WIDTH} max={MAX_WIDTH} step={WIDTH_STEP} bind:value={form.sidebarWidth} />
          <span class="range-value">{t('settings.pixels', { count: form.sidebarWidth })}</span>
        </div>
      </div>
    {/if}
    {#if visible('type_badge_display')}
      <div class="settings-field">
        <label class="field-label" for="{id}-badges">{t('settings.type_badges')}</label>
        {#if ui}
          <select id="{id}-badges" bind:value={ui.type_badge_display}>
            {#each BADGES as choice (choice)}
              <option value={choice}>{t(`settings.type_badges.${choice}`)}</option>
            {/each}
          </select>
        {:else}
          <select id="{id}-badges" disabled><option>{t('settings.type_badges.color')}</option></select>
        {/if}
        {@render desktopOnly()}
      </div>
    {/if}
  </SettingsFold>
{/if}

{#if ['enter_key', 'default_category_name'].some(visible)}
  <SettingsFold id="writing" title={t('settings.fold.writing')} summary={writingSummary(enterKey.choice, preferences)}>
    {#if visible('enter_key')}
      <div class="settings-field">
        <label class="field-label" for="{id}-enter">{t('settings.enter_key')}</label>
        <select id="{id}-enter" value={enterKey.choice} onchange={(event) => enterKey.set(ENTER_KEYS.find((k) => k === event.currentTarget.value) ?? enterKey.choice)}>
          {#each ENTER_KEYS as choice (choice)}
            <option value={choice}>{t(`settings.enter_key.${choice}`)}</option>
          {/each}
        </select>
        <span class="field-hint">{t('settings.enter_key_hint')}</span>
      </div>
    {/if}
    {#if visible('default_category_name') && preferences}
      <div class="settings-field">
        <label class="field-label" for="{id}-category">{t('settings.default_category')}</label>
        <input id="{id}-category" type="text" autocomplete="off" placeholder={t('settings.default_category_placeholder')} bind:value={preferences.default_category_name} />
        <span class="field-hint">{t('settings.default_category_hint')}</span>
      </div>
    {/if}
  </SettingsFold>
{/if}

{#if ['inbox_recent_cards_limit', 'inbox_activity_limit'].some(visible)}
  <SettingsFold id="inbox" title={t('settings.fold.inbox')} summary={inboxSummary(ui)}>
    {#if visible('inbox_recent_cards_limit')}
      <div class="settings-field">
        <label class="field-label" for="{id}-recent">{t('settings.recent_limit')}</label>
        {#if ui}
          <input id="{id}-recent" type="number" class="number-input" min="1" max={MAX_RECENT_LIMIT} bind:value={ui.inbox_recent_cards_limit} />
        {:else}
          <input id="{id}-recent" type="number" class="number-input" value={DEFAULT_RECENT_LIMIT} disabled />
        {/if}
        <span class="field-hint">{t('settings.recent_limit_hint')}</span>
        {@render desktopOnly()}
      </div>
    {/if}
    {#if visible('inbox_activity_limit')}
      <div class="settings-field">
        <label class="field-label" for="{id}-activity">{t('settings.activity_limit')}</label>
        {#if ui}
          <input id="{id}-activity" type="number" class="number-input" min="1" max={MAX_ACTIVITY_LIMIT} bind:value={ui.inbox_activity_limit} />
        {:else}
          <input id="{id}-activity" type="number" class="number-input" value={DEFAULT_ACTIVITY_LIMIT} disabled />
        {/if}
        <span class="field-hint">{t('settings.activity_limit_hint')}</span>
        {@render desktopOnly()}
      </div>
    {/if}
  </SettingsFold>
{/if}

{#if ['server_name', 'updates', 'local_server_port'].some(visible)}
  <SettingsFold id="server" title={t('settings.fold.server')} summary={serverSummary(preferences, session.identity?.computer ?? session.serverLabel)}>
    {#if visible('server_name') && preferences}
      <ServerNameField {preferences} />
    {/if}
    {#if visible('updates') && preferences}
      <div class="settings-field">
        <label class="field-label" for="{id}-updates">{t('settings.updates')}</label>
        <select id="{id}-updates" bind:value={preferences.updates}>
          {#each UPDATES as choice (choice)}
            <option value={choice}>{t(`settings.updates.${choice}`)}</option>
          {/each}
        </select>
        <span class="field-hint">{t('settings.updates_hint')}</span>
      </div>
    {/if}
    {#if visible('local_server_port')}
      <div class="settings-field">
        <label class="field-label" for="{id}-port">{t('settings.local_port')}</label>
        {#if ui}
          <input id="{id}-port" type="number" class="number-input" min="0" max={MAX_PORT} bind:value={ui.local_server_port} />
        {:else}
          <input id="{id}-port" type="number" class="number-input" value="0" disabled />
        {/if}
        <span class="field-hint">{t('settings.local_port_hint')}</span>
        {@render desktopOnly()}
      </div>
    {/if}
  </SettingsFold>
{/if}
