import {
  commands,
  dashKeys,
  fieldTerms,
  flags,
  pickerKeys,
  settingsKeys,
  vimFilterKeys,
  vimNormalKeys,
} from '@/data/reference';
import styles from './docs.module.css';
import { KeyTable } from './key-table';

export function SectionsReference() {
  return (
    <>
      <h2 id="commands">Commands</h2>
      <KeyTable head={['Command', 'What it does']} rows={commands} />

      <h2 id="flags">Flags</h2>
      <p>
        Flags go before or after a command: <code>grove --all ls</code> and{' '}
        <code>grove ls --all</code> are the same.
      </p>
      <KeyTable head={['Flag', 'Effect']} rows={flags} />
      <p>
        Environment: <code>GROVE_ICONS=1</code> turns on icons, <code>XDG_CONFIG_HOME</code> moves
        the config folder.
      </p>

      <h2 id="picker-keys">Picker keys</h2>
      <KeyTable head={['Key', 'Action']} rows={pickerKeys} />

      <h3 id="vim">Vim keymap</h3>
      <p>
        Set <code>keymap = "vim"</code> in the config, or switch it in the settings popup. grove
        starts in normal mode; the prompt line shows <code>NORMAL</code> or <code>FILTER</code>.
      </p>
      <KeyTable head={['Normal mode', 'Action']} rows={vimNormalKeys} />
      <KeyTable head={['Filter mode', 'Action']} rows={vimFilterKeys} />

      <h2 id="filtering">Filtering</h2>
      <p>
        Free text fuzzy-matches the repo, worktree, branch, title, first prompt and last prompt, and
        highlights the match. Spaces are ignored. Field terms narrow the list first, as
        case-insensitive substrings:
      </p>
      <KeyTable head={['Term', 'Keeps sessions whose']} rows={fieldTerms} />
      <pre>
        {'repo:shop checkout       '}
        <span className={styles.comment}># shop sessions that mention checkout</span>
        {'\nagent:codex branch:189   '}
        <span className={styles.comment}># codex sessions on a branch containing 189</span>
        {'\nfile:auth.go            '}
        <span className={styles.comment}># sessions that edited a path containing auth.go</span>
        {'\nrepo:api age:>30d rotate '}
        <span className={styles.comment}># api sessions idle over 30 days, matching rotate</span>
      </pre>
      <p>
        grove also looks inside the conversation. Every word you type must appear somewhere in the
        session's messages, in any order and ignoring case. Sessions that match on repo, branch or
        prompts come first, and sessions that match only in the conversation follow. The preview
        shows a short snippet around the first hit. grove reads the first 16 KB of each
        conversation, for Claude, Codex and Gemini sessions.
      </p>
      <p>
        The preview also lists the files a session edited, relative to its folder, with a{' '}
        <code>+N more</code> when the list is long. Claude and Codex sessions have it.
      </p>
      <p>
        Claude Code sessions show their title in the list: a background agent’s name, or else the
        title Claude gave the session. Without one, the list shows the first prompt. The preview of
        a background agent (<code>claude agents</code>) also shows its run state as Claude last
        recorded it, such as <code>background, done</code>. If your search matches only the first
        prompt, the row shows the prompt.
      </p>
      <p>
        An unknown field, such as <code>foo:bar</code>, is treated as plain text. So is a malformed
        age, such as <code>age:abc</code>, <code>age:7d</code> or <code>age:&lt;</code>.
      </p>

      <h2 id="favorites">Favorites</h2>
      <p>
        <code>Ctrl-f</code> stars the selected session. Favorites show a <code>★</code> in place of
        the status dot and stay at the top of the list, also while filtering. They are saved to{' '}
        <code>~/.config/grove/favorites</code>, one session ID per line.
      </p>

      <h2 id="grouping">Grouping by repo</h2>
      <p>
        <code>Ctrl-g</code> groups the list under one heading per repo, so each project reads as one
        block. Worktrees sit inside their repo, and the repo with the newest session comes first.
        The cursor skips the headings, and filtering still works.
      </p>
      <p>
        <code>Ctrl-g</code> lasts for the session. To start grouped every time, set{' '}
        <code>group_by_repo = true</code> in the config or turn it on in the settings popup.
      </p>

      <h2 id="settings">Settings popup</h2>
      <p>
        <code>,</code> opens the settings popup: theme, keymap, gone sessions and grouping by repo.
        Moving through themes previews each one live.
      </p>
      <KeyTable head={['Key', 'Action']} rows={settingsKeys} />

      <h2 id="dashboard">Dashboard</h2>
      <p>
        <code>grove dash</code> opens a lazygit-style view. Left: <code>1 Trees</code>, the repos
        and worktrees found from your sessions’ directories, and <code>2 Sessions</code>, the
        sessions of the selected tree. Right: the preview with git status. It takes{' '}
        <code>--all</code> and <code>--icons</code>.
      </p>
      <KeyTable head={['Key', 'Action']} rows={dashKeys} />

      <h2 id="inline">Inline mode</h2>
      <p>
        <code>grove --inline</code> draws the picker under your shell prompt and clears it on exit.
        Below 20 lines it shows only the list; from 20 lines up it adds the preview.{' '}
        <code>--height N</code> sets the height.
      </p>
      <pre>
        <span className={styles.comment}># Ghostty, ~/.config/ghostty/config</span>
        {'\nkeybind = ctrl+g=text:grove --inline\\r\n\n'}
        <span className={styles.comment}># zsh, ~/.zshrc</span>
        {
          "\ngrove-widget() { BUFFER='grove --inline'; zle accept-line }\nzle -N grove-widget\nbindkey '^g' grove-widget"
        }
      </pre>
    </>
  );
}
