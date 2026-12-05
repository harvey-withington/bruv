<script lang="ts">
  import { CloudOff, Info, Moon, Settings, Sun, UserCircle } from 'lucide-svelte'
  import { appScreens } from '../lib/appScreens.svelte'
  import { t } from '../lib/i18n'
  import { offline, offlineView } from '../lib/offline.svelte'
  import { profile } from '../lib/profile.svelte'
  import { theme } from '../lib/theme.svelte'

  // The app's own controls along the bottom of the sidebar, as 1.0's: your
  // profile (1.0's User Profile dialog) on the left; on the right the cards kept on this device (where
  // the server can go out of reach), the theme, About and Settings.
  interface Props {
    /** On the folded sidebar: one above the other. */
    collapsed?: boolean
  }
  let { collapsed = false }: Props = $props()

  function toggleTheme(): void {
    theme.set(theme.current === 'dark' ? 'light' : 'dark')
  }
</script>

<footer class:collapsed>
  <!-- A dot while the profile has no name to sign activity with. -->
  <button class="foot" title={t(profile.unnamed ? 'profile.unnamed' : 'profile.title')} aria-label={t(profile.unnamed ? 'profile.unnamed' : 'profile.title')} onclick={() => (appScreens.profile = true)}>
    <UserCircle size={16} />
    {#if profile.unnamed}<span class="dot"></span>{/if}
  </button>
  <span class="gap"></span>
  {#if offline.scope}
    <button class="foot" title={t('offline.open_hint', { count: offline.cards.length })} aria-label={t('offline.open')} onclick={() => offlineView.show()}><CloudOff size={16} /></button>
  {/if}
  <button class="theme" title={t('theme.toggle')} aria-label={t('theme.toggle')} onclick={toggleTheme}>
    {#if theme.current === 'dark'}<Sun size={16} />{:else}<Moon size={16} />{/if}
  </button>
  <button class="foot" title={t('about.open')} aria-label={t('about.open')} onclick={() => (appScreens.about = true)}><Info size={16} /></button>
  <button class="foot" title={t('settings.title')} aria-label={t('settings.title')} onclick={() => appScreens.openSettings()}><Settings size={16} /></button>
</footer>

<style>
  footer {
    display: flex;
    flex: none;
    align-items: center;
    align-self: stretch;
    gap: 0.25rem;
    margin-top: auto;
    padding: 0.5rem;
    border-top: 1px solid var(--border-muted);
  }
  .gap {
    flex: 1;
  }
  .dot {
    position: absolute;
    top: 0.2rem;
    right: 0.2rem;
    width: 6px;
    height: 6px;
    background: var(--accent);
    border-radius: 50%;
  }
  .foot {
    position: relative;
    display: flex;
    align-items: center;
    padding: 0.35rem;
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-normal),
      background var(--duration-normal);
  }
  .foot:hover {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .theme {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-secondary);
    cursor: pointer;
    transition:
      background var(--duration-normal),
      color var(--duration-normal),
      border-color var(--duration-normal);
  }
  .theme:hover {
    background: var(--bg-subtle-hover);
    border-color: var(--border-hover);
    color: var(--text-primary);
  }
  .collapsed {
    flex-direction: column;
    gap: 0.15rem;
    padding: 0.5rem 0.25rem;
  }
  .collapsed .gap {
    display: none;
  }
  @media (pointer: coarse) {
    .foot {
      padding: 0.6rem;
    }
  }
</style>
