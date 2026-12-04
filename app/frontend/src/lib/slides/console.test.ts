import { describe, expect, it } from 'vitest'
import { AT_START, controlsFor, currentIndex, goTo, isPlaying, step, toggleImageFull, toggleVideo, toggleVideoFull } from './console'
import { postSlide, slide } from './fixtures'

describe('the presenter’s commands', () => {
  it('keep the slide that is up inside the deck', () => {
    expect(currentIndex({ currentIndex: 5 }, 3)).toBe(2)
    expect(currentIndex({ currentIndex: -1 }, 3)).toBe(0)
    expect(currentIndex(AT_START, 0)).toBe(0)
  })

  it('go to another slide with its video at rest and nothing enlarged, the counters carried on', () => {
    const playing = { currentIndex: 0, videoSeq: 3, videoAction: 'play', videoFull: true, imageFull: true, scrollSeq: 2, scrollDir: -1, carouselSeq: 1, carouselDir: 1 }
    expect(goTo(playing, 2)).toEqual({ currentIndex: 2, videoSeq: 3, scrollSeq: 2, carouselSeq: 1 })
  })

  it('play and pause with a new number each time', () => {
    const played = toggleVideo(AT_START)
    expect(played).toEqual({ currentIndex: 0, videoSeq: 1, videoAction: 'play' })
    expect(isPlaying(played)).toBe(true)
    expect(toggleVideo(played)).toEqual({ currentIndex: 0, videoSeq: 2, videoAction: 'pause' })
  })

  it('enlarge without starting the video again', () => {
    const played = toggleVideo(AT_START)
    expect(toggleVideoFull(played)).toEqual({ ...played, videoFull: true })
    expect(toggleVideoFull(toggleVideoFull(played)).videoFull).toBe(false)
    expect(toggleImageFull(AT_START)).toEqual({ currentIndex: 0, imageFull: true })
  })

  it('step along the slide’s own axis, either way', () => {
    expect(step(AT_START, 'scroll', 1)).toEqual({ currentIndex: 0, scrollSeq: 1, scrollDir: 1 })
    expect(step({ currentIndex: 0, scrollSeq: 1, scrollDir: 1 }, 'scroll', -1)).toEqual({ currentIndex: 0, scrollSeq: 2, scrollDir: -1 })
    expect(step(AT_START, 'gallery', -1)).toEqual({ currentIndex: 0, carouselSeq: 1, carouselDir: -1 })
  })
})

describe('what the console offers for a slide', () => {
  it('offers nothing for a slide of words, or for no slide', () => {
    expect(controlsFor(slide('a'), 0)).toEqual({ within: null, video: false, image: false })
    expect(controlsFor(undefined, 0)).toEqual({ within: null, video: false, image: false })
  })

  it('steps a gallery, and pages a slide that scrolls first', () => {
    expect(controlsFor(postSlide(), 2)).toEqual({ within: 'gallery', video: false, image: true })
    expect(controlsFor(postSlide(), 1).within).toBeNull()
    expect(controlsFor(postSlide('p', { overflow: 'scroll' }), 2).within).toBe('scroll')
  })

  it('controls a video, bound or its own, and enlarges that rather than the picture', () => {
    expect(controlsFor(postSlide('p', { values: { video: 'https://v.test/a.mp4' } }), 2)).toMatchObject({ video: true, image: false })
    expect(controlsFor(slide('v', { contentTypeId: 'video', values: {}, bindings: { video: 'b1' } }), 0)).toMatchObject({ video: true })
    expect(controlsFor(slide('i', { contentTypeId: 'image', values: { image: 'a.jpg' } }), 1)).toMatchObject({ video: false, image: true })
  })
})
