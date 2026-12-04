// A template's blocks are a card type's fields, and a field is known by
// its key: that is how a card keeps its values when its type's template
// changes. Blocks added by hand have no key until the template is saved.
import type { Block } from '../api/contract.gen'

/** A key made of a label: lower case, words joined by underscores. */
export function slugKey(label: string): string {
  return label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
}

/** The blocks, each with a key no other has. Keys already there are kept. */
export function withKeys(blocks: readonly Block[]): Block[] {
  const used = new Set(blocks.map((block) => block.key).filter((key): key is string => Boolean(key)))
  return blocks.map((block) => {
    if (block.key) return block
    const base = slugKey(block.label) || block.type
    let key = base
    for (let n = 2; used.has(key); n++) key = `${base}_${n}`
    used.add(key)
    return { ...block, key }
  })
}
