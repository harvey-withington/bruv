// Where the window is, kept in the URL's hash so Back, reload and a copied
// link all work:
//
//   #/                    nothing open
//   #/p/<project>         a project
//   #/p/<project>/c/<id>  a card, over its project
//   #/c/<id>              a card filed nowhere
//
// Opening a card pushes a history entry, so Back closes it (on a phone,
// Back is Escape).
//
// A link may also open Settings on a tab, once the app has loaded:
//
//   #/settings/<tab>         Settings, on that tab
//   #/settings/devices/pair  Devices, with a pairing code open: where
//                            BRUV Server's tray and installer send the
//                            browser to pair a phone

export interface Place {
  project: string | null
  card: string | null
}

export function parseHash(hash: string): Place {
  const parts = hash.replace(/^#\/?/, '').split('/').map(decodeURIComponent)
  const place: Place = { project: null, card: null }
  for (let i = 0; i + 1 < parts.length; i += 2) {
    if (parts[i] === 'p') place.project = parts[i + 1] || null
    else if (parts[i] === 'c') place.card = parts[i + 1] || null
  }
  return place
}

export function formatHash(place: Place): string {
  let hash = '#/'
  if (place.project) hash += `p/${encodeURIComponent(place.project)}`
  if (place.card) hash += `${place.project ? '/' : ''}c/${encodeURIComponent(place.card)}`
  return hash
}

/** Where a settings link sends the window. */
export interface SettingsLink {
  tab: string
  /** Open a pairing code on the Devices tab. */
  pair: boolean
}

const SETTINGS_LINK = /^#\/settings\/([a-z-]+)(\/pair)?\/?$/

/** The settings link in a hash, or null when it holds none. */
export function parseSettingsLink(hash: string): SettingsLink | null {
  const match = SETTINGS_LINK.exec(hash)
  if (!match?.[1]) return null
  const pair = match[2] !== undefined
  if (pair && match[1] !== 'devices') return null
  return { tab: match[1], pair }
}

/**
 * The settings link the window was opened with, taken out of the address
 * as it is read: it is followed once, not again on a reload.
 */
export function takeSettingsLink(): SettingsLink | null {
  const link = parseSettingsLink(location.hash)
  if (link) history.replaceState(null, '', location.pathname + location.search)
  return link
}

class Route {
  project = $state<string | null>(null)
  card = $state<string | null>(null)

  constructor() {
    this.#read()
    window.addEventListener('hashchange', () => this.#read())
  }

  #read(): void {
    const place = parseHash(location.hash)
    this.project = place.project
    this.card = place.card
  }

  /** Shows a project (or none), closing any open card. */
  showProject(project: string | null): void {
    this.#go({ project, card: null }, false)
  }

  /** Opens a card over the current project. */
  openCard(card: string): void {
    this.#go({ project: this.project, card }, false)
  }

  /** Closes the open card, as Back would. */
  closeCard(): void {
    if (this.card) this.#go({ project: this.project, card: null }, false)
  }

  /** Corrects the address without leaving a history entry. */
  replace(place: Place): void {
    this.#go(place, true)
  }

  #go(place: Place, replace: boolean): void {
    const hash = formatHash(place)
    if (hash !== (location.hash || '#/')) {
      if (replace) history.replaceState(null, '', hash)
      else history.pushState(null, '', hash)
    }
    this.project = place.project
    this.card = place.card
  }
}

export const route = new Route()
