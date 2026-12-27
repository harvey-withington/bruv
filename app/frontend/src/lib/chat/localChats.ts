// The desktop app's own CLI chats, when their cards or projects are
// deleted, here or on another device: their sessions are on this computer,
// whichever server the cards were on, so the window deletes them. The
// server deletes those of its own CLIs.
import type { ChatRef, ShellApi } from '../api/contract.gen'
import { t } from '../i18n'
import { errorMessage, showToast } from '../toast.svelte'
import { chatMeta } from './uncli'

export async function deleteLocalChats(shell: ShellApi, repoId: string, chats: readonly ChatRef[]): Promise<void> {
  const failures = (await Promise.allSettled(chats.map((chat) => shell.deleteLocalUncliChat(chatMeta(repoId, chat))))).filter((result) => result.status === 'rejected')
  if (failures[0]) showToast(t('uncli.error.delete', { error: errorMessage(failures[0].reason) }), 'error')
}
