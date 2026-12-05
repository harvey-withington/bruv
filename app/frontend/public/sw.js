// BRUV's service worker. It does one thing: shows the notifications the
// server pushes to this device, so they arrive with BRUV closed, and
// brings BRUV to the front when one is tapped.
//
// It is plain JavaScript served as it is (no build step), and it handles
// no requests: the page loads from the network as it always did.
//
// What the server pushes (internal/push, Message):
//   { title: string, body?: string, url?: string, tag?: string }
// `url` is where a tap goes, in the app; `tag` makes a later notification
// with the same tag take the place of this one.

self.addEventListener('install', () => {
  // A new worker takes over at once: there is no cache for an old one to
  // keep consistent.
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim())
})

self.addEventListener('push', (event) => {
  let message = {}
  try {
    message = event.data ? event.data.json() : {}
  } catch (_) {
    // Not JSON: shown with the app's name alone.
  }
  event.waitUntil(
    self.registration.showNotification(message.title || 'BRUV', {
      body: message.body || '',
      icon: '/icon.svg',
      badge: '/icon.svg',
      tag: message.tag || undefined,
      data: { url: message.url || '/' },
    }),
  )
})

// How long an open page has to say it went where it was asked.
const ANSWER_MS = 1500

// Asks an open page to go to `url` where it is (lib/push.svelte), which
// keeps what the page has open; a page that does not answer is old or
// stuck.
function goInPage(client, url) {
  return new Promise((resolve) => {
    const channel = new MessageChannel()
    const timer = setTimeout(() => resolve(false), ANSWER_MS)
    channel.port1.onmessage = () => {
      clearTimeout(timer)
      resolve(true)
    }
    try {
      client.postMessage({ type: 'bruv:navigate', url }, [channel.port2])
    } catch (_) {
      clearTimeout(timer)
      resolve(false)
    }
  })
}

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = (event.notification.data && event.notification.data.url) || '/'
  event.waitUntil(
    (async () => {
      const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      const client = windows.find((c) => c.focused) || windows.find((c) => c.visibilityState === 'visible') || windows[0]
      if (client) {
        try {
          await client.focus()
        } catch (_) {
          // Focusing is a courtesy; going there is the point.
        }
        if (await goInPage(client, url)) return
        if (typeof client.navigate === 'function') {
          try {
            await client.navigate(url)
            return
          } catch (_) {
            // Falls through to a window of its own.
          }
        }
      }
      await self.clients.openWindow(url)
    })(),
  )
})
