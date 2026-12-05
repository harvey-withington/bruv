<script lang="ts">
  import { appScreens } from '../lib/appScreens.svelte'
  import { hasLayer } from '../lib/layers'
  import { session } from '../lib/session.svelte'
  import AboutDialog from './AboutDialog.svelte'
  import CardTypesDialog from './CardTypesDialog.svelte'
  import KeyboardShortcuts from './KeyboardShortcuts.svelte'
  import MCPServersDialog from './mcp/MCPServersDialog.svelte'
  import ProfileDialog from './ProfileDialog.svelte'
  import SettingsDialog from './SettingsDialog.svelte'

  // The app's own screens, opened from the top bar and the sidebar alike
  // (lib/appScreens): Card types, About, Settings, and 1.0's User Profile
  // and MCP Servers dialogs; and, as in 1.0, the
  // keyboard shortcuts on ?, unless a field has the keyboard or anything
  // is open over the page.
  const usable = $derived(session.repos.filter((repo) => !repo.disabled))

  function typing(target: EventTarget | null): boolean {
    return target instanceof HTMLElement && (target.isContentEditable || target.closest('input, textarea, select') !== null)
  }

  function onkeydown(event: KeyboardEvent): void {
    if (event.key !== '?' || event.ctrlKey || event.metaKey || event.altKey) return
    if (typing(event.target) || hasLayer()) return
    event.preventDefault()
    appScreens.shortcuts = true
  }
</script>

<svelte:window {onkeydown} />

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

{#if appScreens.profile && session.server}
  <ProfileDialog server={session.server} onclose={() => (appScreens.profile = false)} />
{/if}

{#if appScreens.mcpServers}
  <MCPServersDialog onclose={() => (appScreens.mcpServers = false)} />
{/if}

{#if appScreens.shortcuts}
  <KeyboardShortcuts onclose={() => (appScreens.shortcuts = false)} />
{/if}
