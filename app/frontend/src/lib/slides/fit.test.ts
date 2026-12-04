import { afterEach, describe, expect, it, vi } from 'vitest'
import { STAGE_WIDTH, fitContent, scaleToFrame } from './fit'

// jsdom lays nothing out, so the sizes a fit reads are given here.
function staged(room: number, heights: () => number) {
  const frame = document.createElement('div')
  const stage = document.createElement('div')
  const content = document.createElement('div')
  const text = document.createElement('p')
  content.className = 'fit'
  text.dataset.fitText = ''
  text.style.fontSize = '48px'
  content.append(text)
  stage.append(content)
  frame.append(stage)
  document.body.append(frame)
  Object.defineProperty(stage, 'clientHeight', { get: () => room })
  Object.defineProperty(content, 'scrollHeight', { get: heights })
  return { frame, stage, content, text }
}

const settled = () => new Promise<void>((resolve) => queueMicrotask(resolve))
const fontSize = (text: HTMLElement) => parseFloat(getComputedStyle(text).fontSize)

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('scaleToFrame', () => {
  it('scales the stage to the frame it is in', () => {
    const { frame, stage } = staged(720, () => 100)
    Object.defineProperty(frame, 'clientWidth', { get: () => STAGE_WIDTH / 4 })
    scaleToFrame(stage)
    expect(stage.style.transform).toBe('scale(0.25)')
  })
})

describe('fitContent', () => {
  it('leaves a slide that fits as it is', async () => {
    const onoverflow = vi.fn()
    const { stage, content } = staged(720, () => 300)
    fitContent(stage, { scroll: false, watch: 0, onoverflow })
    await settled()
    expect(content.style.transform).toBe('')
    expect(onoverflow).toHaveBeenLastCalledWith(false)
  })

  it('shrinks the text until the slide fits', async () => {
    const onoverflow = vi.fn()
    // The content is as tall as its text is big: it fits once the text is under 30px.
    const { stage, content, text } = staged(600, () => (fontSize(text) < 30 ? 500 : 900))
    vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => ({ fontSize: (element as HTMLElement).style.fontSize || '48px', paddingTop: '0', paddingBottom: '0' }) as CSSStyleDeclaration)
    fitContent(stage, { scroll: false, watch: 0, onoverflow })
    await settled()
    expect(fontSize(text)).toBeLessThan(30)
    expect(fontSize(text)).toBeGreaterThan(14)
    expect(content.style.transform).toBe('')
    expect(onoverflow).toHaveBeenLastCalledWith(false)
  })

  it('scales what still does not fit once the text is as small as it goes', async () => {
    const onoverflow = vi.fn()
    const { stage, content, text } = staged(600, () => 1200)
    vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => ({ fontSize: (element as HTMLElement).style.fontSize || '48px', paddingTop: '0', paddingBottom: '0' }) as CSSStyleDeclaration)
    fitContent(stage, { scroll: false, watch: 0, onoverflow })
    await settled()
    expect(fontSize(text)).toBeLessThanOrEqual(14)
    expect(content.style.transform).toBe('scale(0.5)')
    expect(onoverflow).toHaveBeenLastCalledWith(true)
  })

  it('leaves a slide that scrolls at its full size, and says it has more than fits', async () => {
    const onoverflow = vi.fn()
    const { stage, content, text } = staged(600, () => 1200)
    fitContent(stage, { scroll: true, watch: 0, onoverflow })
    await settled()
    expect(content.style.transform).toBe('')
    expect(text.style.fontSize).toBe('')
    expect(onoverflow).toHaveBeenLastCalledWith(true)
  })

  it('fits again when told the slide changed, and when a picture arrives', async () => {
    const onoverflow = vi.fn()
    let height = 300
    const { stage, content } = staged(600, () => height)
    const image = document.createElement('img')
    content.append(image)
    const action = fitContent(stage, { scroll: false, watch: 0, onoverflow })
    await settled()
    height = 1200
    image.dispatchEvent(new Event('load'))
    expect(content.style.transform).toBe('scale(0.5)')
    height = 300
    if (action && 'update' in action) action.update?.({ scroll: false, watch: 1, onoverflow })
    await settled()
    expect(content.style.transform).toBe('')
    if (action && 'destroy' in action) action.destroy?.()
  })
})
