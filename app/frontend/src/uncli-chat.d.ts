// UNCLI's <uncli-chat> element in Svelte's markup: the attributes BRUV
// sets on it (its own types, element.d.ts, give the properties).
import type { HTMLAttributes } from 'svelte/elements'

declare module 'svelte/elements' {
  interface SvelteHTMLElements {
    'uncli-chat': HTMLAttributes<HTMLElement> & {
      src?: string
      scheme?: 'light' | 'dark'
      compact?: boolean | 'false'
      'link-schemes'?: string
      'storage-key'?: string
    }
  }
}
