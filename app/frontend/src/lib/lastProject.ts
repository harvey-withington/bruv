// The project a vault was last showing, remembered per device, so opening
// the vault lands where it was left.
const key = (repoId: string) => `bruv-last-project:${repoId}`

export function rememberProject(repoId: string, projectId: string | null): void {
  if (projectId) localStorage.setItem(key(repoId), projectId)
  else localStorage.removeItem(key(repoId))
}

export function recallProject(repoId: string): string | null {
  return localStorage.getItem(key(repoId))
}
