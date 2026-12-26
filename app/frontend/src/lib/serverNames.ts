// How a computer is named: by its server's name, so that a phone, a
// browser and the desktop app all mean the same one by it.
import { t } from './i18n'

/** The desktop app's own computer, marked as the one the user is at; Local while its name isn't known. */
export function thisPC(name: string): string {
  return name ? t('servers.this_pc', { name }) : t('servers.local')
}

/** An address's host, or the text itself when it is no address. */
export function hostOf(url: string): string {
  try {
    return new URL(url).hostname
  } catch {
    return url
  }
}
