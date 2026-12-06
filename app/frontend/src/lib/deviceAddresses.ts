// The addresses a new device might open to reach this server, as the
// "Address devices use" picker offers them: what the server found (the
// setting, the computer's name, its network addresses), with the address
// this page is open on added when another device could use it too.
import type { DeviceAddress } from './api/contract.gen'
import { t } from './i18n'

/** Where an offered address came from: the server's kinds, and the page's own. */
export type AddressKind = 'saved' | 'host' | 'network' | 'page'

/** What the picker's "Another address…" row is, as a value no address can be. */
export const OTHER_ADDRESS = ' other'

/** The addresses to offer, each once: the page's own first when it isn't among them. */
export function addressChoices(found: readonly DeviceAddress[], page: string): DeviceAddress[] {
  if (!page || found.some((address) => address.url === page)) return [...found]
  return [{ url: page, kind: 'page' }, ...found]
}

/** The line under an offered address saying what it is. */
export function addressHint(address: DeviceAddress): string {
  switch (address.kind as AddressKind) {
    case 'saved':
      return t('devices.address_kind.saved')
    case 'host':
      return t('devices.address_kind.host')
    case 'page':
      return t('devices.address_kind.page')
    default:
      return address.interface ? t('devices.address_kind.network', { network: address.interface }) : t('devices.address_kind.network_unnamed')
  }
}

/** The "Address devices use" setting, as the server's list has it; '' when none is set. */
export const savedAddress = (found: readonly DeviceAddress[]): string => found.find((address) => address.kind === 'saved')?.url ?? ''

/** The address a pairing link was built on: the link without its `#/pair/<CODE>`. */
export function linkAddress(url: string | undefined): string {
  return (url ?? '').replace(/\/?#\/pair\/[^/]*\/?$/, '')
}
