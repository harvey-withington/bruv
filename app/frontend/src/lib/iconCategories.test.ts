import { expect, it } from 'vitest'
import en from '../locales/en.json'
import { ICON_CATEGORIES, searchIcons } from './iconCategories'
import { ICON_MAP } from './icons'

const strings: Record<string, string> = en
const label = (id: string) => strings[`icon.category.${id}`] ?? id
const filed = ICON_CATEGORIES.flatMap((category) => category.icons)

it('files only icons that exist', () => {
  expect(filed.filter((name) => !(name in ICON_MAP))).toEqual([])
})

it('files every icon, each under one heading', () => {
  expect(Object.keys(ICON_MAP).filter((name) => !filed.includes(name))).toEqual([])
  expect(filed.filter((name, index) => filed.indexOf(name) !== index)).toEqual([])
})

it('has 25 categories, each with a heading of its own', () => {
  expect(ICON_CATEGORIES).toHaveLength(25)
  expect(ICON_CATEGORIES.filter((category) => !(`icon.category.${category.id}` in strings)).map((category) => category.id)).toEqual([])
  expect(new Set(ICON_CATEGORIES.map((category) => label(category.id))).size).toBe(25)
})

it('gives every category back for an empty search', () => {
  expect(searchIcons(ICON_CATEGORIES, '  ', label)).toEqual(ICON_CATEGORIES)
})

it('finds icons by part of their name, whatever the case, dropping empty categories', () => {
  const found = searchIcons(ICON_CATEGORIES, 'CALENDAR', label)
  expect(found).toEqual([{ id: 'time', icons: ['calendar', 'calendar-days', 'calendar-clock', 'calendar-check'] }])
})

it('keeps a whole category whose heading matches', () => {
  const found = searchIcons(ICON_CATEGORIES, 'animal', label)
  expect(found.map((category) => category.id)).toEqual(['animals'])
  expect(found[0]!.icons).toHaveLength(8)
})

it('finds nothing for a word no icon or heading holds', () => {
  expect(searchIcons(ICON_CATEGORIES, 'zzz', label)).toEqual([])
})
