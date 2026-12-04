import { describe, expect, it } from 'vitest'
import { SaveQueue } from './saveQueue'

function setup() {
  const sent: string[] = []
  const gates: { resolve: () => void; reject: (error: Error) => void }[] = []
  const queue = new SaveQueue<string>(
    (edit) => {
      sent.push(edit)
      return new Promise<void>((resolve, reject) => gates.push({ resolve, reject }))
    },
    (earlier, later) => earlier + later,
  )
  return { queue, sent, gates }
}

describe('SaveQueue', () => {
  it('sends one edit at a time and merges those that wait', async () => {
    const { queue, sent, gates } = setup()
    const first = queue.push('a')
    const second = queue.push('b')
    const third = queue.push('c')
    expect(sent).toEqual(['a'])
    expect(queue.hasWaiting).toBe(true)

    gates[0]!.resolve()
    expect(await first).toBeNull()
    expect(sent).toEqual(['a', 'bc'])

    gates[1]!.resolve()
    expect(await Promise.all([second, third])).toEqual([null, null])
    expect(queue.busy).toBe(false)
  })

  it('reports a failed save to those it carried, and carries on', async () => {
    const { queue, sent, gates } = setup()
    const first = queue.push('a')
    const second = queue.push('b')
    gates[0]!.reject(new Error('offline'))
    expect(await first).toEqual({ error: new Error('offline') })
    gates[1]!.resolve()
    expect(await second).toBeNull()
    expect(sent).toEqual(['a', 'b'])
  })

  it('says when everything has settled', async () => {
    const { queue, gates } = setup()
    await queue.settled()
    void queue.push('a')
    let settled = false
    void queue.settled().then(() => (settled = true))
    await Promise.resolve()
    expect(settled).toBe(false)
    gates[0]!.resolve()
    await queue.settled()
    expect(queue.busy).toBe(false)
  })
})
