import { mockBackend } from '@goodegg/uncli-client/mock'
import { describe, expect, it, vi } from 'vitest'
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

  it("says a CLI that signs in elsewhere is signed in on UNCLI's computer", async () => {
    const setup = new CliSetup(mockBackend(), 'antigravity')
    const stop = setup.start()
    await vi.waitFor(() => expect(setup.busy).toBeNull())
    expect(setup.way).toBe('elsewhere')
    await setup.recheck()
    expect(setup.error).toBe('')
    stop()
  })
})
