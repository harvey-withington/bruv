<script lang="ts">
  import { Laptop, Smartphone } from 'lucide-svelte'
  import type { PairingRequest } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import Countdown from './Countdown.svelte'

  // A device that gave the pairing code and waits to be allowed: what it
  // calls itself, what it asks for when it is an assistant signing in to
  // one vault's board tools, where it is calling from, and how long it
  // will wait.
  interface Props {
    request: PairingRequest
    /** The request ran out of time. */
    onexpire?: () => void
  }
  let { request, onexpire }: Props = $props()
</script>

<div class="request">
  <span class="icon" aria-hidden="true">
    {#if request.local}<Laptop size={18} />{:else}<Smartphone size={18} />{/if}
  </span>
  <div class="about">
    <strong>{request.name}</strong>
    {#if request.for}<span class="for">{t('pairing.for_tools', { client: request.for.client, vault: request.for.vault_name })}</span>{/if}
    <span class="from">{request.local ? t('pairing.from_local') : request.address ? t('pairing.from_address', { address: request.address }) : t('pairing.from_unknown')}</span>
    <span class="left">{t('pairing.waits')} <Countdown until={request.expires_at} {onexpire} /></span>
  </div>
</div>

<style>
  .request {
    display: flex;
    gap: var(--space-3);
    align-items: flex-start;
    min-width: 0;
  }
  .icon {
    flex: none;
    padding-top: 2px;
    color: var(--text-muted);
  }
  .about {
    display: grid;
    gap: 2px;
    min-width: 0;
  }
  strong {
    color: var(--text-primary);
    overflow-wrap: anywhere;
  }
  .for {
    color: var(--text-primary);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
  .from,
  .left {
    color: var(--text-muted);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
</style>
