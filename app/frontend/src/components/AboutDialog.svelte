<script lang="ts">
  import { FolderOpen, Github, Globe, Heart, RefreshCw, X } from 'lucide-svelte'
  import type { BuildInfo } from '../lib/api/contract.gen'
  import { formatWhen } from '../lib/countdown'
  import { t } from '../lib/i18n'
  import { thisComputer } from '../lib/thisComputer.svelte'
  import { updates } from '../lib/updates.svelte'
  import AboutUpdate from './AboutUpdate.svelte'
  import Dialog from './Dialog.svelte'

  // 1.0's About: the logo and tagline, which BRUV this is, a column of
  // buttons (Check for updates, the website, the source, and, in the
  // desktop app, the folder BRUV keeps its own files in), what a check
  // found, and the credits. In a browser the folder's button stays,
  // disabled, with a line saying where it is done instead.
  interface Props {
    build: BuildInfo | null
    onclose: () => void
  }
  let { build, onclose }: Props = $props()

  const WEBSITE = 'https://bruv-ai.app'
  const SOURCE = 'https://github.com/harvey-withington/bruv'
  const LICENSE = 'https://opensource.org/licenses/MIT'

  const built = $derived(formatWhen(build?.build_date ?? ''))
  const status = $derived(updates.status)
</script>

<Dialog title={t('about.title')} size="small" bare {onclose}>
  <div class="about">
    <header class="dialog-header">
      <h2>{t('about.title')}</h2>
      <button class="close-btn" onclick={onclose} title={t('common.close')} aria-label={t('common.close')}><X size={18} /></button>
    </header>

    <div class="dialog-body">
      <div class="brand">
        <img src="/icon.svg" alt="BRUV" class="logo" />
        <div>
          <h1>BRUV</h1>
          <p class="tagline">{t('about.tagline')}</p>
        </div>
      </div>

      <p class="description">{t('about.description')}</p>

      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">{t('about.version')}</span>
          <span class="info-value mono">{build?.version ?? ''}</span>
        </div>
        {#if built}
          <div class="info-row">
            <span class="info-label">{t('about.build_date')}</span>
            <span class="info-value mono">{built}</span>
          </div>
        {/if}
        <div class="info-row">
          <span class="info-label">{t(build?.desktop ? 'status.desktop' : 'status.server')}</span>
        </div>
      </div>

      <div class="actions">
        <button type="button" class="action-btn" title={t('about.update.hint')} disabled={!status || status.dev || updates.checking} onclick={() => void updates.check()}>
          <RefreshCw size={16} class={updates.checking ? 'spinning' : ''} />
          <span>{t(updates.checking ? 'about.update.checking' : 'about.update.check')}</span>
        </button>
        <a class="action-btn" href={WEBSITE} target="_blank" rel="noopener noreferrer">
          <Globe size={16} />
          <span>{t('about.website')}</span>
        </a>
        <a class="action-btn" href={SOURCE} target="_blank" rel="noopener noreferrer">
          <Github size={16} />
          <span>{t('about.view_source')}</span>
        </a>
        <button type="button" class="action-btn" title={thisComputer.available ? t('about.data_folder_hint') : undefined} disabled={!thisComputer.available} onclick={() => void thisComputer.openDataFolder()}>
          <FolderOpen size={16} />
          <span>{t('about.data_folder')}</span>
        </button>
        {#if status?.dev}<p class="hint">{t('about.update.dev_build')}</p>{/if}
        {#if !thisComputer.available}<p class="hint">{t('about.data_folder_desktop_only')}</p>{/if}
      </div>

      <AboutUpdate />

      <p class="credit">
        {t('about.made_with')}
        <Heart size={12} class="heart-inline" />
        {t('about.by')}
      </p>
      <p class="license">
        <a href={LICENSE} target="_blank" rel="noopener noreferrer">{t('about.license')}</a> · {t('about.license_terms')}
      </p>
    </div>
  </div>
</Dialog>

<style>
  /* 1.0's About is its own size and frosted; the shared Dialog holds it. */
  @media (min-width: 641px) {
    :global(.overlay > .dialog:has(> .about)) {
      max-width: 440px;
      max-height: 90vh;
      overflow: hidden;
      background: color-mix(in srgb, var(--bg-surface) 85%, transparent);
      backdrop-filter: blur(20px);
      border-radius: 8px;
      box-shadow: 0 12px 40px var(--shadow-lg);
    }
  }
  .about {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .dialog-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border);
    cursor: move;
  }
  .dialog-header h2 {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text-primary);
  }
  .close-btn {
    display: flex;
    align-items: center;
    padding: 0.25rem;
    background: transparent;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .close-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .dialog-body {
    min-height: 0;
    padding: 1.25rem 1.5rem 1.5rem;
    overflow-y: auto;
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-bottom: 1rem;
  }
  .logo {
    width: 64px;
    height: 64px;
    flex-shrink: 0;
  }
  h1 {
    margin: 0;
    font-size: 1.75rem;
    font-weight: 700;
    letter-spacing: 0.02em;
    color: var(--text-primary);
  }
  .tagline {
    margin: 0.15rem 0 0;
    color: var(--text-muted);
    font-size: 0.85rem;
    font-style: italic;
  }
  .description {
    margin: 0 0 1.25rem;
    color: var(--text-secondary);
    font-size: 0.85rem;
    line-height: 1.5;
  }
  .info-grid {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    margin-bottom: 1.25rem;
    padding: 0.75rem 0.9rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .info-row {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    font-size: 0.8rem;
  }
  .info-label {
    color: var(--text-muted);
  }
  .info-value {
    color: var(--text-primary);
  }
  .mono {
    font-family: var(--font-mono);
    font-size: 0.75rem;
  }
  .actions {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    margin-bottom: 1.25rem;
  }
  .action-btn {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    padding: 0.55rem 0.85rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.82rem;
    text-align: left;
    text-decoration: none;
    cursor: pointer;
    transition: background 0.12s, border-color 0.12s;
  }
  .action-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    border-color: var(--accent);
  }
  .action-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .action-btn :global(.spinning) {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .credit {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.3rem;
    margin: 0 0 0.5rem;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .credit :global(.heart-inline) {
    color: var(--accent);
  }
  .license {
    margin: 0;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.72rem;
  }
  .license a {
    color: var(--accent);
    text-decoration: none;
  }
  .license a:hover {
    text-decoration: underline;
  }
</style>
