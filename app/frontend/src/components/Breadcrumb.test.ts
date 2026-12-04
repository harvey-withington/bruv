import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import type { ProjectPath } from '../lib/vault.svelte'
import Breadcrumb from './Breadcrumb.svelte'

const NOW = '2027-01-01T00:00:00Z'
const base = { position: 0, created_at: NOW, updated_at: NOW }
const path: ProjectPath = {
  brand: { ...base, id: 'b1', name: 'Good Egg', slug: 'good-egg' },
  stream: { ...base, id: 's1', brand_id: 'b1', name: 'Apps', slug: 'apps' },
  project: { ...base, id: 'p1', brand_id: 'b1', stream_id: 's1', name: 'BRUV', slug: 'bruv' },
}

describe('Breadcrumb', () => {
  it('names the brand, stream and project, marking the project as where you are', () => {
    render(Breadcrumb, { path })
    expect(screen.getByRole('navigation', { name: 'Where you are' })).toHaveTextContent('Good Egg › Apps › BRUV')
    expect(screen.getByText('BRUV')).toHaveAttribute('aria-current', 'page')
  })

  it('says so when no project is on show', () => {
    render(Breadcrumb, { path: null })
    expect(screen.getByText('No project open')).toBeInTheDocument()
  })
})
