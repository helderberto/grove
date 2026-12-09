import { AgentsTable } from '@/components/agents-table';
import { CopyCommand } from '@/components/copy-command';
import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { links } from '@/data/links';
import { Picker } from '@/demo/picker';
import layout from '@/styles/layout.module.css';
import styles from './landing.module.css';
import { LocalFirst } from './local-first';
import { steps } from './steps';

const brew = 'brew install helderberto/tap/grove';

export function Landing() {
  return (
    <>
      <SiteHeader />
      <main>
        <section className={`${layout.wrap} ${styles.hero}`}>
          <h1>Pick up where your coding agents left off.</h1>
          <p className={styles.lede}>
            Every session from Claude Code, Codex, Gemini, Copilot and Grok, across all your repos
            and worktrees, in one fuzzy picker. Choose one and grove resumes it in the right
            directory.
          </p>
          <div className={styles.actions}>
            <CopyCommand command={brew} />
            <a href="/docs/">Read the docs</a>
          </div>
        </section>

        <section aria-label="Try the picker" className={`${layout.wrap} ${styles.demo}`}>
          <Picker />
          <p className={styles.caption}>
            A working demo with sample sessions. Type in it, use the arrow keys, or try another
            theme.
          </p>
        </section>

        <section id="how" aria-labelledby="how-h" className={layout.band}>
          <div className={`${layout.wrap} ${styles.section} ${styles.split}`}>
            <div>
              <h2 id="how-h">Your repo is the trunk. Your worktrees are the branches.</h2>
              <p>
                <code>claude --resume</code> lists the sessions of one project, so you{' '}
                <code>cd</code> around and guess. grove reads every agent’s sessions, finds the
                worktree each one ran in, and steps you back into it.
              </p>
            </div>
            <ol className={styles.graph}>
              {steps.map((s) => (
                <li key={s.cmd} className={styles[s.node]}>
                  <p className={styles.cmd}>{s.cmd}</p>
                  <p className={styles.body}>{s.body}</p>
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section
          id="agents"
          aria-labelledby="agents-h"
          className={`${layout.band} ${layout.raised}`}
        >
          <div className={`${layout.wrap} ${styles.section}`}>
            <h2 id="agents-h">Works with the agents you already use</h2>
            <p>
              grove hands over to each agent’s own resume command, so nothing about your agent
              changes.
            </p>
            <AgentsTable />
            <p>
              Using an AI app? <code>grove mcp</code> lets Claude Code, Claude Desktop or Cursor
              search and read your sessions. Read-only, local, and grove never calls a model.{' '}
              <a href="/docs/#mcp">Set it up</a>
            </p>
          </div>
        </section>

        <LocalFirst />

        <section aria-labelledby="install-h" className={layout.band}>
          <div className={`${layout.wrap} ${styles.section} ${styles.split}`}>
            <div>
              <h2 id="install-h">Install</h2>
              <p>
                macOS and Linux, amd64 and arm64. Then run <code>grove</code> anywhere, or{' '}
                <code>grove --here</code> inside a repo.
              </p>
              <p>
                <a href="/docs/">Every command, flag and key</a> ·{' '}
                <a href={links.releases}>Releases</a>
              </p>
            </div>
            <pre className={styles.install}>
              <span className={styles.comment}># Homebrew</span>
              {'\n' + brew + '\n\n'}
              <span className={styles.comment}># Go 1.27 or newer</span>
              {'\ngo install github.com/helderberto/grove@latest\n\n'}
              <span className={styles.comment}># Prebuilt binary</span>
              {"\ngh release download -R helderberto/grove -p '*darwin_arm64.tar.gz'"}
            </pre>
          </div>
        </section>
      </main>
      <SiteFooter />
    </>
  );
}
