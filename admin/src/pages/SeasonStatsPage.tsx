import { useCallback, useEffect, useMemo, useState } from 'react'
import { AlertTriangle, Calculator, Loader2, RefreshCw, Zap } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  JOB_STATUS,
  STATS_SOURCE,
  listSeasonStats,
  recomputeAllSeasonStats,
  recomputeSeasonStats,
  type JobRun,
  type SeasonStats,
} from '@/lib/api'
import { useAdminEvents } from '@/lib/events'
import {
  countSeasonStatsBySource,
  matchesSeasonQuery,
  matchesStatsSource,
  needsStatsRecompute,
  type StatsSourceFilter,
} from '@/lib/seasonStats'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

const SOURCE_FILTERS: readonly { id: StatsSourceFilter; label: string; title?: string }[] = [
  { id: 'all', label: 'Todas' },
  { id: 'non-fifa', label: 'Sem FIFA', title: 'Derivadas ou vazias' },
  { id: 'derived', label: 'Derivada' },
  { id: 'none', label: 'Vazia' },
  { id: 'fifa', label: 'FIFA' },
]

// The event stream pushes the changes; this slow poll only covers a stream that is down.
const FALLBACK_POLL_MS = 30_000

const dateTime = new Intl.DateTimeFormat('pt-BR', {
  dateStyle: 'short',
  timeStyle: 'short',
})

function isActive(run: JobRun | null): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  // The backend sends the zero time for a state the run has not reached.
  return date.getFullYear() <= 1 ? '—' : dateTime.format(date)
}

function formatMatches(count: number): string {
  return count === 1 ? '1 jogo' : `${count} jogos`
}

function StatsStatus({ season }: { season: SeasonStats }) {
  const needsRecompute = needsStatsRecompute(season)

  switch (season.stats_source) {
    case STATS_SOURCE.fifa:
      return <Badge variant="secondary">FIFA</Badge>
    case STATS_SOURCE.derived:
      return (
        <div className="flex flex-col gap-1">
          <Badge>Derivada</Badge>
          {needsRecompute && (
            <span className="text-xs font-medium text-amber-700">
              {season.stats_matches_played} de {formatMatches(season.played_matches)} · recalcular
            </span>
          )}
        </div>
      )
    default:
      return needsRecompute ? (
        <div className="flex flex-col gap-1">
          <Badge className="border-amber-500/50 bg-amber-500/15 text-amber-900">
            <AlertTriangle className="size-3" />
            Vazia
          </Badge>
          <span className="text-xs font-medium text-amber-700">
            {formatMatches(season.played_matches)} sem estatísticas
          </span>
        </div>
      ) : (
        <Badge variant="outline">Vazia</Badge>
      )
  }
}

function RunStatus({ run }: { run: JobRun | null }) {
  if (!run) {
    return <span className="text-muted-foreground">Nunca executada</span>
  }

  const written = run.recompute
    ? [
        run.recompute.stats_written ? 'estatísticas' : null,
        run.recompute.scorers_written > 0
          ? `${run.recompute.scorers_written} artilheiros`
          : null,
        run.recompute.champion_written ? 'campeão' : null,
      ].filter(Boolean)
    : []

  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap items-center gap-2">
        {run.status === JOB_STATUS.queued && <Badge variant="outline">Na fila</Badge>}
        {run.status === JOB_STATUS.running && (
          <Badge variant="outline">
            <Loader2 className="size-3 animate-spin" />
            Executando
          </Badge>
        )}
        {run.status === JOB_STATUS.succeeded && <Badge variant="secondary">Concluída</Badge>}
        {run.status === JOB_STATUS.failed && (
          <Badge className="bg-destructive text-white">Falhou</Badge>
        )}
        {run.force && <Badge variant="outline">Forçada</Badge>}
        <span className="text-xs text-muted-foreground">
          {formatDateTime(
            run.status === JOB_STATUS.succeeded || run.status === JOB_STATUS.failed
              ? run.finished_at
              : run.requested_at,
          )}
        </span>
      </div>

      {run.status === JOB_STATUS.succeeded && (
        <span className="text-xs text-muted-foreground">
          {written.length > 0 ? `Gravou ${written.join(', ')}` : 'Nada a gravar'}
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

export function SeasonStatsPage() {
  const [seasons, setSeasons] = useState<SeasonStats[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [sourceFilter, setSourceFilter] = useState<StatsSourceFilter>('all')
  const [submitting, setSubmitting] = useState<number | 'all' | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    listSeasonStats()
      .then((items) => {
        if (cancelled) return
        setSeasons(items)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as edições')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [refreshTick])

  const hasActiveRun = seasons.some((season) => isActive(season.last_run))

  useAdminEvents(['job'], reload)

  // Keep the table moving while the worker picks up and finishes the runs.
  useEffect(() => {
    if (!hasActiveRun) return

    const timer = setInterval(reload, FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [hasActiveRun, reload])

  const searched = useMemo(
    () => seasons.filter((season) => matchesSeasonQuery(season, search)),
    [seasons, search],
  )

  const sourceCounts = useMemo(() => countSeasonStatsBySource(searched), [searched])

  const filtered = useMemo(
    () => searched.filter((season) => matchesStatsSource(season.stats_source, sourceFilter)),
    [searched, sourceFilter],
  )

  async function handleRecompute(season: SeasonStats, force: boolean) {
    setSubmitting(season.season_id)
    setFeedback(null)

    try {
      await recomputeSeasonStats(season.season_id, force)
      setFeedback({
        kind: 'success',
        message: `Recálculo${force ? ' forçado' : ''} de "${season.season_name}" enviado para a fila.`,
      })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message:
          err instanceof Error
            ? `Erro ao enfileirar "${season.season_name}": ${err.message}`
            : `Erro ao enfileirar "${season.season_name}".`,
      })
    } finally {
      setSubmitting(null)
    }
  }

  async function handleRecomputeAll(force: boolean) {
    const scope = force ? 'forçado' : 'normal'
    if (!window.confirm(`Enfileirar o recálculo ${scope} de todas as ${seasons.length} edições?`)) {
      return
    }

    setSubmitting('all')
    setFeedback(null)

    try {
      const { queued, skipped } = await recomputeAllSeasonStats(force)
      setFeedback({
        kind: 'success',
        message: `${queued} ${queued === 1 ? 'edição enfileirada' : 'edições enfileiradas'}; ${skipped} ${
          skipped === 1 ? 'pulada' : 'puladas'
        } por já ter uma execução em andamento.`,
      })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message: err instanceof Error ? `Erro ao enfileirar: ${err.message}` : 'Erro ao enfileirar.',
      })
    } finally {
      setSubmitting(null)
    }
  }

  const busy = submitting !== null

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div className="min-w-0 flex-1 basis-80">
          <h1 className="text-2xl font-semibold tracking-tight">Estatísticas das edições</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Recalcula as estatísticas e a artilharia a partir dos jogos salvos. “Recalcular” só
            preenche o que a FIFA deixou vazio; “Forçar” recalcula tudo o que dá para derivar.
          </p>
        </div>

        <div className="ml-auto flex flex-wrap justify-end gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setLoading(true)
              reload()
            }}
            disabled={loading}
          >
            <RefreshCw className={loading ? 'animate-spin' : undefined} />
            Atualizar
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={busy || seasons.length === 0}
            onClick={() => void handleRecomputeAll(false)}
          >
            {submitting === 'all' ? <Loader2 className="animate-spin" /> : <Calculator />}
            Recalcular todas
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={busy || seasons.length === 0}
            onClick={() => void handleRecomputeAll(true)}
          >
            <Zap />
            Forçar todas
          </Button>
        </div>
      </header>

      {feedback && (
        <div
          role="status"
          className={
            feedback.kind === 'success'
              ? 'mb-6 rounded-md border border-border bg-secondary px-4 py-3 text-sm text-foreground'
              : 'mb-6 rounded-md border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive'
          }
        >
          {feedback.message}
        </div>
      )}

      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <Input
            type="search"
            placeholder="Buscar por competição, edição ou ID..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full sm:w-72"
          />

          <div
            role="group"
            aria-label="Filtrar por origem das estatísticas"
            className="flex flex-wrap items-center gap-1.5"
          >
            {SOURCE_FILTERS.map((option) => {
              const active = sourceFilter === option.id

              return (
                <Button
                  key={option.id}
                  size="sm"
                  variant={active ? 'default' : 'outline'}
                  aria-pressed={active}
                  title={option.title}
                  onClick={() => setSourceFilter(option.id)}
                >
                  {option.label}
                  {!loading && !loadError && (
                    <span className="tabular-nums opacity-75">{sourceCounts[option.id]}</span>
                  )}
                </Button>
              )
            })}
          </div>
        </div>

        {!loading && !loadError && (
          <p className="text-sm text-muted-foreground">
            {filtered.length} de {seasons.length} edições
          </p>
        )}
      </div>

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar as edições.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Competição</TableHead>
                <TableHead>Edição</TableHead>
                <TableHead>Estatísticas</TableHead>
                <TableHead>Artilharia</TableHead>
                <TableHead className="min-w-44">Última execução</TableHead>
                <TableHead className="text-right">Ação</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando edições...
                    </span>
                  </TableCell>
                </TableRow>
              ) : filtered.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    Nenhuma edição encontrada.
                  </TableCell>
                </TableRow>
              ) : (
                filtered.map((season) => {
                  const active = isActive(season.last_run)
                  const disabled = busy || active
                  const needsRecompute = needsStatsRecompute(season)

                  return (
                    <TableRow key={season.season_id}>
                      <TableCell className="whitespace-normal text-muted-foreground">
                        {season.competition_name}
                      </TableCell>
                      <TableCell className="whitespace-normal">
                        <span className="font-medium">{season.season_name}</span>
                        <span className="ml-2 font-mono text-xs text-muted-foreground">
                          {season.season_id}
                        </span>
                      </TableCell>
                      <TableCell className="whitespace-normal">
                        <StatsStatus season={season} />
                      </TableCell>
                      <TableCell className="text-xs text-muted-foreground">
                        {season.scorers_fifa + season.scorers_derived === 0
                          ? '—'
                          : `${season.scorers_fifa} FIFA · ${season.scorers_derived} deriv.`}
                      </TableCell>
                      <TableCell className="whitespace-normal">
                        <RunStatus run={season.last_run} />
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          <Button
                            size="sm"
                            variant={needsRecompute && !active ? 'default' : 'outline'}
                            disabled={disabled}
                            onClick={() => void handleRecompute(season, false)}
                          >
                            {submitting === season.season_id ? (
                              <Loader2 className="animate-spin" />
                            ) : (
                              <Calculator />
                            )}
                            Recalcular
                          </Button>
                          <Button
                            size="sm"
                            variant="outline"
                            disabled={disabled}
                            onClick={() => void handleRecompute(season, true)}
                          >
                            <Zap />
                            Forçar
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  )
                })
              )}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}
