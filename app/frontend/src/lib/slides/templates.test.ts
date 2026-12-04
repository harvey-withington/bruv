import { describe, expect, it } from 'vitest'
import en from '../../locales/en.json'
import { SLIDE_CONTENT_TYPES, contentType, fieldType, isMediaField } from './contentTypes'
import { AUTO_TEMPLATE, SLIDE_TEMPLATES, autoOrder, autoTemplate, compilePattern, resolveTemplate, templatesFor } from './templates'

const strings: Record<string, string> = en
const X = 'https://x.com/egg/status/1'

describe('content types', () => {
  it('have a name for every kind of slide and every field', () => {
    const keys = SLIDE_CONTENT_TYPES.flatMap((type) => [`slide.type.${type.id}`, ...type.fields.map((field) => `slide.field.${field.key}`)])
    expect(keys.filter((key) => !(key in strings))).toEqual([])
  })

  it('say what a field holds, and take one they do not know for text', () => {
    expect(fieldType('post', 'avatar')).toBe('image')
    expect(fieldType('post', 'video')).toBe('video')
    expect(fieldType('post', 'from_the_future')).toBe('text')
    expect(fieldType('hologram', 'title')).toBe('text')
    expect(contentType('hologram')).toBeUndefined()
    expect([isMediaField('image'), isMediaField('video'), isMediaField('longtext')]).toEqual([true, true, false])
  })
})

describe('templates', () => {
  it('have a name each, and one for every kind of slide', () => {
    expect(SLIDE_TEMPLATES.map((each) => `slide.template.${each.id}`).filter((key) => !(key in strings))).toEqual([])
    expect(SLIDE_CONTENT_TYPES.filter((type) => templatesFor(type.id).length === 0)).toEqual([])
  })

  it('show only fields their content types have', () => {
    const strays = SLIDE_TEMPLATES.flatMap((each) => Object.entries(each.fieldMap).flatMap(([type, fields]) => fields.filter(({ field }) => !contentType(type)?.fields.some((known) => known.key === field)).map(({ field }) => `${each.id}: ${type}.${field}`)))
    expect(strays).toEqual([])
  })

  it('give a named template to a slide it can show, and the fallback to one it cannot', () => {
    expect(resolveTemplate('reddit-post', 'post', X).id).toBe('reddit-post')
    expect(resolveTemplate('elegant-quote', 'post').id).toBe('social-post')
    expect(resolveTemplate('no-such', 'quote').id).toBe('elegant-quote')
    expect(resolveTemplate(undefined, 'title').id).toBe('clean')
    expect(resolveTemplate(undefined, 'hologram').id).toBe('clean')
  })

  it('let Auto go by the address, and fall back when none claims it', () => {
    expect(resolveTemplate(AUTO_TEMPLATE, 'post', X).id).toBe('x-post')
    expect(resolveTemplate(AUTO_TEMPLATE, 'post', 'https://youtu.be/abc').id).toBe('yt-video')
    expect(resolveTemplate(AUTO_TEMPLATE, 'post', 'https://example.com/a').id).toBe('social-post')
    expect(resolveTemplate(AUTO_TEMPLATE, 'post').id).toBe('social-post')
    expect(autoTemplate('title', X)).toBeNull()
  })

  it('try templates in the order the vault prefers, the rest as registered', () => {
    expect(autoOrder()).toEqual(['x-post', 'truth-post', 'reddit-post', 'yt-video'])
    expect(autoOrder({ order: ['yt-video', 'gone', 'x-post'] })).toEqual(['yt-video', 'x-post', 'truth-post', 'reddit-post'])
    const both = { urlOverrides: { 'reddit-post': '^https://x\\.com/' } }
    expect(autoTemplate('post', X, both)?.id).toBe('x-post')
    expect(autoTemplate('post', X, { ...both, order: ['reddit-post'] })?.id).toBe('reddit-post')
  })

  it('use the vault’s pattern in place of the template’s, unless it cannot be read', () => {
    expect(autoTemplate('post', 'https://nitter.net/egg/1', { urlOverrides: { 'x-post': '^https://nitter\\.net/' } })?.id).toBe('x-post')
    expect(autoTemplate('post', X, { urlOverrides: { 'x-post': '^https://nitter\\.net/' } })).toBeNull()
    expect(autoTemplate('post', X, { urlOverrides: { 'x-post': '([' } })?.id).toBe('x-post')
    expect(compilePattern('([')).toBeNull()
  })
})
