export const Node = { trunk: 'trunk', here: 'here', branch: 'branch', resume: 'resume' } as const;
export type Node = (typeof Node)[keyof typeof Node];

export interface Step {
  cmd: string;
  body: string;
  node: Node;
}

export const steps: readonly Step[] = [
  {
    cmd: 'grove',
    node: Node.trunk,
    body: 'Opens the picker over every session of every agent, newest first. Each row shows the repo, worktree and first prompt.',
  },
  {
    cmd: 'grove --here',
    node: Node.here,
    body: 'Only the repo you stand in: its main checkout and all its worktrees.',
  },
  {
    cmd: 'repo:api agent:codex rotate',
    node: Node.branch,
    body: 'Field terms narrow the list. Free text fuzzy-matches repo, worktree, branch, first and last prompt.',
  },
  {
    cmd: 'ctrl+f',
    node: Node.branch,
    body: 'Stars the sessions you return to and pins them on top.',
  },
  {
    cmd: 'grove dash',
    node: Node.branch,
    body: 'A lazygit-style view: trees on the left, their sessions and git status on the right. Prunes gone worktrees.',
  },
  {
    cmd: 'enter',
    node: Node.resume,
    body: 'grove changes to the session’s directory and execs the agent’s resume command. No wrapper stays behind.',
  },
];
