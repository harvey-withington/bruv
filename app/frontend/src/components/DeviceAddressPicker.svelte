<script lang="ts">
  import { untrack } from 'svelte'
  import type { DeviceAddress } from '../lib/api/contract.gen'
  import { addressHint, OTHER_ADDRESS } from '../lib/deviceAddresses'
  import { t } from '../lib/i18n'
  import RadioRows, { type RadioRow } from './RadioRows.svelte'

  // The address a new device opens to reach this server: one of those
  // found for this computer, or another typed in (a VPN's, a proxy's).
  // Pair a device and Settings, Devices both choose it here. It sits in
  // a `.settings-field`, which gives the typed address its look.
  interface Props {
    /** What is being chosen, as the group's name. */
    legend: string
    /** The addresses found, in the order to offer them. */
    addresses: readonly DeviceAddress[]
    /** The address chosen; '' is the `empty` row when there is one. */
    value: string
    onchange: (value: string) => void
    /** A row for '' (no address of its own), with what it means. */
    empty?: { label: string; hint: string }
    disabled?: boolean
  }
  let { legend, addresses, value, onchange, empty, disabled = false }: Props = $props()

  const id = $props.id()
  const offered = (url: string): boolean => (url === '' && empty !== undefined) || addresses.some((address) => address.url === url)
  // An address that isn't among those found is one that was typed.
  let typing = $state(untrack(() => !offered(value)))
  let typed = $state(untrack(() => (offered(value) ? '' : value)))

  const rows = $derived<RadioRow[]>([
    ...(empty ? [{ value: '', label: empty.label, hint: empty.hint }] : []),
    ...addresses.map((address) => ({ value: address.url, label: address.url, hint: addressHint(address) })),
    { value: OTHER_ADDRESS, label: t('devices.address_other') },
  ])

  function pick(picked: string): void {
    typing = picked === OTHER_ADDRESS
    onchange(typing ? typed.trim() : picked)
  }

  function type(text: string): void {
    typed = text
    onchange(text.trim())
  }
</script>

<div class="picker">
  <RadioRows {legend} {rows} value={typing ? OTHER_ADDRESS : value} onchange={pick} {disabled} />
  {#if typing}
    <label class="visually-hidden" for="{id}-other">{t('devices.address_other')}</label>
    <input id="{id}-other" type="url" autocomplete="off" spellcheck="false" placeholder={t('devices.address_placeholder')} {disabled} value={typed} oninput={(event) => type(event.currentTarget.value)} />
  {/if}
</div>

<style>
  .picker {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
  }
</style>
