// Where a card is filed, in words, and finding somewhere to file it.
import type { CategoryPath } from './vault.svelte'

const SEPARATOR = ' › '

/** "Brand › Stream › Project › Category". */
export function pathLabel(path: CategoryPath): string {
  return [path.brand.name, path.stream.name, path.project.name, path.category.name].join(SEPARATOR)
}

/**
 * Categories to offer for filing a card: those whose path contains what
 * was typed, in alphabetical order, leaving out the ones in `exclude`.
 */
export function searchCategories(paths: readonly CategoryPath[], query: string, exclude: readonly string[] = [], limit = 12): CategoryPath[] {
  const wanted = query.trim().toLowerCase()
  return paths
    .filter((path) => !exclude.includes(path.category.id) && pathLabel(path).toLowerCase().includes(wanted))
    .sort((a, b) => pathLabel(a).localeCompare(pathLabel(b)))
    .slice(0, limit)
}

/** Moves a highlight through a list of `count`, wrapping at the ends. */
export function step(index: number, by: 1 | -1, count: number): number {
  return count === 0 ? -1 : (index + by + count) % count
}
