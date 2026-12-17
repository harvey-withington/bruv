import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LocalUncli } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { chatEngine, resolveChatEngine } from './engine.svelte'

const ready: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }

beforeEach(() => chatEngine.reset())

describe('the chat engine', () => {
  it("is BRUV's own unless the device chose UNCLI", () => {
    expect(resolveChatEngine(null, ready)).toEqual({ engine: 'builtin', fallback: null, detail: '' })
    expect(resolveChatEngine({ chat_engine: 'builtin' }, ready)).toEqual({ engine: 'builtin', fallback: null, detail: '' })
    expect(resolveChatEngine({ chat_engine: 'uncli' }, ready)).toEqual({ engine: 'uncli', local: ready })
    expect(resolveChatEngine({ chat_engine: 'uncli' }, null)).toEqual({ engine: 'pending' })
  })

  it("keeps to BRUV's own, saying why, when this computer's UNCLI can't run", () => {
    expect(resolveChatEngine({ chat_engine: 'uncli' }, { ...ready, ready: false, reason: 'service_account', account: 'LocalSystem' })).toEqual({ engine: 'builtin', fallback: 'service_account', detail: 'LocalSystem' })
    expect(resolveChatEngine({ chat_engine: 'uncli' }, { ...ready, ready: false, reason: 'failed', detail: 'folder locked' })).toEqual({ engine: 'builtin', fallback: 'failed', detail: 'folder locked' })
    expect(resolveChatEngine({ chat_engine: 'uncli' }, null, 'no answer')).toEqual({ engine: 'builtin', fallback: 'failed', detail: 'no answer' })
  })

  it("asks the shell how UNCLI stands once it's chosen, and a browser has BRUV's own", async () => {
    const getLocalUncli = vi.fn(async () => ready)
    const { shell } = mockBackend({ shell: { getLocalUncli } })
    await chatEngine.load(shell, { chat_engine: 'builtin' })
    expect(getLocalUncli).not.toHaveBeenCalled()
    await chatEngine.load(shell, { chat_engine: 'uncli' })
    await chatEngine.load(shell, { chat_engine: 'uncli' })
    expect(getLocalUncli).toHaveBeenCalledOnce()
    expect(chatEngine.choice).toEqual({ engine: 'uncli', local: ready })
    await chatEngine.load(null, { chat_engine: 'uncli' })
    expect(chatEngine.choice.engine).toBe('builtin')
  })
})
