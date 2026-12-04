// A workspace's files as a tree that is read one folder at a time, the
// first time that folder is opened: a folder nobody opens is never read,
// whatever is in it. Each folder is loading, listed or failed, and the
// three are told apart: a folder that couldn't be read is never shown as
// an empty one.
import type { WorkspaceEntry } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'
import { ancestors, baseName, isListable, parentPath } from './paths'

export interface TreeNode {
  /** From the workspace's folder: what the row is keyed by. */
  path: string
  name: string
  isDir: boolean
  symlink: boolean
}

export type DirState = { status: 'loading' } | { status: 'ready'; children: readonly TreeNode[]; template: boolean } | { status: 'error'; error: string }

/** Reads what one folder holds; '' is the workspace's own folder. */
export type DirLoader = (dir: string) => Promise<readonly WorkspaceEntry[]>

/** Whether a path is in the workspace, as far as the folders read so far can say. */
export type Presence = 'present' | 'missing' | 'unknown'

/** A folder holding this one is a folder template. */
const TEMPLATE_MARKER = '.ft'
const ACCORDION_KEY = 'bruv-workspace-tree-accordion'

export class WorkspaceTree {
  #dirs = $state<Record<string, DirState>>({})
  #open = $state<Record<string, boolean>>({})
  /** Opening a folder closes the ones beside it. Kept on the device. */
  accordion = $state(localStorage.getItem(ACCORDION_KEY) === 'true')
  readonly #load: DirLoader
  // Raised by clear(): an answer from before it must not fill the emptied tree.
  #generation = 0

  constructor(load: DirLoader) {
    this.#load = load
  }

  /** What is known of a folder; undefined until it has been asked for. */
  dir(path: string): DirState | undefined {
    return this.#dirs[path]
  }

  isOpen(path: string): boolean {
    return this.#open[path] === true
  }

  /** True once the folder has been read and holds a template's marker. */
  isTemplate(path: string): boolean {
    const dir = this.#dirs[path]
    return dir?.status === 'ready' && dir.template
  }

  presence(path: string): Presence {
    const parent = this.#dirs[parentPath(path)]
    if (parent?.status !== 'ready') return 'unknown'
    return parent.children.some((child) => child.path === path) ? 'present' : 'missing'
  }

  async #read(dir: string, quietly: boolean): Promise<void> {
    const generation = this.#generation
    if (!quietly) this.#dirs[dir] = { status: 'loading' }
    try {
      const entries = await this.#load(dir)
      if (generation !== this.#generation) return
      const children = entries.filter((entry) => isListable(entry.path)).map((entry) => ({ path: entry.path, name: baseName(entry.path), isDir: entry.is_dir === true, symlink: entry.symlink === true }))
      this.#dirs[dir] = { status: 'ready', children, template: children.some((child) => child.isDir && child.name === TEMPLATE_MARKER) }
    } catch (error) {
      if (generation === this.#generation) this.#dirs[dir] = { status: 'error', error: errorMessage(error) }
    }
  }

  /** Reads a folder once: one already read, being read or failed is left as it is. */
  ensure(dir: string): Promise<void> {
    return this.#dirs[dir] ? Promise.resolve() : this.#read(dir, false)
  }

  /** Reads a folder again, whatever is known of it: Try again after a failure. */
  reload(dir: string): Promise<void> {
    return this.#read(dir, false)
  }

  /** Reads again every folder read so far, leaving each on show until its answer is in. */
  async refresh(): Promise<void> {
    await Promise.all(Object.keys(this.#dirs).map((dir) => this.#read(dir, this.#dirs[dir]?.status === 'ready')))
  }

  open(dir: string): Promise<void> {
    if (this.accordion) {
      const parent = parentPath(dir)
      for (const other of Object.keys(this.#open)) if (other !== dir && parentPath(other) === parent) this.#open[other] = false
    }
    this.#open[dir] = true
    return this.ensure(dir)
  }

  toggle(dir: string): void {
    if (this.isOpen(dir)) this.#open[dir] = false
    else void this.open(dir)
  }

  /** Shows something made a moment ago: its folder is read again, every folder above it opened, and a folder itself opened. */
  async reveal(path: string, isDir: boolean): Promise<void> {
    for (const dir of ancestors(path)) this.#open[dir] = true
    if (isDir) this.#open[path] = true
    await Promise.all(['', ...ancestors(path), ...(isDir ? [path] : [])].map((dir) => this.#read(dir, this.#dirs[dir]?.status === 'ready')))
  }

  collapseAll(): void {
    this.#open = {}
  }

  /** Opens every folder already read. It reads nothing, so it is never "open everything". */
  expandLoaded(): void {
    for (const dir of Object.keys(this.#dirs)) if (dir && this.#dirs[dir]?.status === 'ready') this.#open[dir] = true
  }

  setAccordion(on: boolean): void {
    this.accordion = on
    localStorage.setItem(ACCORDION_KEY, String(on))
  }

  /** Forgets everything read and closes every folder: the tree is another workspace's now. */
  clear(): void {
    this.#generation++
    this.#dirs = {}
    this.#open = {}
  }
}
