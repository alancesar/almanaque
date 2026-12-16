import type { Coach } from '@/lib/types'
import { MANAGER, titleCase } from '@/lib/format'
import { cn } from '@/lib/utils'

const roleLabel = (role: number) => (role === MANAGER ? 'Técnico' : role === 1 ? 'Auxiliar' : 'Comissão')

// A team's coaching staff in one edition, the manager first (the API orders it so).
export function TeamCoaches({ coaches }: { coaches: Coach[] }) {
  if (coaches.length === 0) return null

  return (
    <section>
      <div className="border-b-2 border-foreground pb-3">
        <h2 className="font-display-title text-2xl leading-none">Comissão técnica</h2>
      </div>
      <ul className="divide-y divide-border">
        {coaches.map((c) => (
          <li key={c.coach_id} className="flex items-center gap-3 py-3 text-sm">
            <span className="w-24 shrink-0 text-xs text-muted-foreground">{roleLabel(c.role)}</span>
            <span className={cn('min-w-0 flex-1 break-words', c.role === MANAGER && 'font-semibold')}>{titleCase(c.name)}</span>
          </li>
        ))}
      </ul>
    </section>
  )
}
