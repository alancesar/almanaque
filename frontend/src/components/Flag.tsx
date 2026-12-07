import { flagUrl } from '@/lib/format'
import { cn } from '@/lib/utils'

export function Flag({ code, w = 24, h = 16, className }: { code: string; w?: number; h?: number; className?: string }) {
  const url = flagUrl(code, w <= 40 ? 80 : 160)
  return url ? (
    <img
      src={url}
      alt=""
      width={w}
      height={h}
      className={cn('shrink-0 rounded-[2px] border border-border object-cover', className)}
      style={{ width: w, height: h }}
    />
  ) : (
    <span className={cn('shrink-0 rounded-[2px] bg-muted', className)} style={{ width: w, height: h }} />
  )
}
