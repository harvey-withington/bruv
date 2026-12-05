<script lang="ts">
  import { CheckCheck, Mail, MailOpen, Trash2, X } from 'lucide-svelte'
  import type { Notification } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { notifications } from '../lib/notifications.svelte'
  import { fullTime, relativeTime } from '../lib/relativeTime'
  import { session } from '../lib/session.svelte'
  import LoadError from './LoadError.svelte'

  // The server's notifications, newest first: due dates and alarms, from
  // every vault, in 1.0's panel. A row opens its card when the card is in
  // the open vault; pressing it marks it read either way. A row's own
  // buttons show on hover: read or unread, and dismiss.
  interface Props {
    onopencard: (cardId: string) => void
    onclose: () => void
    /** Shows its own title and close button: for where nothing around it does. */
    titled?: boolean
  }
  let { onopencard, onclose, titled = false }: Props = $props()

  const items = $derived(notifications.items)

  /** The vault a notification came from, when it is not the open one. */
  function otherVault(item: Notification): string | null {
    if (!item.repo_id || item.repo_id === session.vault?.repoId) return null
    return session.repos.find((repo) => repo.id === item.repo_id)?.name ?? t('notifications.unknown_vault')
  }

  function open(item: Notification): void {
    if (!item.read) void notifications.setRead(item.id, true)
    if (!item.card_id || !session.vault || otherVault(item) !== null) return
    onopencard(item.card_id)
    onclose()
  }

  async function clear(): Promise<void> {
    if (await askConfirm({ message: t('notifications.clear_confirm') })) void notifications.clear()
  }
</script>

<div class="notif-panel" class:titled>
  <div class="notif-header">
    <span class="notif-title">{#if titled}{t('notifications.title')}{/if}</span>
    <div class="notif-actions">
      <button
        class="notif-action-btn"
        disabled={notifications.unread === 0}
        title={t(notifications.unread === 0 ? 'notifications.read_all_none' : 'notifications.mark_all_read')}
        aria-label={t('notifications.mark_all_read')}
        onclick={() => void notifications.markAllRead()}><CheckCheck size={14} /></button
      >
      <button
        class="notif-action-btn"
        disabled={items.length === 0}
        title={t(items.length === 0 ? 'notifications.clear_none' : 'notifications.clear_all')}
        aria-label={t('notifications.clear_all')}
        onclick={() => void clear()}><Trash2 size={14} /></button
      >
      {#if titled}
        <button class="notif-action-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={14} /></button>
      {/if}
    </div>
  </div>

  {#if notifications.state === 'error' && items.length === 0}
    <LoadError message={t('notifications.error.load', { error: notifications.error })} onretry={() => void notifications.load()} />
  {:else if items.length === 0 && notifications.state !== 'ready'}
    <div class="notif-empty">{t('common.loading')}</div>
  {:else if items.length === 0}
    <div class="notif-empty">{t('notifications.empty')}</div>
  {:else}
    <ul class="notif-list">
      {#each items as item (item.id)}
        {@const elsewhere = otherVault(item)}
        <li class="notif-item-row">
          <button class="notif-item" class:unread={!item.read} onclick={() => open(item)}>
            <span class="notif-item-content">
              <span class="notif-item-title">{item.title}</span>
              {#if item.body}<span class="notif-item-body">{item.body}</span>{/if}
            </span>
            <span class="notif-item-meta">
              {#if item.card_title}<span class="notif-card">{item.card_title}</span>{/if}
              {#if elsewhere !== null}<span class="notif-elsewhere">{t('notifications.other_vault', { name: elsewhere })}</span>{/if}
              <time class="notif-time" datetime={item.created_at} title={fullTime(item.created_at)}>{relativeTime(item.created_at)}</time>
            </span>
          </button>
          <button class="notif-row-btn" title={t(item.read ? 'notifications.mark_unread' : 'notifications.mark_read')} aria-label={t(item.read ? 'notifications.mark_unread' : 'notifications.mark_read')} onclick={() => void notifications.setRead(item.id, !item.read)}>
            {#if item.read}<Mail size={12} />{:else}<MailOpen size={12} />{/if}
          </button>
          <button class="notif-row-btn danger" title={t('notifications.dismiss')} aria-label={t('notifications.dismiss')} onclick={() => void notifications.remove(item.id)}><X size={12} /></button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .notif-panel {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: 100%;
    overflow: hidden;
  }
  /* Beside the bell it is 1.0's own box; on a phone the dialog around it is. */
  .notif-panel.titled {
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 8px;
    box-shadow: 0 8px 24px var(--shadow);
    transform-origin: top right;
    animation: slide-down var(--duration-moderate) var(--ease-out);
  }
  @keyframes slide-down {
    from {
      opacity: 0;
      transform: translateY(-8px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  .notif-header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    padding: 0.6rem 0.75rem;
    background: var(--bg-elevated);
    border-bottom: 1px solid var(--border-muted);
  }
  .notif-title {
    flex: 1;
    color: var(--text-body);
    font-size: 0.8rem;
    font-weight: 600;
  }
  .notif-actions {
    display: flex;
    gap: 0.25rem;
  }
  .notif-action-btn {
    display: flex;
    align-items: center;
    padding: 0.2rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-fast),
      background var(--duration-fast);
  }
  .notif-action-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    color: var(--text-body);
  }
  .notif-action-btn:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .notif-list {
    flex: 1;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  .notif-item-row {
    display: flex;
    align-items: stretch;
    border-bottom: 1px solid var(--border-muted);
    transition: background var(--duration-fast);
  }
  .notif-item-row:last-child {
    border-bottom: none;
  }
  .notif-item-row:hover {
    background: var(--bg-hover);
  }
  .notif-item {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.2rem;
    min-width: 0;
    padding: 0.5rem 0.75rem;
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .notif-item.unread {
    background: color-mix(in srgb, var(--accent) 5%, transparent);
    border-left: 3px solid var(--accent);
  }
  .notif-item-content {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
  }
  .notif-item-title {
    font-size: 0.8rem;
    font-weight: 500;
    line-height: 1.3;
  }
  .notif-item.unread .notif-item-title {
    font-weight: 600;
  }
  .notif-item-body {
    display: -webkit-box;
    overflow: hidden;
    color: var(--text-muted);
    font-size: 0.73rem;
    line-height: 1.3;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  .notif-item-meta {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.1rem;
  }
  .notif-card {
    max-width: 200px;
    overflow: hidden;
    color: var(--accent);
    font-size: 0.65rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .notif-elsewhere {
    overflow: hidden;
    color: var(--text-muted);
    font-size: 0.65rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .notif-time {
    flex: none;
    margin-left: auto;
    color: var(--text-muted);
    font-size: 0.65rem;
  }
  /* 1.0's action-reveal: unseen until the row is hovered or the button has the focus. */
  .notif-row-btn {
    display: flex;
    align-self: center;
    align-items: center;
    justify-content: center;
    padding: 0.15rem 0.3rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: transparent;
    cursor: pointer;
    transition:
      color var(--duration-fast),
      background var(--duration-fast);
  }
  .notif-row-btn:last-child {
    margin-right: 0.5rem;
  }
  .notif-item-row:hover .notif-row-btn,
  .notif-row-btn:focus-visible {
    color: var(--text-muted);
  }
  .notif-item-row .notif-row-btn:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  .notif-item-row .notif-row-btn.danger:hover,
  .notif-row-btn.danger:focus-visible {
    background: color-mix(in srgb, var(--danger-light) 10%, transparent);
    color: var(--danger-light);
  }
  .notif-empty {
    padding: 2rem 1rem;
    color: var(--text-muted);
    font-size: 0.8rem;
    text-align: center;
  }
</style>
