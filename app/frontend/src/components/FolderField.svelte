<script lang="ts">
  import { FolderOpen } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { thisComputer } from '../lib/thisComputer.svelte'

  // A folder's full path: typed or pasted, or picked in the system's own
  // dialog where the folder is on this computer (the desktop app using its
  // own server). Anywhere else the Browse button stays, disabled, and
  // says why.
  interface Props {
    id: string
    value: string
    /** What is being asked for: the title of the system's dialog. */
    label: string
    placeholder?: string
    disabled?: boolean
    /** Takes the focus when its dialog opens. */
    autofocus?: boolean
    onkeydown?: (event: KeyboardEvent) => void
  }
  let { id, value = $bindable(), label, placeholder, disabled = false, autofocus = false, onkeydown }: Props = $props()

  let browsing = $state(false)

  async function browse(): Promise<void> {
    browsing = true
    const chosen = await thisComputer.chooseFolder(label)
    browsing = false
    if (chosen) value = chosen
  }
</script>

<div class="folder-field">
  <input {id} class="field" type="text" autocomplete="off" spellcheck="false" data-autofocus={autofocus ? '' : undefined} {disabled} {placeholder} bind:value {onkeydown} />
  <button type="button" class="btn" disabled={disabled || browsing || !thisComputer.local} title={thisComputer.local ? undefined : t('computer.browse_unavailable')} onclick={() => void browse()}><FolderOpen size={14} />{t('computer.browse')}</button>
</div>

<style>
  .folder-field {
    display: flex;
    flex: 1 1 220px;
    gap: var(--space-2);
    min-width: 0;
  }
  input {
    flex: 1;
    width: auto;
    min-width: 0;
    font-family: var(--font-mono);
  }
  .btn {
    flex: none;
  }
</style>
