import { describe, expect, it } from 'vitest'
import { mockBackend } from './mock'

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
