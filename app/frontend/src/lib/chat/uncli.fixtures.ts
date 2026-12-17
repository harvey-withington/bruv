// A stand-in for UNCLI's <uncli-chat>, for component tests: jsdom can't
// run the real one. It keeps what BRUV gives it and makes sessions on
// request.
import { vi } from 'vitest'
import type { ChatHost } from '@goodegg/uncli-chat/element'

export class FakeUncliChat extends HTMLElement {
  host: ChatHost | null = null
  session = ''
  newSession = vi.fn(async () => 'new-1')
}

/** Registers the stand-in, once per test file. */
export function defineFakeUncliChat(): void {
  if (!customElements.get('uncli-chat')) customElements.define('uncli-chat', FakeUncliChat)
}

/** The stand-in on the page, once it is there. */
export async function findUncliChat(): Promise<FakeUncliChat> {
  return vi.waitFor(() => {
    const el = document.querySelector('uncli-chat')
    if (!(el instanceof FakeUncliChat)) throw new Error('no <uncli-chat> yet')
    return el
  })
}
