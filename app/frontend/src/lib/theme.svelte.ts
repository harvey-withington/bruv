// The theme: light, dark, or whatever the system is using (the default).
// The tokens in app.css are dark unless <html data-theme="light">.

export type ThemeChoice = 'system' | 'light' | 'dark'
export type Theme = 'light' | 'dark'

export const THEME_KEY = 'bruv-theme'

export function resolveTheme(choice: ThemeChoice, systemPrefersLight: boolean): Theme {
  if (choice === 'system') return systemPrefersLight ? 'light' : 'dark'
  return choice
}

function storedChoice(): ThemeChoice {
  const stored = localStorage.getItem(THEME_KEY)
  return stored === 'light' || stored === 'dark' ? stored : 'system'
}

class ThemeState {
  choice = $state<ThemeChoice>(storedChoice())
  #system = window.matchMedia('(prefers-color-scheme: light)')

  constructor() {
    this.#system.addEventListener('change', () => this.#apply())
    this.#apply()
  }

  get current(): Theme {
    return resolveTheme(this.choice, this.#system.matches)
  }

  set(choice: ThemeChoice): void {
    this.choice = choice
    if (choice === 'system') localStorage.removeItem(THEME_KEY)
    else localStorage.setItem(THEME_KEY, choice)
    this.#apply()
  }

  #apply(): void {
    document.documentElement.dataset.theme = this.current
  }
}

export const theme = new ThemeState()
