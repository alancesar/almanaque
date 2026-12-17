# Agent Harness Registry & Maintenance

Why each automated guardrail in this repository exists, and how to prevent
harness rot when models change.

---

## Guardrail Registry

Every important rule is written twice: once as short guidance (in `AGENTS.md` or
a linked doc) and once as a deterministic check or permission wall that cannot
be skimmed past.

| Guardrail | Layer | Where | Failure class prevented |
|---|---|---|---|
| `golangci-lint` (33 linters + formatters) | Harness / Loop | `backend/.golangci.yml`, `.github/workflows/ci.yml` | Style drift, unchecked errors, leaked bodies, missing contexts, non-idiomatic Go |
| `depguard` rules (4 import boundaries) | Harness / Loop | `backend/.golangci.yml` | `pkg/football`, `pkg/event`, `pkg/usecase`, or `internal/handler` accidentally importing lower infrastructure layers or `database/sql` |
| `cmd/layout` AST analyzer | Harness / Loop | `backend/internal/layout/`, `.github/workflows/ci.yml` | Entity structs declared outside `internal/database/entity`, wrong declaration/function order, stuttering constructor names |
| `make check` / `make check-all` | Loop | `Makefile` | Partial self-reported verification ("tests should pass") skipping `lint`, Vitest, or production builds |
| `.claude/settings.json` `permissions.deny` | Harness (Wall) | `.claude/settings.json` | Reading/overwriting `.env` secrets, hand-editing the 775 KB upstream `swagger_v1.json`, or force-pushing |
| `.claude/settings.json` `permissions.ask` | Harness / Graph (No-undo gate) | `.claude/settings.json` | Unapproved edits to `backend/migrations/*` or `backend/patches/*`, wiping Postgres volumes (`make reset` / `docker compose down -v`), `git reset --hard`, or ad-hoc `psql` |
| `design-gate.sh` (`PreToolUse`) | Harness / Graph | `.claude/hooks/design-gate.sh` | Visual edits to `frontend/` or `admin/` landing before the screen exists in Paper (`FIFA Dataset — Frontend`) |
| `designer` subagent (`model: sonnet`, no `Edit`/`Write`) | Graph (L2 Judge) | `.claude/agents/designer.md` | Self-grading UI parity; structurally unable to edit app code |
| `editor` subagent (opt-in `@editor`) | Graph (L2 Judge) | `.claude/agents/editor.md` | Stale or inaccurate Go doc comments and Markdown docs drifting from implementation |
| Curated Go skills (27 skills) | Harness | `.agents/skills/`, `.claude/skills/`, `skills-lock.json` | Context bloat and wrong-library suggestions from unused frameworks (`grpc`, `graphql`, `cobra`, `viper`, `wire`, `dig`, `fx`, `testify`, unused `samber/*`) |
| Local `PROGRESS.md` (gitignored) | Harness (Memory) | `.gitignore`, `AGENTS.md` | Losing decisions and dead ends across context resets or multi-session work |

---

## Filing Lessons in the Right Layer

When an agent fails repeatedly on the same class of mistake, fix the layer that
owns it instead of adding capitalized warnings to prompts:

- **Couldn't see or safely run something** → fix the **harness** (tool, doc map,
  permission wall, or `PROGRESS.md`).
- **Claimed "done" without proof or spun on the same error** → fix the **loop**
  (failing test first, `make check`, `depguard` / linter rule, stall exit).
- **Self-graded a high-impact change or ran independent checks serially** → fix
  the **graph** (independent subagent context or undo-price gate).

---

## Decay Check (On Major Model Upgrades)

Every rule, hook, skill, and check is a bet about what current models get wrong.
When adopting a new model generation, audit the registry above:

1. Ask which failure class a rule, skill, or hook was added to prevent.
2. Temporarily remove or relax it on a scratch branch and run representative
   tasks.
3. If quality is the same or better without it, delete it; if worse, keep it and
   update the rationale in the table above.
