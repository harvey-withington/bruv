import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import ServerStatus from './ServerStatus.svelte'

describe('ServerStatus', () => {
  it('shows the version and that BRUV runs on this computer', () => {
    render(ServerStatus, { build: { version: '2.0.1', desktop: true } })
    expect(screen.getByText('Version 2.0.1')).toBeInTheDocument()
    expect(screen.getByText('Running on this computer')).toBeInTheDocument()
  })

  it('says when it is a BRUV Server instead', () => {
    render(ServerStatus, { build: { version: '2.0.1', desktop: false } })
    expect(screen.getByText('Connected to a BRUV Server')).toBeInTheDocument()
  })
})
