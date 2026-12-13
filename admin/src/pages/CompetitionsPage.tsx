import { useEffect, useMemo, useState } from 'react'
import { Check, Download, Loader2, RefreshCw } from 'lucide-react'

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
  listAvailableCompetitions,
  requestIngestion,
  type AvailableCompetition,
} from '@/lib/api'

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

export function CompetitionsPage() {
  const [competitions, setCompetitions] = useState<AvailableCompetition[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [submittingId, setSubmittingId] = useState<number | null>(null)
  const [queuedIds, setQueuedIds] = useState<Set<number>>(() => new Set())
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
      setQueuedIds((prev) => new Set(prev).add(competition.competition_id))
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
            FIFA Dataset · Admin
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
                  const isQueued = queuedIds.has(competition.competition_id)

                  return (
                    <TableRow key={competition.competition_id}>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {competition.competition_id}
                      </TableCell>
                      <TableCell className="font-medium">{competition.name}</TableCell>
                      <TableCell className="text-muted-foreground">
                        {formatGender(competition.gender)}
                      </TableCell>
                      <TableCell className="text-muted-foreground">
                        {formatAgeType(competition.age_type)}
                      </TableCell>
                      <TableCell>
                        {competition.ingested ? (
                          <Badge variant="secondary">
                            Ingerida ({formatSeasons(competition.seasons)})
                          </Badge>
                        ) : (
                          <Badge variant="outline">Não ingerida</Badge>
                        )}
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          size="sm"
                          variant={competition.ingested || isQueued ? 'outline' : 'default'}
                          disabled={isSubmitting}
                          onClick={() => void handleIngest(competition)}
                        >
                          {isSubmitting ? (
                            <>
                              <Loader2 className="animate-spin" />
                              Enviando...
                            </>
                          ) : isQueued ? (
                            <>
                              <Check />
                              Enfileirada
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
