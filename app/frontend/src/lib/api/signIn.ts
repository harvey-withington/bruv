// An assistant (an MCP client) signing in to a vault's board tools: the
// approval page's calls. The browser is sent here by the server's
// /oauth/authorize, and each answer says where it goes next: back to the
// assistant, with a code or a refusal.
//
//   GET  /oauth/requests/{id}         -> SignIn
//   POST /oauth/requests/{id}/allow   {name}        -> {redirect} (a paired browser's token)
//   POST /oauth/requests/{id}/deny                  -> {redirect}
//   POST /oauth/requests/{id}/pair    {code, name}  -> {id, claim}
//   POST /oauth/requests/{id}/claim   {id, claim}   -> {redirect}, or 202 while waiting
//
// Routes, not API methods, so their shapes are written here.
import { t } from '../i18n'
import { ApiError } from './client'
import { CLAIM_TIMEOUT_MS, field, keepAsking, refuse, send, type PairingTicket, type PairOptions, type Refusals, type Reply } from './pairing'

/** A sign-in waiting to be approved. */
export interface SignIn {
  id: string
  /** What the assistant calls itself. */
  client: string
  vault_id: string
  vault_name: string
  /** Where the browser goes after: a host, or an app's own scheme. */
  returns_to: string
  expires_at: string
}

const GONE: Refusals = { 404: 'sign_in.error.gone' }

const path = (id: string, action = ''): string => `/oauth/requests/${encodeURIComponent(id)}${action ? `/${action}` : ''}`

function redirect(reply: Reply, refusals: Refusals): string {
  if (reply.status !== 200) refuse(reply, refusals)
  const to = field(reply.data, 'redirect')
  if (!to) throw new ApiError(t('sign_in.error.no_redirect'), 'internal')
  return to
}

/** What is asking to sign in. */
export async function getSignIn(url: string, id: string, options: PairOptions = {}): Promise<SignIn> {
  const reply = await send(url, path(id), null, options)
  if (reply.status !== 200 || typeof reply.data !== 'object' || reply.data === null) refuse(reply, GONE)
  return reply.data as SignIn
}

/** Approves it as this browser, a paired device (`options.token`). */
export async function allowSignIn(url: string, id: string, name: string, options: PairOptions = {}): Promise<string> {
  return redirect(await send(url, path(id, 'allow'), { name }, options), { ...GONE, 401: 'sign_in.error.unpaired' })
}

/** Turns it away. */
export async function denySignIn(url: string, id: string, options: PairOptions = {}): Promise<string> {
  return redirect(await send(url, path(id, 'deny'), {}, options), GONE)
}

/** Asks, with a pairing code, for a paired device to approve it. */
export async function requestSignInPairing(url: string, id: string, code: string, name: string, options: PairOptions = {}): Promise<PairingTicket> {
  const reply = await send(url, path(id, 'pair'), { code, name }, options)
  if (reply.status !== 200) refuse(reply, { ...GONE, 403: 'pair.error.code', 429: 'pair.error.limited' })
  const ticket: PairingTicket = { id: field(reply.data, 'id'), claim: field(reply.data, 'claim') }
  if (!ticket.id || !ticket.claim) throw new ApiError(t('sign_in.error.no_redirect'), 'internal')
  return ticket
}

/** Waits for the paired device's answer, and returns where the browser goes next. */
export async function awaitSignInPairing(url: string, id: string, ticket: PairingTicket, options: PairOptions = {}): Promise<string> {
  return keepAsking(async () => {
    const reply = await send(url, path(id, 'claim'), ticket, { timeoutMs: CLAIM_TIMEOUT_MS, ...options })
    if (reply.status === 202) return null
    return redirect(reply, { 404: 'pair.error.expired', 429: 'pair.error.limited' })
  }, options)
}
