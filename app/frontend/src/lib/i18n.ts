// Every string a user reads comes from here, by key, with named values
// for its {placeholders}.
// rules.test.ts checks that each key used exists and each key that exists
// is used.
import en from '../locales/en.json'

const strings: Record<string, string> = en

export type Params = Record<string, string | number>

export function t(key: string, params: Params = {}): string {
  const text = strings[key]
  if (text === undefined) return key
  return text.replace(/\{(\w+)\}/g, (whole, name: string) => (name in params ? String(params[name]) : whole))
}
