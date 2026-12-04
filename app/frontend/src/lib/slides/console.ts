// The presenter's commands, as the live state each one sends. A deck's
// live state is replaced whole, so every command is the state before it
// with one thing changed. The counters only ever go up: the output acts
// once on each number it hasn't seen, so a counter carried through a
// change of slide commands nothing.
import type { DeckLiveState } from '../api/contract.gen'
import type { DeckSlide } from './deck'

export const AT_START: DeckLiveState = { currentIndex: 0 }

/** The slide that is up, kept inside the deck however it has changed since. */
export const currentIndex = (state: DeckLiveState, count: number): number => Math.min(Math.max(state.currentIndex, 0), Math.max(count - 1, 0))

const counters = (state: DeckLiveState): Partial<DeckLiveState> => ({ videoSeq: state.videoSeq, scrollSeq: state.scrollSeq, carouselSeq: state.carouselSeq })

/** Another slide: its video is at rest and nothing is enlarged. */
export const goTo = (state: DeckLiveState, index: number): DeckLiveState => ({ ...counters(state), currentIndex: index })

export const isPlaying = (state: DeckLiveState): boolean => state.videoAction === 'play'

/** Plays the slide's video, or pauses it. */
export const toggleVideo = (state: DeckLiveState): DeckLiveState => ({ ...state, videoSeq: (state.videoSeq ?? 0) + 1, videoAction: isPlaying(state) ? 'pause' : 'play' })

// Enlarging leaves the counters alone: it must not start the video again.
export const toggleVideoFull = (state: DeckLiveState): DeckLiveState => ({ ...state, videoFull: !state.videoFull })
export const toggleImageFull = (state: DeckLiveState): DeckLiveState => ({ ...state, imageFull: !state.imageFull })

/** What Up and Down move through on a slide: a slide that scrolls, or a gallery. */
export type WithinAxis = 'scroll' | 'gallery'

/** One step along the slide's own axis: a page of a scrolling slide, or a picture of a gallery. */
export function step(state: DeckLiveState, axis: WithinAxis, direction: 1 | -1): DeckLiveState {
  return axis === 'scroll' ? { ...state, scrollSeq: (state.scrollSeq ?? 0) + 1, scrollDir: direction } : { ...state, carouselSeq: (state.carouselSeq ?? 0) + 1, carouselDir: direction }
}

/** What the console offers for a slide, given how many pictures its media comes to. */
export interface SlideControls {
  /** Scrolling comes first when a slide somehow has both. */
  within: WithinAxis | null
  video: boolean
  /** Enlarging a picture; a slide with a video enlarges that instead. */
  image: boolean
}

const has = (slide: DeckSlide, field: string): boolean => Boolean(slide.values[field]?.trim() || slide.bindings?.[field])

export function controlsFor(slide: DeckSlide | undefined, pictures: number): SlideControls {
  if (!slide) return { within: null, video: false, image: false }
  const video = has(slide, 'video')
  return { within: slide.overflow === 'scroll' ? 'scroll' : pictures > 1 ? 'gallery' : null, video, image: !video && (has(slide, 'media') || has(slide, 'image')) }
}
