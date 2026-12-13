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
import { cn } from '@/lib/utils'
import { listFeatureFlags, setFeatureFlag, type FeatureFlag } from '@/lib/api'

type Feedback = {
  kind: 'success' | 'error'
  message: string
}

// What each flag does, for the table; a flag without an entry shows no text.
const DESCRIPTIONS: Record<string, string> = {
  'show-upcoming-seasons':
    'Mostra na API pública a próxima edição de cada competição, antes de ela começar.',
}

const dateTime = new Intl.DateTimeFormat('pt-BR', {
  dateStyle: 'short',
  timeStyle: 'short',
})

function Switch({
  checked,
  disabled,
  label,
  onChange,
}: {
  checked: boolean
  disabled: boolean
  label: string
  onChange: (next: boolean) => void
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className={cn(
        'relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border border-transparent transition-colors outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50',
        checked ? 'bg-primary' : 'bg-input',
      )}
    >
      <span
        className={cn(
          'pointer-events-none block size-5 rounded-full bg-background shadow transition-transform',
          checked ? 'translate-x-5' : 'translate-x-0.5',
        )}
      />
    </button>
  )
}

export function FeatureFlagsPage() {
  const [flags, setFlags] = useState<FeatureFlag[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [updating, setUpdating] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const [refreshTick, setRefreshTick] = useState(0)

  const reload = useCallback(() => setRefreshTick((n) => n + 1), [])

  useEffect(() => {
    let cancelled = false

    listFeatureFlags()
      .then((items) => {
        if (cancelled) return
        setFlags(items)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setLoadError(err instanceof Error ? err.message : 'Falha ao carregar as flags')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [refreshTick])

  async function handleToggle(flag: FeatureFlag, enabled: boolean) {
    setUpdating(flag.name)
    setFeedback(null)

    try {
      const updated = await setFeatureFlag(flag.name, enabled)
      setFlags((current) => current.map((f) => (f.name === updated.name ? updated : f)))
      setFeedback({
        kind: 'success',
        message: `"${flag.name}" ${enabled ? 'ligada' : 'desligada'}. Outras instâncias da API levam até 15 s para refletir.`,
      })
    } catch (err) {
      setFeedback({
        kind: 'error',
        message:
          err instanceof Error
            ? `Erro ao alterar "${flag.name}": ${err.message}`
            : `Erro ao alterar "${flag.name}".`,
      })
    } finally {
      setUpdating(null)
    }
  }

  return (
    <div className="mx-auto max-w-6xl px-6 py-10">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Feature flags</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Liga e desliga recursos da API sem novo deploy. A API lê as flags a cada 15 segundos.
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
          <p className="font-medium">Não foi possível carregar as flags.</p>
          <p className="mt-1 opacity-90">{loadError}</p>
        </div>
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-64">Flag</TableHead>
                <TableHead>Descrição</TableHead>
                <TableHead className="w-40">Atualizada em</TableHead>
                <TableHead className="w-24 text-right">Ligada</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    <span className="inline-flex items-center gap-2">
                      <Loader2 className="size-4 animate-spin" />
                      Carregando flags...
                    </span>
                  </TableCell>
                </TableRow>
              ) : flags.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                    Nenhuma flag cadastrada.
                  </TableCell>
                </TableRow>
              ) : (
                flags.map((flag) => (
                  <TableRow key={flag.name}>
                    <TableCell className="font-mono text-xs">{flag.name}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      {DESCRIPTIONS[flag.name] ?? '—'}
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      {dateTime.format(new Date(flag.updated_at))}
                    </TableCell>
                    <TableCell className="text-right">
                      <Switch
                        checked={flag.enabled}
                        disabled={updating !== null}
                        label={`${flag.enabled ? 'Desligar' : 'Ligar'} ${flag.name}`}
                        onChange={(next) => void handleToggle(flag, next)}
                      />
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
