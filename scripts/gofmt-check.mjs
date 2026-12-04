// Fails when gofmt would change a Go file under app/. Run from app/ by
// `npm run check`.
import { execFileSync } from 'node:child_process'

const unformatted = execFileSync('gofmt', ['-l', '.'], { encoding: 'utf8' }).trim()
if (unformatted) {
  console.error(`gofmt would change:\n${unformatted}\nRun: gofmt -w app`)
  process.exit(1)
}
