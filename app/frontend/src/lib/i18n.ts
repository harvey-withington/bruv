// Every string a user reads comes from here, by key, with named values
// for its {placeholders}.
// rules.test.ts checks that each key used exists and each key that exists
// is used.
import en from '../locales/en.json'

const strings: Record<string, string> = en

export type Params = Record<string, string | number>

// What any string can say without being given it: {server} is the server
// in use by name and {this_pc} the desktop app's own computer, so that no
// string has to say "the server" (lib/session registers them; without it
// they have no names yet).
let computers: () => Params = () => ({ server: en['servers.unnamed'], this_pc: en['servers.local'] })

export function nameComputers(names: () => Params): void {
  computers = names
}

export function t(key: string, params: Params = {}): string {
  const text = strings[key]
  if (text === undefined) return key
  return text.replace(/\{(\w+)\}/g, (whole, name: string) => String(params[name] ?? computers()[name] ?? whole))
}
