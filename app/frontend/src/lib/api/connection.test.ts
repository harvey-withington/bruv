import { describe, expect, it, vi } from 'vitest'
import { desktopShell } from './connection'

describe('desktopShell', () => {
  it('is null in a browser', () => {
    expect(desktopShell({})).toBeNull()
  })

  it("calls the shell's bound methods by their wire names", async () => {
    const GetLocalServer = vi.fn(async () => ({ url: 'http://127.0.0.1:9870', token: 'abc' }))
    const shell = desktopShell({ go: { bridge: { Shell: { GetLocalServer } } } })
    await expect(shell?.getLocalServer()).resolves.toEqual({ url: 'http://127.0.0.1:9870', token: 'abc' })
  })

  it('rejects a method this build of the shell lacks', async () => {
    const shell = desktopShell({ go: { bridge: { Shell: {} } } })
    await expect(shell?.getLocalServer()).rejects.toThrow('GetLocalServer')
  })
})
