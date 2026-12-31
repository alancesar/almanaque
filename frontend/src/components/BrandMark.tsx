import { cn } from '@/lib/utils'

const PAGE = 'M32 112Q32 96 48 96C118.4 96 189.4 107.2 224 128V416C189.4 395.2 118.4 384 48 384Q32 384 32 368Z'

// The drawing of public/favicon.svg, always in the light colours: it sits on
// the ink top bar in both themes. Decorative, next to the written name.
export function BrandMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 512 512" aria-hidden="true" className={cn('size-7 shrink-0', className)}>
      <rect width="512" height="512" rx="70" className="fill-accent" />
      <path d={PAGE} className="fill-accent-foreground" />
      <path d={PAGE} transform="matrix(-1 0 0 1 512 0)" className="fill-accent-foreground" />
      <circle cx="256" cy="256" r="80" strokeWidth="40" className="fill-accent-foreground stroke-accent" />
    </svg>
  )
}
