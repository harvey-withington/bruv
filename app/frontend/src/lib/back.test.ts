import { waitFor } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import { goBack, pushEntry } from './back'
import { pushLayer } from './layers'

/** Lets a history step (which arrives later) and what follows it settle. */
async function settle(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, 20))
}

describe('Back', () => {
  it('ends the topmost thing open, and the page stays where it is', async () => {
    pushEntry('#/p/p1')
    const under = vi.fn()
    const top = vi.fn()
    const lower = pushLayer({ onEscape: under })
    const upper = pushLayer({ onEscape: top })
    history.back()
    await waitFor(() => expect(top).toHaveBeenCalledOnce())
    expect(under).not.toHaveBeenCalled()
    expect(location.hash).toBe('#/p/p1')
    upper.remove()

    // Whatever is still open takes the next Back.
    await settle()
    history.back()
    await waitFor(() => expect(under).toHaveBeenCalledOnce())
    expect(location.hash).toBe('#/p/p1')
    lower.remove()
    await settle()
  })

  it('goes back when nothing is open, even after something closed without it', async () => {
    pushEntry('#/p/first')
    pushEntry('#/p/second')
    const onEscape = vi.fn()
    pushLayer({ onEscape }).remove()
    history.back()
    await waitFor(() => expect(location.hash).toBe('#/p/first'))
    expect(onEscape).not.toHaveBeenCalled()
  })

  it('passes over a layer that declines, to the one under it', async () => {
    pushEntry('#/p/p2')
    const under = vi.fn()
    const lower = pushLayer({ onEscape: under })
    const upper = pushLayer({ onEscape: () => false })
    history.back()
    await waitFor(() => expect(under).toHaveBeenCalledOnce())
    upper.remove()
    lower.remove()
    await settle()
  })

  it("does not take the router's own step back for the user's", async () => {
    pushEntry('#/p/p3')
    pushEntry('#/p/p3/c/c3')
    const onEscape = vi.fn()
    const open = pushLayer({ onEscape })
    goBack()
    await waitFor(() => expect(location.hash).toBe('#/p/p3'))
    await settle()
    expect(onEscape).not.toHaveBeenCalled()
    open.remove()
  })
})
