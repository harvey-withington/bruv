import { describe, expect, it } from 'vitest'
import type { CategoryPath } from './vault.svelte'
import { pathLabel, projectLabel, searchCategories, step } from './pins'

const NOW = '2027-01-01T00:00:00Z'
const node = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })

function path(project: string, category: string): CategoryPath {
  return {
    brand: node('b1', 'Good Egg'),
    stream: { ...node('s1', 'Apps'), brand_id: 'b1' },
    project: { ...node(project, project), stream_id: 's1', brand_id: 'b1' },
    category: { ...node(`${project}-${category}`, category), project_id: project },
  }
}

const paths = [path('Web', 'To do'), path('BRUV', 'To do'), path('BRUV', 'Done')]

describe('filing a card', () => {
  it('names a category by everything above it', () => {
    expect(pathLabel(paths[0]!)).toBe('Good Egg › Apps › Web › To do')
  })

  it('offers categories in alphabetical order', () => {
    expect(searchCategories(paths, '').map((found) => found.category.id)).toEqual(['BRUV-Done', 'BRUV-To do', 'Web-To do'])
  })

  it('narrows by any part of the path, whatever the case', () => {
    expect(searchCategories(paths, 'bruv › to').map((found) => found.category.id)).toEqual(['BRUV-To do'])
    expect(searchCategories(paths, 'zzz')).toEqual([])
  })

  it('leaves out where the card already is, and stops at the limit', () => {
    expect(searchCategories(paths, '', ['BRUV-Done'], 1).map((found) => found.category.id)).toEqual(['BRUV-To do'])
  })

  it('steps a highlight round a list', () => {
    expect([step(-1, 1, 3), step(2, 1, 3), step(0, -1, 3), step(0, 1, 0)]).toEqual([0, 0, 2, -1])
  })

  it('names a project by its path', () => {
    expect(projectLabel(path('BRUV', 'Done'))).toBe('Good Egg › Apps › BRUV')
    expect(pathLabel(path('BRUV', 'Done'))).toBe('Good Egg › Apps › BRUV › Done')
  })
})
