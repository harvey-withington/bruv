import { describe, expect, it } from 'vitest'
import { mockBackend } from './mock'
import { PROTOCOL } from './pairing'

describe('mockBackend', () => {
  it('answers with a stub', async () => {
    const backend = mockBackend({ server: { getBuildInfo: async () => ({ version: '9.9', desktop: true }) } })
    await expect(backend.server.getBuildInfo()).resolves.toEqual({ version: '9.9', desktop: true })
  })

  it('rejects a call with no stub, naming it', async () => {
    await expect(mockBackend().server.getBuildInfo()).rejects.toThrow("server.GetBuildInfo isn't stubbed")
  })

  it('has no shell unless one is stubbed', () => {
    expect(mockBackend().shell).toBeNull()
    expect(mockBackend({ shell: {} }).shell).not.toBeNull()
  })
})

describe("mockBackend's server side", () => {
  it("drives the server's feed by hand, apart from the vault's", () => {
    const backend = mockBackend()
    const topics: string[] = []
    const states: string[] = []
    const stop = backend.subscribe({ onEvent: (topic) => topics.push(topic), onReset: () => topics.push('reset'), onState: (state) => states.push(state) })
    backend.serverFeed.emit('pairing.changed', {})
    backend.serverFeed.reset()
    backend.serverFeed.state('retrying')
    expect(topics).toEqual(['pairing.changed', 'reset'])
    expect(states).toEqual(['live', 'retrying'])
    expect(backend.feed.listeners).toBe(0)
    stop()
    expect(backend.serverFeed.listeners).toBe(0)
  })

  it("speaks the client's own protocol unless told otherwise, and counts reconnects", async () => {
    const backend = mockBackend()
    await expect(backend.version()).resolves.toMatchObject({ protocol: PROTOCOL })
    backend.reconnect()
    expect(backend.reconnects).toBe(1)
  })
})
