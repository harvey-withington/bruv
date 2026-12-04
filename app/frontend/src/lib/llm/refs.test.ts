import { describe, expect, it } from 'vitest'
import { claude, local, routing } from './fixtures'
import { choiceGroups, hasMissingModelRefs, isMissing, nextRouterName, parseRef, refLabel, refTo, ruleSummary, shortId, withoutMissingModelRefs, withoutModel, withoutRouter } from './refs'

const providers = [claude, local]

describe('model refs', () => {
  it('reads a ref, and takes anything else for no choice', () => {
    expect(parseRef('model:m-opus')).toEqual({ kind: 'model', id: 'm-opus' })
    expect(parseRef(refTo('tier', 'fast'))).toEqual({ kind: 'tier', id: 'fast' })
    expect(parseRef('')).toBeNull()
    expect(parseRef(undefined)).toBeNull()
    expect(parseRef('model:')).toBeNull()
    expect(parseRef('brand:x')).toBeNull()
  })

  it('makes ids that differ', () => {
    expect(shortId()).toMatch(/^[0-9a-f]{8}$/)
    expect(shortId()).not.toBe(shortId())
  })

  it('names a choice: a label, else the name; a router; a tier; a missing one', () => {
    const doc = routing()
    expect(refLabel('model:m-opus', doc)).toBe('Opus')
    expect(refLabel('model:m-llama', doc)).toBe('llama3.1')
    expect(refLabel('router:r-auto', doc)).toBe('Auto · Everyday')
    expect(refLabel('tier:fast', doc)).toBe('Fast tier')
    expect(refLabel('model:gone', doc)).toBe('Missing (deleted)')
    expect(refLabel('', doc, 'First available model')).toBe('First available model')
    expect(isMissing('router:gone', doc)).toBe(true)
    expect(isMissing('tier:fast', doc)).toBe(false)
  })

  it('offers the models that are on under their providers, and one that is off only while it is the choice', () => {
    const doc = routing()
    expect(choiceGroups(doc, providers).map((group) => [group.label, group.models.map((model) => model.id)])).toEqual([
      ['Work Claude', ['m-opus']],
      ['Local', ['m-llama']],
    ])
    expect(choiceGroups(doc, providers, 'model:m-haiku')[0]!.models.map((model) => model.id)).toEqual(['m-opus', 'm-haiku'])
    expect(choiceGroups(doc, [local, claude]).map((group) => group.label)).toEqual(['Local', 'Work Claude'])
  })

  it('takes a model out with everything that chose it: a task inherits, a rule falls to the balanced tier', () => {
    const doc = { ...routing(), tasks: { card_chat: 'model:m-opus', agent_run: 'router:r-auto' } }
    const next = withoutModel(doc, 'm-opus')
    expect(next.models.map((model) => model.id)).toEqual(['m-haiku', 'm-llama'])
    expect(next.default).toBe('')
    expect(next.tasks).toEqual({ agent_run: 'router:r-auto' })
    expect(next.routers[0]!.rules!.map((rule) => rule.target)).toEqual(['tier:fast', 'tier:balanced'])
  })

  it('takes a router out with every task that chose it', () => {
    const next = withoutRouter(routing(), 'r-auto')
    expect(next.routers).toEqual([])
    expect(next.tasks).toEqual({})
    expect(next.default).toBe('model:m-opus')
  })

  it('clears the choices of models that went with their provider', () => {
    const doc = routing()
    doc.models = doc.models.filter((model) => model.account_id !== claude.id)
    expect(hasMissingModelRefs(doc)).toBe(true)
    const next = withoutMissingModelRefs(doc)
    expect(next.default).toBe('')
    expect(next.routers[0]!.rules![1]!.target).toBe('tier:balanced')
    expect(hasMissingModelRefs(next)).toBe(false)
  })

  it('says a rule as a sentence', () => {
    const doc = routing()
    expect(ruleSummary(doc.routers[0]!.rules![0]!, doc)).toBe('Low complexity → Fast tier')
    expect(ruleSummary(doc.routers[0]!.rules![1]!, doc)).toBe('High complexity · with tools → Opus')
    expect(ruleSummary({ id: 'x', target: 'tier:balanced' }, doc)).toBe('Any request → Balanced tier')
    expect(ruleSummary({ id: 'y', tasks: ['agent_run'], keywords: ['plan', 'prove'], min_tokens: 200, max_tokens: 900, tools: 'no', target: 'model:gone' }, doc)).toBe(
      'Agents · mentions plan, prove · ≥ 200 tokens · ≤ 900 tokens · without tools → Missing (deleted)',
    )
  })

  it('names a new router with a number no router has', () => {
    const doc = routing()
    expect(nextRouterName(doc.routers)).toBe('Router 2')
    expect(nextRouterName([{ ...doc.routers[0]!, name: 'Router 2' }])).toBe('Router 3')
  })
})
