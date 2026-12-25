import { mockBackend } from '@goodegg/uncli-client/mock'
import type { Backend, CLIStatus } from '@goodegg/uncli-client'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CliSetup } from './uncliSetup.svelte'

const fresh = () => mockBackend({ cli: { installed: false, loggedIn: false } })

describe('setting up a CLI', () => {
  it('reads the CLI and how it signs in', async () => {
    const setup = new CliSetup(fresh(), 'claude')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    expect(setup.provider?.name).toBe('Claude Code')
    expect(setup.installed).toBe(false)
    expect(setup.way).toBe('link')
    stop()
  })

  it('installs it, following the download', async () => {
    const setup = new CliSetup(fresh(), 'claude')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    const done = setup.install()
    await vi.waitFor(() => expect(setup.progress?.total).toBeGreaterThan(0))
    await done
    expect(setup.installed).toBe(true)
    expect(setup.progress).toBeNull()
    stop()
  }, 10_000)

  it('signs in by link and code, a wrong code ending the attempt', async () => {
    const setup = new CliSetup(mockBackend({ cli: { installed: true, loggedIn: false } }), 'claude')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    await setup.signIn()
    expect(setup.page?.url).toContain('oauth')
    await setup.submit('bad-code')
    expect(setup.error).toContain('Invalid code')
    expect(setup.page).toBeNull()
    await setup.signIn()
    await setup.submit('good-code')
    expect(setup.signedIn).toBe(true)
    expect(setup.ready).toBe(true)
    stop()
  })

  it('signs in a CLI that is not the first by link and code too', async () => {
    const backend = mockBackend()
    const signIn = vi.spyOn(backend, 'signIn')
    const submit = vi.spyOn(backend, 'submitLoginCode')
    const setup = new CliSetup(backend, 'antigravity')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    expect(setup.way).toBe('link')
    await setup.signIn()
    expect(signIn).toHaveBeenCalledWith('antigravity')
    expect(setup.page).toMatchObject({ url: expect.stringContaining('google'), approve: false })
    await setup.submit(' good-code ')
    expect(submit).toHaveBeenCalledWith('antigravity', 'good-code')
    expect(setup.error).toBe('')
    stop()
  })

  describe('approved on its page', () => {
    const out = { installed: true, loggedIn: false } as CLIStatus
    const approving = async (progress: Backend['signInProgress']) => {
      const backend = mockBackend({ cli: out })
      backend.signIn = async () => ({ url: 'https://x.test/device', code: 'ABCD-1234', approve: true, signedIn: false, status: out })
      backend.signInProgress = progress
      const setup = new CliSetup(backend, 'claude')
      const stop = setup.start()
      await vi.waitFor(() => expect(setup.busy).toBeNull())
      vi.useFakeTimers()
      await setup.signIn()
      expect(setup.page).toEqual({ url: 'https://x.test/device', code: 'ABCD-1234', approve: true })
      return { backend, setup, stop }
    }
    afterEach(() => vi.useRealTimers())

    it('follows it until it is, through a moment out of reach', async () => {
      const progress = vi.fn<Backend['signInProgress']>()
        .mockRejectedValueOnce(new Error('unreachable'))
        .mockResolvedValueOnce({ waiting: true, status: out })
        .mockResolvedValue({ waiting: false, status: { ...out, loggedIn: true } })
      const { setup, stop } = await approving(progress)
      await vi.advanceTimersByTimeAsync(4000)
      expect(setup.page).not.toBeNull()
      await vi.advanceTimersByTimeAsync(2000)
      expect(setup.signedIn).toBe(true)
      expect(setup.page).toBeNull()
      expect(setup.error).toBe('')
      stop()
    })

    it("says why when it ends without it", async () => {
      const { setup, stop } = await approving(async () => ({ waiting: false, status: out }))
      await vi.advanceTimersByTimeAsync(2000)
      expect(setup.page).toBeNull()
      expect(setup.error).toContain("wasn't approved")
      stop()
    })

    it('stops asking once cancelled', async () => {
      const progress = vi.fn<Backend['signInProgress']>().mockResolvedValue({ waiting: true, status: out })
      const { backend, setup, stop } = await approving(progress)
      const cancel = vi.spyOn(backend, 'cancelSignIn')
      await setup.cancel()
      await vi.advanceTimersByTimeAsync(10_000)
      expect(cancel).toHaveBeenCalledWith('claude')
      expect(progress).not.toHaveBeenCalled()
      stop()
    })
  })

  it("says a CLI that signs in elsewhere is signed in on UNCLI's computer", async () => {
    const backend = mockBackend()
    const boot = await backend.bootstrap()
    backend.bootstrap = async () => ({ ...boot, providers: boot.providers.map((p) => (p.id === 'antigravity' ? { ...p, signIn: 'elsewhere' } : p)) })
    const setup = new CliSetup(backend, 'antigravity')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    expect(setup.way).toBe('elsewhere')
    await setup.recheck()
    expect(setup.error).toBe('')
    stop()
  })
})
