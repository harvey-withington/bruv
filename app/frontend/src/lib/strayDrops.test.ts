import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { refuseStrayDrops } from './strayDrops'

function drag(type: 'dragover' | 'drop', types: string[]): DragEvent {
  const event = new Event(type, { bubbles: true, cancelable: true, composed: true })
  Object.defineProperty(event, 'dataTransfer', { value: { types, dropEffect: 'copy' } })
  return event as DragEvent
}

let stop: () => void
beforeEach(() => {
  stop = refuseStrayDrops()
})
afterEach(() => {
  stop()
  document.body.replaceChildren()
})

describe('files dropped outside any drop target', () => {
  it.each(['dragover', 'drop'] as const)('refuses them on %s', (type) => {
    const event = drag(type, ['Files'])
    document.body.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(event.dataTransfer?.dropEffect).toBe('none')
  })

  it('leaves them to a target that takes them, inside a shadow root too', () => {
    const host = document.body.appendChild(document.createElement('div'))
    const target = host.attachShadow({ mode: 'open' }).appendChild(document.createElement('div'))
    target.addEventListener('dragover', (event) => event.preventDefault())
    const event = drag('dragover', ['Files'])
    target.dispatchEvent(event)
    expect(event.dataTransfer?.dropEffect).toBe('copy')
  })

  it('leaves dragged text alone', () => {
    const event = drag('drop', ['text/plain'])
    document.body.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(false)
  })
})
