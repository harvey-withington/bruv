// What a build that isn't a release calls itself: the last release's
// version with +dev.<commits since>.<commit>, e.g.
// 2.0.0-alpha.3+dev.5.f0b11f1. Build metadata counts for nothing when
// versions are compared (internal/update), so such a test build is offered
// the next release, from any device, like the release it was built after
// (decision 0007). With no release to go by, it is dev-<commit>, which is
// never updated.
// Run by itself it prints it.
import { execFileSync } from 'node:child_process'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const git = (...args) => execFileSync('git', ['-C', root, ...args], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim()

export function testVersion() {
  try {
    const [, release, commits, commit] = /^v(\d+\.\d+\.\d+.*)-(\d+)-g([0-9a-f]+)$/.exec(git('describe', '--tags', '--long', '--match', 'v*.*.*')) ?? []
    if (release) return `${release}+dev.${commits}.${commit}`
  } catch {
    // No release's tag here: a shallow copy, or a fork.
  }
  return `dev-${git('rev-parse', '--short', 'HEAD')}`
}

if (process.argv[1] === fileURLToPath(import.meta.url)) console.log(testVersion())
