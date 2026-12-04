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
  // every vault. A row opens its card when the card is in the open vault;
  // pressing it marks it read either way.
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
    const sure = await askConfirm({ title: t('notifications.clear_title'), message: t('notifications.clear_message'), confirmLabel: t('notifications.clear') })
    if (sure) void notifications.clear()
  }
</script>

<div class="panel">
  <header>
    {#if titled}<h2>{t('notifications.title')}</h2>{/if}
    <span class="count">{t('notifications.unread', { count: notifications.unread })}</span>
    <span class="tools">
      <button class="btn" disabled={notifications.unread === 0} title={t(notifications.unread === 0 ? 'notifications.read_all_none' : 'notifications.read_all_hint')} onclick={() => void notifications.markAllRead()}>
        <CheckCheck size={14} />{t('notifications.read_all')}
      </button>
      <button class="btn danger" disabled={items.length === 0} title={t(items.length === 0 ? 'notifications.clear_none' : 'notifications.clear_hint')} onclick={() => void clear()}>
        <Trash2 size={14} />{t('notifications.clear')}
      </button>
      {#if titled}
        <button class="icon-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
      {/if}
    </span>
  </header>

  {#if notifications.state === 'error' && items.length === 0}
    <LoadError message={t('notifications.error.load', { error: notifications.error })} onretry={() => void notifications.load()} />
  {:else if items.length === 0 && notifications.state !== 'ready'}
    <p class="note">{t('common.loading')}</p>
  {:else if items.length === 0}
    <p class="note">{t('notifications.empty')}</p>
  {:else}
    <ul>
      {#each items as item (item.id)}
        {@const elsewhere = otherVault(item)}
        <li class:unread={!item.read}>
          <button class="row" onclick={() => open(item)}>
            <span class="title">
              {#if !item.read}<span class="dot" role="img" aria-label={t('notifications.is_unread')}></span>{/if}{item.title}
            </span>
            {#if item.body}<span class="body">{item.body}</span>{/if}
            {#if item.card_title}<span class="card">{item.card_title}</span>{/if}
            {#if elsewhere !== null}<span class="elsewhere">{t('notifications.other_vault', { name: elsewhere })}</span>{/if}
            <time datetime={item.created_at} title={fullTime(item.created_at)}>{relativeTime(item.created_at)}</time>
          </button>
          <button class="icon-btn" title={t(item.read ? 'notifications.mark_unread' : 'notifications.mark_read')} aria-label={t(item.read ? 'notifications.mark_unread' : 'notifications.mark_read')} onclick={() => void notifications.setRead(item.id, !item.read)}>
            {#if item.read}<Mail size={16} />{:else}<MailOpen size={16} />{/if}
          </button>
          <button class="icon-btn danger" title={t('notifications.delete')} aria-label={t('notifications.delete')} onclick={() => void notifications.remove(item.id)}><X size={16} /></button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: 100%;
  }
  header {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2);
    border-bottom: 1px solid var(--border-muted);
  }
  h2 {
    margin: 0;
    font-size: var(--text-md);
    font-weight: 600;
  }
  .count {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .tools {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin-left: auto;
  }
  .note {
    margin: 0;
    padding: var(--space-6) var(--space-4);
    color: var(--text-muted);
    text-align: center;
  }
  ul {
    min-height: 0;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    border-bottom: 1px solid var(--border-muted);
    border-left: 3px solid transparent;
  }
  li.unread {
    background: var(--accent-glow-3);
    border-left-color: var(--accent);
  }
  .row {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
    padding: var(--space-2);
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .row:hover {
    background: var(--bg-hover);
  }
  .title {
    color: var(--text-primary);
    overflow-wrap: anywhere;
  }
  .unread .title {
    font-weight: 600;
  }
  .dot {
    display: inline-block;
    width: 8px;
    height: 8px;
    margin-right: var(--space-2);
    background: var(--accent);
    border-radius: 50%;
  }
  .body {
    display: -webkit-box;
    overflow: hidden;
    color: var(--text-secondary);
    font-size: var(--text-sm);
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  .card {
    color: var(--accent);
    font-size: var(--text-sm);
  }
  .elsewhere,
  time {
    color: var(--text-faint);
    font-size: var(--text-sm);
  }
</style>
