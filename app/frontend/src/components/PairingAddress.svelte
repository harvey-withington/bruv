<script lang="ts">
  import { untrack } from 'svelte'
  import { access } from '../lib/access.svelte'
  import { addressChoices } from '../lib/deviceAddresses'
  import { t } from '../lib/i18n'
  import DeviceAddressPicker from './DeviceAddressPicker.svelte'
  import Spinner from './Spinner.svelte'

  // Pair a device's first step where the page's own address is no use to
  // another device (on the server's own computer, with no address set),
  // and what Change opens: which address the new device opens, kept as
  // the "Address devices use" setting when Remember is ticked.
  interface Props {
    /** The address to start from. */
    initial: string
    /** Remember starts ticked. */
    remember?: boolean
    oncancel: () => void
    /** Show the code for this address, keeping it first when `remember`. */
    onchoose: (address: string, remember: boolean) => Promise<void>
  }
  let { initial, remember: rememberFirst = true, oncancel, onchoose }: Props = $props()

  const local = $derived(access.address === '')
  const choices = $derived(addressChoices(access.addresses, access.address))
  // Asked for before this is shown: with nothing given, the first found is the likeliest.
  let address = $state(untrack(() => initial || choices[0]?.url || ''))
  let remember = $state(untrack(() => rememberFirst))
  let busy = $state(false)

  async function choose(): Promise<void> {
    busy = true
    await onchoose(address, remember && address !== '')
    busy = false
  }
</script>

<section class="choose settings-field" aria-label={t('devices.address')}>
  <p class="field-hint">{t(local ? 'devices.address_intro_local' : 'devices.address_intro')}</p>
  {#if access.addressesState === 'loading'}
    <p class="field-hint">{t('common.loading')}</p>
  {:else}
    {#if access.addressesState === 'unsupported'}<p class="field-hint">{t('devices.address_older_server')}</p>
    {:else if choices.length === 0}<p class="field-hint">{t('devices.address_none')}</p>{/if}
    <DeviceAddressPicker legend={t('devices.address')} addresses={choices} value={address} onchange={(value) => (address = value)} disabled={busy} />
  {/if}
  <label class="toggle"><input type="checkbox" bind:checked={remember} disabled={busy || address === ''} />{t('devices.address_remember')}</label>
  <div class="buttons">
    <button class="btn" disabled={busy} onclick={oncancel}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={busy || access.addressesState === 'loading'} onclick={() => void choose()}>{#if busy}<Spinner />{/if}{t('devices.address_show')}</button>
  </div>
</section>

<style>
  .choose {
    padding: var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    justify-content: flex-end;
  }
</style>
