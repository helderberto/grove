import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { CopyCommand } from './copy-command'

afterEach(cleanup)

describe('CopyCommand', () => {
  it('copies the command and confirms', async () => {
    const user = userEvent.setup()
    render(<CopyCommand command="brew install helderberto/tap/grove" />)
    await user.click(screen.getByRole('button', { name: 'Copy' }))
    expect(await navigator.clipboard.readText()).toBe('brew install helderberto/tap/grove')
    expect(screen.getByRole('button', { name: 'Copied' })).toBeTruthy()
  })
})
