import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import IconGrid from './IconGrid.svelte'

function setup(selected = '', color: string | null = null) {
  const onselect = vi.fn()
  const onapply = vi.fn()
  const { container } = render(IconGrid, { selected, color, onselect, onapply })
  return { onselect, onapply, container, search: screen.getByLabelText('Search icons…') }
}

const headings = () => screen.queryAllByRole('heading').map((heading) => heading.textContent)
const cells = () => screen.queryAllByRole('button').map((cell) => cell.title)

describe('IconGrid', () => {
  it('shows every icon under its category', () => {
    setup()
    expect(headings()).toHaveLength(25)
    expect(headings().slice(0, 3)).toEqual(['General', 'People', 'Communication'])
    expect(cells()).toHaveLength(231)
    expect(within(screen.getByRole('region', { name: 'Animals' })).getAllByRole('button')).toHaveLength(8)
  })

  it('narrows by an icon name, whatever the case, hiding empty categories', async () => {
    const { search } = setup()
    await userEvent.type(search, 'ROCK')
    expect(headings()).toEqual(['General'])
    expect(cells()).toEqual(['rocket'])
  })

  it('narrows by a category name', async () => {
    const { search } = setup()
    await userEvent.type(search, 'weather')
    expect(headings()).toEqual(['Nature & weather'])
    expect(cells()).toHaveLength(15)
  })

  it('says so when nothing matches', async () => {
    const { search } = setup()
    await userEvent.type(search, 'zzz')
    expect(screen.getByText('No icons found. Try another word.')).toBeInTheDocument()
    expect(cells()).toEqual([])
  })

  it('selects on a click and applies on a double click', async () => {
    const { onselect, onapply } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'rocket' }))
    expect(onselect).toHaveBeenLastCalledWith('rocket')
    expect(onapply).not.toHaveBeenCalled()
    await userEvent.dblClick(screen.getByRole('button', { name: 'star' }))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('star')
  })

  it('marks the selected icon, and previews the grid in the colour', () => {
    const { container } = setup('heart', '#dc2626')
    expect(screen.getAllByRole('button', { pressed: true }).map((cell) => cell.title)).toEqual(['heart'])
    expect(container.querySelector('.ip-icon-grid-wrap')).toHaveStyle({ color: '#dc2626' })
  })

  it('has one tab stop: the selected icon, else the first one shown', async () => {
    const { search } = setup('heart')
    const stops = () => screen.getAllByRole('button').filter((cell) => cell.tabIndex === 0)
    expect(stops().map((cell) => cell.title)).toEqual(['heart'])
    await userEvent.type(search, 'calend')
    expect(stops().map((cell) => cell.title)).toEqual(['calendar'])
  })

  it('goes down from the search into the grid, along it with the arrows, and back up', async () => {
    const { search } = setup()
    search.focus()
    await userEvent.keyboard('{ArrowDown}')
    expect(screen.getByRole('button', { name: 'folder' })).toHaveFocus()
    await userEvent.keyboard('{ArrowRight}{ArrowRight}')
    expect(screen.getByRole('button', { name: 'star' })).toHaveFocus()
    await userEvent.keyboard('{ArrowLeft}')
    expect(screen.getByRole('button', { name: 'folder-open' })).toHaveFocus()
    // jsdom lays nothing out, so this is the top row: up leaves for the search.
    await userEvent.keyboard('{ArrowUp}')
    expect(search).toHaveFocus()
  })

  it('goes to the last icon on down past the last row', async () => {
    setup()
    screen.getByRole('button', { name: 'folder' }).focus()
    await userEvent.keyboard('{ArrowDown}')
    expect(screen.getByRole('button', { name: 'percent' })).toHaveFocus()
  })
})
