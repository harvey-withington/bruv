import { describe, expect, it } from 'vitest'
import type { WorkspacePublishReport } from '../api/contract.gen'
import { cloneCommand, publishPlan, publishState } from './publish'

const report = (patch: Partial<WorkspacePublishReport> = {}): WorkspacePublishReport => ({ path: 'D:/work/song', git_available: true, state: '', is_repo: false, has_commits: false, uncommitted_paths: 0, has_gitignore: false, files: 12, bytes: 2048, truncated: false, ...patch })

describe('publishing a workspace', () => {
  it('reads how far publishing is, taking anything unknown for off', () => {
    expect([undefined, '', 'initializing', 'ready', 'error', 'later'].map(publishState)).toEqual(['off', 'off', 'initializing', 'ready', 'error', 'off'])
  })

  it('refuses without git, and inside another repository', () => {
    expect(publishPlan(report({ git_available: false }))).toEqual({ allowed: false, line: { key: 'workspace.publish.no_git', params: {} } })
    expect(publishPlan(report({ enclosing_repo: 'D:/work' }))).toEqual({ allowed: false, line: { key: 'workspace.publish.enclosed', params: { path: 'D:/work' } } })
  })

  it('says what a first commit would take', () => {
    expect(publishPlan(report())).toEqual({ allowed: true, line: { key: 'workspace.publish.plan_new', params: { files: 12, size: '2.0 KB' } } })
    expect(publishPlan(report({ truncated: true })).line.key).toBe('workspace.publish.plan_new_many')
    expect(publishPlan(report({ is_repo: true })).line.key).toBe('workspace.publish.plan_new')
  })

  it('tells a clean repository from one with work not committed', () => {
    expect(publishPlan(report({ is_repo: true, has_commits: true })).line.key).toBe('workspace.publish.plan_repo')
    expect(publishPlan(report({ is_repo: true, has_commits: true, uncommitted_paths: 3 })).line).toEqual({ key: 'workspace.publish.plan_dirty', params: { count: 3 } })
  })

  it('clones with the token in a header, never in the address', () => {
    expect(cloneCommand('http://bruv.test/repos/r1/workspaces/w1/git/')).toBe('git -c http.extraHeader="Authorization: Bearer <token>" clone http://bruv.test/repos/r1/workspaces/w1/git/')
  })
})
