import { run, claudeCode } from "@ai-hero/sandcastle";
import { bwrap } from "@ai-hero/sandcastle/sandboxes/bwrap";
import { seatbelt } from "@ai-hero/sandcastle/sandboxes/seatbelt";

// Simple loop over open `agent-ready` issues, one issue per iteration.
// Run with: npm --prefix .sandcastle run sandcastle

await run({
  name: "worker",
  sandbox: process.platform === "darwin" ? seatbelt() : bwrap(),
  agent: claudeCode("opus"),
  promptFile: "./.sandcastle/prompt.md",
  maxIterations: 3,
  branchStrategy: { type: "merge-to-head" },
  hooks: {
    sandbox: {
      // The sandbox has a private $HOME, so the Go module cache starts empty.
      onSandboxReady: [{ command: "go mod download" }],
    },
  },
});
