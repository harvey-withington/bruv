import { describe, expect, it } from 'vitest'
import { fileFromBase64, fileKind, formatSize, readBase64 } from './files'

describe('formatSize', () => {
  it('says bytes, then kilobytes, megabytes and gigabytes to one decimal', () => {
    expect(formatSize(3.5 * 1024 ** 3)).toBe('3.5 GB')
    expect(formatSize(0)).toBe('0 B')
    expect(formatSize(1023)).toBe('1023 B')
    expect(formatSize(1536)).toBe('1.5 KB')
    expect(formatSize(3.2 * 1024 * 1024)).toBe('3.2 MB')
  })
})

describe('fileKind', () => {
  it.each([
    ['photo.png', 'image/png', 'image'],
    ['clip.mp4', 'video/mp4', 'video'],
    ['song.mp3', 'audio/mpeg', 'audio'],
    ['paper.pdf', 'application/pdf', 'pdf'],
    ['notes.md', 'application/octet-stream', 'text'],
    ['Pilot.fountain', 'application/octet-stream', 'text'],
    ['Pilot.spmd', 'application/octet-stream', 'text'],
    ['data', 'application/json', 'text'],
    ['plain', 'text/plain; charset=utf-8', 'text'],
    ['page.html', 'text/html', 'html'],
    ['page.HTM', 'application/octet-stream', 'html'],
    ['archive.zip', 'application/zip', 'other'],
  ])('%s (%s) is %s', (name, mime, kind) => {
    expect(fileKind(name, mime)).toBe(kind)
  })
})

describe('readBase64', () => {
  it('gives the bytes as base64, without the data URL prefix', async () => {
    expect(await readBase64(new Blob(['hello'], { type: 'text/plain' }))).toBe('aGVsbG8=')
  })
})

describe('fileFromBase64', () => {
  it('makes the file the base64 holds, and reads back the same', async () => {
    const file = fileFromBase64('aGVsbG8=', 'hello.txt', 'text/plain')
    expect([file.name, file.type, file.size]).toEqual(['hello.txt', 'text/plain', 5])
    expect(await readBase64(file)).toBe('aGVsbG8=')
  })

  it('throws for what is not base64', () => {
    expect(() => fileFromBase64('not base64!', 'x', '')).toThrow()
  })
})
