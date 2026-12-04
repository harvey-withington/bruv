// Getting a browser in: the state of the connect screen. Three ways, each
// ending with a device token: a pairing code that someone at a paired
// device then allows, the server's connection token, or (on the server's
// own machine) asking with nothing at all.
import { awaitPairing, enrol, localPair, requestPairing, type Paired } from './api/pairing'
import { t } from './i18n'
import { errorMessage } from './toast.svelte'

/** The calls the flow makes, so a test can stand in for the server. */
export interface ConnectApi {
  requestPairing: typeof requestPairing
  awaitPairing: typeof awaitPairing
  enrol: typeof enrol
  localPair: typeof localPair
}

export type ConnectMode = 'code' | 'token'
/** Filling in the form, sending it, or waiting for someone to allow this device. */
export type ConnectPhase = 'form' | 'busy' | 'waiting'

const PAIR_LINK = /^#\/pair\/([A-Za-z0-9]+)\/?$/

/** A pairing code as the server compares it: no spaces or dashes, upper case. */
export function cleanCode(code: string): string {
  return code.replace(/[\s-]/g, '').toUpperCase()
}

/**
 * The code a pairing link (`#/pair/<CODE>`) brought, or ''. The code is
 * taken out of the address as it is read, so it is not left in the
 * history or copied along with the link.
 */
export function takePairingCode(): string {
  const match = PAIR_LINK.exec(location.hash)
  if (!match) return ''
  history.replaceState(null, '', location.pathname + location.search)
  return cleanCode(match[1] ?? '')
}

const GUESSES: readonly [RegExp, string][] = [
  [/iPad/, 'device.guess.ipad'],
  [/iPhone|iPod/, 'device.guess.iphone'],
  [/Android/, 'device.guess.android'],
  [/Windows/, 'device.guess.windows'],
  [/Macintosh|Mac OS/, 'device.guess.mac'],
  [/Linux|CrOS/, 'device.guess.linux'],
]

/** A name to start from, by what the browser says it runs on. */
export function guessDeviceName(userAgent: string = navigator.userAgent): string {
  return t(GUESSES.find(([pattern]) => pattern.test(userAgent))?.[1] ?? 'device.guess.other')
}

export class ConnectFlow {
  mode = $state<ConnectMode>('code')
  code = $state('')
  name = $state('')
  token = $state('')
  phase = $state<ConnectPhase>('form')
  failure = $state('')

  readonly #url: string
  readonly #onpaired: (device: Paired) => void
  readonly #api: ConnectApi
  #waiting: AbortController | null = null
  /** Counts the asks, so the answer to one that was cancelled is told apart. */
  #run = 0

  constructor(url: string, onpaired: (device: Paired) => void, code = '', api: ConnectApi = { requestPairing, awaitPairing, enrol, localPair }) {
    this.#url = url
    this.#onpaired = onpaired
    this.#api = api
    this.code = cleanCode(code)
    this.name = guessDeviceName()
  }

  /** Whether the form on show can be sent. */
  get ready(): boolean {
    if (this.phase !== 'form' || this.name.trim() === '') return false
    return this.mode === 'code' ? cleanCode(this.code) !== '' : this.token.trim() !== ''
  }

  setMode(mode: ConnectMode): void {
    this.mode = mode
    this.failure = ''
  }

  /** Sends the form on show. */
  async submit(): Promise<void> {
    if (!this.ready) return
    if (this.mode === 'token') {
      await this.#pair(() => this.#api.enrol(this.#url, this.token.trim(), this.name.trim()))
      return
    }
    await this.#pair(async () => {
      const ticket = await this.#api.requestPairing(this.#url, cleanCode(this.code), this.name.trim())
      // The code is spent now, whatever the answer turns out to be.
      this.code = ''
      this.phase = 'waiting'
      this.#waiting = new AbortController()
      return this.#api.awaitPairing(this.#url, ticket, { signal: this.#waiting.signal })
    })
  }

  /** Pairs with the server on this same machine. */
  async pairLocal(): Promise<void> {
    if (this.phase !== 'form') return
    await this.#pair(() => this.#api.localPair(this.#url, this.name.trim()))
  }

  /** Stops waiting to be allowed and goes back to the form. */
  cancel(): void {
    this.#run++
    this.#waiting?.abort()
    this.#waiting = null
    this.phase = 'form'
  }

  async #pair(ask: () => Promise<Paired>): Promise<void> {
    const run = ++this.#run
    this.phase = 'busy'
    this.failure = ''
    let device: Paired
    try {
      device = await ask()
    } catch (error) {
      if (run !== this.#run) return // cancelled; the form is already back
      this.failure = errorMessage(error)
      this.phase = 'form'
      this.#waiting = null
      return
    }
    this.token = ''
    this.#waiting = null
    this.#onpaired(device)
  }
}
