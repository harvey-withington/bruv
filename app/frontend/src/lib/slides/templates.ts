// How slides look. A template is data: the content types it shows, and
// for each the role every field plays, which one renderer interprets.
// The output page (remote/present.html) holds the same list.
//
// Which template a slide gets:
//   - a template named on the slide always wins;
//   - "auto" picks, from the templates for the slide's content type, the
//     first whose URL pattern matches the slide's address (what a capture
//     stamps), in the order the vault's preferences give;
//   - otherwise the content type's fallback.
// The pattern serves Auto alone: showing a Reddit post on the X template
// is a choice, not a mistake.
//
// The colours here are platform skins, part of a slide's content: a
// slide looks the same whatever the app's theme. They are the one place
// colours are written out, and reach the renderer as custom properties.
import type { TemplatePrefs } from '../api/contract.gen'

export const AUTO_TEMPLATE = 'auto'

export type SlideRole = 'heading' | 'subheading' | 'body' | 'quote' | 'attribution' | 'media' | 'caption' | 'avatar' | 'meta'
export type SlideEntrance = 'none' | 'fadeIn' | 'zoomIn' | 'slideInLeft' | 'slideInRight' | 'slideInUp'

export interface SlideFieldRole {
  field: string
  role: SlideRole
}

/** A post card's skin. */
export interface SlideCardStyles {
  background: string
  border: string
  text: string
  muted: string
  /** Colours the platform's mark. */
  accent: string
  font: string
}

export interface SlideTemplate {
  id: string
  /** By content type, the fields shown and the role each plays, in order. */
  fieldMap: Readonly<Record<string, readonly SlideFieldRole[]>>
  entrance: SlideEntrance
  durationMs: number
  /** `stack` puts the fields one under another; `post-card` lays them out as a post. */
  layout: 'stack' | 'post-card'
  /** The addresses Auto gives this template to, as a regular expression. */
  urlPattern?: string
  card?: SlideCardStyles
}

const stack = (id: string, entrance: SlideEntrance, durationMs: number, fieldMap: SlideTemplate['fieldMap']): SlideTemplate => ({ id, fieldMap, entrance, durationMs, layout: 'stack' })

// Every post template shows the same fields in the same roles; platforms differ in skin and pattern only.
// `url` is left out on purpose: it is what Auto matches on, not something to show.
const POST_FIELDS: readonly SlideFieldRole[] = [
  { field: 'avatar', role: 'avatar' },
  { field: 'author', role: 'subheading' },
  { field: 'handle', role: 'meta' },
  { field: 'text', role: 'heading' },
  { field: 'media', role: 'media' },
  { field: 'video', role: 'media' },
  { field: 'date', role: 'meta' },
]

const SYSTEM_FONT = "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif"

const post = (id: string, urlPattern?: string, card?: SlideCardStyles, fields: readonly SlideFieldRole[] = POST_FIELDS): SlideTemplate => ({ id, fieldMap: { post: fields }, entrance: 'slideInUp', durationMs: 500, layout: 'post-card', urlPattern, card })

/** In the order a picker lists them, and the order Auto tries them in when the preferences don't say. */
export const SLIDE_TEMPLATES: readonly SlideTemplate[] = [
  stack('clean', 'fadeIn', 500, {
    title: [{ field: 'title', role: 'heading' }, { field: 'subtitle', role: 'subheading' }],
    statement: [{ field: 'statement', role: 'heading' }],
    lower_third: [{ field: 'name', role: 'heading' }, { field: 'subtitle', role: 'subheading' }],
  }),
  stack('elegant-quote', 'zoomIn', 600, { quote: [{ field: 'quote', role: 'quote' }, { field: 'author', role: 'attribution' }] }),
  stack('showcase', 'zoomIn', 700, {
    image: [{ field: 'image', role: 'media' }, { field: 'caption', role: 'caption' }],
    video: [{ field: 'video', role: 'media' }, { field: 'caption', role: 'caption' }],
  }),
  // The plain post: no pattern, so Auto never picks it; it is what a post falls back to.
  post('social-post'),
  post('x-post', '^https?://(mobile\\.)?(twitter|x)\\.com/', { background: '#000000', border: '#2f3336', text: '#e7e9ea', muted: '#71767b', accent: '#e7e9ea', font: SYSTEM_FONT }),
  post('truth-post', '^https?://([a-z0-9-]+\\.)?truthsocial\\.com/', { background: '#10141f', border: '#2a3245', text: '#e8eaf0', muted: '#7a849b', accent: '#5448ee', font: "'Segoe UI', Roboto, Helvetica, Arial, sans-serif" }),
  post('reddit-post', '^https?://([a-z0-9-]+\\.)?(reddit\\.com|redd\\.it)/', { background: '#0f1113', border: '#343536', text: '#d7dadc', muted: '#818384', accent: '#ff4500', font: "'Segoe UI', Roboto, Helvetica, Arial, sans-serif" }),
  // A YouTube slide holds the thumbnail and the player: showing both is the same picture twice, so the picture is left out.
  post('yt-video', '^https?://([a-z0-9-]+\\.)?(youtube\\.com|youtu\\.be)/', { background: '#0f0f0f', border: '#303030', text: '#f1f1f1', muted: '#aaaaaa', accent: '#ff0000', font: "Roboto, 'Segoe UI', Helvetica, Arial, sans-serif" }, POST_FIELDS.filter((each) => each.field !== 'media')),
]

const FALLBACK: Readonly<Record<string, string>> = { post: 'social-post' }

export const template = (id: string): SlideTemplate | undefined => SLIDE_TEMPLATES.find((each) => each.id === id)

/** The templates that can show a content type: what a picker offers. */
export const templatesFor = (contentTypeId: string): SlideTemplate[] => SLIDE_TEMPLATES.filter((each) => contentTypeId in each.fieldMap)

/** The templates Auto chooses between. */
export const autoTemplates = (): SlideTemplate[] => SLIDE_TEMPLATES.filter((each) => each.urlPattern)

// Patterns are compiled once; one that can't be read is remembered as null, so a bad pattern never breaks a slide.
const compiled = new Map<string, RegExp | null>()

/** A URL pattern as a regular expression, or null when it isn't one. */
export function compilePattern(source: string): RegExp | null {
  let pattern = compiled.get(source)
  if (pattern === undefined) {
    try {
      pattern = new RegExp(source, 'i')
    } catch {
      pattern = null
    }
    compiled.set(source, pattern)
  }
  return pattern
}

function matches(candidate: SlideTemplate, url: string, prefs?: TemplatePrefs): boolean {
  const override = prefs?.urlOverrides?.[candidate.id]
  // The vault's own pattern when it can be read; the template's otherwise.
  const source = override && compilePattern(override) ? override : candidate.urlPattern
  return source ? (compilePattern(source)?.test(url) ?? false) : false
}

/** Template ids in the order Auto tries them: the preferences' order, then the rest as registered. */
export function autoOrder(prefs?: TemplatePrefs): string[] {
  const known = autoTemplates().map((each) => each.id)
  const listed = (prefs?.order ?? []).filter((id) => known.includes(id))
  return [...listed, ...known.filter((id) => !listed.includes(id))]
}

/** The template Auto picks for an address, or null when none claims it. */
export function autoTemplate(contentTypeId: string, url: string | undefined, prefs?: TemplatePrefs): SlideTemplate | null {
  if (!url) return null
  const candidates = templatesFor(contentTypeId).filter((each) => matches(each, url, prefs))
  const order = autoOrder(prefs)
  return candidates.sort((a, b) => order.indexOf(a.id) - order.indexOf(b.id))[0] ?? null
}

function fallback(contentTypeId: string): SlideTemplate {
  return template(FALLBACK[contentTypeId] ?? '') ?? templatesFor(contentTypeId)[0] ?? SLIDE_TEMPLATES[0]!
}

/** The template a slide is shown with: always one that shows its content type. */
export function resolveTemplate(templateId: string | undefined, contentTypeId: string, url?: string, prefs?: TemplatePrefs): SlideTemplate {
  if (templateId === AUTO_TEMPLATE) return autoTemplate(contentTypeId, url, prefs) ?? fallback(contentTypeId)
  const named = templateId ? template(templateId) : undefined
  return named && contentTypeId in named.fieldMap ? named : fallback(contentTypeId)
}
