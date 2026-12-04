<script lang="ts">
  import { Bell } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { notifications } from '../lib/notifications.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import Dialog from './Dialog.svelte'
  import NotificationPanel from './NotificationPanel.svelte'
  import Popover from './Popover.svelte'

  // The bell in the top bar: how many notifications are unread, and the
  // way to them. They open beside the bell, or as a whole screen on a phone.
  interface Props {
    onopencard: (cardId: string) => void
  }
  let { onopencard }: Props = $props()

  const BADGE_MAX = 99

  let open = $state(false)
  let anchor = $state<HTMLButtonElement | null>(null)
  const unread = $derived(notifications.unread)
  const badge = $derived(unread > BADGE_MAX ? t('notifications.badge_max') : String(unread))
  const label = $derived(unread > 0 ? t('notifications.open_unread', { count: unread }) : t('notifications.title'))
  const close = () => (open = false)

  function toggle(): void {
    open = !open
    // The feed says when the history changes only while a vault is open: read it again to be sure.
    if (open) void notifications.load()
  }
</script>

<button class="icon-btn bell" bind:this={anchor} aria-expanded={open} title={label} aria-label={label} onclick={toggle}>
  <Bell size={16} />
  {#if unread > 0}<span class="badge" aria-hidden="true">{badge}</span>{/if}
</button>

{#if open && viewport.layout === 'phone'}
  <Dialog title={t('notifications.title')} onclose={close}>
    <NotificationPanel {onopencard} onclose={close} />
  </Dialog>
{:else if open}
  <Popover {anchor} label={t('notifications.title')} onclose={close}>
    <div class="beside"><NotificationPanel {onopencard} onclose={close} titled /></div>
  </Popover>
{/if}

<style>
  .bell {
    position: relative;
    flex: none;
  }
  .badge {
    position: absolute;
    top: 2px;
    right: 0;
    min-width: 16px;
    padding: 0 4px;
    background: var(--danger);
    border-radius: 999px;
    color: var(--on-color);
    font-size: 10px;
    font-weight: 700;
    line-height: 16px;
    text-align: center;
  }
  .beside {
    display: flex;
    width: min(380px, calc(100vw - 24px));
    max-height: min(480px, calc(100vh - 32px));
  }
  .beside :global(.panel) {
    flex: 1;
    min-width: 0;
  }
</style>
