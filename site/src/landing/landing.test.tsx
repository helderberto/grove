import { cleanup, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { agents } from '../data/agents'
import { Landing } from './landing'

afterEach(cleanup)

describe('Landing', () => {
  it('leads with the offer and the install command', () => {
    render(<Landing />)
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Pick up where your coding agents left off.')
    expect(screen.getByRole('button', { name: 'Copy' })).toBeTruthy()
  })

  it('embeds the working picker demo', () => {
    render(<Landing />)
    expect(screen.getByRole('combobox')).toBeTruthy()
  })

  it('lists every agent with its resume command', () => {
    render(<Landing />)
    const table = screen.getByRole('table')
    for (const a of agents) {
      expect(within(table).getByText(a.resume)).toBeTruthy()
    }
  })

  it('links to the docs', () => {
    render(<Landing />)
    expect(screen.getAllByRole('link', { name: /docs/i }).some((l) => l.getAttribute('href') === '/docs/')).toBe(true)
  })
})
