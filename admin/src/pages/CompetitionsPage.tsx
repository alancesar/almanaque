import { Fragment, useCallback, useEffect, useMemo, useState } from 'react'
import { ChevronDown, ChevronRight, Download, Loader2, RefreshCw } from 'lucide-react'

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
  STEP_STATUS,
  getIngestion,
  listAvailableCompetitions,
  requestIngestion,
  type AvailableCompetition,
  type IngestionRun,
  type IngestionStep,
  type JobRun,
} from '@/lib/api'
import { useAdminEvents } from '@/lib/events'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

function formatGender(gender: number): string {
  switch (gender) {
    case 1:
      return 'Masculino'
    case 2:
      return 'Feminino'
    default:
      return 'Outro'
  }
}

const AGE_TYPES_PT: Record<number, string> = {
  1: 'Sub-17',
  2: 'Sub-18',
  3: 'Sub-19',
  4: 'Sub-20',
  5: 'Olímpico',
  6: 'Olímpico Juvenil',
  7: 'Principal',
  8: 'Sub-13',
  9: 'Sub-14',
  10: 'Sub-15',
  11: 'Sub-16',
  12: 'Sub-21',
  13: 'Sub-22',
  14: 'Sub-23',
}

function formatAgeType(ageType: number): string {
  return AGE_TYPES_PT[ageType] ?? '—'
}

function formatSeasons(count: number): string {
  return count === 1 ? '1 edição' : `${count} edições`
}

// The event stream pushes the changes; this slow poll only covers a stream that is down.
const FALLBACK_POLL_MS = 30_000

const STEP_LABELS: Record<string, string> = {
  fetch_stages_on_season_saved: 'Fases',
  fetch_groups_on_stages_fetched: 'Grupos',
  fetch_stadiums_on_groups_fetched: 'Estádios',
  fetch_squads_on_stadiums_fetched: 'Elencos',
  fetch_matches_on_squads_fetched: 'Partidas',
  fetch_season_summary_on_matches_fetched: 'Resumo',
  fetch_standings_on_matches_fetched: 'Classificação',
  fetch_third_place_on_matches_fetched: 'Melhores terceiros',
  fetch_top_scorers_on_matches_fetched: 'Artilheiros',
  fetch_top_attempts_on_matches_fetched: 'Finalizações',
  fetch_top_cards_on_matches_fetched: 'Cartões',
  fetch_top_savers_on_matches_fetched: 'Defesas',
  fetch_season_awards_on_matches_fetched: 'Prêmios',
  fetch_qualified_teams_on_matches_fetched: 'Times classificados',
  fetch_broadcasts_on_matches_fetched: 'Transmissões',
  fetch_season_statistics_on_matches_fetched: 'Estatísticas da edição',
  // The match statistics were one step until they were split by resource; past runs keep the old key.
  fetch_match_statistics_on_matches_fetched: 'Estatísticas das partidas',
  fetch_match_team_statistics_on_matches_fetched: 'Estatísticas das partidas (times)',
  fetch_match_player_statistics_on_matches_fetched: 'Estatísticas das partidas (jogadores)',
  fetch_match_power_ranking_on_matches_fetched: 'Ranking de desempenho das partidas',
  fetch_player_photos_on_matches_fetched: 'Fotos dos jogadores',
  fetch_coaches_on_matches_fetched: 'Técnicos',
}

function isActive(run: JobRun | null): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function progressOf(run: IngestionRun): { done: number; total: number; failed: number } {
  const seasons = run.seasons ?? []

  return {
    done: seasons.reduce((sum, s) => sum + s.steps_done, 0),
    total: seasons.reduce((sum, s) => sum + s.steps_total, 0),
    failed: seasons.reduce((sum, s) => sum + s.steps_failed, 0),
  }
}

function RunStatus({ competition }: { competition: AvailableCompetition }) {
  const run = competition.last_run

  if (!run) {
    return competition.ingested ? (
      <Badge variant="secondary">Ingerida ({formatSeasons(competition.seasons)})</Badge>
    ) : (
      <Badge variant="outline">Não ingerida</Badge>
    )
  }

  const { done, total, failed } = progressOf(run)

  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap items-center gap-2">
        {run.status === JOB_STATUS.queued && <Badge variant="outline">Na fila</Badge>}
        {run.status === JOB_STATUS.running && (
          <Badge variant="outline">
            <Loader2 className="size-3 animate-spin" />
            Ingerindo
          </Badge>
        )}
        {run.status === JOB_STATUS.succeeded && <Badge variant="secondary">Concluída</Badge>}
        {run.status === JOB_STATUS.failed && (
          <Badge className="bg-destructive text-white">Falhou</Badge>
        )}
      </div>
      {total > 0 && (
        <span className="text-xs text-muted-foreground">
          {done}/{total} etapas{failed > 0 ? ` · ${failed} com falha` : ''}
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

function StepChip({ step }: { step: IngestionStep }) {
  const label = STEP_LABELS[step.step] ?? step.step
  const tone =
    step.status === STEP_STATUS.failed
      ? 'bg-destructive text-white'
      : step.status === STEP_STATUS.done
        ? 'bg-secondary text-foreground'
        : 'border text-muted-foreground'

  return (
    <span
      title={step.error || undefined}
      className={`inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs ${tone}`}
    >
      {step.status === STEP_STATUS.running && <Loader2 className="size-3 animate-spin" />}
      {label}
    </span>
  )
}

function IngestionDetail({ competitionId, active }: { competitionId: number; active: boolean }) {
  const [run, setRun] = useState<IngestionRun | null>(null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(() => {
    getIngestion(competitionId)
      .then((value) => {
        setRun(value)
        setError(null)
      })
      .catch((err: unknown) => {
        setError(err instanceof Error ? err.message : 'Falha ao carregar o andamento')
      })
  }, [competitionId])

  useEffect(load, [load])
  useAdminEvents(['job'], load)

  useEffect(() => {
    if (!active) return

    const timer = setInterval(load, FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [active, load])

  if (error) return <p className="text-sm text-destructive">{error}</p>
  if (!run) return <p className="text-sm text-muted-foreground">Carregando...</p>

  const seasons = run.seasons ?? []
  const failures = seasons.flatMap((season) =>
    (season.steps ?? [])
      .filter((step) => step.status === STEP_STATUS.failed || (step.error && !isDone(step)))
      .map((step) => ({ season: season.season_name || String(season.season_id), step })),
  )

  return (
    <div className="flex flex-col gap-3">
      {run.error && <p className="text-sm text-destructive">{run.error}</p>}
      {seasons.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhuma edição registrada neste run.</p>
      )}
      {seasons.map((season) => (
        <div key={season.season_id} className="flex flex-col gap-1">
          <p className="text-sm font-medium">
            {season.season_name || `Edição ${season.season_id}`}{' '}
            <span className="font-normal text-muted-foreground">
              {season.steps_done}/{season.steps_total} etapas
            </span>
          </p>
          <div className="flex flex-wrap gap-1">
            {(season.steps ?? []).map((step) => (
              <StepChip key={step.step} step={step} />
            ))}
          </div>
        </div>
      ))}
      {failures.length > 0 && (
        <ul className="flex flex-col gap-1 text-xs text-destructive">
          {failures.map(({ season, step }) => (
            <li key={`${season}-${step.step}`}>
              {season} · {STEP_LABELS[step.step] ?? step.step}: {step.error}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function isDone(step: IngestionStep): boolean {
  return step.status === STEP_STATUS.done
}

export function CompetitionsPage() {
  const [competitions, setCompetitions] = useState<AvailableCompetition[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [submittingId, setSubmittingId] = useState<number | null>(null)
  const [expandedId, setExpandedId] = useState<number | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const [refreshTick, setRefreshTick] = useState(0)

  useEffect(() => {
    let cancelled = false

    listAvailableCompetitions()
      .then((items) => {
        if (cancelled) return
        setCompetitions(items)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar competições')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [refreshTick])

  const hasActiveRun = competitions.some((c) => isActive(c.last_run))

  const refreshList = useCallback(() => {
    listAvailableCompetitions()
      .then(setCompetitions)
      .catch(() => undefined)
  }, [])

  useAdminEvents(['job'], refreshList)

  // Keep the list moving while the worker runs the ingestions.
  useEffect(() => {
    if (!hasActiveRun) return

    const timer = setInterval(refreshList, FALLBACK_POLL_MS)

    return () => clearInterval(timer)
  }, [hasActiveRun, refreshList])

  function handleRefresh() {
    setLoading(true)
    setLoadError(null)
    setRefreshTick((n) => n + 1)
  }

  const filtered = useMemo(() => {
    const query = search.trim().toLowerCase()
    if (!query) return competitions

    return competitions.filter(
      (c) =>
        c.name.toLowerCase().includes(query) ||
        String(c.competition_id).includes(query),
    )
  }, [competitions, search])

  const ingestedCount = useMemo(
    () => competitions.filter((c) => c.ingested).length,
    [competitions],
  )

  async function handleIngest(competition: AvailableCompetition) {
    setSubmittingId(competition.competition_id)
    setFeedback(null)

    try {
      await requestIngestion(competition.competition_id)
      setCompetitions(await listAvailableCompetitions())
      setExpandedId(competition.competition_id)
      setFeedback({
        kind: 'success',
        message: `Ingestão de "${competition.name}" (ID ${competition.competition_id}) enviada para a fila.`,
      })
    } catch (err) {
      setFeedback({
        kind: 'error',
        message:
          err instanceof Error
            ? `Erro ao enfileirar "${competition.name}": ${err.message}`
            : `Erro ao enfileirar "${competition.name}".`,
      })
    } finally {
      setSubmittingId(null)
    }
  }

  return (
    <div className="mx-auto max-w-5xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            Almanaque · Admin
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Selecione uma competição da FIFA para enfileirar a ingestão no pipeline.
          </p>
        </div>

        <Button
          variant="outline"
          size="sm"
          onClick={handleRefresh}
          disabled={loading}
        >
          <RefreshCw className={loading ? 'animate-spin' : undefined} />
          Atualizar
        </Button>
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
        <Input
          type="search"
          placeholder="Buscar por nome ou ID..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-sm"
        />

        {!loading && !loadError && (
          <p className="text-sm text-muted-foreground">
            {filtered.length} de {competitions.length} competições · {ingestedCount}{' '}
            {ingestedCount === 1 ? 'ingerida' : 'ingeridas'}
          </p>
        )}
      </div>

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar as competições.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-24">ID</TableHead>
                <TableHead>Competição</TableHead>
                <TableHead className="w-32">Gênero</TableHead>
                <TableHead className="w-32">Categoria</TableHead>
                <TableHead className="w-44">Status</TableHead>
                <TableHead className="w-36 text-right">Ação</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando competições da API da FIFA...
                    </span>
                  </TableCell>
                </TableRow>
              ) : filtered.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    Nenhuma competição encontrada.
                  </TableCell>
                </TableRow>
              ) : (
                filtered.map((competition) => {
                  const isSubmitting = submittingId === competition.competition_id
                  const active = isActive(competition.last_run)
                  const expanded = expandedId === competition.competition_id
                  const hasRun = competition.last_run !== null

                  return (
                    <Fragment key={competition.competition_id}>
                      <TableRow>
                        <TableCell className="font-mono text-xs text-muted-foreground">
                          {competition.competition_id}
                        </TableCell>
                        <TableCell className="font-medium">
                          {hasRun ? (
                            <button
                              type="button"
                              className="inline-flex items-center gap-1 text-left"
                              aria-expanded={expanded}
                              onClick={() =>
                                setExpandedId(expanded ? null : competition.competition_id)
                              }
                            >
                              {expanded ? (
                                <ChevronDown className="size-4" />
                              ) : (
                                <ChevronRight className="size-4" />
                              )}
                              {competition.name}
                            </button>
                          ) : (
                            competition.name
                          )}
                        </TableCell>
                        <TableCell className="text-muted-foreground">
                          {formatGender(competition.gender)}
                        </TableCell>
                        <TableCell className="text-muted-foreground">
                          {formatAgeType(competition.age_type)}
                        </TableCell>
                        <TableCell>
                          <RunStatus competition={competition} />
                        </TableCell>
                        <TableCell className="text-right">
                          <Button
                            size="sm"
                            variant={competition.ingested || active ? 'outline' : 'default'}
                            disabled={isSubmitting || active}
                            onClick={() => void handleIngest(competition)}
                          >
                            {isSubmitting ? (
                              <>
                                <Loader2 className="animate-spin" />
                                Enviando...
                              </>
                            ) : active ? (
                              <>
                                <Loader2 className="animate-spin" />
                                Em andamento
                              </>
                            ) : (
                              <>
                                <Download />
                                {competition.ingested ? 'Reingerir' : 'Ingerir'}
                              </>
                            )}
                          </Button>
                        </TableCell>
                      </TableRow>
                      {expanded && hasRun && (
                        <TableRow>
                          <TableCell colSpan={6} className="bg-muted/30 px-6 py-4">
                            <IngestionDetail
                              competitionId={competition.competition_id}
                              active={active}
                            />
                          </TableCell>
                        </TableRow>
                      )}
                    </Fragment>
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
