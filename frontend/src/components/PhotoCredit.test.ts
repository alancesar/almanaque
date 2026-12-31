import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import { PhotoCredit } from '@/components/PhotoCredit'
import type { PhotoCredit as Credit } from '@/lib/types'

const render = (credit: Credit) => renderToStaticMarkup(createElement(PhotoCredit, { credit }))
const text = (html: string) => html.replace(/<[^>]+>/g, '')

// What the Creative Commons licenses ask for: author, source and license, each one linked.
it('links the author to the file and the license to its text', () => {
  const html = render({
    author: 'Steffen Prößdorf',
    source_url: 'https://commons.wikimedia.org/wiki/File:A.jpg',
    license: 'CC BY-SA 4.0',
    license_url: 'https://creativecommons.org/licenses/by-sa/4.0',
  })

  expect(text(html)).toBe('Foto: Steffen Prößdorf · CC BY-SA 4.0')
  expect(html).toMatch(/href="https:\/\/commons\.wikimedia\.org\/wiki\/File:A\.jpg"[^>]*>Steffen/)
  expect(html).toMatch(/href="https:\/\/creativecommons\.org\/licenses\/by-sa\/4\.0"[^>]*>CC BY-SA/)
})

it('names Commons when the author is unknown and translates the public domain', () => {
  const html = render({ source_url: 'https://commons.wikimedia.org/wiki/File:B.jpg', license: 'Public domain' })

  expect(text(html)).toBe('Foto: Wikimedia Commons · Domínio público')
  expect(html.match(/<a /g)).toHaveLength(1)
})
