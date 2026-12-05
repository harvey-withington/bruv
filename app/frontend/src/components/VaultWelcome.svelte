<script lang="ts">
  import { FolderPlus, Server } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import VaultPicker from './VaultPicker.svelte'

  // What a first run shows with no vault open. It never makes one: the
  // first step may as well be connecting to a BRUV Server (a home server,
  // say) as adding a vault on this computer, so both are offered.
  // Connecting is for the desktop app; a browser already uses the server
  // whose address it has open, and says so.
  let picking = $state<'vault' | 'server' | null>(null)
  const desktop = $derived(session.shell !== null)
</script>

<section class="welcome">
  <h1>{t('app.name')}</h1>
  <p>{t('app.tagline')}</p>
  <p class="hint">{t('welcome.hint')}</p>
  <div class="actions">
    <button class="btn primary" onclick={() => (picking = 'vault')}><FolderPlus size={14} />{t('welcome.add_vault')}</button>
    <button class="btn" disabled={!desktop} title={desktop ? t('welcome.connect_hint') : undefined} onclick={() => (picking = 'server')}><Server size={14} />{t('welcome.connect')}</button>
  </div>
  {#if !desktop}
    <p class="hint">{t('servers.browser_only', { url: session.serverUrl })}</p>
  {/if}
</section>

{#if picking}
  <VaultPicker start={picking} onclose={() => (picking = null)} />
{/if}

<style>
  .welcome {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: var(--space-2);
    height: 100%;
    padding: var(--space-6);
    text-align: center;
  }
  h1,
  p {
    margin: 0;
  }
  h1 {
    font-size: var(--text-lg);
  }
  p {
    max-width: 32rem;
    color: var(--text-muted);
  }
  .hint {
    font-size: var(--text-sm);
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: var(--space-2);
    margin-top: var(--space-2);
  }
</style>
