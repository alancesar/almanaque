# Lint Report

Atualizado em 2026-12-06 em `chore/lint-internal` (sobre `main` `421ec28`): 608 → 366 → **0 issues**.

| Ferramenta                       | Comando                                                              | Resultado     |
|----------------------------------|----------------------------------------------------------------------|---------------|
| golangci-lint 2.15.0             | `golangci-lint run --max-issues-per-linter 0 --max-same-issues 0 ./...` | **0 issues** |
| Analisador de layout (gobrew)    | `go run ./cmd/layout ./...`                                          | **0 issues**  |

## Histórico

1. `golangci-lint fmt ./...` — PR #3.
2. `pkg/` zerado (docs, enums em tabela, ordem de declarações, `t.Parallel()`) — PR #4.
3. `internal/` e `cmd/` (branch `chore/lint-internal`):
   - `zerolog` → `log/slog` (`internal/log.Fatal` substitui o `Fatal()` do zerolog).
   - gosec G114 (`/metrics` com `ReadHeaderTimeout`), noctx (Loki writer e `doGet` com contexto), G304 (fixtures via `embed`).
   - `repository.go` reordenado, construtores/tipos agrupados, `TestFailedEventMiddleware` dividido.
   - Campos `Id*`/`*Url` → `ID*`/`*URL` em `internal/fifa` (tags JSON intactas).
   - Doc comments em todo identificador exportado + `doc.go` por pacote.
   - `t.Parallel()` em todos os testes de `internal/` (sem estado compartilhado).

## Pendências fora do lint

- `doGet` ainda não checa `resp.StatusCode` (Known Gap no `CLAUDE.md`).
- `pkg/usecase` tem testes que dependem do Postgres `fifa_test` (`docker compose up postgres`). `TestBackfill_Execute` e `TestFetchMatchDetails_Execute` são pulados com `go test -short ./...` (`testing.Short()`).
