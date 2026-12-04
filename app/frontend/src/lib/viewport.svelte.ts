// Which layout the window gets. One app serves every device: a phone gets
// the mobile shell, anything wider the desktop one, decided by width alone
// (never by sniffing the device), so a narrow desktop window gets the
// phone layout too.

export type Layout = 'phone' | 'wide'

export const PHONE_MAX_WIDTH = 640

export function layoutFor(width: number): Layout {
  return width <= PHONE_MAX_WIDTH ? 'phone' : 'wide'
}

class Viewport {
  layout = $state<Layout>(layoutFor(window.innerWidth))

  constructor() {
    window.addEventListener('resize', () => {
      this.layout = layoutFor(window.innerWidth)
    })
  }
}

export const viewport = new Viewport()
