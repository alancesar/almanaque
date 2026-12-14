import { useCallback, useEffect, useState } from 'react'
import { Loader2, Plus, RefreshCw, Trash2, Tv } from 'lucide-react'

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
  addBroadcastCountry,
  getSeasonBroadcasts,
  listBroadcastCountries,
  listSeasonStats,
  refreshSeasonBroadcasts,
  removeBroadcastCountry,
  type BroadcastCountry,
  type JobRun,
  type SeasonBroadcasts,
  type SeasonStats,
} from '@/lib/api'
import { useAdminEvents } from '@/lib/events'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

// The event stream pushes the changes; this slow poll only covers a stream that is down.
const FALLBACK_POLL_MS = 30_000

const COUNTRY_CODE = /^[A-Za-z]{3}$/

const dateTime = new Intl.DateTimeFormat('pt-BR', {
  dateStyle: 'short',
  timeStyle: 'short',
})

function isActive(run: JobRun | null | undefined): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  // The backend sends the zero time for a state that was not reached.
  return date.getFullYear() <= 1 ? '—' : dateTime.format(date)
}

function RunSummary({ run }: { run: JobRun | null }) {
  if (!run) return <span className="text-sm text-muted-foreground">Nenhuma atualização nesta edição.</span>

  const result = run.broadcasts

  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-muted-foreground">Última atualização:</span>
      {run.status === JOB_STATUS.queued && <Badge variant="outline">Na fila</Badge>}
      {run.status === JOB_STATUS.running && (
        <Badge variant="outline">
          <Loader2 className="size-3 animate-spin" />
          Executando
        </Badge>
      )}
      {run.status === JOB_STATUS.succeeded && <Badge variant="secondary">Concluída</Badge>}
      {run.status === JOB_STATUS.failed && <Badge className="bg-destructive text-white">Falhou</Badge>}
      <span className="text-xs text-muted-foreground">
        {formatDateTime(
          run.status === JOB_STATUS.succeeded || run.status === JOB_STATUS.failed
            ? run.finished_at
            : run.requested_at,
        )}
      </span>
      {result && (
        <span className="text-xs text-muted-foreground">
          {result.countries} {result.countries === 1 ? 'país' : 'países'} · {result.matches} jogos ·{' '}
          {result.channels} canais{result.failed > 0 ? ` · ${result.failed} com falha` : ''}
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

export function BroadcastsPage() {
  const [seasons, setSeasons] = useState<SeasonStats[]>([])
  const [seasonId, setSeasonId] = useState<number | null>(null)
  const [data, setData] = useState<SeasonBroadcasts | null>(null)
  // The plain list, shown while there is no edition to count against.
  const [countries, setCountries] = useState<BroadcastCountry[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [code, setCode] = useState('')
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    listSeasonStats()
      .then((items) => {
        if (cancelled) return
        setSeasons(items)
        setSeasonId((current) => current ?? items[0]?.season_id ?? null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as edições')
        setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    let cancelled = false

    const load = seasonId === null
      ? listBroadcastCountries().then((items) => {
          if (!cancelled) setCountries(items)
        })
      : getSeasonBroadcasts(seasonId).then((result) => {
          if (!cancelled) setData(result)
        })

    load
      .then(() => {
        if (!cancelled) setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as transmissões')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [seasonId, refreshTick])

  const active = isActive(data?.last_run)

  useAdminEvents(['job'], reload)

  // Keep the counts moving while the worker fetches the schedules.
  useEffect(() => {
    if (!active) return

    const timer = setInterval(reload, FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [active, reload])

  async function run(action: () => Promise<unknown>, success: string, failure: string) {
    setSubmitting(true)
    setFeedback(null)

    try {
      await action()
      setFeedback({ kind: 'success', message: success })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message: err instanceof Error ? `${failure}: ${err.message}` : `${failure}.`,
      })
    } finally {
      setSubmitting(false)
    }
  }

  async function handleAdd(event: React.FormEvent) {
    event.preventDefault()

    const next = code.trim().toUpperCase()
    if (!COUNTRY_CODE.test(next)) {
      setFeedback({ kind: 'error', message: 'Use o código de três letras da FIFA, como BRA ou POR.' })
      return
    }

    await run(() => addBroadcastCountry(next), `${next} entrou na lista.`, 'Erro ao adicionar')
    setCode('')
  }

  const rows = data?.countries ?? countries
  const busy = submitting || active

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Transmissões</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Onde assistir cada jogo, nos países da lista. A ingestão busca a grade das edições que ainda
            não acabaram; aqui você muda a lista e atualiza uma edição quando quiser.
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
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
            size="sm"
            disabled={busy || seasonId === null || rows.length === 0}
            onClick={() =>
              seasonId !== null &&
              void run(
                () => refreshSeasonBroadcasts(seasonId),
                'Atualização das transmissões enviada para a fila.',
                'Erro ao enfileirar',
              )
            }
          >
            {submitting || active ? <Loader2 className="animate-spin" /> : <Tv />}
            Atualizar transmissões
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
        <select
          aria-label="Edição"
          value={seasonId ?? ''}
          onChange={(e) => {
            setLoading(true)
            setData(null)
            setSeasonId(Number(e.target.value))
          }}
          className="h-9 max-w-sm rounded-md border bg-transparent px-3 text-sm"
        >
          {seasons.map((season) => (
            <option key={season.season_id} value={season.season_id}>
              {season.competition_name} — {season.season_name}
            </option>
          ))}
        </select>

        <RunSummary run={data?.last_run ?? null} />
      </div>

      <form onSubmit={(e) => void handleAdd(e)} className="mb-4 flex items-center gap-2">
        <Input
          aria-label="Código do país"
          placeholder="Código FIFA, ex.: POR"
          maxLength={3}
          value={code}
          onChange={(e) => setCode(e.target.value)}
          className="max-w-48 font-mono uppercase"
        />
        <Button type="submit" variant="outline" size="sm" disabled={submitting || code.trim() === ''}>
          <Plus />
          Adicionar país
        </Button>
      </form>

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar as transmissões.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>País</TableHead>
                <TableHead className="w-40">Jogos na edição</TableHead>
                <TableHead className="w-40">Canais</TableHead>
                <TableHead className="w-32 text-right">Ação</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando países...
                    </span>
                  </TableCell>
                </TableRow>
              ) : rows.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    Nenhum país na lista. Adicione um para buscar as transmissões.
                  </TableCell>
                </TableRow>
              ) : (
                rows.map((country) => (
                  <TableRow key={country.country_code}>
                    <TableCell>
                      <span className="font-mono font-medium">{country.country_code}</span>
                    </TableCell>
                    <TableCell className="text-muted-foreground">{country.matches}</TableCell>
                    <TableCell className="text-muted-foreground">{country.channels}</TableCell>
                    <TableCell className="text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        disabled={submitting}
                        aria-label={`Remover ${country.country_code}`}
                        onClick={() =>
                          void run(
                            () => removeBroadcastCountry(country.country_code),
                            `${country.country_code} saiu da lista; o que já foi salvo continua.`,
                            'Erro ao remover',
                          )
                        }
                      >
                        <Trash2 />
                        Remover
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}
