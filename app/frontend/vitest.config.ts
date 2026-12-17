import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [svelte({ hot: false })],
  // Use Svelte's browser build in jsdom, or mount() picks the SSR entry.
  resolve: { conditions: ['browser'] },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts'],
    setupFiles: ['src/test-setup.ts'],
    // UNCLI's client is published with extensionless imports between its
    // own files, which Vite resolves and Node's loader doesn't: it is run
    // through Vite, as the app's build does.
    server: { deps: { inline: ['@goodegg/uncli-client'] } },
  },
})
