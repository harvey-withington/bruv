// A bruv: link's target (what follows "bruv:"): card:<id> opens the card,
// project:<id> shows the project.
import { route } from './route.svelte'

/** Follows the link; false when it names nothing BRUV knows how to open. */
export function followBruv(target: string): boolean {
  const [kind, id] = target.split(/:(.*)/)
  if (kind === 'card' && id) route.openCard(id)
  else if (kind === 'project' && id) route.showProject(id)
  else return false
  return true
}
