// BRUV's service worker. It does two things. It shows the notifications
// the server pushes to this device, so they arrive with BRUV closed, and
// brings BRUV to the front when one is tapped. And it keeps the app
// itself (the page and its scripts) so BRUV opens with the server out of
// reach, on the cards the device keeps (lib/offline).
//
// It is plain JavaScript served as it is (no build step). Of requests it
// answers only the app's own page and its built files; everything the
// app asks the server (calls, feeds, attachments, the manifest) goes to
// the network untouched, and is never kept here.
//
// What the server pushes (internal/push, Message):
//   { title: string, body?: string, url?: string, tag?: string }
// `url` is where a tap goes, in the app; `tag` makes a later notification
// with the same tag take the place of this one.

// Changing this drops what earlier workers kept.
const SHELL = 'bruv-shell-v1'
const PAGE = '/'

// Keeps a page the server just gave, and with it the built files it
// names, so the app opens offline after one visit; built files of an
// earlier build are dropped.
async function keepPage(response) {
  const cache = await caches.open(SHELL)
  const html = await response.clone().text()
  await cache.put(PAGE, response)
  const named = [...html.matchAll(/(?:src|href)="(\/(?:assets\/[^"]+|icon\.svg))"/g)].map((match) => match[1])
  for (const request of await cache.keys()) {
    const path = new URL(request.url).pathname
    if (path.startsWith('/assets/') && !named.includes(path)) await cache.delete(request)
  }
  await Promise.all(
    named.map(async (path) => {
      try {
        if (!(await cache.match(path))) await cache.add(path)
      } catch (_) {
        // Kept the first time the page asks for it instead.
      }
    }),
  )
}

self.addEventListener('install', (event) => {
  event.waitUntil(
    (async () => {
      try {
        const fresh = await fetch(PAGE)
        if (fresh.ok) await keepPage(fresh)
      } catch (_) {
        // Out of reach right now: the page is kept the next time it loads.
      }
      // A new worker takes over at once: the page is fetched fresh
      // whenever the server is in reach, so there is nothing an old
      // worker has to keep consistent.
      await self.skipWaiting()
    })(),
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    (async () => {
      const names = await caches.keys()
      await Promise.all(names.filter((name) => name.startsWith('bruv-shell-') && name !== SHELL).map((name) => caches.delete(name)))
      await self.clients.claim()
    })(),
  )
})

// The page: from the server whenever it answers (so a new build shows at
// once), from what was kept when it does not.
async function page(event) {
  try {
    const fresh = await fetch(event.request)
    if (fresh.ok) event.waitUntil(keepPage(fresh.clone()).catch(() => {}))
    return fresh
  } catch (error) {
    const kept = await (await caches.open(SHELL)).match(PAGE)
    if (kept) return kept
    throw error
  }
}

// A built file: its name carries a hash of what is in it, so one that
// was kept never goes stale.
async function built(request) {
  const cache = await caches.open(SHELL)
  const kept = await cache.match(request)
  if (kept) return kept
  const fresh = await fetch(request)
  if (fresh.ok) await cache.put(request, fresh.clone())
  return fresh
}

self.addEventListener('fetch', (event) => {
  const request = event.request
  if (request.method !== 'GET') return
  const url = new URL(request.url)
  if (url.origin !== self.location.origin) return
  if (request.mode === 'navigate' && url.pathname === PAGE) event.respondWith(page(event))
  else if (url.pathname.startsWith('/assets/') || url.pathname === '/icon.svg') event.respondWith(built(request))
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
