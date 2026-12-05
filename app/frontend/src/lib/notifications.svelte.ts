// The server's notifications: one history for the whole machine,
// whichever vault raised each, newest first. A change is shown at once and
// then sent; one that fails says so and the list is read again.
import type { Notification, ServerApi, ServerEvents } from './api/contract.gen'
import { t } from './i18n'
import { LiveList, type ListState } from './liveList.svelte'
import { errorMessage, showToast } from './toast.svelte'

class Notifications {
  #server: ServerApi | null = null
  readonly #list = new LiveList<Notification>(async () => (this.#server ? this.#server.listNotifications() : []))

  get items(): Notification[] {
    return this.#list.items
  }

  get state(): ListState {
    return this.#list.state
  }

  get error(): string {
    return this.#list.error
  }

  get unread(): number {
    return this.items.filter((item) => !item.read).length
  }

  /** Reads the history of the server just connected to. */
  connect(server: ServerApi): void {
    this.#server = server
    this.#list.reset()
    void this.load()
  }

  disconnect(): void {
    this.#server = null
    this.#list.reset()
  }

  load(): Promise<void> {
    return this.#list.refresh()
  }

  setRead(id: string, read: boolean): Promise<void> {
    return this.#change(
      'notifications.error.update',
      (items) => items.map((item) => (item.id === id ? { ...item, read } : item)),
      (server) => server.updateNotification(id, { read }),
    )
  }

  markAllRead(): Promise<void> {
    return this.#change(
      'notifications.error.update',
      (items) => items.map((item) => ({ ...item, read: true })),
      (server) => server.updateNotifications({ read: true }),
    )
  }

  remove(id: string): Promise<void> {
    return this.#change(
      'notifications.error.delete',
      (items) => items.filter((item) => item.id !== id),
      (server) => server.deleteNotification(id),
    )
  }

  clear(): Promise<void> {
    return this.#change(
      'notifications.error.clear',
      () => [],
      (server) => server.deleteNotifications(),
    )
  }

  /** A notification has just been raised: it goes on top, and is announced. */
  created({ notification }: ServerEvents['notification.created']): void {
    if (this.items.some((item) => item.id === notification.id)) return
    this.#list.items = [notification, ...this.items]
    showToast(notification.title, 'info')
  }

  /** Something else changed the history (another window, another device). */
  changed(): void {
    void this.load()
  }

  async #change(failKey: string, apply: (items: Notification[]) => Notification[], send: (server: ServerApi) => Promise<void>): Promise<void> {
    const server = this.#server
    if (!server) return
    this.#list.items = apply(this.items)
    try {
      await send(server)
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      void this.load()
    }
  }
}

export const notifications = new Notifications()
