import { afterEach, describe, expect, it, vi } from 'vitest'
import userEvent from '@testing-library/user-event'
import { cardLink, mentionable, mentions, opensMention, projectLink, searchProjects } from './mentions.svelte'
import type { ProjectPath } from './vault.svelte'

function field(value = ''): HTMLTextAreaElement {
  const node = document.createElement('textarea')
  node.value = value
  document.body.append(node)
  mentionable(node)
  return node
}

afterEach(() => {
  mentions.field = null
  document.body.replaceChildren()
})

describe('links', () => {
  it('writes a card and a project as Markdown links', () => {
    expect(cardLink('Plan', 'c1')).toBe('[Plan](bruv:card:c1)')
    expect(projectLink('Acme / Web / Site', 'p1')).toBe('[Acme / Web / Site](bruv:project:p1)')
  })

  it('escapes square brackets in the label', () => {
    expect(cardLink('[WIP] plan', 'c1')).toBe('[\\[WIP\\] plan](bruv:card:c1)')
  })
})

describe('opensMention', () => {
  it('opens at the start and after whitespace', () => {
    expect(opensMention('@', 1)).toBe(true)
    expect(opensMention('see @', 5)).toBe(true)
    expect(opensMention('line\n@', 6)).toBe(true)
  })

  it('stays shut mid-word and away from an @', () => {
    expect(opensMention('me@', 3)).toBe(false)
    expect(opensMention('see ', 4)).toBe(false)
    expect(opensMention('', 0)).toBe(false)
  })
})

describe('mentionable', () => {
  it('opens the picker when @ is typed after a space', async () => {
    const node = field()
    await userEvent.type(node, 'see @')
    expect(mentions.holds(node)).toBe(true)
  })

  it('leaves an email address alone', async () => {
    const node = field()
    await userEvent.type(node, 'me@')
    expect(mentions.field).toBeNull()
  })

  it('does not open on a paste', async () => {
    const node = field()
    node.focus()
    await userEvent.paste('@')
    expect(mentions.field).toBeNull()
  })

  it('puts the pick where the @ was, tells the owner and returns to the field', async () => {
    const node = field()
    const oninput = vi.fn()
    node.addEventListener('input', oninput)
    await userEvent.type(node, 'see @')
    oninput.mockClear()
    document.body.focus()
    mentions.pick(cardLink('Plan', 'c1'))
    expect(node.value).toBe('see [Plan](bruv:card:c1) ')
    expect(node.selectionStart).toBe(node.value.length)
    expect(oninput).toHaveBeenCalledOnce()
    expect(mentions.field).toBeNull()
    expect(document.activeElement).toBe(node)
  })

  it('keeps the @ when the picker closes without a pick', async () => {
    const node = field()
    await userEvent.type(node, '@')
    mentions.close()
    expect(node.value).toBe('@')
    expect(document.activeElement).toBe(node)
  })

  it('can be switched off', async () => {
    const node = document.createElement('textarea')
    document.body.append(node)
    mentionable(node, false)
    await userEvent.type(node, '@')
    expect(mentions.field).toBeNull()
  })
})

describe('searchProjects', () => {
  const NOW = '2027-01-01T00:00:00Z'
  const named = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })
  const project = (name: string): ProjectPath => ({ brand: named('b1', 'Good Egg'), stream: { ...named('s1', 'Apps'), brand_id: 'b1' }, project: { ...named(name, name), stream_id: 's1', brand_id: 'b1' } })
  const paths = [project('Web'), project('BRUV'), project('Clipper')]

  it('finds projects by any part of their path, in alphabetical order, up to the limit', () => {
    expect(searchProjects(paths, 'good egg', 2).map((path) => path.project.id)).toEqual(['BRUV', 'Clipper'])
    expect(searchProjects(paths, 'WEB', 5).map((path) => path.project.id)).toEqual(['Web'])
    expect(searchProjects(paths, 'zzz', 5)).toEqual([])
  })
})
