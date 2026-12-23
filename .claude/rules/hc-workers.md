# Model and effort of hc workers

Every `claude` session started with `hc run` from this repository, under `/orchestrate` or not, takes one role
of `.claude/skills/orchestrate/routing.md` and launches with that role's flags, exactly as in
`.claude/skills/orchestrate/hc-cheatsheet.md`. The reasons are in `model-guidance.md` beside them.

| Work | Role | Flags |
|---|---|---|
| Read-only: CI triage, logs, search, history, diff checks | haiku | `--model claude-haiku-5-5 --effort high` |
| One package with a local automated test; a fix whose plan is already decided; porting tests or repros; prose docs; app sizes measured with the script | sonnet | `--model claude-sonnet-5-5 --effort medium` |
| Logic across two or more packages; exported API; backends; `loop.go`, purego; shared size paths; Windows-only failures with no local repro; independent review against a reference | opus | `--model claude-opus-5-5 --effort medium` |

- Never launch a worker without `--model` and `--effort`, and never at `high`, `xhigh` or `max` on Opus unless
  the owner asks for that worker.
- Pick the role from the task in the brief, not from the last worker's. One brief, one role: split a task that
  needs two.
- Escalate in this order:
  1. Make sure the worker can check its own work (a test, a build, a script).
  2. Raise its effort one level.
  3. Move up a model, at the lower effort.

  Write each escalation, with its reason, in the work's log (`.orch/log.md`, or the ledger of a long job).
- A resumed session (`claude --resume <id>`) gets its role's flags again: resuming without them runs on the
  defaults.
- After a spawn, check the banner (`hc read <name> --lines 0 | grep -E ' with [a-z]+ effort'`) or, once it has
  scrolled off, `pgrep -fl` for the flags. `CLAUDE_CODE_EFFORT_LEVEL` overrides `--effort`.
- Agent-tool subagents follow the same table: `model: "haiku"` for lookups, `"sonnet"` for scoped implementation,
  `"opus"` only for review and design.
