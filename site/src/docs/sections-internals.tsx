import { AgentsTable } from '@/components/agents-table';
import { links } from '@/data/links';
import { exitCodes, lsColumns } from '@/data/reference';
import styles from './docs.module.css';
import { KeyTable } from './key-table';

export function SectionsInternals() {
  return (
    <>
      <h2 id="agents">Agents</h2>
      <AgentsTable />
      <p>
        Adding an agent means implementing <code>Name()</code>, <code>Sessions()</code> and{' '}
        <code>ResumeCmd()</code> in <code>internal/agent/&lt;name&gt;/</code>. See{' '}
        <a href={links.addAgent}>CONTRIBUTING.md</a>.
      </p>
      <p>
        <strong>sandwright runs.</strong> grove also lists the runs sandwright left in{' '}
        <code>$XDG_STATE_HOME/sandwright/runs/*.json</code> (default{' '}
        <code>~/.local/state/sandwright</code>). Each run shows its repo, worktree, branch, agent
        and status. Blocked and failed runs need you, so they sort first. Choose one to resume its
        agent in its worktree. grove skips a run file it can’t read and warns you.
      </p>

      <h2 id="how-it-works">How it works</h2>
      <p>
        <strong>Discovery.</strong> grove reads each agent’s session files and finds the git repo
        behind each one, worktrees included. A session in any linked worktree joins its repo:{' '}
        <code>git worktree add</code>, <code>claude --worktree</code> or tools like sandwright.{' '}
        <code>--here</code> asks git for the current repo’s worktrees.
      </p>
      <p>
        <strong>Live or gone.</strong> A session is live while its directory exists, gone after.
        Gone sessions stay hidden until <code>--all</code> or <code>Ctrl-a</code>. With the folder
        deleted, git can’t be asked, so grove only recognizes worktrees under{' '}
        <code>.claude/worktrees/&lt;name&gt;</code>, <code>.sandwright/worktrees/&lt;name&gt;</code>{' '}
        and the older <code>.sandcastle/worktrees/&lt;name&gt;</code>.
      </p>
      <p>
        <strong>Resume.</strong> grove changes to the session’s directory and execs the resume
        command. No wrapper process stays behind.
      </p>

      <h2 id="scripting">Scripting with grove ls</h2>
      <p>
        <code>grove ls</code> prints one session per line, tab-separated, newest first. It honors{' '}
        <code>--all</code> and <code>--here</code>.
      </p>
      <KeyTable head={['Column', 'Field']} rows={lsColumns} />
      <pre>
        {'grove ls --here | cut -f2 | sort | uniq -c   '}
        <span className={styles.comment}># sessions per agent in this repo</span>
      </pre>

      <h2 id="exit-codes">Exit codes</h2>
      <KeyTable head={['Code', 'Meaning']} rows={exitCodes} />

      <h2 id="for-agents">For coding agents</h2>
      <p>
        <a href="/llms.txt">
          <code>/llms.txt</code>
        </a>{' '}
        indexes these docs and{' '}
        <a href="/llms-full.txt">
          <code>/llms-full.txt</code>
        </a>{' '}
        carries all of them as one plain-text file, generated from the README. For data, use{' '}
        <code>grove ls</code>.
      </p>
    </>
  );
}
