import { useCallback, useEffect, useState } from 'react'
import { Download, Loader2, RefreshCw, RotateCw } from 'lucide-react'

import { CsvUploadButton } from '@/components/CsvUploadButton'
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
  JOB_STATUS,
  STADIUM_PHOTO_STATUS,
  downloadStadiumPhotos,
  getSeasonStadiumPhotos,
  importStadiums,
  listSeasonStats,
  type JobRun,
  type SeasonStadiumPhotos,
  type SeasonStats,
  type StadiumPhoto,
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

function isActive(run: JobRun | null | undefined): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  // The backend sends the zero time for a state that was not reached.
  return date.getFullYear() <= 1 ? '—' : dateTime.format(date)
}

function PhotoStatus({ status }: { status: number }) {
  switch (status) {
    case STADIUM_PHOTO_STATUS.stored:
      return <Badge variant="secondary">Salva</Badge>
    case STADIUM_PHOTO_STATUS.failed:
      return <Badge className="bg-destructive text-white">Falhou</Badge>
    case STADIUM_PHOTO_STATUS.noSource:
      return <Badge variant="outline">Sem URL</Badge>
    default:
      return <Badge variant="outline">Pendente</Badge>
  }
}

function LastAttempt({ photo }: { photo: StadiumPhoto }) {
  if (photo.attempts === 0) {
    return <span className="text-muted-foreground">Nunca tentada</span>
  }

  return (
    <div className="flex flex-col gap-1">
      <span className="text-xs text-muted-foreground">
        {formatDateTime(photo.last_attempt_at)} · {photo.attempts}{' '}
        {photo.attempts === 1 ? 'tentativa' : 'tentativas'}
      </span>
      {photo.last_error && <span className="text-xs text-destructive">{photo.last_error}</span>}
    </div>
  )
}

function RunSummary({ run }: { run: JobRun | null }) {
  if (!run) return null

  const result = run.stadium_photos

  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-muted-foreground">Último download:</span>
      {run.status === JOB_STATUS.queued && <Badge variant="outline">Na fila</Badge>}
      {run.status === JOB_STATUS.running && (
        <Badge variant="outline">
          <Loader2 className="size-3 animate-spin" />
          Executando
        </Badge>
      )}
      {run.status === JOB_STATUS.succeeded && <Badge variant="secondary">Concluído</Badge>}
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
          {result.downloaded} baixadas · {result.skipped} já salvas · {result.failed} com falha
          {result.rate_limited && ' · interrompido pelo limite da Wikimedia'}
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

export function StadiumPhotosPage() {
  const [seasons, setSeasons] = useState<SeasonStats[]>([])
  const [seasonId, setSeasonId] = useState<number | null>(null)
  const [data, setData] = useState<SeasonStadiumPhotos | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState<number | 'all' | 'csv' | null>(null)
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
        if (items.length === 0) setLoading(false)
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
    if (seasonId === null) return

    let cancelled = false

    getSeasonStadiumPhotos(seasonId)
      .then((result) => {
        if (cancelled) return
        setData(result)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar os estádios')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [seasonId, refreshTick])

  const active = isActive(data?.last_run)

  useAdminEvents(['job', 'photos'], reload)

  // Keep the table moving while the worker downloads the photos.
  useEffect(() => {
    if (!active) return

    const timer = setInterval(reload, FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [active, reload])

  async function handleDownload(stadium?: StadiumPhoto) {
    if (seasonId === null) return

    setSubmitting(stadium?.stadium_id ?? 'all')
    setFeedback(null)

    try {
      await downloadStadiumPhotos(seasonId, stadium?.stadium_id)
      setFeedback({
        kind: 'success',
        message: stadium
          ? `Download da foto de "${stadium.name}" enviado para a fila.`
          : 'Download das fotos que faltam enviado para a fila.',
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

  async function handleFile(file: File) {
    setSubmitting('csv')
    setFeedback(null)

    try {
      const { stadiums } = await importStadiums(file)
      setFeedback({
        kind: 'success',
        message: `CSV recebido: ${stadiums} estádios salvos e download das fotos enviado para a fila.`,
      })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message: err instanceof Error ? `Erro ao enviar o CSV: ${err.message}` : 'Erro ao enviar o CSV.',
      })
    } finally {
      setSubmitting(null)
    }
  }

  const photos = data?.photos ?? []
  const missing = photos.filter(
    (p) => p.status === STADIUM_PHOTO_STATUS.missing || p.status === STADIUM_PHOTO_STATUS.failed,
  ).length
  const busy = submitting !== null || active

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex items-center justify-between gap-4 max-md:flex-wrap">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Estádios</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Capacidade, inauguração, localização e foto. O CSV traz os dados, de onde baixar cada foto e
            quem creditar. Só um download roda por vez.
          </p>
        </div>

        <div className="flex flex-wrap gap-2 md:shrink-0">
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
            disabled={busy || missing === 0}
            onClick={() => void handleDownload()}
          >
            {submitting === 'all' ? <Loader2 className="animate-spin" /> : <Download />}
            Baixar faltantes{missing > 0 ? ` (${missing})` : ''}
          </Button>
          <CsvUploadButton
            label="Enviar CSV"
            inputLabel="CSV dos estádios"
            disabled={busy}
            submitting={submitting === 'csv'}
            onFile={(file) => void handleFile(file)}
          />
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

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar os estádios.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Estádio</TableHead>
                <TableHead className="w-28">Foto</TableHead>
                <TableHead className="w-72">Última tentativa</TableHead>
                <TableHead className="w-40 text-right">Ação</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando estádios...
                    </span>
                  </TableCell>
                </TableRow>
              ) : photos.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    Nenhum estádio com jogos nesta edição.
                  </TableCell>
                </TableRow>
              ) : (
                photos.map((photo) => (
                  <TableRow key={photo.stadium_id}>
                    <TableCell>
                      <span className="font-medium">{photo.name}</span>
                      <span className="ml-2 font-mono text-xs text-muted-foreground">
                        {photo.stadium_id}
                      </span>
                    </TableCell>
                    <TableCell>
                      <PhotoStatus status={photo.status} />
                    </TableCell>
                    <TableCell>
                      <LastAttempt photo={photo} />
                    </TableCell>
                    <TableCell className="text-right">
                      {photo.status !== STADIUM_PHOTO_STATUS.noSource && (
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={busy}
                          onClick={() => void handleDownload(photo)}
                        >
                          {submitting === photo.stadium_id ? (
                            <Loader2 className="animate-spin" />
                          ) : (
                            <RotateCw />
                          )}
                          {photo.status === STADIUM_PHOTO_STATUS.stored
                            ? 'Baixar de novo'
                            : photo.status === STADIUM_PHOTO_STATUS.failed
                              ? 'Tentar de novo'
                              : 'Baixar'}
                        </Button>
                      )}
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
