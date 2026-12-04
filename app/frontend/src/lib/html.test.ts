import { expect, it } from 'vitest'
import { escapeHtml } from './html'

it('escapes what would end a text node or a quoted attribute', () => {
  expect(escapeHtml(`<a href="x" title='y'>&</a>`)).toBe('&lt;a href=&quot;x&quot; title=&#39;y&#39;&gt;&amp;&lt;/a&gt;')
})
