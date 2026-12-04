import { expect, it } from 'vitest'
import { canOpen, isVideo, mediaKind, withScheme } from './url'

it('gives a bare address https, and leaves the rest alone', () => {
  expect(['example.com', ' example.com/a ', 'http://a', 'HTTPS://a', '/local', ''].map(withScheme)).toEqual(['https://example.com', 'https://example.com/a', 'http://a', 'HTTPS://a', '/local', ''])
})

it('tells video from images by the address or the kind kept with it', () => {
  expect([isVideo('a.mp4'), isVideo('a.MOV?x=1'), isVideo('a.png'), isVideo('a', 'video')]).toEqual([true, true, false, true])
  expect(['a.webm', 'a.gif', 'a.gif#x', 'a.jpg', 'a'].map(mediaKind)).toEqual(['video', 'image/gif', 'image/gif', 'image', 'image'])
})

it('opens web addresses and paths, never a script or a reference', () => {
  expect(['https://a.example', 'HTTP://a.example', '/files/a.png', 'javascript:alert(1)', 'attachment:c1/att-1', 'data:text/html,x', ''].map(canOpen)).toEqual([true, true, true, false, false, false, false])
})
