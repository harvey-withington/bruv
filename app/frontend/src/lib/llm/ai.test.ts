import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ServerApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { aiServer, llmConfig } from '../chat/fixtures'
import { ai } from './ai.svelte'

function connect(server: Partial<ServerApi> = {}) {
  const getLLMStatus = vi.fn<ServerApi['getLLMStatus']>(async () => ({ configured: true, key_storage: 'keychain' }))
  ai.connect(mockBackend({ server: aiServer({ getLLMStatus, ...server }) }).server)
  return { getLLMStatus }
}

beforeEach(() => ai.disconnect())

describe("what a chat knows of the server's AI", () => {
  it('knows nothing until a chat asks, then reads it once', async () => {
    const { getLLMStatus } = connect({ getLLMConfig: async () => llmConfig({ ai_mode: 'suggest' }) })
    expect(ai.configured).toBeNull()
    await ai.ensure()
    await ai.ensure()
    expect(getLLMStatus).toHaveBeenCalledTimes(1)
    expect([ai.configured, ai.mode, ai.routing.models.length, ai.providers.length]).toEqual([true, 'suggest', 3, 1])
  })

  it("reads again when the AI's settings change, once a chat has asked", async () => {
    const { getLLMStatus } = connect()
    ai.settingsChanged('llm_routing')
    expect(getLLMStatus).not.toHaveBeenCalled()
    await ai.ensure()
    ai.settingsChanged('profile')
    expect(getLLMStatus).toHaveBeenCalledTimes(1)
    ai.settingsChanged('llm_accounts')
    expect(getLLMStatus).toHaveBeenCalledTimes(2)
  })

  it('says why the settings could not be read', async () => {
    connect({ getLLMConfig: async () => Promise.reject(new Error('offline')) })
    await ai.ensure()
    expect([ai.error, ai.configured]).toEqual(['offline', null])
  })

  it('changes how the AI may act, and puts it back when the server refuses', async () => {
    const updateLLMConfig = vi.fn<ServerApi['updateLLMConfig']>(async (edit) => llmConfig({ ai_mode: edit.ai_mode ?? 'edit' }))
    connect({ updateLLMConfig })
    await ai.setMode('chat')
    expect(updateLLMConfig).toHaveBeenCalledExactlyOnceWith({ ai_mode: 'chat' })
    expect(ai.mode).toBe('chat')
    updateLLMConfig.mockRejectedValueOnce(new Error('offline'))
    await expect(ai.setMode('suggest')).rejects.toThrow('offline')
    expect(ai.mode).toBe('chat')
  })

  it('forgets one server when another is connected', async () => {
    connect()
    await ai.ensure()
    connect({ getLLMStatus: async () => ({ configured: false, key_storage: '' }) })
    expect(ai.configured).toBeNull()
    await ai.ensure()
    expect(ai.configured).toBe(false)
  })
})
