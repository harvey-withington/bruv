// The kinds of slide and the fields each has. The backend
// (internal/slides/fields.go) and the output page (remote/present.html)
// know the same list: a field added here is added there.
//
// A content type is a named set of typed fields; how it looks is a
// template's business (templates.ts). Names are strings in the locale
// file: `slide.type.<id>` and `slide.field.<key>`.

export type SlideFieldType = 'text' | 'longtext' | 'image' | 'video'

export interface SlideField {
  key: string
  type: SlideFieldType
}

export interface SlideContentType {
  id: string
  fields: readonly SlideField[]
}

const field = (key: string, type: SlideFieldType = 'text'): SlideField => ({ key, type })

export const SLIDE_CONTENT_TYPES: readonly SlideContentType[] = [
  { id: 'title', fields: [field('title'), field('subtitle')] },
  { id: 'statement', fields: [field('statement', 'longtext')] },
  { id: 'quote', fields: [field('quote', 'longtext'), field('author')] },
  { id: 'image', fields: [field('image', 'image'), field('caption')] },
  { id: 'video', fields: [field('video', 'video'), field('caption')] },
  { id: 'lower_third', fields: [field('name'), field('subtitle')] },
  // Any platform's post: the look is a template's, and `platform` and `url` are data most templates don't show.
  { id: 'post', fields: [field('author'), field('handle'), field('avatar', 'image'), field('text', 'longtext'), field('media', 'image'), field('video', 'video'), field('date'), field('url'), field('platform')] },
]

export const DEFAULT_CONTENT_TYPE = 'title'

const BY_ID = new Map(SLIDE_CONTENT_TYPES.map((type) => [type.id, type]))

/** A content type by id; undefined for one this version doesn't know. */
export const contentType = (id: string): SlideContentType | undefined => BY_ID.get(id)

/** The type of a content type's field; text for one this version doesn't know. */
export const fieldType = (contentTypeId: string, key: string): SlideFieldType => contentType(contentTypeId)?.fields.find((each) => each.key === key)?.type ?? 'text'

export const isMediaField = (type: SlideFieldType): boolean => type === 'image' || type === 'video'
