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
| `golangci-lint` (38 linters + 2 formatters) | Harness / Loop | `backend/.golangci.yml`, `.github/workflows/ci.yml` | Style drift, unchecked errors, leaked bodies, missing contexts, non-idiomatic Go |
| `depguard` rules (7 import boundaries) | Harness / Loop | `backend/.golangci.yml` | `pkg/football`, `pkg/apperr`, `pkg/featureflag`, `pkg/job`, `pkg/event`, `pkg/usecase`, or `internal/handler` accidentally importing lower infrastructure layers or `database/sql` |
| `cmd/layout` AST analyzer | Harness / Loop | `backend/internal/layout/`, `.github/workflows/ci.yml` | Entity structs declared outside `internal/database/entity`, wrong declaration/function order, stuttering constructor names |
| `go test -race` + `make check` / `make check-all` | Loop | `Makefile`, `.github/workflows/ci.yml` | Data races, partial self-reported verification skipping `lint`, `frontend`/`admin` Vitest suites, or production builds |
| `.claude/settings.json` `permissions.deny` | Harness (Wall) | `.claude/settings.json` | Reading/overwriting `.env` / `.env.*` secrets, hand-editing the 775 KB upstream `swagger_v1.json`, `rm -rf`, or force-pushing |
| `.claude/settings.json` `permissions.ask` | Harness / Graph (No-undo gate) | `.claude/settings.json` | Unapproved edits to `backend/migrations/*`, `backend/patches/*`, or dependency manifests (`go.mod`, `package.json`, `go get`, `npm install <pkg>`), wiping Postgres volumes (`make reset` / `docker compose down -v`), `git reset --hard`, or ad-hoc `psql` |
| `design-gate.sh` (`PreToolUse`) | Harness / Graph | `.agents/hooks/design-gate.sh` (symlinked in `.claude/hooks/`) | Visual edits to `frontend/` or `admin/` landing before the screen exists in Paper (`Almanaque — Frontend`) |
| `designer` subagent (`model: sonnet`, no `Edit`/`Write`) | Graph (L2 Judge) | `.agents/agents/designer.md` (symlinked in `.claude/agents/`) | Self-grading UI parity; structurally unable to edit app code |
| `reviewer` subagent (`model: inherit`, no `Edit`/`Write`) | Graph (L2 Judge) | `.agents/agents/reviewer.md` (symlinked in `.claude/agents/`) | Same-context self-review blind spots on Cleanup-undo diffs (contract gaps, deleted tests, edge cases, auth/visibility, ADR regressions) |
| `editor` subagent (opt-in `@editor`) | Graph (L2 Judge) | `.agents/agents/editor.md` (symlinked in `.claude/agents/`) | Stale or inaccurate Go doc comments and Markdown docs drifting from implementation |
| Curated Go skills (27 skills) | Harness | `.agents/skills/` (symlinked in `.claude/skills/`), `skills-lock.json` | Context bloat and wrong-library suggestions from unused frameworks (`grpc`, `graphql`, `cobra`, `viper`, `wire`, `dig`, `fx`, `testify`, unused `samber/*`) |
| `backend/docs/decisions.md` + local `PROGRESS.md` | Harness (Memory) | `backend/docs/decisions.md`, `.gitignore`, `AGENTS.md` | Re-litigating accepted ADRs or losing decisions and dead ends across context resets |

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
