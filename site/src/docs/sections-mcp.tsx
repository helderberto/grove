import { LearningDiagram } from '@/components/learning-diagram';
import { McpDiagram } from '@/components/mcp-diagram';
import { learnPrompts } from '@/data/learn-prompts';
import { mcpTools } from '@/data/reference';
import styles from './docs.module.css';
import { KeyTable } from './key-table';

const entry = '{\n  "mcpServers": {\n    "grove": { "command": "grove", "args": ["mcp"] }\n  }\n}';

export function SectionsMcp() {
  return (
    <>
      <h2 id="mcp">Use grove from your AI app</h2>
      <p>
        <code>grove mcp</code> is a Model Context Protocol server. It lets an AI app search and read
        your coding-agent sessions. grove never calls a model itself: the app you connect does the
        reading and thinking. Ask it to read your recent sessions in a repo and add what it learns
        to <code>AGENTS.md</code>, or to find the files that keep coming up.
      </p>
      <McpDiagram />
      <KeyTable head={['Tool', 'What it does']} rows={mcpTools} />
      <p>
        Transcripts exist for Claude, Codex and Gemini. Other agents return their metadata and a
        note.
      </p>
      <p>
        It is read-only and local. It talks over stdio, opens no port and makes no network calls.
        Nothing leaves your machine except what the connected app reads, and that app may send it to
        its own model. Token-like strings in transcripts and prompts are replaced with{' '}
        <code>[redacted]</code> first. That is best effort, so skim sessions you would not want an
        AI app to see.
      </p>
      <p>
        Apps that need a remote MCP server, such as ChatGPT connectors, are not supported: grove
        exposes nothing on the network.
      </p>
      <p>
        Run <code>grove mcp --help</code> to see these steps in your terminal.
      </p>
      <pre>
        <span className={styles.comment}># Claude Code</span>
        {'\nclaude mcp add --scope user grove -- grove mcp\n\n'}
        <span className={styles.comment}>
          # Claude Desktop: claude_desktop_config.json. Use the full path from `which grove` if
          needed
        </span>
        {'\n' + entry + '\n\n'}
        <span className={styles.comment}># Cursor: .cursor/mcp.json, or ~/.cursor/mcp.json</span>
        {'\n' + entry}
      </pre>
      <h3 id="learn">Learn from your sessions</h3>
      <p>
        Your sessions hold what you decided, what you corrected and what broke. Once the app is
        connected, ask it to dig that out and write it down.
      </p>
      <LearningDiagram />
      <p>Paste any of these into your AI app:</p>
      <ul>
        {learnPrompts.map(({ prompt }) => (
          <li key={prompt}>
            <code>{prompt}</code>
          </li>
        ))}
      </ul>
      <p>
        The app proposes and you review the diff before anything lands. grove stores nothing new: no
        index, no notes and no account. It only reads your session files.
      </p>
    </>
  );
}
