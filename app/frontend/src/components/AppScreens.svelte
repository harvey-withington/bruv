<script lang="ts">
  import { appScreens } from '../lib/appScreens.svelte'
  import { session } from '../lib/session.svelte'
  import AboutDialog from './AboutDialog.svelte'
  import CardTypesDialog from './CardTypesDialog.svelte'
  import SettingsDialog from './SettingsDialog.svelte'

  // The app's own screens, opened from the top bar and the sidebar alike
  // (lib/appScreens): Card types, About and Settings.
  const usable = $derived(session.repos.filter((repo) => !repo.disabled))
</script>

{#if appScreens.cardTypes && session.vault}
  {@const open = session.vault}
  <CardTypesDialog vault={open} otherVaults={usable.filter((repo) => repo.id !== open.repoId)} onclose={() => (appScreens.cardTypes = false)} />
{/if}

{#if appScreens.about}
  <AboutDialog build={session.build} onclose={() => (appScreens.about = false)} />
{/if}

{#if appScreens.settingsTab !== null && session.server}
  <SettingsDialog server={session.server} shell={session.shell} initialTab={appScreens.settingsTab || undefined} onclose={() => (appScreens.settingsTab = null)} />
{/if}
