import { describe, expect, it, vi } from 'vitest'
import { LiveList } from './liveList.svelte'

describe('LiveList', () => {
  it('reads its items, and is only wanted once asked for', async () => {
    const list = new LiveList(async () => ['a'])
    expect(list.state).toBe('idle')
    expect(list.wanted).toBe(false)
    await list.refresh()
    expect(list.state).toBe('ready')
    expect(list.wanted).toBe(true)
    expect(list.items).toEqual(['a'])
    list.reset()
    expect(list.items).toEqual([])
    expect(list.wanted).toBe(false)
  })

  it('folds refreshes asked for mid-read into one more read', async () => {
    let release: (items: string[]) => void = () => {}
    const read = vi.fn<() => Promise<string[]>>(() => new Promise((resolve) => (release = resolve)))
    const list = new LiveList(read)
    const first = list.refresh()
    void list.refresh()
    void list.refresh()
    release(['a'])
    await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2))
    release(['a', 'b'])
    await first
    expect(read).toHaveBeenCalledTimes(2)
    expect(list.items).toEqual(['a', 'b'])
  })

  it('says when the read failed, keeps what it had, and recovers', async () => {
    const read = vi.fn<() => Promise<string[]>>().mockResolvedValueOnce(['a']).mockRejectedValueOnce(new Error('offline')).mockResolvedValue([])
    const list = new LiveList(read)
    await list.refresh()
    await list.refresh()
    expect(list.state).toBe('error')
    expect(list.error).toBe('offline')
    expect(list.items).toEqual(['a'])
    await list.refresh()
    expect(list.state).toBe('ready')
  })
})
