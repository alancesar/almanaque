import { useRef } from 'react'
import { Loader2, Upload } from 'lucide-react'

import { Button } from '@/components/ui/button'

// A button that opens the file picker and hands over the chosen CSV.
export function CsvUploadButton({
  label,
  inputLabel,
  variant,
  disabled,
  submitting,
  onFile,
}: {
  label: string
  inputLabel: string
  variant?: 'default' | 'outline'
  disabled: boolean
  submitting: boolean
  onFile: (file: File) => void
}) {
  const input = useRef<HTMLInputElement>(null)

  return (
    <>
      <Button variant={variant} size="sm" disabled={disabled} onClick={() => input.current?.click()}>
        {submitting ? <Loader2 className="animate-spin" /> : <Upload />}
        {label}
      </Button>
      <input
        ref={input}
        type="file"
        accept=".csv,text/csv"
        aria-label={inputLabel}
        hidden
        onChange={(e) => {
          const file = e.target.files?.[0]
          // Lets the same file be chosen again after it is corrected.
          e.target.value = ''
          if (file) onFile(file)
        }}
      />
    </>
  )
}
