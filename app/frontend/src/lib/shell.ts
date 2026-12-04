// What a shell (the wide layout or the phone's) tells the sidebar it shows.
export interface SidebarSlot {
  /** Call after navigating: the phone's drawer closes. */
  navigated: () => void
  /** Folded down to a rail of icons. */
  collapsed: boolean
  /** Folds and unfolds the sidebar; absent where it cannot fold. */
  ontogglecollapse?: () => void
}
