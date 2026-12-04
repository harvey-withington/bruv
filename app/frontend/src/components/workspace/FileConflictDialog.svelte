<script lang="ts">
  import { t } from '../../lib/i18n'
  import type { ConflictChoice } from '../../lib/workspace/document.svelte'
  import Dialog from '../Dialog.svelte'

  // A file was changed on disk by another program while it has unsaved
  // edits here. Only the user can say which version wins; closing the
  // question any other way keeps both, with saving stopped.
  interface Props {
    name: string
    onanswer: (choice: ConflictChoice) => void
  }
  let { name, onanswer }: Props = $props()
</script>

<Dialog title={t('document.conflict.title', { name })} size="small" role="alertdialog" onclose={() => onanswer('keep')}>
  <p>{t('document.conflict.message')}</p>
  <ul>
    <li>{t('document.conflict.reload_hint')}</li>
    <li>{t('document.conflict.overwrite_hint')}</li>
    <li>{t('document.conflict.keep_hint')}</li>
  </ul>
  {#snippet footer()}
    <button class="btn" data-autofocus onclick={() => onanswer('keep')}>{t('document.conflict.keep')}</button>
    <button class="btn" onclick={() => onanswer('reload')}>{t('document.conflict.reload')}</button>
    <button class="btn danger" onclick={() => onanswer('overwrite')}>{t('document.conflict.overwrite')}</button>
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0 0 var(--space-2);
  }
  ul {
    margin: 0;
    padding-left: var(--space-5);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
