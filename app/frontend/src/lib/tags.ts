// How a tag looks. A card's tags are names; a project gives some of them
// a colour and an icon, and the vault remembers a colour for a name used
// anywhere. Names match whatever their case.
import type { ProjectTag } from './api/contract.gen'

export interface TagLook {
  name: string
  color?: string
  icon?: string
}

const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase()

export function tagLook(name: string, projectTags: readonly ProjectTag[], colors: Readonly<Record<string, string>>): TagLook {
  const tag = projectTags.find((candidate) => same(candidate.name, name))
  const remembered = Object.entries(colors).find(([key]) => same(key, name))?.[1]
  return { name, color: tag?.color || remembered || undefined, icon: tag?.icon || undefined }
}

export function hasTag(tags: readonly string[], name: string): boolean {
  return tags.some((tag) => same(tag, name))
}

/**
 * The tags after adding what was typed: a comma separates several, and a
 * name the card already has (in any case) is left out. Returns the same
 * list when nothing was added.
 */
export function addTags(tags: readonly string[], typed: string): readonly string[] {
  const next = [...tags]
  for (const name of typed.split(',').map((part) => part.trim())) {
    if (name && !hasTag(next, name)) next.push(name)
  }
  return next.length === tags.length ? tags : next
}

export function removeTag(tags: readonly string[], name: string): readonly string[] {
  return tags.filter((tag) => !same(tag, name))
}

/** The project's tags a card could still be given, narrowed by what is typed. */
export function suggestTags(projectTags: readonly ProjectTag[], tags: readonly string[], typed: string): ProjectTag[] {
  const query = typed.trim().toLowerCase()
  return projectTags.filter((tag) => !hasTag(tags, tag.name) && tag.name.toLowerCase().includes(query))
}
