export type Row = readonly [key: string, value: string];

export const commands: readonly Row[] = [
  ['grove', 'Open the session picker'],
  ['grove dash', 'Open the lazygit-style dashboard'],
  ['grove ls', 'Print sessions as tab-separated rows'],
  ['grove themes', 'Pick the default theme with a live preview; a plain list when piped'],
  ['grove themes NAME', 'Set the default theme directly'],
  ['grove settings', 'Edit settings in an inline popup; key = value lines when piped'],
  ['grove mcp', 'Serve sessions to AI apps over MCP: stdio, read-only, local'],
  ['grove config path', 'Print the settings file path'],
  ['grove config init', 'Write a default settings file; never overwrites'],
  ['grove --version', 'Print the version'],
];

export const flags: readonly Row[] = [
  [
    '--here',
    'Only sessions of the repo in the current directory, all its worktrees included. Outside git: sessions under the current directory',
  ],
  ['--all', 'Include sessions whose directory is gone. Overrides show_gone'],
  ['--theme NAME', 'Color theme for this run, or auto to follow the terminal. Overrides theme'],
  ['--icons', 'Nerd Font icons. Also GROVE_ICONS=1'],
  ['--inline', 'Draw the picker under the prompt instead of full screen'],
  ['--height N', 'Inline height in lines, minimum 7, default 15. Implies --inline'],
  ['--help', 'Print usage'],
];

export const pickerKeys: readonly Row[] = [
  ['type', 'Filter sessions'],
  ['↑ ↓, Ctrl-p Ctrl-n', 'Move selection'],
  ['Enter', 'Resume the session'],
  ['Ctrl-f', 'Favorite the session, pinned on top'],
  ['Ctrl-a', 'Toggle gone sessions'],
  ['Ctrl-g', 'Group sessions by repo'],
  ['Ctrl-d Ctrl-u', 'Scroll the preview half a page'],
  ['?', 'Toggle help, when the filter is empty'],
  [',', 'Open settings, when the filter is empty'],
  ['Esc, Ctrl-c', 'Quit'],
];

export const vimNormalKeys: readonly Row[] = [
  ['j k, ↓ ↑', 'Move selection'],
  ['gg G', 'Jump to top or bottom'],
  ['Enter', 'Resume the session'],
  ['/ i', 'Enter filter mode'],
  ['Ctrl-f', 'Favorite the session'],
  ['Ctrl-a', 'Toggle gone sessions'],
  ['Ctrl-g', 'Group sessions by repo'],
  ['Ctrl-d Ctrl-u', 'Scroll the preview'],
  ['? ,', 'Help, settings'],
  ['q, Esc, Ctrl-c', 'Quit'],
];

export const vimFilterKeys: readonly Row[] = [
  ['type', 'Filter sessions'],
  ['↑ ↓, Ctrl-p Ctrl-n', 'Move selection'],
  ['Enter', 'Resume the session'],
  ['Esc', 'Back to normal mode, keeping the query'],
  ['Ctrl-c', 'Quit'],
];

export const mcpTools: readonly Row[] = [
  [
    'search_sessions',
    'Search with the picker query syntax. Takes query, include_gone and limit (default 20, max 100)',
  ],
  [
    'read_session',
    'Read a session transcript, redacted, plus files touched. Takes id, max_chars (default 60000) and offset; a truncated page returns next_offset',
  ],
  [
    'sessions_for_file',
    'Sessions that touched a file, newest first. Absolute path, or relative with repo',
  ],
  [
    'hotspots',
    'Files ranked by distinct sessions that touched them. Takes repo, age such as 30d, and limit',
  ],
];

export const fieldTerms: readonly Row[] = [
  ['repo:<text>', 'Repo name contains the text'],
  ['agent:<text>', 'Agent is claude, codex, gemini, copilot or grok'],
  ['branch:<text>', 'Branch name contains the text'],
  ['file:<text>', 'A file the session edited has a path containing the text'],
  ['age:<N[mhdw]', 'Last active less than N minutes, hours, days or weeks ago'],
  ['age:>N[mhdw]', 'Last active more than N minutes, hours, days or weeks ago'],
];

export const settingsKeys: readonly Row[] = [
  ['Tab Shift-Tab', 'Next or previous field'],
  ['↑ ↓, j k', 'Pick a theme, or toggle the field'],
  ['Space, ← →', 'Toggle keymap, gone sessions or grouping'],
  ['Enter', 'Apply and save to the config'],
  ['Esc', 'Cancel and restore the previous theme'],
];

export const dashKeys: readonly Row[] = [
  ['1 2', 'Jump to Trees or Sessions'],
  ['Tab Shift-Tab', 'Cycle panel focus'],
  ['j k, ↓ ↑', 'Move within the panel'],
  ['Enter', 'On a tree: focus Sessions. On a session: resume it'],
  [
    'd',
    'Remove a linked worktree with git worktree remove, after a y/N confirm. The main checkout stays',
  ],
  [
    'v',
    'On a worktree with changes: show its diff (git diff HEAD) in your git pager, such as delta',
  ],
  ['/', 'Open the fuzzy picker'],
  ['q, Esc, Ctrl-c', 'Quit'],
];

export const themeRoles: readonly string[] = [
  'bg',
  'panel',
  'border',
  'selection',
  'text',
  'muted',
  'accent',
  'match',
  'live',
  'stale',
  'gone',
  'agent_claude',
  'agent_codex',
  'agent_copilot',
  'agent_gemini',
  'agent_grok',
];

export const lsColumns: readonly Row[] = [
  ['1', 'Session ID'],
  ['2', 'Agent'],
  ['3', 'Status: live or gone'],
  ['4', 'Last active, RFC 3339 in UTC'],
  ['5', 'Repo'],
  ['6', 'Worktree, empty for the main checkout'],
  ['7', 'Branch'],
  ['8', 'Working directory'],
  ['9', 'First prompt'],
  ['10', 'Title, empty when the session has none'],
  ['11', 'Run state of a background agent, such as background, done'],
];

export const exitCodes: readonly Row[] = [
  ['0', 'Success, or the picker was closed without choosing'],
  ['1', 'Sessions could not be read, resuming failed, or config init found an existing file'],
  ['2', 'Bad usage: unknown command or flag, --height below 7, invalid config or theme'],
];

export const configKeys: readonly Row[] = [
  ['theme', 'Color theme, or auto to follow the terminal. The --theme flag overrides it'],
  ['theme_dark', 'Theme auto picks for a dark terminal'],
  ['theme_light', 'Theme auto picks for a light terminal'],
  ['keymap', 'Picker key bindings: default or vim'],
  ['show_gone', 'Show sessions whose directory is gone. The --all flag overrides it'],
  ['group_by_repo', 'Group the picker by project. Toggle with ctrl+g'],
];
