import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { WorkspaceSaveResult } from '../api/contract.gen'
import { AUTOSAVE_MS, DocumentSession, type ConflictChoice, type DocumentSource } from './document.svelte'

/** A file on a disk another program can also write to. */
function disk(content = 'one') {
  const file = { content, hash: 'h1', saves: 0 }
  const stampOf = () => ({ hash: file.hash, size: file.content.length })
  const source: DocumentSource = {
    open: vi.fn(async () => ({ content: file.content, stamp: stampOf() })),
    stamp: vi.fn(async () => stampOf()),
    save: vi.fn(async (text: string, expected: string): Promise<WorkspaceSaveResult> => {
      if (expected && expected !== file.hash) return { diverged: true, stamp: stampOf() }
      file.content = text
      file.hash = `h${++file.saves + 1}`
      return { diverged: false, stamp: stampOf() }
    }),
  }
  /** Another program writes the file. */
  const touch = (text: string) => {
    file.content = text
    file.hash = `x${file.saves++}`
  }
  return { file, source, touch }
}

async function open(choice: ConflictChoice = 'keep', content = 'one') {
  const { file, source, touch } = disk(content)
  const resolveConflict = vi.fn(async () => choice)
  const onReloaded = vi.fn()
  const session = new DocumentSession(source, { resolveConflict, onReloaded })
  await session.load()
  return { session, file, source, touch, resolveConflict, onReloaded }
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('DocumentSession', () => {
  it('opens a file clean, and says why when it cannot be opened', async () => {
    const { session } = await open()
    expect([session.status, session.text, session.dirty]).toEqual(['ready', 'one', false])

    const failing = new DocumentSession({ ...disk().source, open: async () => Promise.reject(new Error('not a text file')) }, { resolveConflict: async () => 'keep' })
    await failing.load()
    expect([failing.status, failing.loadError]).toEqual(['error', 'not a text file'])
  })

  it('saves by itself a second after the last change, with the hash it last saw', async () => {
    const { session, file, source } = await open()
    session.edit('one two')
    session.edit('one two three')
    expect(session.dirty).toBe(true)
    await vi.advanceTimersByTimeAsync(AUTOSAVE_MS)
    expect(source.save).toHaveBeenCalledExactlyOnceWith('one two three', 'h1')
    expect([file.content, session.dirty]).toEqual(['one two three', false])
  })

  it('saves at once when asked, and has nothing to do when nothing changed', async () => {
    const { session, source } = await open()
    expect(await session.flush()).toBe(true)
    expect(source.save).not.toHaveBeenCalled()
    session.edit('two')
    expect(await session.flush()).toBe(true)
    await vi.advanceTimersByTimeAsync(AUTOSAVE_MS * 2)
    expect(source.save).toHaveBeenCalledTimes(1)
  })

  it('keeps the draft and says why when a save fails, without trying for ever', async () => {
    const { session, source } = await open()
    vi.mocked(source.save).mockRejectedValue(new Error('disk full'))
    session.edit('two')
    expect(await session.flush()).toBe(false)
    expect([session.saveError, session.dirty, session.text]).toEqual(['disk full', true, 'two'])
    await vi.advanceTimersByTimeAsync(AUTOSAVE_MS * 5)
    expect(source.save).toHaveBeenCalledTimes(1)
  })

  it('writes nothing over a file changed on disk until the user says to', async () => {
    const { session, file, touch, resolveConflict } = await open('overwrite')
    touch('theirs')
    session.edit('mine')
    expect(await session.flush()).toBe(true)
    expect(resolveConflict).toHaveBeenCalledTimes(1)
    expect([file.content, session.dirty, session.paused]).toEqual(['mine', false, false])
  })

  it('reads the file again in place of the draft when the user chooses the disk', async () => {
    const { session, file, touch } = await open('reload')
    touch('theirs')
    session.edit('mine')
    expect(await session.flush()).toBe(true)
    expect([file.content, session.text, session.dirty]).toEqual(['theirs', 'theirs', false])
  })

  it('keeps the draft and stops saving by itself when the user keeps editing', async () => {
    const { session, file, source, touch, resolveConflict } = await open('keep')
    touch('theirs')
    session.edit('mine')
    expect(await session.flush()).toBe(false)
    expect([file.content, session.text, session.paused]).toEqual(['theirs', 'mine', true])
    session.edit('mine too')
    await vi.advanceTimersByTimeAsync(AUTOSAVE_MS * 3)
    expect(source.save).toHaveBeenCalledTimes(1)
    // Saving by hand asks again.
    await session.flush()
    expect(resolveConflict).toHaveBeenCalledTimes(2)
  })

  it('reads a file changed on disk again without asking when there is nothing to lose', async () => {
    const { session, touch, resolveConflict, onReloaded } = await open()
    await session.checkExternal()
    expect(onReloaded).not.toHaveBeenCalled()
    touch('theirs')
    await session.checkExternal()
    expect(session.text).toBe('theirs')
    expect(onReloaded).toHaveBeenCalledTimes(1)
    expect(resolveConflict).not.toHaveBeenCalled()
  })

  it('asks when the file changed on disk under unsaved edits', async () => {
    const { session, touch, resolveConflict } = await open('reload')
    session.edit('mine')
    touch('theirs')
    await session.checkExternal()
    expect(resolveConflict).toHaveBeenCalledTimes(1)
    expect([session.text, session.dirty]).toEqual(['theirs', false])
  })

  it('lets a check that fails go, and shows a failed read beside the editor', async () => {
    const { session, source, touch } = await open()
    vi.mocked(source.stamp).mockRejectedValueOnce(new Error('offline'))
    await session.checkExternal()
    expect(session.syncError).toBe('')
    touch('theirs')
    vi.mocked(source.open).mockRejectedValueOnce(new Error('gone'))
    await session.checkExternal()
    expect([session.syncError, session.text]).toEqual(['gone', 'one'])
  })

  it('throws the draft away on discard, and saves nothing once disposed', async () => {
    const { session, source } = await open()
    session.edit('mine')
    session.discard()
    expect([session.text, session.dirty]).toEqual(['one', false])
    session.edit('again')
    session.dispose()
    await vi.advanceTimersByTimeAsync(AUTOSAVE_MS * 2)
    expect(source.save).not.toHaveBeenCalled()
  })
})

describe('DocumentSession.saveAs', () => {
  it('puts the draft in the copy and the original back as it was opened', async () => {
    const { session, source, file } = await open()
    const copy: DocumentSource = { open: vi.fn(), stamp: vi.fn(), save: vi.fn() }
    source.saveAs = vi.fn(async () => ({ source: copy, path: 'one (copy).md' }))
    expect(session.canSaveAs).toBe(true)
    session.edit('two')
    await session.flush()
    expect(file.content).toBe('two')
    const saved = await session.saveAs('one (copy).md')
    expect(source.saveAs).toHaveBeenCalledExactlyOnceWith('one (copy).md', 'two')
    expect(saved).toEqual({ source: copy, path: 'one (copy).md' })
    expect(file.content).toBe('one')
  })

  it('has no copies where the source makes none', async () => {
    const { session } = await open()
    expect(session.canSaveAs).toBe(false)
    await expect(session.saveAs('x.md')).rejects.toThrow()
  })
})

describe('DocumentSession.close', () => {
  it('saves a draft when the editor goes away unclosed', async () => {
    const { session, file } = await open()
    session.edit('two')
    expect(await session.close()).toBe(true)
    expect(file.content).toBe('two')
  })

  it('says a draft was left unsaved while saving by itself is stopped', async () => {
    const { session, touch } = await open('keep')
    session.edit('two')
    touch('theirs')
    await session.flush()
    expect(session.paused).toBe(true)
    expect(await session.close()).toBe(false)
  })
})
