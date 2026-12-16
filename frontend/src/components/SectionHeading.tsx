import type { ReactNode } from 'react'

export function SectionHeading({ title, note }: { title: string; note?: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-3">
      <h2 className="font-display-title min-w-0 text-2xl leading-none">{title}</h2>
      {note && <span className="shrink-0 text-right text-sm text-muted-foreground">{note}</span>}
    </div>
  )
}
