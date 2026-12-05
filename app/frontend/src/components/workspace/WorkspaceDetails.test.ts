import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { overview, workspace } from '../../lib/workspace/fixtures'
import WorkspaceDetails from './WorkspaceDetails.svelte'

describe('WorkspaceDetails', () => {
  it("is 1.0's card: what the index found and where the folder is, then what it left out", () => {
    const index = overview({ details: { Notes: '12', Attachments: '3' }, warnings: ['Skipped node_modules (too many files).'] })
    render(WorkspaceDetails, { workspace: workspace({ adapter: 'obsidian-vault' }), index })
    expect(screen.getByText('D:/work/song')).toBeInTheDocument()
    // What the adapter found, in a steady order.
    expect(screen.getAllByRole('term').map((term) => term.textContent)).toEqual(['Attachments', 'Notes'])
    expect(screen.getByText('Folder with 3 files in 1 folder (2.0 KB).')).toBeInTheDocument()
    expect(screen.getByText(/^4 entries indexed /)).toBeInTheDocument()
    expect(screen.getByText('Skipped node_modules (too many files).')).toBeInTheDocument()
  })

  it('says so when the folder has not been indexed', () => {
    render(WorkspaceDetails, { workspace: workspace(), index: null })
    expect(screen.getByText("This folder hasn't been indexed yet.")).toBeInTheDocument()
  })
})
