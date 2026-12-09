import { colorRoles, type ColorRole, type ThemeColors } from '@/data/themes';

const names: Record<ColorRole, string> = {
  bg: '--bg-raised',
  panel: '--panel',
  border: '--border',
  selection: '--selection',
  text: '--text',
  muted: '--muted',
  accent: '--accent',
  match: '--match',
  live: '--live',
  stale: '--stale',
  gone: '--gone',
  agentClaude: '--agent-claude',
  agentCodex: '--agent-codex',
  agentCopilot: '--agent-copilot',
  agentGemini: '--agent-gemini',
  agentGrok: '--agent-grok',
};

export function themeVars(colors: ThemeColors): Record<string, string> {
  return Object.fromEntries(colorRoles.map((role) => [names[role], colors[role]]));
}
