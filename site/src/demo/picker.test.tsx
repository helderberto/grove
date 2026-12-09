import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { Picker } from './picker'
import { demoSessions } from './sessions'

afterEach(cleanup)

const rows = () => screen.getAllByRole('option')
const preview = () => screen.getByRole('region', { name: 'Selected session' })

describe('Picker', () => {
  it('lists every sample session and previews the first', () => {
    render(<Picker />)
    expect(rows()).toHaveLength(demoSessions.length)
    expect(preview().textContent).toContain(demoSessions[0].last)
  })

  it('filters by field term as you type', async () => {
    render(<Picker />)
    await userEvent.type(screen.getByRole('combobox'), 'agent:codex')
    expect(rows()).toHaveLength(1)
    expect(screen.getByText(`1/${demoSessions.length}`)).toBeTruthy()
  })

  it('shows no matches', async () => {
    render(<Picker />)
    await userEvent.type(screen.getByRole('combobox'), 'zzzz')
    expect(screen.queryAllByRole('option')).toHaveLength(0)
    expect(screen.getByText('no matches')).toBeTruthy()
  })

  it('selects with a click and with arrow keys', async () => {
    render(<Picker />)
    await userEvent.click(rows()[2])
    expect(rows()[2].getAttribute('aria-selected')).toBe('true')
    await userEvent.type(screen.getByRole('combobox'), '{ArrowDown}')
    expect(rows()[3].getAttribute('aria-selected')).toBe('true')
    expect(preview().textContent).toContain(demoSessions[3].last)
    await userEvent.type(screen.getByRole('combobox'), '{ArrowUp}{ArrowUp}{ArrowUp}{ArrowUp}{ArrowUp}')
    expect(rows()[0].getAttribute('aria-selected')).toBe('true')
  })

  it('shows the resume command of the selected agent', async () => {
    render(<Picker />)
    await userEvent.type(screen.getByRole('combobox'), 'agent:codex')
    expect(preview().textContent).toContain('codex resume <id>')
  })
})
