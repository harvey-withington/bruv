import { beforeEach, describe, expect, it } from 'vitest'
import { mockBackend } from './api/mock'
import { serverLabel } from './serverLabel'
import { session } from './session.svelte'

const start = (stubs: { serverName?: string; local?: boolean; url?: string }) =>
  session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [] }, ...stubs }))

beforeEach(() => session.close())

describe('serverLabel', () => {
  it("names a saved server, this computer's own as Local, and otherwise its host", async () => {
    await start({ serverName: 'RIPPED', url: 'http://100.1.2.3:9870' })
    expect(serverLabel()).toBe('RIPPED')
    await start({ local: true })
    expect(serverLabel()).toBe('Local')
    await start({ url: 'http://ripped.local:9870' })
    expect(serverLabel()).toBe('ripped.local')
  })
})
