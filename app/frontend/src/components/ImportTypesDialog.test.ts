import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardTypesImportResult } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import * as download from '../lib/download'
import { toasts } from '../lib/toast.svelte'
import { openVault } from './cardFixtures'
import ImportTypesDialog from './ImportTypesDialog.svelte'

const result: CardTypesImportResult = { types_added: 2, types_overwritten: 0, types_skipped: 1, templates_added: 1, templates_overwritten: 0, templates_skipped: 0 }
const others = [{ id: 'r2', name: 'Work', path: '/work' }]
const doc = { format: 'bruv-card-types', version: 1, types: [], templates: [] }

beforeEach(() => {
  confirmState.answer(false)
  toasts.items = []
  vi.restoreAllMocks()
})

describe('ImportTypesDialog', () => {
  it("imports a picked file, keeping the vault's own types by default", async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(JSON.stringify(doc))
    const importCardTypes = vi.fn(async () => result)
    const onclose = vi.fn()
    const { vault } = await openVault({}, { importCardTypes })
    render(ImportTypesDialog, { vault, otherVaults: others, onclose })
    expect(screen.getByRole('radio', { name: /From exported JSON file/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: /Keep mine \(merge\)/ })).toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled())
    expect(importCardTypes).toHaveBeenCalledWith(doc, 'merge')
    expect(toasts.items.at(-1)?.message).toBe('2 type(s) added, 1 type(s) skipped, 1 template(s) added')
  })

  it('refuses a file that is not an export', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue('{"hello": 1}')
    const importCardTypes = vi.fn(async () => result)
    const { vault } = await openVault({}, { importCardTypes })
    render(ImportTypesDialog, { vault, otherVaults: [], onclose: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    await vi.waitFor(() => expect(toasts.items.at(-1)?.message).toBe("That file isn't a BRUV card types export."))
    expect(importCardTypes).not.toHaveBeenCalled()
  })

  it('asks before replacing everything, from another vault', async () => {
    const importCardTypesFromRepo = vi.fn(async () => result)
    const { vault } = await openVault({}, { importCardTypesFromRepo })
    render(ImportTypesDialog, { vault, otherVaults: others, onclose: vi.fn() })
    await userEvent.click(screen.getByRole('radio', { name: /From the vault Work/ }))
    await userEvent.click(screen.getByRole('radio', { name: /Replace everything/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    await vi.waitFor(() => expect(confirmState.pending?.title).toMatch(/^This will replace ALL card types/))
    expect(importCardTypesFromRepo).not.toHaveBeenCalled()
    confirmState.answer(true)
    await vi.waitFor(() => expect(importCardTypesFromRepo).toHaveBeenCalledWith('r2', 'replace'))
  })
})
