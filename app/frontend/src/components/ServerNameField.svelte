<script lang="ts">
  import type { Preferences } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'

  // Settings, General: what the server in use is called, on every device
  // that uses it (lib/session's serverLabel). Empty, it is its computer's
  // name, shown as the placeholder. A server too old to have a name keeps
  // the field in sight, off, saying why.
  interface Props {
    /** The server's preferences as the dialog has them. */
    preferences: Preferences
  }
  let { preferences }: Props = $props()

  const MAX_LENGTH = 40
  const id = $props.id()
  const known = $derived(session.identity !== null)
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-name">{t('settings.server_name')}</label>
  <input
    id="{id}-name"
    type="text"
    autocomplete="off"
    maxlength={MAX_LENGTH}
    disabled={!known}
    placeholder={session.identity?.computer ?? ''}
    bind:value={() => preferences.server_name ?? '', (name) => (preferences.server_name = name)}
  />
  <span class="field-hint">{t(known ? 'settings.server_name_hint' : 'settings.server_name_older')}</span>
</div>
