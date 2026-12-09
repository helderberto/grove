import { agents } from '@/data/agents';
import { learnPrompts } from '@/data/learn-prompts';
import {
  commands,
  configKeys,
  dashKeys,
  exitCodes,
  fieldTerms,
  flags,
  lsColumns,
  mcpTools,
  pickerKeys,
  settingsKeys,
  vimFilterKeys,
  vimNormalKeys,
  type Row,
} from '@/data/reference';
import { themes } from '@/data/themes';
import { nav } from '@/docs/nav';

export interface SearchEntry {
  id: string;
  page: 'landing' | 'docs';
  href: string;
  title: string;
  section: string;
  text: string;
  heading: boolean;
}

const docsSections = new Map(nav.flatMap((g) => g.items));

type LandingSection = Pick<SearchEntry, 'id' | 'title' | 'text' | 'href'>;

const landingSections: readonly LandingSection[] = [
  {
    id: 'landing:how',
    title: 'Your repo is the trunk. Your worktrees are the branches.',
    text: 'grove reads every agent’s sessions, finds the worktree each one ran in, and steps you back into it.',
    href: '/#how',
  },
  {
    id: 'landing:agents',
    title: 'Works with the agents you already use',
    text: 'grove hands over to each agent’s own resume command.',
    href: '/#agents',
  },
  {
    id: 'landing:local-first',
    title: 'Your sessions never leave your machine.',
    text: 'Local-first, read-only, no network.',
    href: '/#local-first',
  },
  {
    id: 'landing:learn',
    title: 'Let your AI app learn from your sessions.',
    text: 'grove mcp serves your sessions to an AI app.',
    href: '/#learn',
  },
  {
    id: 'landing:install',
    title: 'Install',
    text: 'Homebrew, go install or a prebuilt binary. macOS and Linux, amd64 and arm64.',
    href: '/#install',
  },
];

const landing: readonly SearchEntry[] = landingSections.map((e) => ({
  ...e,
  page: 'landing',
  section: 'Home',
  heading: true,
}));

const overview: SearchEntry = {
  id: 'docs:overview',
  page: 'docs',
  href: '/docs/#overview',
  title: 'grove documentation',
  section: 'Start',
  text: 'Every command, flag and key.',
  heading: true,
};

const headings: readonly SearchEntry[] = [
  overview,
  ...nav.flatMap((g) =>
    g.items.map(([id, title]) => ({
      id: `docs:${id}`,
      page: 'docs' as const,
      href: `/docs/#${id}`,
      title,
      section: g.title,
      text: '',
      heading: true,
    })),
  ),
];

function rows(sectionId: string, list: readonly Row[]): SearchEntry[] {
  return list.map(([key, value], i) => ({
    id: `docs:${sectionId}:${i}`,
    page: 'docs',
    href: `/docs/#${sectionId}`,
    title: key,
    section: docsSections.get(sectionId) ?? sectionId,
    text: value,
    heading: false,
  }));
}

const items: readonly SearchEntry[] = [
  ...rows('commands', commands),
  ...rows('flags', flags),
  ...rows('picker-keys', pickerKeys),
  ...rows('vim', [...vimNormalKeys, ...vimFilterKeys]),
  ...rows('filtering', fieldTerms),
  ...rows('settings', settingsKeys),
  ...rows('dashboard', dashKeys),
  ...rows('mcp', mcpTools),
  ...rows(
    'learn',
    learnPrompts.map((p): Row => [p.title, p.prompt]),
  ),
  ...rows('config', configKeys),
  ...rows(
    'themes',
    themes.map((t): Row => [t.name, `${t.variant} theme`]),
  ),
  ...rows(
    'agents',
    agents.map((a): Row => [a.name, `${a.sessions} ${a.resume}`]),
  ),
  ...rows('scripting', lsColumns),
  ...rows('exit-codes', exitCodes),
];

export const searchIndex: readonly SearchEntry[] = [...landing, ...headings, ...items];

export const suggestionIds: readonly string[] = [
  'docs:install',
  'docs:quick-start',
  'docs:commands',
  'docs:flags',
  'docs:picker-keys',
  'docs:filtering',
  'docs:config',
  'docs:themes',
];
