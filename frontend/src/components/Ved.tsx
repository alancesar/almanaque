import { cn } from '@/lib/utils'

const styles = { V: 'bg-success', E: 'bg-draw', D: 'bg-destructive' }

export function Ved({ result }: { result: keyof typeof styles }) {
  return (
    <span className={cn('inline-flex size-[22px] shrink-0 items-center justify-center rounded-sm text-xs font-bold text-white', styles[result])}>
      {result}
    </span>
  )
}
