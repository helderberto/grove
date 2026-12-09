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
    body: 'Every session from every agent, newest first. Each row shows where it ran and how it started.',
  },
  {
    cmd: 'grove --here',
    node: Node.here,
    body: 'Just the repo you’re in: its main checkout and every worktree.',
  },
  {
    cmd: 'repo:api age:>30d rotate',
    node: Node.branch,
    body: 'Narrow by repo, agent, branch or age, then type anything you remember from the first or last prompt.',
  },
  {
    cmd: 'ctrl+g',
    node: Node.branch,
    body: 'Groups sessions under their repo, so each project reads as one block.',
  },
  {
    cmd: 'ctrl+f',
    node: Node.branch,
    body: 'Stars the sessions you keep coming back to and pins them on top.',
  },
  {
    cmd: 'grove dash',
    node: Node.branch,
    body: 'A lazygit-style view: your repos and worktrees on the left, their sessions and git status on the right.',
  },
  {
    cmd: 'enter',
    node: Node.resume,
    body: 'grove moves to the session’s folder and hands over to the agent’s own resume command. Nothing keeps running behind it.',
  },
];
