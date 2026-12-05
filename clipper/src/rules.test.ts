// The extension's rules, as tests: what a reviewer would otherwise have to
// catch by reading.

import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import messages from '../_locales/en/messages.json'
import manifest from '../manifest.json'

const SRC = 'src'

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name)
    return statSync(path).isDirectory() ? files(path) : [path]
  })
}

const sources = files(SRC).filter((path) => /\.(ts|html)$/.test(path) && !path.endsWith('.test.ts'))
const text = sources.map((path) => readFileSync(path, 'utf8')).join('\n')
const keys = Object.keys(messages)

/** Every string key the sources name: in a quoted literal, a data-i18n attribute or the manifest. */
function usedKeys(): Set<string> {
  const used = new Set<string>()
  for (const match of text.matchAll(/'([a-z][a-z0-9_]*)'/g)) if (keys.includes(match[1] ?? '')) used.add(match[1] ?? '')
  for (const match of text.matchAll(/data-i18n(?:-[a-z]+)?="([a-z0-9_]+)"/g)) used.add(match[1] ?? '')
  for (const match of JSON.stringify(manifest).matchAll(/__MSG_([a-z0-9_]+)__/g)) used.add(match[1] ?? '')
  return used
}

describe('strings', () => {
  it('has every string the pages and the manifest name', () => {
    const named = [...text.matchAll(/data-i18n(?:-[a-z]+)?="([a-z0-9_]+)"/g), ...JSON.stringify(manifest).matchAll(/__MSG_([a-z0-9_]+)__/g)].map((match) => match[1] ?? '')
    expect(named.filter((key) => !keys.includes(key))).toEqual([])
  })

  it('has every string the code asks for by name', () => {
    const asked = [...text.matchAll(/(?:getMessage|msg)\(\s*'([a-z0-9_]+)'/g)].map((match) => match[1] ?? '')
    expect(asked.length).toBeGreaterThan(50)
    expect([...new Set(asked)].filter((key) => !keys.includes(key))).toEqual([])
  })

  it('keeps no string that nothing uses', () => {
    const used = usedKeys()
    expect(keys.filter((key) => !used.has(key))).toEqual([])
  })

  it('gives every string a message', () => {
    const strings: Record<string, { message?: string }> = messages
    expect(keys.filter((key) => !strings[key]?.message?.trim())).toEqual([])
  })
})

describe('the server', () => {
  it('is called only from lib/bruv.ts, which alone knows the calls’ names', () => {
    const callers = sources.filter((path) => /\b(repoRPC|serverRPC|postCapture)(<[^>(]*>)?\(/.test(readFileSync(path, 'utf8'))).map((path) => path.replace(/\\/g, '/'))
    expect(callers.filter((path) => path !== 'src/lib/api.ts')).toEqual(['src/lib/bruv.ts'])
  })
})
