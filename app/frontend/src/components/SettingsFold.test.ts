import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import SettingsFold from './SettingsFold.svelte'

// Folding itself is tested where it is provided, in SettingsDialog.test.
describe('SettingsFold', () => {
  it('is an open, named section with nothing to press outside the settings dialog', () => {
    render(SettingsFold, { id: 'x', title: 'Webhook', summary: 'Not set up', children: createRawSnippet(() => ({ render: () => '<p>fields</p>' })) })
    expect(screen.getByRole('region', { name: 'Webhook' })).toHaveTextContent('fields')
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.queryByText('Not set up')).toBeNull()
  })
})
