import { describe, expect, it, vi } from 'vitest'
import { fetchBase64 } from './bytes'

describe('fetchBase64', () => {
  it('resolves the bytes at the address as base64', async () => {
    const send = vi.fn(async (_url: RequestInfo | URL) => new Response('hi'))
    await expect(fetchBase64('/files/a', send)).resolves.toBe('aGk=')
    expect(send).toHaveBeenCalledWith('/files/a')
  })

  it('reads a file bigger than one chunk whole', async () => {
    const big = new Uint8Array(100_000).fill(65)
    const data = await fetchBase64('/files/big', async () => new Response(big))
    expect(atob(data)).toHaveLength(100_000)
    expect(atob(data).slice(-3)).toBe('AAA')
  })

  it('rejects with the status when the server refuses', async () => {
    const send = vi.fn(async (_url: RequestInfo | URL) => new Response('', { status: 404, statusText: 'Not Found' }))
    await expect(fetchBase64('/files/a', send)).rejects.toThrow('404 Not Found')
  })
})
