import { devicePreferences } from '../devicePreferences.svelte'
import { session } from '../session.svelte'
import type { DocumentFormatId } from './formats'

// The editor's own settings on this device, as 1.0 kept them: Edit, Split
// or Preview remembered for each format, and whether the outline is open.
// The desktop app keeps them with this device's other settings (the
// shell's UI preferences); a browser keeps them in its own storage.

export const DOCUMENT_LAYOUTS = ['edit', 'split', 'preview'] as const
export type DocumentLayout = (typeof DOCUMENT_LAYOUTS)[number]

const DEFAULT_LAYOUT: DocumentLayout = 'split'
export const DOCUMENT_PREFS_KEY = 'bruv-document-prefs'

interface DocumentPrefs {
  layouts: Record<string, string>
  outline: boolean
}

function isLayout(value: unknown): value is DocumentLayout {
  return typeof value === 'string' && (DOCUMENT_LAYOUTS as readonly string[]).includes(value)
}

function browserPrefs(): DocumentPrefs {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(DOCUMENT_PREFS_KEY) ?? '{}')
    if (typeof stored !== 'object' || stored === null) return { layouts: {}, outline: true }
    const { layouts, outline } = stored as Partial<DocumentPrefs>
    return { layouts: typeof layouts === 'object' && layouts !== null ? layouts : {}, outline: outline !== false }
  } catch {
    return { layouts: {}, outline: true }
  }
}

function current(): DocumentPrefs {
  if (!session.shell) return browserPrefs()
  const ui = devicePreferences.value
  return { layouts: ui?.document_layouts ?? {}, outline: ui?.document_outline ?? true }
}

async function store(edit: Partial<DocumentPrefs>): Promise<void> {
  const shell = session.shell
  if (!shell) {
    localStorage.setItem(DOCUMENT_PREFS_KEY, JSON.stringify({ ...browserPrefs(), ...edit }))
    return
  }
  devicePreferences.value = await shell.updateUIPreferences({ document_layouts: edit.layouts, document_outline: edit.outline })
}

/** The layout last chosen for a format; Split until one is. */
export function documentLayout(format: DocumentFormatId): DocumentLayout {
  const stored = current().layouts[format]
  return isLayout(stored) ? stored : DEFAULT_LAYOUT
}

export function outlineShown(): boolean {
  return current().outline
}

/** Remembers the layout for a format; rejects when it couldn't, for the caller to say so. */
export function setDocumentLayout(format: DocumentFormatId, layout: DocumentLayout): Promise<void> {
  return store({ layouts: { ...current().layouts, [format]: layout } })
}

export function setOutlineShown(shown: boolean): Promise<void> {
  return store({ outline: shown })
}
