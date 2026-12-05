// Builds what a release ships and leaves it in dist/: the program
// (bruv.exe: the desktop app, BRUV Server and its command line in one)
// and its Windows installer, with SHA256SUMS.txt beside them. Run by
// `npm run release`; the release workflow publishes whatever is in dist/.
//
//   RELEASE_VERSION   what the build calls itself, e.g. 2.0.0-alpha.1.
//                     Without it the build is dev-<commit>.
//   --no-installer    build the program alone (no NSIS needed).
//
// The names in dist/ do not carry the version, so a link to the latest
// release's installer stays the same from one release to the next.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const app = join(root, 'app')
const bin = join(app, 'build', 'bin')
const dist = join(root, 'dist')
const stamped = 'github.com/harvey-withington/bruv-2.0/app/internal/app'
const PROGRAM = 'bruv.exe'
const INSTALLER = 'bruv-amd64-installer.exe'

const withInstaller = !process.argv.includes('--no-installer')

function fail(message) {
  console.error(`release: ${message}`)
  process.exit(1)
}

const git = (...args) => execFileSync('git', ['-C', root, ...args], { encoding: 'utf8' }).trim()

const version = (process.env.RELEASE_VERSION || `dev-${git('rev-parse', '--short', 'HEAD')}`).replace(/^v/, '')
if (!/^[0-9A-Za-z.+-]+$/.test(version)) fail(`"${version}" is no version: letters, digits, dots, + and - only`)

// Windows wants a file version of numbers alone: 2.0.0-alpha.1 is 2.0.0.
// A dev build keeps the one in wails.json.
const numeric = /^(\d+\.\d+\.\d+)/.exec(version)?.[1]
if (process.env.RELEASE_VERSION && !numeric) fail(`"${version}" has no x.y.z at its start to give Windows`)

const ldflags = [
  `-X ${stamped}.Version=${version}`,
  `-X ${stamped}.BuildDate=${new Date().toISOString().replace(/\.\d+Z$/, 'Z')}`,
  `-X ${stamped}.CommitDate=${git('log', '-1', '--format=%cI')}`,
].join(' ')

// -skipbindings: the frontend reaches the shell through the generated
// contract, not Wails' own bindings, and generating those starts the app.
const args = ['build', '-clean', '-trimpath', '-skipbindings', '-platform', 'windows/amd64', '-ldflags', ldflags]
if (withInstaller) args.push('-nsis')

// The program's file version and the installer's entry in Add/Remove
// Programs come from wails.json, which is put back as it was afterwards.
const wailsJson = join(app, 'wails.json')
const original = readFileSync(wailsJson, 'utf8')
try {
  if (numeric) {
    const config = JSON.parse(original)
    config.info.productVersion = numeric
    writeFileSync(wailsJson, `${JSON.stringify(config, null, 2)}\n`)
  }
  console.log(`release: building BRUV ${version}${withInstaller ? ' and its installer' : ''}`)
  execFileSync('wails', args, { cwd: app, stdio: 'inherit' })
} catch (error) {
  fail(`wails build failed: ${error.message}`)
} finally {
  writeFileSync(wailsJson, original)
}

// Wails does not fail when NSIS is missing: it skips the installer and
// says so in passing. A release must never ship without one unnoticed.
const ships = withInstaller ? [PROGRAM, INSTALLER] : [PROGRAM]
for (const name of ships) {
  if (!existsSync(join(bin, name))) {
    fail(name === INSTALLER ? `${INSTALLER} was not built: is NSIS (makensis) installed and on the PATH?` : `${name} was not built`)
  }
}

rmSync(dist, { recursive: true, force: true })
mkdirSync(dist)
const sums = []
for (const name of ships) {
  copyFileSync(join(bin, name), join(dist, name))
  sums.push(`${createHash('sha256').update(readFileSync(join(dist, name))).digest('hex')}  ${name}\n`)
  console.log(`release: dist/${name}`)
}

// The updater installs only an installer that matches its line here
// (internal/update), and finds a release by this file being in it.
writeFileSync(join(dist, 'SHA256SUMS.txt'), sums.join(''))
console.log('release: dist/SHA256SUMS.txt')
