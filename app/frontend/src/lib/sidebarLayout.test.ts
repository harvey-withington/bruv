import { beforeEach, describe, expect, it } from 'vitest'
import { clampWidth, sidebarLayout } from './sidebarLayout.svelte'

beforeEach(() => {
  localStorage.clear()
  sidebarLayout.reset()
})

describe('clampWidth', () => {
  it('keeps the width between its limits, and falls back when it is not a number', () => {
    expect(clampWidth(10)).toBe(160)
    expect(clampWidth(9999)).toBe(500)
    expect(clampWidth(300.4)).toBe(300)
    expect(clampWidth(Number.NaN)).toBe(260)
  })
})

describe('sidebarLayout', () => {
  it('starts at the default width, open', () => {
    expect(sidebarLayout.width).toBe(260)
    expect(sidebarLayout.collapsed).toBe(false)
  })

  it('remembers the width once the drag ends', () => {
    sidebarLayout.resize(420)
    expect(localStorage.getItem('bruv-sidebar-width')).toBeNull()
    sidebarLayout.keep()
    sidebarLayout.reset()
    expect(sidebarLayout.width).toBe(420)
  })

  it('remembers being collapsed', () => {
    sidebarLayout.toggle()
    sidebarLayout.reset()
    expect(sidebarLayout.collapsed).toBe(true)
  })
})
