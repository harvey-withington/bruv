import { t } from './i18n'
import { session } from './session.svelte'

/** What to call the server in use: its saved name, Local for this computer's own, else its host. */
export function serverLabel(): string {
  if (session.serverName) return session.serverName
  if (session.local) return t('servers.local')
  try {
    return new URL(session.serverUrl).hostname
  } catch {
    return session.serverUrl
  }
}
