import { SectionHeading } from '@/components/SectionHeading'
import type { Broadcast } from '@/lib/types'

/** Onde assistir: canais que transmitem a partida no país configurado (Brasil por padrão). */
export function MatchBroadcasts({ broadcasts }: { broadcasts: Broadcast[] }) {
  return (
    <section>
      <SectionHeading title="Onde assistir" note="Brasil" />
      <ul className="mt-4 flex flex-wrap gap-3">
        {broadcasts.map((b) => {
          const content = (
            <>
              {b.logo_url && <img src={b.logo_url} alt="" loading="lazy" className="size-6 shrink-0 rounded-sm object-contain" />}
              <span className="text-sm font-medium">{b.name}</span>
            </>
          )
          const box = 'flex items-center gap-2 rounded-md border border-border px-3 py-2'

          return (
            <li key={b.channel_id}>
              {b.url ? (
                <a href={b.url} target="_blank" rel="noopener noreferrer" className={`${box} hover:border-foreground`}>
                  {content}
                </a>
              ) : (
                <span className={box}>{content}</span>
              )}
            </li>
          )
        })}
      </ul>
    </section>
  )
}
