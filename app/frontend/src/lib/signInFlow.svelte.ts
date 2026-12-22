// An assistant signing in to a vault's board tools: the state of the
// approval page. A browser that is a paired device approves it with
// Allow; one that isn't asks with a pairing code, and someone at a paired
// device allows it there. Either way the browser then goes back to the
// assistant, which collects its own token: this page never sees one.
import { ApiError } from './api/client'
import { savedToken } from './api/connection'
import { allowSignIn, awaitSignInPairing, denySignIn, getSignIn, requestSignInPairing, type SignIn } from './api/signIn'
import { cleanCode } from './connectFlow.svelte'
import { errorMessage } from './toast.svelte'

/** The calls the flow makes, and where it sends the browser, so a test can stand in for both. */
export interface SignInApi {
  getSignIn: typeof getSignIn
  allowSignIn: typeof allowSignIn
  denySignIn: typeof denySignIn
  requestSignInPairing: typeof requestSignInPairing
  awaitSignInPairing: typeof awaitSignInPairing
  savedToken: () => string
  go: (url: string) => void
}

const REAL: SignInApi = { getSignIn, allowSignIn, denySignIn, requestSignInPairing, awaitSignInPairing, savedToken, go: (url) => location.assign(url) }

/**
 * Loading what asks; showing it; sending an answer; waiting for a paired
 * device's; gone back to the assistant; or no such sign-in.
 */
export type SignInPhase = 'loading' | 'ready' | 'busy' | 'waiting' | 'done' | 'missing'

const SIGN_IN_LINK = /^#\/authorize\/([A-Za-z0-9]+)\/?$/

/** The sign-in an approval link (`#/authorize/<id>`) is for, or ''. */
export function signInLink(hash: string = location.hash): string {
  return SIGN_IN_LINK.exec(hash)?.[1] ?? ''
}

/** Whether the assistant is being told no: its redirect carries an error. */
function refused(to: string): boolean {
  try {
    return new URL(to).searchParams.has('error')
  } catch {
    return false
  }
}

export class SignInFlow {
  phase = $state<SignInPhase>('loading')
  request = $state.raw<SignIn | null>(null)
  /** What the assistant is listed as among the devices. */
  name = $state('')
  code = $state('')
  failure = $state('')
  /** This browser is a paired device, so it can approve with Allow. */
  paired = $state(false)
  /** The answer was Allow: what the done page says. */
  allowed = $state(false)

  readonly #url: string
  readonly #id: string
  readonly #api: SignInApi
  #waiting: AbortController | null = null
  #run = 0

  constructor(url: string, id: string, api: SignInApi = REAL) {
    this.#url = url
    this.#id = id
    this.#api = api
    this.paired = api.savedToken() !== ''
  }

  async load(): Promise<void> {
    try {
      this.request = await this.#api.getSignIn(this.#url, this.#id)
      this.name = this.request.client
      this.phase = 'ready'
    } catch (error) {
      this.failure = errorMessage(error)
      this.phase = 'missing'
    }
  }

  /** Whether the code form can be sent. */
  get ready(): boolean {
    return this.phase === 'ready' && this.name.trim() !== '' && cleanCode(this.code) !== ''
  }

  /** Approves as this paired browser. */
  async allow(): Promise<void> {
    if (this.phase !== 'ready') return
    await this.#answer(true, () => this.#api.allowSignIn(this.#url, this.#id, this.name.trim(), { token: this.#api.savedToken() }))
  }

  async deny(): Promise<void> {
    if (this.phase !== 'ready' && this.phase !== 'waiting') return
    this.#stopWaiting()
    await this.#answer(false, () => this.#api.denySignIn(this.#url, this.#id))
  }

  /** Asks a paired device to approve, with its pairing code, and waits for it. */
  async submit(): Promise<void> {
    if (!this.ready) return
    await this.#answer(true, async () => {
      const ticket = await this.#api.requestSignInPairing(this.#url, this.#id, cleanCode(this.code), this.name.trim())
      this.code = ''
      this.phase = 'waiting'
      this.#waiting = new AbortController()
      return this.#api.awaitSignInPairing(this.#url, this.#id, ticket, { signal: this.#waiting.signal })
    })
  }

  /** Stops waiting and goes back to the form. */
  cancel(): void {
    this.#stopWaiting()
    this.phase = 'ready'
  }

  #stopWaiting(): void {
    this.#run++
    this.#waiting?.abort()
    this.#waiting = null
  }

  async #answer(allow: boolean, ask: () => Promise<string>): Promise<void> {
    const run = ++this.#run
    this.phase = 'busy'
    this.failure = ''
    let to: string
    try {
      to = await ask()
    } catch (error) {
      if (run !== this.#run) return // cancelled; the form is already back
      // A token the server no longer knows: this browser isn't paired after all.
      if (error instanceof ApiError && error.code === 'unauthorized' && this.paired) this.paired = false
      this.failure = errorMessage(error)
      this.phase = 'ready'
      this.#waiting = null
      return
    }
    this.#waiting = null
    this.allowed = allow && !refused(to)
    this.phase = 'done'
    this.#api.go(to)
  }
}
