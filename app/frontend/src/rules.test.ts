// The project's rules, as tests. v1 stated these and drifted from all of
// them; here a change that breaks one fails `npm test`. There are no
// baselines to ratchet down: the limits are hard from the first commit.
import { describe, expect, it } from 'vitest'
import en from './locales/en.json'

const sources = import.meta.glob('./**/*.{svelte,ts,css}', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

const all = Object.entries(sources).filter(([file]) => !file.endsWith('.gen.ts'))
const code = all.filter(([file]) => !file.endsWith('.test.ts') && file !== './test-setup.ts')
const components = code.filter(([file]) => file.endsWith('.svelte'))
const strings: Record<string, string> = en

/** Each match of pattern in the files, as "file: match". */
function find(files: [string, string][], pattern: RegExp): string[] {
  return files.flatMap(([file, source]) => [...source.matchAll(pattern)].map((match) => `${file}: ${match[0]}`))
}

describe('localization', () => {
  const used = new Set<string>()
  const prefixes: string[] = []
  for (const [, source] of code) {
    for (const match of source.matchAll(/\bt\(\s*'([\w.]+)'/g)) used.add(match[1]!)
    // t(condition ? 'a' : 'b') and the keys of a lookup table.
    for (const match of source.matchAll(/'((?:[a-z][\w]*\.)+[\w]+)'/g)) if (match[1]! in strings) used.add(match[1]!)
    // t(`prefix.${name}`): every key under the prefix counts as used.
    for (const match of source.matchAll(/\bt\(\s*`([\w.]+\.)\$\{/g)) prefixes.push(match[1]!)
  }

  it('has a string for every key the code uses', () => {
    expect([...used].filter((key) => !(key in strings))).toEqual([])
  })

  it('has no string the code does not use', () => {
    const dead = Object.keys(strings).filter((key) => !used.has(key) && !prefixes.some((prefix) => key.startsWith(prefix)))
    expect(dead).toEqual([])
  })

  it('speaks of failures in one voice: "Couldn\'t <verb> <thing>"', () => {
    const offVoice = Object.entries(strings).filter(([, text]) => /\b(Could not|Failed to|Unable to|Cannot)\b|^Error:|’|!/.test(text))
    expect(offVoice.map(([key, text]) => `${key}: ${text}`)).toEqual([])
  })

  it('keeps the keys sorted, so a merge cannot duplicate one', () => {
    expect(Object.keys(strings)).toEqual([...Object.keys(strings)].sort())
  })
})

describe('components', () => {
  it('stay under 300 lines', () => {
    const long = components.filter(([, source]) => source.split('\n').length > 300)
    expect(long.map(([file, source]) => `${file}: ${source.split('\n').length} lines`)).toEqual([])
  })

  it('each have a test beside them', () => {
    const missing = components.map(([file]) => file.replace(/\.svelte$/, '.test.ts')).filter((test) => !(test in sources))
    expect(missing).toEqual([])
  })

  it('never silence a Svelte warning', () => {
    expect(find(all, /svelte-ignore/g)).toEqual([])
  })

  it('use runes, not Svelte 4 idioms', () => {
    expect(find(components, /\bexport let\b|\bcreateEventDispatcher\b|\son:[a-z]+[=|]|^\s*\$:/gm)).toEqual([])
  })
})

describe('code', () => {
  it('takes every colour from the tokens in app.css', () => {
    // Colours a user picks from are data, not theme: they live in these files and nowhere else.
    // So are the platform skins of slide templates: a slide looks the same whatever the app's theme.
    const dataColours = ['./lib/palette.ts', './lib/swatches.ts', './lib/slides/templates.ts']
    const outsideTokens = code.filter(([file]) => file !== './app.css' && !dataColours.includes(file))
    expect(find(outsideTokens, /#[0-9a-fA-F]{3,8}\b(?![\w-])|\b(?:rgba?|hsla?|oklch)\(/g)).toEqual([])
  })

  it('never uses any', () => {
    expect(find(all, /:\s*any\b|\bas any\b|<any>|\bany\[\]/g)).toEqual([])
  })

  it('never suppresses the type checker', () => {
    expect(find(all, /@ts-(?:ignore|expect-error|nocheck)/g)).toEqual([])
  })

  it('shows errors to the user instead of logging them', () => {
    expect(find(code, /\bconsole\.\w+/g)).toEqual([])
  })

  it('never uses the native alert, confirm or prompt', () => {
    expect(find(code, /(?<![.\w])(?:window\.)?(?:alert|confirm|prompt)\(/g)).toEqual([])
  })

  it('makes ids that work over plain http (lib/ids), never with crypto.randomUUID', () => {
    expect(find(code, /\brandomUUID\b/g)).toEqual([])
  })

  it('reaches the backend only through lib/api', () => {
    const outsideApi = code.filter(([file]) => !file.startsWith('./lib/api/'))
    expect(find(outsideApi, /\bfetch\(|window\.go\b|wailsjs/g)).toEqual([])
  })
})
