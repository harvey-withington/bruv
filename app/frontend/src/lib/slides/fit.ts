// How a slide is made to fit. A slide is drawn on a stage of a fixed
// size, the size of the output it is made for, and the stage is scaled
// to whatever frame shows it: a preview is the output in miniature, not
// a second layout. What is on the stage is then fitted to it: text is
// shrunk, and whatever still doesn't fit is scaled, so a slide never clips.
import type { Action } from 'svelte/action'

export const STAGE_WIDTH = 1280
export const STAGE_HEIGHT = 720
const SMALLEST_TEXT_PX = 14
const TEXT_STEP = 0.92
const MOST_STEPS = 30

/** Scales the stage to the width of the frame around it. */
export const scaleToFrame: Action<HTMLElement> = (stage) => {
  const frame = stage.parentElement
  if (!frame) return
  const scale = (): void => {
    if (frame.clientWidth > 0) stage.style.transform = `scale(${frame.clientWidth / STAGE_WIDTH})`
  }
  const watcher = new ResizeObserver(scale)
  watcher.observe(frame)
  scale()
  return { destroy: () => watcher.disconnect() }
}

export interface FitParams {
  /** The slide scrolls instead of shrinking. */
  scroll: boolean
  /** Anything whose change means "fit again": the slide's content, the picture on show. */
  watch: unknown
  onoverflow?: (overflowing: boolean) => void
}

/**
 * Fits the stage's `.fit` child to the stage. The scale goes on `.fit`,
 * not on the frame around it: the entrance animation moves the frame,
 * and the two would fight.
 */
export const fitContent: Action<HTMLElement, FitParams> = (stage, start) => {
  let params = start
  let loading: (() => void)[] = []

  function fit(): void {
    const content = stage.querySelector<HTMLElement>('.fit')
    if (!content) return
    const texts = [...content.querySelectorAll<HTMLElement>('[data-fit-text]')]
    for (const text of texts) text.style.fontSize = ''
    content.style.transform = ''
    const style = getComputedStyle(stage)
    const room = stage.clientHeight - parseFloat(style.paddingTop || '0') - parseFloat(style.paddingBottom || '0')
    if (params.scroll || room <= 0) {
      params.onoverflow?.(room > 0 && content.scrollHeight > room)
      return
    }
    for (let steps = 0; content.scrollHeight > room && steps < MOST_STEPS; steps++) {
      const shrinkable = texts.filter((text) => parseFloat(getComputedStyle(text).fontSize) > SMALLEST_TEXT_PX)
      if (shrinkable.length === 0) break
      for (const text of shrinkable) text.style.fontSize = `${parseFloat(getComputedStyle(text).fontSize) * TEXT_STEP}px`
    }
    const overflowing = content.scrollHeight > room
    if (overflowing) content.style.transform = `scale(${room / content.scrollHeight})`
    params.onoverflow?.(overflowing)
  }

  // Pictures and videos have no height until they load: fit again as each arrives.
  function watchMedia(): void {
    for (const stop of loading) stop()
    loading = [...stage.querySelectorAll<HTMLImageElement | HTMLVideoElement>('img, video')].map((media) => {
      const event = media instanceof HTMLImageElement ? 'load' : 'loadedmetadata'
      media.addEventListener(event, fit)
      return () => media.removeEventListener(event, fit)
    })
  }

  // After the slide has been drawn: the action's update runs before its children's.
  const refit = (): void => {
    queueMicrotask(() => {
      watchMedia()
      fit()
    })
  }
  refit()

  return {
    update(next) {
      params = next
      refit()
    },
    destroy() {
      for (const stop of loading) stop()
    },
  }
}
