// Builds what a release ships and leaves it in dist/: the programs
// (bruv.exe, the desktop app, which can do all BRUV Server does too; and
// bruv-server.exe, BRUV Server alone, with no Wails or WebView2) and their
// Windows installers (decision 0012: the desktop app's, per user; BRUV
// Server's, for every user), with SHA256SUMS.txt beside them.
// Run by `npm run release`; the release workflow publishes whatever is in
// dist/.
//
//   RELEASE_VERSION   what the build calls itself, e.g. 2.0.0-alpha.1.
//                     Without it the build is a test build, named after
//                     the last release (scripts/version.mjs).
//   --no-installer    build the programs alone (no NSIS needed).
//
// The names in dist/ do not carry the version, so a link to the latest
// release's installer stays the same from one release to the next.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { testVersion } from './version.mjs'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const app = join(root, 'app')
const bin = join(app, 'build', 'bin')
const dist = join(root, 'dist')
const stamped = 'github.com/harvey-withington/bruv/app/internal/app'
const PROGRAM = 'bruv.exe'
const SERVER = 'bruv-server.exe'
const INSTALLER = 'bruv-amd64-installer.exe'
const SERVER_INSTALLER = 'bruv-server-amd64-installer.exe'
// BRUV Server's program is built here, out of Wails' way (wails build
// -clean empties build/bin); the installer takes it from here.
const serverOut = join(app, 'build', 'server')
const WINRES = 'github.com/tc-hib/go-winres@v0.3.3'

const withInstaller = !process.argv.includes('--no-installer')

function fail(message) {
  console.error(`release: ${message}`)
  process.exit(1)
}

const git = (...args) => execFileSync('git', ['-C', root, ...args], { encoding: 'utf8' }).trim()

const version = (process.env.RELEASE_VERSION || testVersion()).replace(/^v/, '')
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
const fileVersion = numeric ?? JSON.parse(original).info.productVersion

// BRUV Server's program, first: it carries the frontend, so that is built
// before it, and the installer needs it. Its icon, version and manifest
// (the look of today's Windows controls, and sharp at any scale) are
// resources go-winres writes beside its main package for go build.
const syso = join(app, 'cmd', 'bruv-server', 'rsrc')
try {
  console.log(`release: building BRUV Server's program`)
  execFileSync('npm', ['run', 'build'], { cwd: join(app, 'frontend'), stdio: 'inherit', shell: true })
  execFileSync('go', ['run', WINRES, 'simply', '--arch', 'amd64', '--out', syso, '--manifest', 'gui',
    '--icon', join(app, 'build', 'windows', 'icon.ico'), '--product-name', 'BRUV Server', '--file-description', 'BRUV Server',
    '--original-filename', SERVER, '--product-version', fileVersion, '--file-version', fileVersion], { cwd: app, stdio: 'inherit' })
  rmSync(serverOut, { recursive: true, force: true })
  execFileSync('go', ['build', '-trimpath', '-ldflags', `${ldflags} -s -w -H windowsgui`, '-o', join(serverOut, SERVER), './cmd/bruv-server'],
    { cwd: app, stdio: 'inherit', env: { ...process.env, GOOS: 'windows', GOARCH: 'amd64' } })
} catch (error) {
  fail(`building ${SERVER} failed: ${error.message}`)
} finally {
  rmSync(`${syso}_windows_amd64.syso`, { force: true })
}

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

// Wails builds the desktop app's installer (project.nsi) and leaves its
// wails_tools.nsh, which BRUV Server's (server.nsi) includes too.
if (withInstaller && existsSync(join(bin, INSTALLER))) {
  try {
    console.log(`release: building BRUV Server's installer`)
    execFileSync('makensis', ['-V2', `-DARG_WAILS_AMD64_BINARY=${join(bin, PROGRAM)}`, 'server.nsi'],
      { cwd: join(app, 'build', 'windows', 'installer'), stdio: 'inherit' })
  } catch (error) {
    fail(`makensis failed on server.nsi: ${error.message}`)
  }
}

// Wails does not fail when NSIS is missing: it skips the installer and
// says so in passing. A release must never ship without one unnoticed.
const ships = new Map([[PROGRAM, bin], [SERVER, serverOut]])
if (withInstaller) {
  ships.set(INSTALLER, bin)
  ships.set(SERVER_INSTALLER, bin)
}
for (const [name, folder] of ships) {
  if (!existsSync(join(folder, name))) {
    fail(name === INSTALLER ? `${INSTALLER} was not built: is NSIS (makensis) installed and on the PATH?` : `${name} was not built`)
  }
}

rmSync(dist, { recursive: true, force: true })
mkdirSync(dist)
const sums = []
for (const [name, folder] of ships) {
  copyFileSync(join(folder, name), join(dist, name))
  sums.push(`${createHash('sha256').update(readFileSync(join(dist, name))).digest('hex')}  ${name}\n`)
  console.log(`release: dist/${name}`)
}

// The updater installs only an installer that matches its line here
// (internal/update), and finds a release by this file and its own
// installer being in it.
writeFileSync(join(dist, 'SHA256SUMS.txt'), sums.join(''))
console.log('release: dist/SHA256SUMS.txt')
