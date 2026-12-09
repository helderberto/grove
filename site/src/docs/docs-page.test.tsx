import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { DocsPage } from './docs-page'

afterEach(cleanup)

const cliSurface = [
  'grove dash', 'grove ls', 'grove themes', 'grove config path', 'grove config init', 'grove --version',
  '--here', '--all', '--theme NAME', '--icons', '--inline', '--height N',
  'Ctrl-f', 'Ctrl-a', 'repo:<text>', 'agent:<text>', 'branch:<text>', 'GROVE_ICONS=1', 'XDG_CONFIG_HOME',
]

describe('DocsPage', () => {
  it('documents the whole CLI surface', () => {
    const { container } = render(<DocsPage />)
    for (const item of cliSurface) {
      expect(container.textContent, item).toContain(item)
    }
  })

  it('points every nav link at a section on the page', () => {
    const { container } = render(<DocsPage />)
    const nav = screen.getByRole('navigation', { name: 'Documentation' })
    const targets = [...nav.querySelectorAll('a')].map((a) => a.getAttribute('href')?.slice(1) ?? '')
    expect(targets.length).toBeGreaterThan(10)
    for (const id of targets) {
      expect(container.querySelector(`#${id}`), id).not.toBeNull()
    }
  })

  it('marks the section in the URL hash as current', () => {
    window.location.hash = '#flags'
    render(<DocsPage />)
    expect(screen.getByRole('link', { name: 'Flags' }).getAttribute('aria-current')).toBe('location')
  })
})
