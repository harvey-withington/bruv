<script lang="ts">
  import { onMount } from 'svelte'
  import { access } from '../lib/access.svelte'
  import { t } from '../lib/i18n'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import DeviceAddressPicker from './DeviceAddressPicker.svelte'
  import DevicesPanel from './DevicesPanel.svelte'
  import SettingsFold from './SettingsFold.svelte'
  import SharingSettings from './SharingSettings.svelte'

  // Settings, Devices: the paired devices, which act at once, first, as the
  // tab opens on them; in the desktop app, whether this computer lets other
  // devices connect; and the address a new device opens (the server's
  // "Address devices use"), both saved with the dialog's Save.
  interface Props {
    form: SettingsForm
    /** Which fields the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const preferences = $derived(form.preferences.draft)
  // The setting is its own field here; the server lists it among the found ones too.
  const found = $derived(access.addresses.filter((address) => address.kind !== 'saved'))

  onMount(() => void access.loadAddresses())
</script>

{#if visible('devices')}
  <SettingsFold id="devices" title={t('devices.title')} summary={access.devicesState === 'ready' ? t('settings.summary.devices', { count: access.devices.length }) : ''}>
    <DevicesPanel />
  </SettingsFold>
{/if}

{#if visible('sharing')}
  <SharingSettings {form} />
{/if}

{#if visible('device_address') && preferences}
  <SettingsFold id="device_address" title={t('devices.address')} summary={preferences.device_address || t('devices.address_page')}>
    <div class="settings-field">
      {#if access.addressesState === 'idle' || access.addressesState === 'loading'}
        <span class="field-label">{t('devices.address')}</span>
        <p class="field-hint">{t('common.loading')}</p>
      {:else}
        <DeviceAddressPicker
          legend={t('devices.address')}
          addresses={found}
          value={preferences.device_address ?? ''}
          onchange={(value) => (preferences.device_address = value)}
          empty={{ label: t('devices.address_page'), hint: t('devices.address_page_hint') }}
        />
      {/if}
      {#if access.addressesState === 'unsupported'}<span class="field-hint">{t('devices.address_older_server')}</span>{/if}
      <span class="field-hint">{t('devices.address_hint')}</span>
    </div>
  </SettingsFold>
{/if}
