// The last line of defence: an error nothing else caught (a throw in a
// click handler, a promise nobody awaited) is shown as an error toast
// instead of leaving the user pressing a button that seems to do nothing.
// Expected failures are still each caller's to say well; this only makes
// sure an unexpected one is never silent.
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

/** The same failure again within this long is not shown twice. */
export const REPEAT_MS = 5000

/** Listens on the window for errors nobody handled; returns the way to stop. */
export function reportUnexpectedErrors(target: Window = window, now: () => number = Date.now): () => void {
  let last = ''
  let lastAt = -Infinity

  function report(error: unknown): void {
    const message = errorMessage(error)
    if (message === last && now() - lastAt < REPEAT_MS) return
    last = message
    lastAt = now()
    showToast(t('error.unexpected', { error: message }), 'error')
  }

  // Only a thrown error: a browser also fires `error` for things that are
  // no failure of the user's (a ResizeObserver loop note), with no error on it.
  const onError = (event: ErrorEvent) => {
    if (event.error !== undefined && event.error !== null) report(event.error)
  }
  const onRejection = (event: PromiseRejectionEvent) => report(event.reason)

  target.addEventListener('error', onError)
  target.addEventListener('unhandledrejection', onRejection)
  return () => {
    target.removeEventListener('error', onError)
    target.removeEventListener('unhandledrejection', onRejection)
  }
}
