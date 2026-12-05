import { afterEach, describe, expect, it, vi } from 'vitest'
import type { UIPreferences } from '../api/contract.gen'
import { devicePreferences } from '../devicePreferences.svelte'
import { session } from '../session.svelte'
import { desktopSession } from '../thisComputer.fixtures'
import { DOCUMENT_PREFS_KEY, documentLayout, outlineShown, setDocumentLayout, setOutlineShown } from './documentPrefs'

afterEach(() => {
  session.close()
  devicePreferences.value = null
  localStorage.clear()
})

describe('documentPrefs in a browser', () => {
  it('starts at Split with the outline open', () => {
    expect(documentLayout('markdown')).toBe('split')
    expect(outlineShown()).toBe(true)
  })

  it('remembers a layout for each format, and the outline, in its own storage', async () => {
    await setDocumentLayout('fountain', 'preview')
    await setOutlineShown(false)
    expect([documentLayout('fountain'), documentLayout('markdown'), outlineShown()]).toEqual(['preview', 'split', false])
    expect(JSON.parse(localStorage.getItem(DOCUMENT_PREFS_KEY) ?? '')).toEqual({ layouts: { fountain: 'preview' }, outline: false })
  })

  it('reads anything it does not know as the default', () => {
    localStorage.setItem(DOCUMENT_PREFS_KEY, '{"layouts":{"markdown":"sideways"}')
    expect(documentLayout('markdown')).toBe('split')
    localStorage.setItem(DOCUMENT_PREFS_KEY, '{"layouts":{"markdown":"sideways"}}')
    expect(documentLayout('markdown')).toBe('split')
  })
})

describe('documentPrefs in the desktop app', () => {
  it("keeps them with the device's settings, as 1.0 did", async () => {
    const stored = { document_layouts: { markdown: 'edit' }, document_outline: false } as Partial<UIPreferences> as UIPreferences
    const updateUIPreferences = vi.fn(async () => ({ ...stored, document_layouts: { markdown: 'edit', fountain: 'preview' } }))
    await desktopSession({ getUIPreferences: async () => stored, updateUIPreferences })
    await devicePreferences.load(session.shell)
    expect([documentLayout('markdown'), outlineShown()]).toEqual(['edit', false])
    await setDocumentLayout('fountain', 'preview')
    expect(updateUIPreferences).toHaveBeenCalledExactlyOnceWith({ document_layouts: { markdown: 'edit', fountain: 'preview' }, document_outline: undefined })
    expect(documentLayout('fountain')).toBe('preview')
    expect(localStorage.getItem(DOCUMENT_PREFS_KEY)).toBeNull()
  })
})
