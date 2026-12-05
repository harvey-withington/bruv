<script lang="ts">
  import { ShieldAlert } from 'lucide-svelte'
  import { t } from '../../lib/i18n'

  // 1.0's notice on a server row whose status is 'unapproved': switched on
  // in the vault, which travels, but not approved where BRUV runs, so it
  // isn't run. Approve is the row's to ask about (it shows the exact
  // command first).
  interface Props {
    name: string
    busy?: boolean
    onapprove: () => void
  }
  let { name, busy = false, onapprove }: Props = $props()
</script>

<div class="unapproved-notice" role="note">
  <ShieldAlert size={13} />
  <span class="notice-text">{t('mcp.unapproved_notice')}</span>
  <button class="approve-btn" disabled={busy} aria-label={t('mcp.approve_named', { name })} onclick={onapprove}>{t('mcp.approve')}</button>
</div>

<style>
  .unapproved-notice {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    margin-top: 4px;
    padding: 6px 8px;
    font-size: 11px;
    line-height: 1.4;
    color: var(--warning-text);
    background: var(--warning-bg);
    border: 1px solid var(--warning-border);
    border-radius: var(--radius);
  }
  .notice-text {
    flex: 1;
  }
  .approve-btn {
    flex-shrink: 0;
    padding: 2px 10px;
    font-size: 11px;
    border-radius: var(--radius);
    border: 1px solid var(--warning);
    background: var(--warning);
    color: var(--on-color);
    cursor: pointer;
  }
  .approve-btn:hover {
    filter: brightness(1.1);
  }
  .approve-btn:disabled {
    opacity: 0.6;
    cursor: default;
  }
</style>
