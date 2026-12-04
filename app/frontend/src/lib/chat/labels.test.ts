import { describe, expect, it } from 'vitest'
import { elapsedText, noticeText, routeLabel, routeReason, toolLabel, toolName, usageText } from './labels'

const route = { model: 'claude-opus-5', provider: 'anthropic', source: 'task' }

describe('chat labels', () => {
  it('words a tool call, in the words it left when it left any', () => {
    expect(toolName('set_card_title')).toBe('Set card title')
    expect(toolLabel({ tool: 'add_card_tags' })).toBe('Add card tags')
    expect(toolLabel({ tool: 'move_card', result: 'moved to Done' })).toBe('Move card: moved to Done')
  })

  it('says why a turn ended unusually', () => {
    expect(noticeText({ code: 'stopped' })).toBe('Stopped.')
    expect(noticeText({ code: 'over_budget', used: 2400, budget: 2000 })).toBe('The reply used 2400 output tokens, over the 2000-token budget.')
    expect(noticeText({ code: 'rate_limited', retry_after: 30 })).toBe('The provider asked to slow down. Try again in 30 seconds.')
    expect(noticeText({ code: 'rate_limited' })).toBe('The provider asked to slow down. Try again in a moment.')
    // A code from a newer server still says something.
    expect(noticeText({ code: 'paused_for_tea' })).toBe('The reply ended early.')
  })

  it('names the model that answered and says whose choice it was', () => {
    expect(routeLabel(route)).toBe('claude-opus-5')
    expect(routeLabel({ ...route, model_label: 'Opus' })).toBe('Opus')
    expect(routeReason(route)).toBe('anthropic · the model for this kind of work')
    expect(routeReason({ ...route, provider_label: 'Work Claude', source: 'override', router_name: 'Auto', skipped: [{ source: 'override', ref: 'model:gone', why: 'deleted' }] })).toBe(
      'Work Claude · chosen for this chat · chosen by the router Auto · passed over: deleted',
    )
    expect(routeReason({ ...route, source: 'somewhere new' })).toBe('anthropic')
  })

  it('says what a turn used and cost', () => {
    const usage = { prompt_tokens: 1000, completion_tokens: 234, total_tokens: 1234, calls: 2, cost_usd: 0 }
    expect(usageText(usage)).toBe(`${(1234).toLocaleString()} tokens`)
    expect(usageText({ ...usage, cost_usd: 0.0042 })).toBe(`${(1234).toLocaleString()} tokens · $0.0042`)
    expect(usageText({ ...usage, cost_usd: 1.5 })).toBe(`${(1234).toLocaleString()} tokens · $1.50`)
  })

  it('says how long a turn has run', () => {
    const start = '2027-01-01T00:00:00Z'
    const at = (seconds: number) => new Date(start).getTime() + seconds * 1000
    expect([elapsedText(start, at(8)), elapsedText(start, at(65)), elapsedText(start, at(-5))]).toEqual(['8s', '1m 05s', '0s'])
  })
})
