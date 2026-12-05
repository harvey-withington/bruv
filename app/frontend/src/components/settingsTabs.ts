// The tabs of the settings dialog, in the order they are shown. To add
// one, write its component and add a line here; nothing else needs to
// change.
//
// A tab's component is given the dialog's working copy as `form`. A tab
// that edits the sections the form holds names them in `needs`: it is
// shown once they have loaded, a failed one is shown as a failure in its
// place, and the dialog's Save saves them. A tab that loads and saves for
// itself is given as `panel` instead, and is handed nothing.
import type { Component } from 'svelte'
import type { SectionId, SettingsForm } from '../lib/settingsForm.svelte'
import AIModelsPanel from './ai/AIModelsPanel.svelte'
import CaptureSettingsPanel from './capture/CaptureSettingsPanel.svelte'
import DevicesPanel from './DevicesPanel.svelte'
import MCPServersPanel from './mcp/MCPServersPanel.svelte'
import ServersPanel from './ServersPanel.svelte'
import SettingsAITab from './SettingsAITab.svelte'
import SettingsGeneralTab from './SettingsGeneralTab.svelte'
import SettingsNotificationsTab from './SettingsNotificationsTab.svelte'
import SettingsProfileTab from './SettingsProfileTab.svelte'
import SlideTemplateSettingsPanel from './slides/SlideTemplateSettingsPanel.svelte'

interface TabLabel {
  id: string
  /** The key of the string on the tab. */
  labelKey: string
}
interface FormTab extends TabLabel {
  component: Component<{ form: SettingsForm }>
  needs: readonly SectionId[]
}
interface PanelTab extends TabLabel {
  panel: Component<Record<string, never>>
}
export type SettingsTab = FormTab | PanelTab

export const settingsTabs: readonly SettingsTab[] = [
  { id: 'general', labelKey: 'settings.tab.general', component: SettingsGeneralTab, needs: ['preferences', 'ui'] },
  { id: 'notifications', labelKey: 'settings.tab.notifications', component: SettingsNotificationsTab, needs: ['preferences', 'notify'] },
  { id: 'profile', labelKey: 'settings.tab.profile', component: SettingsProfileTab, needs: ['profile'] },
  // AI is two tabs because it is saved two ways: providers, models and routers at once, behaviour with the dialog.
  { id: 'ai', labelKey: 'settings.tab.ai', panel: AIModelsPanel },
  { id: 'ai-behaviour', labelKey: 'settings.tab.ai_behaviour', component: SettingsAITab, needs: ['llm'] },
  // Capture's and slide templates' preferences and the MCP servers are the open vault's, not the server's: each panel reads and saves them there.
  { id: 'capture', labelKey: 'settings.tab.capture', panel: CaptureSettingsPanel },
  { id: 'slide-templates', labelKey: 'settings.tab.slide_templates', panel: SlideTemplateSettingsPanel },
  { id: 'mcp-servers', labelKey: 'settings.tab.mcp_servers', panel: MCPServersPanel },
  { id: 'devices', labelKey: 'devices.title', panel: DevicesPanel },
  // Which BRUV the desktop app is using is this device's own business: the panel keeps it through the shell.
  { id: 'servers', labelKey: 'servers.title', panel: ServersPanel },
]
