import { beforeAll, describe, expect, it, vi } from 'vitest'
import { cliHasBoardTools, followRunsOn } from './boardTools'
import { defineFakeUncliChat, FakeUncliChat } from './uncli.fixtures'

beforeAll(defineFakeUncliChat)

describe('boardTools', () => {
  it('knows which CLIs get the board tools', () => {
    expect(cliHasBoardTools('claude')).toBe(true)
    expect(cliHasBoardTools('antigravity')).toBe(true)
    expect(cliHasBoardTools('codex')).toBe(false)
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
