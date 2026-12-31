import { useState } from 'react'
import { initials, playerPhotoUrl } from '@/lib/format'
import { cn } from '@/lib/utils'

// A player's photo, or their initials when the API has none (a 404: neither FIFA nor
// Wikimedia Commons has a photo of everyone). The block keeps its size either way.
export function PlayerPhoto({
  playerId,
  name,
  className,
}: {
  playerId: number
  name: string
  className?: string
}) {
  const [failed, setFailed] = useState(false)

  if (failed) {
    return (
      <span
        role="img"
        aria-label={name}
        className={cn('flex shrink-0 items-center justify-center rounded-[10px] bg-muted', className)}
      >
        <span className="font-display-title text-[40px] leading-none tracking-[0.02em] text-muted-foreground md:text-[64px]">
          {initials(name)}
        </span>
      </span>
    )
  }

  return (
    <img
      src={playerPhotoUrl(playerId)}
      alt={name}
      onError={() => setFailed(true)}
      className={cn('shrink-0 rounded-[10px] bg-muted object-cover object-top', className)}
    />
  )
}
