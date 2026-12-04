<script lang="ts">
  import type { BuildInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'

  interface Props {
    build: BuildInfo
  }
  let { build }: Props = $props()
</script>

<section class="status">
  <h1>{t('app.name')}</h1>
  <p class="tagline">{t('app.tagline')}</p>
  <p class="detail">{t(build.desktop ? 'status.desktop' : 'status.server')}</p>
  <p class="detail">{t('status.version', { version: build.version })}</p>
</section>

<style>
  .status {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-6);
  }
  h1 {
    margin: 0;
    font-size: var(--text-lg);
  }
  p {
    margin: 0;
  }
  .tagline,
  .detail {
    color: var(--text-muted);
  }
  .detail {
    font-size: var(--text-sm);
  }
</style>
