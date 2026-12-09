export interface LearnPrompt {
  title: string;
  prompt: string;
}

export const learnPrompts: readonly LearnPrompt[] = [
  {
    title: 'Propose AGENTS.md rules',
    prompt:
      'Use grove to read my last 20 sessions in this repo and propose AGENTS.md rules for things I corrected more than once.',
  },
  {
    title: 'See hotspots',
    prompt:
      'Which files did my sessions touch most this month? Suggest what to refactor or document.',
  },
  {
    title: 'Find a past session',
    prompt: 'Find the session where we fixed the Vercel deploy and summarize the fix as a gotcha.',
  },
  {
    title: 'Write an ADR',
    prompt: 'Search my sessions for decisions about releases and write them up as an ADR.',
  },
  {
    title: 'Learn how you test',
    prompt: 'What do my sessions across all repos say about how I like tests written?',
  },
];
