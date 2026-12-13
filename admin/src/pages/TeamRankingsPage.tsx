import { useCallback, useEffect, useState } from 'react'
import { Loader2, RefreshCw, Trophy } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  GENDER,
  JOB_STATUS,
  getTeamRankings,
  refreshTeamRankings,
  type JobRun,
  type TeamRankingsStatus,
} from '@/lib/api'
import { useAdminEvents } from '@/lib/events'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

// The event stream pushes the changes; this slow poll only covers a stream that is down.
const FALLBACK_POLL_MS = 30_000

const dateTime = new Intl.DateTimeFormat('pt-BR', {
  dateStyle: 'short',
  timeStyle: 'short',
})

const date = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'medium', timeZone: 'UTC' })

function isActive(run: JobRun | null | undefined): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function formatDateTime(value: string): string {
  const parsed = new Date(value)
  // The backend sends the zero time for a state the run has not reached.
  return parsed.getFullYear() <= 1 ? '—' : dateTime.format(parsed)
}

function genderName(gender: number): string {
  return gender === GENDER.male ? 'Masculino' : gender === GENDER.female ? 'Feminino' : 'Outro'
}

function RunStatus({ run }: { run: JobRun | null }) {
  if (!run) {
    return <span className="text-muted-foreground">Nunca atualizado</span>
  }

  const result = run.team_rankings

  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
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
          {result.female} seleções femininas · {result.male} masculinas
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

export function TeamRankingsPage() {
  const [status, setStatus] = useState<TeamRankingsStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    getTeamRankings()
      .then((result) => {
        if (cancelled) return
        setStatus(result)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar os rankings')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [refreshTick])

  const active = isActive(status?.last_run)

  useAdminEvents(['job'], reload)

  // Keep the page moving while the worker fetches the rankings.
  useEffect(() => {
    if (!active) return

    const timer = setInterval(reload, FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [active, reload])

  async function handleRefresh() {
    setSubmitting(true)
    setFeedback(null)

    try {
      await refreshTeamRankings()
      setFeedback({ kind: 'success', message: 'Atualização do ranking enviada para a fila.' })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message: err instanceof Error ? `Erro ao enfileirar: ${err.message}` : 'Erro ao enfileirar.',
      })
    } finally {
      setSubmitting(false)
    }
  }

  const genders = status?.genders ?? []
  const busy = submitting || active

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Ranking da FIFA</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Busca o ranking mundial aprovado das seleções, que alimenta a probabilidade de
            resultado das partidas futuras. Só uma atualização roda por vez.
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
            Atualizar tela
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void handleRefresh()}>
            {submitting ? <Loader2 className="animate-spin" /> : <Trophy />}
            Atualizar ranking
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

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar os rankings.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <>
          <div className="mb-6 rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Categoria</TableHead>
                  <TableHead className="w-48">Última publicação</TableHead>
                  <TableHead className="w-32">Seleções</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  <TableRow>
                    <TableCell colSpan={3} className="py-10 text-center text-muted-foreground">
                      <span className="inline-flex items-center gap-2">
                        <Loader2 className="size-4 animate-spin" />
                        Carregando rankings...
                      </span>
                    </TableCell>
                  </TableRow>
                ) : genders.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={3} className="py-10 text-center text-muted-foreground">
                      Nenhum ranking salvo. Clique em “Atualizar ranking”.
                    </TableCell>
                  </TableRow>
                ) : (
                  genders.map((item) => (
                    <TableRow key={item.gender}>
                      <TableCell className="font-medium">{genderName(item.gender)}</TableCell>
                      <TableCell>{date.format(new Date(item.published_at))}</TableCell>
                      <TableCell>{item.teams}</TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          <div className="flex flex-wrap items-center gap-2 text-sm">
            <span className="text-muted-foreground">Última atualização:</span>
            <RunStatus run={status?.last_run ?? null} />
          </div>
        </>
      )}
    </div>
  )
}
