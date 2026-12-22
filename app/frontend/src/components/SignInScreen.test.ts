import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api/client'
import type { SignIn } from '../lib/api/signIn'
import { SignInFlow, signInLink, type SignInApi } from '../lib/signInFlow.svelte'
import SignInScreen from './SignInScreen.svelte'

const signIn: SignIn = { id: 's1', client: 'Claude Code', vault_id: 'v1', vault_name: 'Home', returns_to: '127.0.0.1:4000', expires_at: '2027-01-01T00:10:00Z' }
const back = 'http://127.0.0.1:4000/cb?code=abc&state=x'

function api(overrides: Partial<SignInApi> = {}): SignInApi {
  return {
    getSignIn: vi.fn(async () => signIn),
    allowSignIn: vi.fn(async () => back),
    denySignIn: vi.fn(async () => 'http://127.0.0.1:4000/cb?error=access_denied'),
    requestSignInPairing: vi.fn(async () => ({ id: 'p1', claim: 'c1' })),
    awaitSignInPairing: vi.fn(async () => back),
    savedToken: () => '',
    go: vi.fn(),
    ...overrides,
  }
}

const show = (calls: SignInApi) => render(SignInScreen, { id: 's1', flow: new SignInFlow('http://bruv.test', 's1', calls) })

describe('SignInScreen', () => {
  it('says what asks, for which vault, and where the tab goes after', async () => {
    show(api())
    expect(await screen.findByRole('heading', { name: 'Sign in Claude Code to BRUV' })).toBeInTheDocument()
    expect(screen.getByText(/wants to use the board tools of Home/)).toBeInTheDocument()
    expect(screen.getByText('Afterwards this tab goes back to 127.0.0.1:4000.')).toBeInTheDocument()
    expect(screen.getByLabelText('Name in the devices list')).toHaveValue('Claude Code')
  })

  it('in a paired browser, allows with one press and goes back to the assistant', async () => {
    const calls = api({ savedToken: () => 'tok' })
    show(calls)
    await userEvent.click(await screen.findByRole('button', { name: 'Allow' }))
    expect(calls.allowSignIn).toHaveBeenCalledWith('http://bruv.test', 's1', 'Claude Code', { token: 'tok' })
    expect(calls.go).toHaveBeenCalledWith(back)
    expect(await screen.findByRole('heading', { name: 'Signed in' })).toBeInTheDocument()
    expect(screen.getByText(/Claude Code can use the board tools of Home now/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Pairing code')).not.toBeInTheDocument()
  })

  it('in any other browser, asks a paired device with a code and waits for it', async () => {
    let answer: (to: string) => void = () => {}
    const calls = api({ awaitSignInPairing: vi.fn(() => new Promise<string>((resolve) => (answer = resolve))) })
    show(calls)
    const ask = await screen.findByRole('button', { name: 'Ask a paired device' })
    expect(ask).toBeDisabled() // no code yet
    const name = screen.getByLabelText('Name in the devices list')
    await userEvent.clear(name)
    await userEvent.type(name, 'Claude Code on TROPIX')
    await userEvent.type(screen.getByLabelText('Pairing code'), 'abcde-23456{Enter}')

    expect(await screen.findByText('Waiting for approval on a paired device')).toBeInTheDocument()
    expect(screen.getByText(/choose Allow for Claude Code on TROPIX/)).toBeInTheDocument()
    expect(calls.requestSignInPairing).toHaveBeenCalledWith('http://bruv.test', 's1', 'ABCDE23456', 'Claude Code on TROPIX')
    answer(back)
    await waitFor(() => expect(calls.go).toHaveBeenCalledWith(back))
  })

  it('denies, and says the assistant was turned away', async () => {
    const calls = api()
    show(calls)
    await userEvent.click(await screen.findByRole('button', { name: 'Deny' }))
    expect(calls.go).toHaveBeenCalledWith('http://127.0.0.1:4000/cb?error=access_denied')
    expect(await screen.findByRole('heading', { name: 'Turned away' })).toBeInTheDocument()
  })

  it('falls back to a pairing code when this browser is no longer paired', async () => {
    const stale = new ApiError("This browser isn't paired with this server any more. Use a pairing code instead.", 'unauthorized')
    const calls = api({ savedToken: () => 'old', allowSignIn: vi.fn(async () => Promise.reject(stale)) })
    show(calls)
    await userEvent.click(await screen.findByRole('button', { name: 'Allow' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't sign in the assistant: This browser isn't paired")
    expect(screen.getByLabelText('Pairing code')).toBeInTheDocument()
    expect(calls.go).not.toHaveBeenCalled()
  })

  it('says when there is no such sign-in', async () => {
    show(api({ getSignIn: vi.fn(async () => Promise.reject(new Error("This sign-in isn't waiting any more."))) }))
    expect(await screen.findByRole('heading', { name: 'No sign-in here' })).toBeInTheDocument()
    expect(screen.getByText(/Couldn't load this sign-in/)).toBeInTheDocument()
  })
})

describe('signInLink', () => {
  it('reads the sign-in from an approval link and nothing else', () => {
    expect(signInLink('#/authorize/abc123')).toBe('abc123')
    expect(signInLink('#/pair/ABC')).toBe('')
    expect(signInLink('#/authorize/../x')).toBe('')
  })
})
