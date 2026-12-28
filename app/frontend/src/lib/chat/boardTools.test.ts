import { beforeAll, describe, expect, it, vi } from 'vitest'
import type { UncliProvider } from '../api/contract.gen'
import { findCli, followRunsOn, knownCli } from './boardTools'
import { defineFakeUncliChat, FakeUncliChat } from './uncli.fixtures'

beforeAll(defineFakeUncliChat)

describe('boardTools', () => {
  it('knows the usual CLIs at once, and asks UNCLI about another', async () => {
    const codex: UncliProvider = { id: 'codex', name: 'Codex', ready: true, models: [], board_tools: false }
    const list = vi.fn(async () => [codex])
    expect(await findCli('claude', list)).toEqual({ name: 'Claude Code', board_tools: true })
    expect(list).not.toHaveBeenCalled()
    expect(knownCli('codex')).toBeNull()
    expect(await findCli('codex', list)).toBe(codex)
    expect(await findCli('gone', list)).toBeNull()
    expect(await findCli('codex', () => Promise.reject(new Error('offline')))).toBeNull()
  })

  it("follows the shown session's CLI until unsubscribed", () => {
    const el = new FakeUncliChat()
    const seen = vi.fn()
    const stop = followRunsOn(el, seen)
    el.reportRunsOn('antigravity')
    stop()
    el.reportRunsOn('claude')
    expect(seen.mock.calls).toEqual([[null], ['antigravity']])
  })
})
