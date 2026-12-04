// A card as Markdown someone can read: to paste into a note, print, or
// send. One way only, and lossy on purpose: ids, keys and settings are
// dropped, attachments are named but not included. The way back into BRUV
// is the card file (cardJson.ts).
import type { Block, Card, Comment } from '../api/contract.gen'
import { asChecklist, asList, asMedia, asNumber, asStrings, asSurvey, asText, asUrlValue, DEFAULT_MAX_STARS, metaFlag, metaNumber, metaOptions, metaText, type SurveyQuestion } from '../blocks/values'
import { t } from '../i18n'

/** The day of a stored date or timestamp. */
function day(iso: string): string {
  return iso.slice(0, 10)
}

// ---- front matter ---------------------------------------------------------------

/** A YAML scalar, quoted unless it is plainly safe bare. */
function yaml(value: string): string {
  if (/^[\w./-]+$/.test(value)) return value
  return `"${value.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`
}

const yamlList = (items: readonly string[]): string => `[${items.map(yaml).join(', ')}]`

function frontMatter(card: Card): string[] {
  const lines: string[] = []
  if (card.type) lines.push(`type: ${yaml(card.type)}`)
  if (card.tags.length > 0) lines.push(`tags: ${yamlList(card.tags)}`)
  if (card.due_date) lines.push(`due: ${yaml(day(card.due_date))}`)
  if (card.created_at) lines.push(`created: ${yaml(day(card.created_at))}`)
  if (card.members?.length) lines.push(`members: ${yamlList(card.members)}`)
  return lines.length > 0 ? ['---', ...lines, '---', ''] : []
}

// ---- blocks -----------------------------------------------------------------------

const bullets = (items: readonly string[]): string => items.map((item) => `- ${item}`).join('\n')
const tick = (done: boolean, text = ''): string => `- [${done ? 'x' : ' '}]${text && ` ${text}`}`
const image = (url: string, caption = ''): string => `![${caption.trim()}](${url})`

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** The files and folders a workspace block names, a folder with its trailing slash. */
function workspacePaths(value: unknown): string[] {
  if (!Array.isArray(value)) return []
  return value.flatMap((entry) => {
    if (!isRecord(entry) || typeof entry.path !== 'string' || entry.path === '') return []
    return entry.is_dir === true ? entry.path.replace(/\/?$/, '/') : entry.path
  })
}

/** The title of each slide of a deck that has one. */
function slideTitles(value: unknown): string[] {
  if (!isRecord(value) || !Array.isArray(value.slides)) return []
  return value.slides.flatMap((slide) => {
    const title = isRecord(slide) && isRecord(slide.values) ? slide.values.title : undefined
    return typeof title === 'string' && title.trim() ? title.trim() : []
  })
}

function answered(question: SurveyQuestion): string {
  const prompt = `**${question.prompt.trim()}**`
  const answer = question.answer
  if (Array.isArray(answer)) return `${prompt}\n\n${answer.length > 0 ? bullets(answer) : `_${t('transfer.md.no_answer')}_`}`
  return `${prompt}\n\n${answer === undefined || answer === '' ? `_${t('transfer.md.no_answer')}_` : answer}`
}

/** What a block says, or '' when it says nothing. */
function body(block: Block): string {
  const value = block.value
  switch (block.type) {
    case 'checklist':
      return asChecklist(value)
        .filter((item) => item.text.trim())
        .map((item) => tick(item.done, item.text.trim()))
        .join('\n')
    case 'list':
      return bullets(asList(value).flatMap((item) => item.text.trim() || []))
    case 'media':
      return asMedia(value)
        .map((item) => image(item.url, item.caption))
        .join('\n\n')
    case 'image': {
      // One picture now; a list of them in files from older versions.
      if (Array.isArray(value)) return body({ ...block, type: 'media' })
      const { url, caption } = asUrlValue(value)
      return url ? image(url, caption) : ''
    }
    case 'url': {
      const { url, caption } = asUrlValue(value)
      return url ? `[${caption?.trim() || url}](${url})` : ''
    }
    case 'number':
    case 'progress': {
      const suffix = metaText(block.meta, 'suffix')
      return `${asNumber(value)}${suffix && ` ${suffix}`}`
    }
    case 'date':
      return day(asText(value))
    case 'rating':
      return `${asNumber(value)} / ${metaNumber(block.meta, 'max') ?? DEFAULT_MAX_STARS}`
    case 'checkbox':
      return tick(value === true)
    case 'checkbox_group': {
      const chosen = asStrings(value)
      const options = metaOptions(block.meta)
      return (options.length > 0 ? options : chosen).map((option) => tick(chosen.includes(option), option)).join('\n')
    }
    case 'alarm': {
      const at = metaText(block.meta, 'alarm_time')
      if (!at) return ''
      return `${t('transfer.md.alarm')}: ${at}${metaFlag(block.meta, 'alarm_fired') ? ` (${t('transfer.md.alarm_fired')})` : ''}`
    }
    case 'survey':
      return asSurvey(value)
        .filter((question) => question.prompt.trim())
        .map(answered)
        .join('\n\n')
    case 'workspace_files':
      return bullets(workspacePaths(value))
    case 'slide_deck':
      return bullets(slideTitles(value))
    default:
      // Text, a choice, or a type this version does not know: say it only if it is plain.
      return asText(value).trim()
  }
}

// A number at 0, a rating of none and an unticked box are answers, not
// blanks: a card that has the block says so. An alarm keeps its time in
// its settings, so its value says nothing either way.
const SAYS_SOMETHING_EMPTY = ['number', 'progress', 'rating', 'checkbox', 'alarm']

function isBlank(block: Block): boolean {
  const value = block.value
  if (SAYS_SOMETHING_EMPTY.includes(block.type)) return false
  return value === null || value === undefined || value === '' || value === 0 || value === false || (Array.isArray(value) && value.length === 0)
}

/** "release_date" as "Release Date", for a block with a key and no label. */
function titleCase(key: string): string {
  return key
    .replace(/[_-]+/g, ' ')
    .replace(/\b\w/g, (letter) => letter.toUpperCase())
    .trim()
}

function section(block: Block): string {
  if (block.type === 'divider') return '---'
  if (isBlank(block)) return ''
  const text = body(block)
  return text && `## ${block.label.trim() || titleCase(block.key ?? '') || block.type}\n\n${text}`
}

// ---- the document -----------------------------------------------------------------

/** The card, with its comments, as a Markdown document. */
export function cardToMarkdown(card: Card, comments: readonly Comment[] = []): string {
  const out: string[] = [...frontMatter(card), `# ${card.title.trim() || t('transfer.md.untitled')}`, '']

  const description = card.description?.trim()
  if (description) out.push(description, '')

  for (const block of card.blocks) {
    const text = section(block)
    if (text) out.push(text, '')
  }

  const attachments = card.file_attachments ?? []
  if (attachments.length > 0) out.push(`## ${t('transfer.md.attachments')}`, '', bullets(attachments.map((attachment) => attachment.name)), '')

  if (comments.length > 0) {
    out.push(`## ${t('transfer.md.comments')}`, '')
    for (const comment of comments) {
      out.push(`### ${comment.author || t('transfer.md.unknown_author')} — ${day(comment.updated_at || comment.created_at)}`, '', comment.text.trim(), '')
    }
  }

  return `${out.join('\n').replace(/\n{3,}/g, '\n\n').trimEnd()}\n`
}
