<script lang="ts">
  import { Pencil, Plus, Trash2 } from 'lucide-svelte'
  import { onMount } from 'svelte'
  import { access } from '../lib/access.svelte'
  import type { Device } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { formatWhen } from '../lib/countdown'
  import { linkAddress, savedAddress } from '../lib/deviceAddresses'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import InlineEdit from './InlineEdit.svelte'
  import LoadError from './LoadError.svelte'
  import PairingAddress from './PairingAddress.svelte'
  import PairingCode from './PairingCode.svelte'
  import PairingRequestInfo from './PairingRequestInfo.svelte'
  import Spinner from './Spinner.svelte'

  // The devices paired with this server: pair another, answer the ones
  // waiting to be allowed, rename one, unpair one. A new device opens the
  // page's own address, or, on the server's own computer (where that is no
  // use to it), the "Address devices use" setting: with none set, Pair a
  // device asks for one first. Self-contained: it
  // reads and changes everything through the access store, so it can sit
  // in any dialog or tab.
  interface Props {
    /** Whether the settings dialog's search leaves the panel on show. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()
  let renaming = $state<string | null>(null)
  let opening = $state(false)

  onMount(() => void access.loadDevices())

  async function pair(): Promise<void> {
    opening = true
    await access.beginPairing()
    opening = false
  }

  function rename(device: Device, name: string): void {
    renaming = null
    if (name) void access.rename(device.id, name)
  }

  // The desktop window's pairing with its own server is the app's
  // business: unpairing it would lock the window out until the next start.
  const fixed = (device: Device): boolean => Boolean(device.current) && session.local
  /** The vault an assistant signed in for, by name while this server still has it. */
  const vaultName = (id: string): string => session.repos.find((repo) => repo.id === id)?.name ?? id

  async function revoke(device: Device): Promise<void> {
    const confirmed = await askConfirm({
      title: t('devices.revoke_title', { name: device.name }),
      message: t(device.current ? 'devices.revoke_self' : 'devices.revoke_other'),
      confirmLabel: t('devices.revoke'),
    })
    if (!confirmed || !(await access.revoke(device.id))) return
    if (device.current) session.signOut()
  }
</script>

{#if visible('devices')}
<div class="devices">
  <div class="top">
    <p class="form-hint">{t('devices.intro')}</p>
    <button class="btn primary" disabled={opening || access.choosingAddress || access.pairing !== null} title={t(access.pairing ? 'devices.pair_open' : 'devices.pair_hint')} onclick={() => void pair()}>
      {#if opening}<Spinner />{:else}<Plus size={16} />{/if}{t('devices.pair')}
    </button>
  </div>

  {#if access.choosingAddress}
    <PairingAddress
      initial={linkAddress(access.pairing?.url) || savedAddress(access.addresses)}
      remember={access.address === ''}
      oncancel={() => (access.choosingAddress = false)}
      onchoose={(address, remember) => access.chooseAddress(address, remember)}
    />
  {:else if access.pairing}
    <PairingCode pairing={access.pairing} onchange={() => void access.changeAddress()} oncancel={() => void access.endPairing()} onexpire={() => void access.endPairing(true)} />
  {/if}

  {#if access.requests.length > 0}
    <h3>{t('devices.waiting')}</h3>
    <ul>
      {#each access.requests as request (request.id)}
        <li>
          <div class="grow"><PairingRequestInfo {request} onexpire={() => void access.loadRequests()} /></div>
          <button class="btn" title={t('pairing.deny_hint')} onclick={() => void access.deny(request.id)}>{t('pairing.deny')}</button>
          <button class="btn primary" title={t('pairing.allow_hint')} onclick={() => void access.allow(request.id)}>{t('pairing.allow')}</button>
        </li>
      {/each}
    </ul>
  {/if}

  <h3>{t('devices.paired')}</h3>
  {#if access.devicesState === 'failed'}
    <LoadError message={t('devices.error.load', { error: access.devicesError })} onretry={() => void access.loadDevices()} />
  {:else if access.devicesState !== 'ready'}
    <p class="form-hint">{t('common.loading')}</p>
  {:else if access.devices.length === 0}
    <p class="form-hint">{t('devices.none')}</p>
  {:else}
    <ul>
      {#each access.devices as device (device.id)}
        {@const seen = formatWhen(device.last_seen_at)}
        <li>
          <div class="grow">
            {#if renaming === device.id}
              <InlineEdit value={device.name} label={t('devices.name')} oncommit={(name) => rename(device, name)} oncancel={() => (renaming = null)} />
            {:else}
              <span class="name">
                <strong>{device.name}</strong>
                {#if device.current}<span class="mark">{t('devices.current')}</span>{/if}
              </span>
            {/if}
            {#if device.vault}<span class="when">{t('devices.board_tools', { vault: vaultName(device.vault) })}</span>{/if}
            <span class="when">{t('devices.added', { when: formatWhen(device.created_at) })} · {seen ? t('devices.seen', { when: seen }) : t('devices.never_seen')}</span>
          </div>
          <button class="icon-btn" title={t('devices.rename')} aria-label={t('devices.rename_named', { name: device.name })} onclick={() => (renaming = device.id)}><Pencil size={16} /></button>
          <button class="icon-btn danger" disabled={fixed(device)} title={t(fixed(device) ? 'devices.revoke_desktop' : 'devices.revoke_hint')} aria-label={t('devices.revoke_named', { name: device.name })} onclick={() => void revoke(device)}><Trash2 size={16} /></button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
{/if}

<style>
  .devices {
    display: grid;
    gap: var(--space-3);
  }
  .top {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    align-items: center;
    justify-content: space-between;
  }
  .top .form-hint {
    flex: 1;
    min-width: 200px;
  }
  /* 1.0's settings section label (.field-section-label). */
  h3 {
    margin: 0.5rem 0 0;
    padding-bottom: 0.25rem;
    border-bottom: 1px solid var(--border-muted);
    color: var(--text-muted);
    font-size: 0.75rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  .grow {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
  }
  .name {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    align-items: center;
  }
  strong {
    color: var(--text-primary);
    overflow-wrap: anywhere;
  }
  .mark {
    padding: 0 var(--space-2);
    background: var(--accent-glow-3);
    border-radius: 999px;
    color: var(--text-primary);
    font-size: var(--text-sm);
  }
  .when {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  @media (max-width: 640px) {
    li {
      flex-wrap: wrap;
    }
    .grow {
      flex-basis: 100%;
    }
  }
</style>
