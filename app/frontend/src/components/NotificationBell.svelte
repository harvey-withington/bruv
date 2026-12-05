<script lang="ts">
  import { Bell } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { notifications } from '../lib/notifications.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import Dialog from './Dialog.svelte'
  import NotificationPanel from './NotificationPanel.svelte'
  import Popover from './Popover.svelte'

  // The bell in the top bar: how many notifications are unread, and the
  // way to them. They open in 1.0's panel under the bell, or as a whole
  // screen on a phone.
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

<button class="icon-btn bell" bind:this={anchor} aria-expanded={open} title={t('notifications.title')} aria-label={label} onclick={toggle}>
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
    top: 0;
    right: 0;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    background: var(--danger);
    border-radius: 999px;
    color: var(--on-color);
    font-size: 0.6rem;
    font-weight: 700;
    line-height: 16px;
    text-align: center;
    pointer-events: none;
    animation: badge-pop var(--duration-slow) var(--ease-spring);
  }
  @keyframes badge-pop {
    from {
      opacity: 0;
      transform: scale(0);
    }
    to {
      opacity: 1;
      transform: scale(1);
    }
  }
  /* 1.0's panel is its own box: the popover around it only places it. */
  :global(div.popover:has(> .beside)) {
    padding: 0;
    overflow: visible;
    background: none;
    border: none;
    box-shadow: none;
  }
  .beside {
    display: flex;
    width: min(380px, calc(100vw - 24px));
    max-height: min(480px, calc(100vh - 32px));
  }
  .beside :global(.notif-panel) {
    flex: 1;
    min-width: 0;
  }
</style>
