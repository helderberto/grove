export interface Agent {
  id: string;
  name: string;
  color: string;
  sessions: string;
  resume: string;
}

export const agents: readonly Agent[] = [
  {
    id: 'claude',
    name: 'Claude Code',
    color: 'var(--agent-claude)',
    sessions: '~/.claude/projects/*/*.jsonl',
    resume: 'claude --resume <id>',
  },
  {
    id: 'codex',
    name: 'Codex CLI',
    color: 'var(--agent-codex)',
    sessions: '$CODEX_HOME/sessions, default ~/.codex',
    resume: 'codex resume <id>',
  },
  {
    id: 'gemini',
    name: 'Gemini CLI',
    color: 'var(--agent-gemini)',
    sessions: '$GEMINI_CLI_HOME/.gemini, default ~/.gemini',
    resume: 'gemini --resume <id>',
  },
  {
    id: 'copilot',
    name: 'Copilot CLI',
    color: 'var(--agent-copilot)',
    sessions: '$COPILOT_HOME, default ~/.copilot',
    resume: 'copilot --resume=<id>',
  },
  {
    id: 'grok',
    name: 'Grok',
    color: 'var(--agent-grok)',
    sessions: '$GROK_HOME, default ~/.grok',
    resume: 'grok --resume <id>',
  },
];

export function agentById(id: string): Agent | undefined {
  return agents.find((a) => a.id === id);
}
