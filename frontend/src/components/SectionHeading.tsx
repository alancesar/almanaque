import type { ReactNode } from 'react'

export function SectionHeading({ title, note }: { title: string; note?: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between border-b-2 border-foreground pb-3">
      <h2 className="font-display-title text-2xl leading-none">{title}</h2>
      {note && <span className="text-sm text-muted-foreground">{note}</span>}
    </div>
  )
}
