// The tabs of the settings dialog, in the order they are shown: 1.0's
// five first, in 1.0's order, then those 2.0 added. To add one, write its
// component and add a line here (and its fields to lib/settingsSearch);
// nothing else needs to change.
//
// A tab's component is given the dialog's working copy as `form`, and
// which of its fields the dialog's search leaves on show as `visible`. A
// tab names the sections of the form it edits in `needs`: it is shown once
// they have loaded, a failed one is shown as a failure in its place, and
// the dialog's Save saves them. A tab whose work is actions rather than
// settings (connecting to a server) is given as `panel` instead, is
// handed only `visible`, and acts at once.
import type { Component } from 'svelte'
import type { SectionId, SettingsForm } from '../lib/settingsForm.svelte'
import type { FieldVisible } from '../lib/settingsSearch'
import CaptureSettingsPanel from './capture/CaptureSettingsPanel.svelte'
import ServersPanel from './ServersPanel.svelte'
import SettingsAITab from './SettingsAITab.svelte'
import SettingsDevicesTab from './SettingsDevicesTab.svelte'
import SettingsGeneralTab from './SettingsGeneralTab.svelte'
import SettingsNotificationsTab from './SettingsNotificationsTab.svelte'
import SlideTemplateSettingsPanel from './slides/SlideTemplateSettingsPanel.svelte'

interface TabLabel {
  id: string
  /** The key of the string on the tab. */
  labelKey: string
}
interface FormTab extends TabLabel {
  component: Component<{ form: SettingsForm; visible?: FieldVisible }>
  needs: readonly SectionId[]
}
interface PanelTab extends TabLabel {
  panel: Component<{ visible?: FieldVisible }>
}
export type SettingsTab = FormTab | PanelTab

export const settingsTabs: readonly SettingsTab[] = [
  { id: 'general', labelKey: 'settings.tab.general', component: SettingsGeneralTab, needs: ['preferences', 'ui'] },
  { id: 'ai', labelKey: 'settings.tab.ai', component: SettingsAITab, needs: ['ai', 'llm'] },
  { id: 'notifications', labelKey: 'settings.tab.notifications', component: SettingsNotificationsTab, needs: ['preferences', 'notify'] },
  // Slide templates' and capture's preferences are the open vault's, not the server's.
  { id: 'slide-templates', labelKey: 'settings.tab.slide_templates', component: SlideTemplateSettingsPanel, needs: ['slideTemplates'] },
  { id: 'capture', labelKey: 'settings.tab.capture', component: CaptureSettingsPanel, needs: ['capture'] },
  // 1.0 had no devices or servers. The profile and the MCP servers are dialogs of their own, as in 1.0 (ProfileDialog, mcp/MCPServersDialog).
  // The address devices use is a server preference, and sharing this computer's BRUV the desktop app's own: both saved with Save. Pairing and unpairing act at once.
  { id: 'devices', labelKey: 'devices.title', component: SettingsDevicesTab, needs: ['preferences', 'sharing'] },
  // Which BRUV the desktop app is using is this device's own business: the panel keeps it through the shell.
  { id: 'servers', labelKey: 'servers.title', panel: ServersPanel },
]
