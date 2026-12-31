import type { PhotoCredit as Credit } from '@/lib/types'

const link = 'underline underline-offset-2 hover:text-foreground'

// The credit of a Wikimedia Commons photo: the author links to the file's page and the license
// to its text, as the Creative Commons licenses ask.
export function PhotoCredit({ credit }: { credit: Credit }) {
  const license = credit.license === 'Public domain' ? 'Domínio público' : credit.license

  return (
    <p className="break-words text-xs leading-4 text-muted-foreground">
      Foto:{' '}
      <a href={credit.source_url} target="_blank" rel="noopener noreferrer" className={link}>
        {credit.author ?? 'Wikimedia Commons'}
      </a>
      {' · '}
      {credit.license_url ? (
        <a href={credit.license_url} target="_blank" rel="noopener noreferrer" className={link}>
          {license}
        </a>
      ) : (
        license
      )}
    </p>
  )
}
