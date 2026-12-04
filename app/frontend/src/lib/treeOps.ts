// What the sidebar tree does to the vault: creating, and the three kinds
// of drop (reorder, move to another parent, copy). Kept apart from the
// component so each can be tested without rendering.
import type { BrandNode, NodeEdit, ProjectNode, StreamNode } from './api/contract.gen'
import type { DragItem } from './dnd.svelte'
import { t } from './i18n'
import { DROP_END, reorder, type DropTarget, type Identified } from './reorder'
import type { VaultStore } from './vault.svelte'

export type NodeKind = 'brand' | 'stream' | 'project'

/** "New Brand", or "New Brand 2" and so on when that is taken (whatever the case). */
export function uniqueName(base: string, taken: readonly string[]): string {
  const used = new Set(taken.map((name) => name.toLowerCase()))
  if (!used.has(base.toLowerCase())) return base
  for (let n = 2; ; n++) {
    const candidate = `${base} ${n}`
    if (!used.has(candidate.toLowerCase())) return candidate
  }
}

/** The order of ids after `id` lands before `before`, whether or not it was in the list. */
export function orderWith<T extends Identified>(items: readonly T[], id: string, before: DropTarget): string[] {
  const ids = items.map((item) => item.id).filter((existing) => existing !== id)
  const at = before === DROP_END ? -1 : ids.indexOf(before)
  if (at < 0) ids.push(id)
  else ids.splice(at, 0, id)
  return ids
}

function brands(vault: VaultStore): BrandNode[] {
  return vault.tree?.brands ?? []
}

function streamsOf(vault: VaultStore, brandId: string): StreamNode[] {
  return brands(vault).find((brand) => brand.id === brandId)?.streams ?? []
}

function projectsOf(vault: VaultStore, streamId: string): ProjectNode[] {
  for (const brand of brands(vault)) {
    const stream = brand.streams.find((candidate) => candidate.id === streamId)
    if (stream) return stream.projects
  }
  return []
}

/** Creates a brand, stream or project with a placeholder name; resolves its id. */
export async function createNode(vault: VaultStore, kind: NodeKind, parentId: string): Promise<string | undefined> {
  const created = await vault.attempt('error.create', (api) => {
    switch (kind) {
      case 'brand':
        return api.createBrand(uniqueName(t('tree.new_brand'), brands(vault).map((brand) => brand.name)))
      case 'stream':
        return api.createStream(parentId, uniqueName(t('tree.new_stream'), streamsOf(vault, parentId).map((stream) => stream.name)))
      case 'project':
        return api.createProject(parentId, uniqueName(t('tree.new_project'), projectsOf(vault, parentId).map((project) => project.name)))
    }
  })
  return created?.id
}

/** Changes a brand's, stream's or project's name, description or icon. */
export function editNode(vault: VaultStore, kind: NodeKind, id: string, edit: NodeEdit): Promise<unknown> {
  return vault.attempt(edit.name === undefined ? 'error.save' : 'error.rename', (api) => {
    switch (kind) {
      case 'brand':
        return api.updateBrand(id, edit)
      case 'stream':
        return api.updateStream(id, edit)
      case 'project':
        return api.updateProject(id, edit)
    }
  })
}

export function deleteNode(vault: VaultStore, kind: NodeKind, id: string): Promise<unknown> {
  return vault.attempt('error.delete', (api) => {
    switch (kind) {
      case 'brand':
        return api.deleteBrand(id)
      case 'stream':
        return api.deleteStream(id)
      case 'project':
        return api.deleteProject(id)
    }
  })
}

/** A brand dropped among the brands. */
export async function dropBrand(vault: VaultStore, item: DragItem, before: DropTarget, copy: boolean): Promise<void> {
  if (copy) {
    await vault.attempt('error.copy', (api) => api.copyBrand(item.id))
    return
  }
  const next = reorder(brands(vault), item.id, before)
  if (next === brands(vault)) return
  await vault.attempt('error.move', (api) => api.reorderBrands(next.map((brand) => brand.id)))
}

/** A stream dropped among a brand's streams: its own brand's, or another's. */
export async function dropStream(vault: VaultStore, toBrandId: string, item: DragItem, before: DropTarget, copy: boolean): Promise<void> {
  const siblings = streamsOf(vault, toBrandId)
  if (copy) {
    await vault.attempt('error.copy', async (api) => {
      const copied = await api.copyStream(item.id, toBrandId)
      await api.reorderStreams(toBrandId, orderWith(siblings, copied.id, before))
    })
  } else if (item.zone === toBrandId) {
    const next = reorder(siblings, item.id, before)
    if (next === siblings) return
    await vault.attempt('error.move', (api) => api.reorderStreams(toBrandId, next.map((stream) => stream.id)))
  } else {
    await vault.attempt('error.move', async (api) => {
      await api.moveStream(item.id, toBrandId)
      await api.reorderStreams(toBrandId, orderWith(siblings, item.id, before))
    })
  }
}

/** A project dropped among a stream's projects: its own stream's, or another's. */
export async function dropProject(vault: VaultStore, toStreamId: string, item: DragItem, before: DropTarget, copy: boolean): Promise<void> {
  const siblings = projectsOf(vault, toStreamId)
  if (copy) {
    await vault.attempt('error.copy', async (api) => {
      const copied = await api.copyProject(item.id, toStreamId)
      await api.reorderProjects(toStreamId, orderWith(siblings, copied.id, before))
    })
  } else if (item.zone === toStreamId) {
    const next = reorder(siblings, item.id, before)
    if (next === siblings) return
    await vault.attempt('error.move', (api) => api.reorderProjects(toStreamId, next.map((project) => project.id)))
  } else {
    await vault.attempt('error.move', async (api) => {
      await api.moveProject(item.id, toStreamId)
      await api.reorderProjects(toStreamId, orderWith(siblings, item.id, before))
    })
  }
}
