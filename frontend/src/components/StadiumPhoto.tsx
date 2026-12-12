import { useState } from 'react'
import { Landmark } from 'lucide-react'
import { stadiumPhotoUrl } from '@/lib/format'
import { cn } from '@/lib/utils'

export function StadiumPhoto({
  stadium,
  className,
}: {
  stadium: { stadium_id: number; name: string; photo_url?: string }
  className?: string
}) {
  const [failed, setFailed] = useState(false)
  const src = stadiumPhotoUrl(stadium)

  if (!src || failed) {
    return (
      <span className={cn('flex shrink-0 items-center justify-center rounded-md border border-border bg-muted text-muted-foreground', className)}>
        <Landmark className="size-5" />
      </span>
    )
  }

  return (
    <img
      src={src}
      alt={stadium.name}
      loading="lazy"
      onError={() => setFailed(true)}
      className={cn('shrink-0 rounded-md border border-border bg-muted object-cover', className)}
    />
  )
}
