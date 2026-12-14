import { useCallback, useEffect, useState } from 'react'
import { Loader2, RefreshCw } from 'lucide-react'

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
  listSubstitutionReviews,
  resolveSubstitutionReview,
  type ReviewPlayer,
  type SubstitutionReview,
} from '@/lib/api'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

function reviewKey(review: SubstitutionReview): string {
  return `${review.match_id}/${review.team_id}/${review.sequence}`
}

function playerLabel(player: ReviewPlayer): string {
  const shirt = player.shirt_number > 0 ? `${player.shirt_number} · ` : ''
  const position = player.position && player.position !== 'Unknown' ? ` (${player.position})` : ''

  return `${shirt}${player.name}${position}`
}

export function SubstitutionReviewsPage() {
  const [reviews, setReviews] = useState<SubstitutionReview[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [chosen, setChosen] = useState<Record<string, number>>({})
  const [saving, setSaving] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    listSubstitutionReviews()
      .then((items) => {
        if (cancelled) return
        setReviews(items)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as substituições')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [refreshTick])

  async function handleSave(review: SubstitutionReview) {
    const key = reviewKey(review)
    const playerId = chosen[key]
    if (!playerId) return

    setSaving(key)
    setFeedback(null)

    try {
      await resolveSubstitutionReview(review, playerId)
      setFeedback({
        kind: 'success',
        message: `Substituição aos ${review.minute} de ${review.team_name} salva.`,
      })
      reload()
    } catch (err) {
      setFeedback({
        kind: 'error',
        message: err instanceof Error ? `Erro ao salvar: ${err.message}` : 'Erro ao salvar.',
      })
    } finally {
      setSaving(null)
    }
  }

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Revisão de substituições</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Substituições em que a FIFA não informou um dos jogadores. Escolha o que falta entre os
            jogadores da escalação do time na partida; até lá, a substituição não aparece na API pública.
          </p>
        </div>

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
          <p className="font-medium">Não foi possível carregar as substituições.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Partida</TableHead>
                <TableHead className="w-48">Time</TableHead>
                <TableHead className="w-20">Minuto</TableHead>
                <TableHead className="w-56">Informado</TableHead>
                <TableHead className="w-72">Jogador que falta</TableHead>
                <TableHead className="w-24" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando substituições...
                    </span>
                  </TableCell>
                </TableRow>
              ) : reviews.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} className="py-10 text-center text-muted-foreground">
                    Nenhuma substituição para revisar.
                  </TableCell>
                </TableRow>
              ) : (
                reviews.map((review) => {
                  const key = reviewKey(review)
                  const missingOn = review.player_on === null
                  const known = missingOn ? review.player_off : review.player_on

                  return (
                    <TableRow key={key}>
                      <TableCell className="text-sm">
                        <div className="font-medium">
                          {review.home_team_name} × {review.away_team_name}
                        </div>
                        <div className="text-xs text-muted-foreground">
                          {review.season_name} · partida {review.match_id}
                        </div>
                      </TableCell>
                      <TableCell className="text-sm">{review.team_name}</TableCell>
                      <TableCell className="text-sm">{review.minute}</TableCell>
                      <TableCell className="text-sm">
                        <div className="text-xs text-muted-foreground">
                          {missingOn ? 'Saiu' : 'Entrou'}
                        </div>
                        {known ? playerLabel(known) : '—'}
                      </TableCell>
                      <TableCell>
                        <label className="sr-only" htmlFor={`player-${key}`}>
                          {missingOn ? 'Jogador que entrou' : 'Jogador que saiu'}
                        </label>
                        <select
                          id={`player-${key}`}
                          value={chosen[key] ?? ''}
                          disabled={saving !== null || review.candidates.length === 0}
                          onChange={(e) => setChosen((c) => ({ ...c, [key]: Number(e.target.value) }))}
                          className="h-9 w-full rounded-md border bg-transparent px-3 text-sm"
                        >
                          <option value="">
                            {review.candidates.length === 0
                              ? 'Sem candidatos na escalação'
                              : missingOn
                                ? 'Quem entrou…'
                                : 'Quem saiu…'}
                          </option>
                          {review.candidates.map((candidate) => (
                            <option key={candidate.player_id} value={candidate.player_id}>
                              {playerLabel(candidate)}
                            </option>
                          ))}
                        </select>
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          size="sm"
                          disabled={!chosen[key] || saving !== null}
                          onClick={() => void handleSave(review)}
                        >
                          {saving === key ? <Loader2 className="animate-spin" /> : null}
                          Salvar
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
