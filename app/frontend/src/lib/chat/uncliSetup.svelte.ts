// Setting up one CLI on a UNCLI (decision 0011): installing UNCLI's own
// copy of it, then signing it in, in BRUV's own dialog. It talks to UNCLI
// itself, with UNCLI's client, like the chat element (the same exception
// to lib/api, for the same reason): these are UNCLI's calls, on the
// computer whose CLIs they are.
//
// How a CLI signs in is its own (UNCLI's Provider.signIn). By link, the
// CLI gives a page to sign in on, which then shows a code to paste back.
// By device, the page is approved, with a code to enter there if it has
// one, and UNCLI is asked until it is. Elsewhere, the CLI signs in in its
// own app or terminal, on the computer UNCLI runs on: it is said where,
// and checked again.
import { httpBackend, type Backend, type CLIStatus, type Handlers, type Progress, type Provider } from '@goodegg/uncli-client'
import { t } from '../i18n'
import type { UncliReach } from './engine.svelte'

/** How this CLI is signed in from here. */
export type SignInWay = 'link' | 'device' | 'elsewhere'

/** A sign-in under way: the page to open, and whether it is approved there (with the code to enter, if it has one) or shows a code to paste back. */
export interface SignInPage {
  url: string
  code: string
  approve: boolean
}

/** How often UNCLI is asked whether a page has been approved. */
const APPROVE_POLL_MS = 2000

/** UNCLI's client for a reach, allowed to set its CLIs up. */
export function setupBackend(reach: UncliReach): Backend {
  return httpBackend({ base: reach.url.replace(/\/+$/, ''), token: () => null, setup: true, headers: () => ({ Authorization: `Bearer ${reach.token}` }) })
}

const clean = (e: unknown): string => (e instanceof Error ? e.message : String(e)).replace(/^Error:\s*/, '')

export class CliSetup {
  status = $state<CLIStatus | null>(null)
  provider = $state<Provider | null>(null)
  progress = $state<Progress | null>(null)
  /** What it is waiting on now, if anything. */
  busy = $state<'reading' | 'installing' | 'signing' | 'verifying' | null>('reading')
  /** The sign-in page, once one is under way. */
  page = $state<SignInPage | null>(null)
  error = $state('')
  #first = false
  #timer: ReturnType<typeof setTimeout> | undefined
  readonly #backend: Backend
  readonly #id: string

  constructor(backend: Backend, id: string) {
    this.#backend = backend
    this.#id = id
  }

  get installed(): boolean {
    return !!this.status?.installed
  }

  get signedIn(): boolean {
    return !!this.status?.loggedIn
  }

  get ready(): boolean {
    return this.installed && this.signedIn
  }

  get way(): SignInWay {
    return this.provider?.signIn ?? 'link'
  }

  /** Reads the CLI and follows its status and download; the result stops following. */
  start(): () => void {
    const mine = (s: { provider?: string }) => !s.provider || s.provider === this.#id
    const take = (s: CLIStatus) => {
      if (s.provider && s.provider !== this.#id) return
      this.status = s
      if (s.loggedIn) this.#close()
    }
    const handlers: Handlers = {
      sessionEvent: () => {},
      sessionChanged: () => {},
      pageChanged: () => {},
      cliProgress: (p) => {
        if (mine(p) && this.busy === 'installing') this.progress = p
      },
      // The first CLI's status comes as cliStatus, the others' as providerStatus.
      cliStatus: (s) => this.#first && take({ ...s, provider: s.provider ?? this.#id }),
      providerStatus: take,
    }
    const stop = this.#backend.subscribe(handlers)
    void this.#read()
    return () => {
      clearTimeout(this.#timer)
      stop()
    }
  }

  async #read(): Promise<void> {
    try {
      const boot = await this.#backend.bootstrap()
      this.provider = boot.providers.find((p) => p.id === this.#id) ?? null
      this.#first = boot.providers[0]?.id === this.#id
      this.status = await this.#backend.providerStatus(this.#id, true)
      this.error = ''
    } catch (e) {
      this.error = clean(e)
    } finally {
      this.busy = null
    }
  }

  /** Reads the status afresh: after signing in elsewhere. */
  async recheck(): Promise<void> {
    await this.#run('reading', async () => {
      this.status = await this.#backend.providerStatus(this.#id, true)
    })
  }

  async install(): Promise<void> {
    this.progress = null
    await this.#run('installing', async () => {
      this.status = this.#first ? await this.#backend.installCLI() : await this.#backend.installProvider(this.#id)
    })
    this.progress = null
  }

  /** Starts signing in: a page to open, followed until it is approved when no code comes back. */
  async signIn(): Promise<void> {
    await this.#run('signing', async () => {
      const started = await this.#backend.signIn(this.#id)
      if (started.signedIn) {
        this.status = started.status
        return
      }
      this.page = { url: started.url ?? '', code: started.code ?? '', approve: !!started.approve }
      if (this.page.approve) this.#follow(this.page)
    })
  }

  /** Asks UNCLI until the page is approved or the sign-in ends without it. */
  #follow(page: SignInPage): void {
    clearTimeout(this.#timer)
    this.#timer = setTimeout(async () => {
      // Out of reach for now: asked again.
      const now = await this.#backend.signInProgress(this.#id).catch(() => null)
      if (this.page?.url !== page.url) return
      if (!now || now.waiting) return this.#follow(page)
      this.status = now.status
      this.#close()
      if (now.error || !now.status.loggedIn) this.error = now.error || t('uncli.setup.not_approved')
    }, APPROVE_POLL_MS)
  }

  #close(): void {
    clearTimeout(this.#timer)
    this.page = null
  }

  /** The code the sign-in page showed, for a sign-in by link. */
  async submit(code: string): Promise<void> {
    if (!code.trim()) return
    await this.#run('verifying', async () => {
      this.status = await this.#backend.submitLoginCode(this.#id, code.trim())
      this.page = null
    })
    // The CLI ends the attempt after one code: trying again needs a new page.
    if (this.error) this.page = null
  }

  async cancel(): Promise<void> {
    this.#close()
    await this.#backend.cancelSignIn(this.#id).catch(() => {})
  }

  async #run(busy: NonNullable<CliSetup['busy']>, work: () => Promise<void>): Promise<void> {
    this.busy = busy
    this.error = ''
    try {
      await work()
    } catch (e) {
      this.error = clean(e)
    } finally {
      this.busy = null
    }
  }
}
