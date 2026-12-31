import { useCallback, useEffect, useState } from 'react'
import { Download, Loader2, RefreshCw } from 'lucide-react'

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
  downloadPlayerPhotos,
  getPlayerPhotos,
  importPlayerNames,
  importPlayerPhotos,
  type JobRun,
  type PlayerPhotosStatus,
} from '@/lib/api'
import { useAdminEvents } from '@/lib/events'

type Submission = 'names' | 'photos' | 'download'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

// The event stream says when a run starts and ends; this slow poll moves the
// counts while it downloads.
const POLL_MS = 30_000

const number = new Intl.NumberFormat('pt-BR')

const dateTime = new Intl.DateTimeFormat('pt-BR', {
  dateStyle: 'short',
  timeStyle: 'short',
})

function isActive(run: JobRun | null | undefined): boolean {
  return run?.status === JOB_STATUS.queued || run?.status === JOB_STATUS.running
}

function RunSummary({ run }: { run: JobRun | null }) {
  if (!run) return null

  const result = run.player_photos
  const finished = run.status === JOB_STATUS.succeeded || run.status === JOB_STATUS.failed

  return (
    <div className="mb-4 flex flex-wrap items-center gap-2 text-sm">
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
        {dateTime.format(new Date(finished ? run.finished_at : run.requested_at))}
      </span>
      {result && (
        <span className="text-xs text-muted-foreground">
          {number.format(result.downloaded)} baixadas · {number.format(result.skipped)} já tinham foto ·{' '}
          {number.format(result.failed)} com falha
          {result.rate_limited && ' · interrompido pelo limite da Wikimedia'}
        </span>
      )}
      {run.status === JOB_STATUS.failed && run.error && (
        <span className="text-xs text-destructive">{run.error}</span>
      )}
    </div>
  )
}

export function PlayersPage() {
  const [status, setStatus] = useState<PlayerPhotosStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState<Submission | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    getPlayerPhotos()
      .then((result) => {
        if (cancelled) return
        setStatus(result)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as fotos')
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

  useEffect(() => {
    if (!active) return

    const timer = setInterval(reload, POLL_MS)
    return () => clearInterval(timer)
  }, [active, reload])

  async function submit(kind: Submission, send: () => Promise<string>) {
    setSubmitting(kind)
    setFeedback(null)

    try {
      setFeedback({ kind: 'success', message: await send() })
      reload()
    } catch (err) {
      const what = kind === 'download' ? 'Erro ao enfileirar' : 'Erro ao enviar o CSV'
      setFeedback({ kind: 'error', message: err instanceof Error ? `${what}: ${err.message}` : `${what}.` })
    } finally {
      setSubmitting(null)
    }
  }

  function handleNames(file: File) {
    return submit('names', async () => {
      const { players } = await importPlayerNames(file)

      return `CSV recebido: nomes de ${number.format(players)} jogadores salvos.`
    })
  }

  function handlePhotos(file: File) {
    return submit('photos', async () => {
      const { players, unknown } = await importPlayerPhotos(file)
      const ignored = unknown > 0 ? ` ${number.format(unknown)} fora da base foram ignorados.` : ''

      return `CSV recebido: fontes de ${number.format(players)} jogadores salvas e download enviado para a fila.${ignored}`
    })
  }

  function handleDownload() {
    return submit('download', async () => {
      await downloadPlayerPhotos()

      return 'Download das fotos pendentes enviado para a fila.'
    })
  }

  const missing = (status?.pending ?? 0) + (status?.failed ?? 0)
  const failures = status?.failures ?? []
  const busy = submitting !== null || active

  const counts = status
    ? [
        { label: 'Da FIFA', players: status.fifa },
        { label: 'Da Wikimedia Commons', players: status.commons },
        { label: 'Pendente de download', players: status.pending },
        { label: 'Com falha no download', players: status.failed },
        { label: 'Sem foto', players: status.no_source },
      ]
    : []

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex items-center justify-between gap-4 max-md:flex-wrap">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Jogadores</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Nomes e fotos, um CSV para cada. As fotos são da Wikimedia Commons, para quem não tem foto
            da FIFA. Só um download roda por vez, e pode levar horas.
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
            {submitting === 'download' ? <Loader2 className="animate-spin" /> : <Download />}
            Baixar pendentes{missing > 0 ? ` (${number.format(missing)})` : ''}
          </Button>
          <CsvUploadButton
            label="Enviar nomes"
            inputLabel="CSV dos nomes"
            variant="outline"
            disabled={submitting !== null}
            submitting={submitting === 'names'}
            onFile={(file) => void handleNames(file)}
          />
          <CsvUploadButton
            label="Enviar fotos"
            inputLabel="CSV das fotos"
            disabled={busy}
            submitting={submitting === 'photos'}
            onFile={(file) => void handlePhotos(file)}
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

      {loadError ? (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-6 text-sm text-destructive">
          <p className="font-medium">Não foi possível carregar as fotos.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <>
          <RunSummary run={status?.last_run ?? null} />

          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Foto</TableHead>
                  <TableHead className="w-40 text-right">Jogadores</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {status ? (
                  counts.map((row) => (
                    <TableRow key={row.label}>
                      <TableCell className="font-medium">{row.label}</TableCell>
                      <TableCell className="text-right tabular-nums">{number.format(row.players)}</TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={2} className="py-10 text-center text-muted-foreground">
                      <span className="inline-flex items-center gap-2">
                        <Loader2 className="size-4 animate-spin" />
                        Carregando fotos...
                      </span>
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </div>

          {failures.length > 0 && (
            <section className="mt-8">
              <h2 className="mb-3 font-semibold">
                Falhas no download
                {status && status.failed > failures.length && ` (as ${failures.length} primeiras)`}
              </h2>
              <div className="rounded-md border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="w-1/2">Jogador</TableHead>
                      <TableHead>Erro</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {failures.map((failure) => (
                      <TableRow key={failure.player_id}>
                        <TableCell>
                          <span className="font-medium">{failure.name}</span>
                          <span className="ml-2 font-mono text-xs text-muted-foreground">
                            {failure.player_id}
                          </span>
                        </TableCell>
                        <TableCell className="text-xs break-words whitespace-normal text-destructive">
                          {failure.error}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </section>
          )}
        </>
      )}
    </div>
  )
}
