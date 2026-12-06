<script lang="ts">
  import { Copy } from 'lucide-svelte'
  import type { Pairing } from '../lib/api/contract.gen'
  import { linkAddress } from '../lib/deviceAddresses'
  import { t } from '../lib/i18n'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import Countdown from './Countdown.svelte'

  // An open pairing code: the code to type, and, when the server has an
  // address other devices can reach, the link and its QR code. The code
  // works once and for a few minutes. Change chooses another address for
  // the link.
  interface Props {
    pairing: Pairing
    /** Choose the address the link is built on. */
    onchange: () => void
    /** Close the code before it is used. */
    oncancel: () => void
    /** The code ran out of time. */
    onexpire: () => void
  }
  let { pairing, onchange, oncancel, onexpire }: Props = $props()
  const address = $derived(linkAddress(pairing.url))

  async function copy(text: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(text)
      showToast(t('pairing.copied'), 'success')
    } catch (error) {
      showToast(t('error.copy', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<section class="pairing" aria-label={t('pairing.code_title')}>
  {#if pairing.qr}
    <img class="qr" src={pairing.qr} alt={t('pairing.qr_alt')} width="160" height="160" />
  {/if}
  <div class="how">
    <p class="steps">{t(pairing.url ? 'pairing.steps_link' : 'pairing.steps_code')}</p>
    <p class="code-row">
      <output class="code" aria-label={t('pairing.code_title')}>{pairing.code}</output>
      <button class="icon-btn" title={t('pairing.copy_code')} aria-label={t('pairing.copy_code')} onclick={() => void copy(pairing.code)}><Copy size={16} /></button>
    </p>
    {#if pairing.url}
      <p class="link-row">
        <span class="link">{pairing.url}</span>
        <button class="icon-btn" title={t('pairing.copy_link')} aria-label={t('pairing.copy_link')} onclick={() => void copy(pairing.url ?? '')}><Copy size={16} /></button>
      </p>
    {:else}
      <p class="form-hint">{t('pairing.no_link')}</p>
    {/if}
    <p class="address">
      {#if address}<span>{t('pairing.address', { address })}</span>{/if}
      <button class="link-btn" title={t('pairing.change_hint')} onclick={onchange}>{t('pairing.change')}</button>
    </p>
    <p class="foot">
      <span class="left">{t('pairing.expires')} <Countdown until={pairing.expires_at} {onexpire} /></span>
      <button class="btn" title={t('pairing.cancel_hint')} onclick={oncancel}>{t('common.cancel')}</button>
    </p>
  </div>
</section>

<style>
  .pairing {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4);
    align-items: flex-start;
    padding: var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .qr {
    flex: none;
    border-radius: var(--radius-sm);
  }
  .how {
    display: grid;
    flex: 1;
    gap: var(--space-2);
    min-width: 200px;
  }
  p {
    margin: 0;
  }
  .steps {
    color: var(--text-body);
  }
  .code-row,
  .link-row,
  .foot {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .code {
    color: var(--text-primary);
    font-family: ui-monospace, monospace;
    font-size: var(--text-lg);
    font-weight: 600;
    letter-spacing: 0.15em;
  }
  .link {
    min-width: 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
    user-select: all;
  }
  .foot {
    justify-content: space-between;
  }
  .address {
    color: var(--text-muted);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
  .link-btn {
    margin-left: var(--space-2);
    padding: 0;
    background: none;
    border: none;
    color: var(--accent);
    font-size: inherit;
    cursor: pointer;
  }
  .link-btn:hover {
    text-decoration: underline;
  }
  .left {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
