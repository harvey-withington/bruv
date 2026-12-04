// Publishing a workspace: the machine holding its folder makes it a git
// repository and serves it, so another device can clone a working copy.
// This is what the report of what publishing would involve means for the
// user, and the command a device clones with.
import type { WorkspacePublishReport } from '../api/contract.gen'
import { formatSize } from '../files'
import type { Params } from '../i18n'

/** How far publishing is: the values of a workspace's `git_serve`. */
export type PublishState = 'off' | 'initializing' | 'ready' | 'error'

export function publishState(gitServe: string | undefined): PublishState {
  return gitServe === 'initializing' || gitServe === 'ready' || gitServe === 'error' ? gitServe : 'off'
}

/** A string by its key, with its values. */
export interface Line {
  key: string
  params: Params
}

/** What publishing would do, or why it can't be done. */
export interface PublishPlan {
  allowed: boolean
  line: Line
}

export function publishPlan(report: WorkspacePublishReport): PublishPlan {
  const refuse = (key: string, params: Params = {}): PublishPlan => ({ allowed: false, line: { key, params } })
  const allow = (key: string, params: Params = {}): PublishPlan => ({ allowed: true, line: { key, params } })
  if (!report.git_available) return refuse('workspace.publish.no_git')
  if (report.enclosing_repo) return refuse('workspace.publish.enclosed', { path: report.enclosing_repo })
  if (!report.is_repo || !report.has_commits) {
    return allow(report.truncated ? 'workspace.publish.plan_new_many' : 'workspace.publish.plan_new', { files: report.files, size: formatSize(report.bytes) })
  }
  if (report.uncommitted_paths > 0) return allow('workspace.publish.plan_dirty', { count: report.uncommitted_paths })
  return allow('workspace.publish.plan_repo')
}

/** The token goes in a header, never in the address: git would keep an address in its config. */
export const TOKEN_PLACEHOLDER = '<token>'

export function cloneCommand(url: string): string {
  return `git -c http.extraHeader="Authorization: Bearer ${TOKEN_PLACEHOLDER}" clone ${url}`
}
