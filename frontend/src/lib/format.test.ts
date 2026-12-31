import { afterEach, describe, expect, it, vi } from 'vitest'
import { editionTitle } from '@/components/EditionHeader'
import { hostName, playerFullName, playerName, regionName, stadiumCountry, stadiumPhotoUrl, teamName, titleCaseCity, venueLabel } from '@/lib/format'
import type { SeasonSummary, Team } from '@/lib/types'

const season = (country_code: string, iso_2_code: string, year: number) =>
  ({ start_date: `${year}-06-13T00:00:00Z`, hosts: [{ country_code, iso_2_code }] }) as SeasonSummary

describe('country names', () => {
  afterEach(() => vi.restoreAllMocks())

  it('calls China "China" whatever the browser calls it', () => {
    vi.spyOn(Intl.DisplayNames.prototype, 'of').mockReturnValue('China continental')

    expect(hostName({ country_code: 'CHN', iso_2_code: 'CN' })).toBe('China')
    expect(teamName({ country_code: 'CHN', name: 'China PR' } as Team)).toBe('China')
    expect(editionTitle(season('CHN', 'CN', 1991))).toBe('China 1991')
  })

  it('titles an edition by the FIFA code of its host, not by its alpha-2', () => {
    expect(editionTitle(season('FRG', 'FR', 1974))).toBe('Alemanha Ocidental 1974')
    expect(editionTitle(season('BRA', 'BR', 2014))).toBe('Brasil 2014')
  })

  it('takes the other names from the browser', () => {
    expect(regionName('BR')).toBe('Brasil')
    expect(teamName({ country_code: 'JPN', name: 'Japan' } as Team)).toBe('Japão')
  })

  it('falls back when the browser rejects the code', () => {
    expect(regionName('')).toBe('')
    expect(teamName({ country_code: 'XXX', name: 'Somewhere' } as Team)).toBe('Somewhere')
  })
})

describe('titleCaseCity', () => {
  it('title-cases an all-caps name', () => {
    expect(titleCaseCity('ATLANTA')).toBe('Atlanta')
    expect(titleCaseCity('MEXICO CITY')).toBe('Mexico City')
  })

  it('keeps linking words lower case unless first', () => {
    expect(titleCaseCity('RIO DE JANEIRO')).toBe('Rio de Janeiro')
    expect(titleCaseCity('STOKE ON TRENT')).toBe('Stoke on Trent')
    expect(titleCaseCity('DE KUIP')).toBe('De Kuip')
  })

  it('preserves hyphen and apostrophe parts', () => {
    expect(titleCaseCity('SAINT-ETIENNE')).toBe('Saint-Etienne')
    expect(titleCaseCity("COTE D'AZUR")).toBe("Cote D'Azur")
  })

  it('capitalizes slash parts and keeps accents', () => {
    expect(titleCaseCity('NEW YORK/NEW JERSEY')).toBe('New York/New Jersey')
    expect(titleCaseCity('SÃO PAULO')).toBe('São Paulo')
  })

  it('leaves mixed-case and empty names alone', () => {
    expect(titleCaseCity('Lusail')).toBe('Lusail')
    expect(titleCaseCity('São Paulo')).toBe('São Paulo')
    expect(titleCaseCity('')).toBe('')
    expect(titleCaseCity('123')).toBe('123')
  })
})

describe('stadiumCountry', () => {
  it('names the country in PT-BR', () => {
    expect(stadiumCountry({ country_code: 'URU', country_name: 'Uruguay' })).toBe('Uruguai')
    expect(stadiumCountry({ country_code: 'ENG', country_name: 'England' })).toBe('Inglaterra')
  })

  it('falls back to the name FIFA sent for a code without a translation', () => {
    expect(stadiumCountry({ country_code: 'MAS', country_name: 'Malaysia' })).toBe('Malaysia')
    expect(stadiumCountry({ country_name: 'Qatar' })).toBe('Qatar')
  })

  it('is empty without a country', () => {
    expect(stadiumCountry({})).toBe('')
  })
})

describe('venueLabel', () => {
  const base = { name: 'Atlanta Stadium', city_name: 'ATLANTA', country_name: 'EUA' }

  it('joins stadium, city and country', () => {
    expect(venueLabel(base)).toBe('Atlanta Stadium · Atlanta, EUA')
  })

  it('leaves an all-caps stadium name untouched', () => {
    expect(venueLabel({ name: 'AT&T STADIUM', city_name: 'ARLINGTON' })).toBe('AT&T STADIUM · Arlington')
    expect(venueLabel({ name: 'BC PLACE' })).toBe('BC PLACE')
  })

  it('omits missing parts without dangling separators', () => {
    expect(venueLabel({ name: 'Atlanta Stadium' })).toBe('Atlanta Stadium')
    expect(venueLabel({ ...base, country_name: undefined })).toBe('Atlanta Stadium · Atlanta')
    expect(venueLabel({ ...base, city_name: '' })).toBe('Atlanta Stadium · EUA')
  })

  it('shows the country in PT-BR, not the English name FIFA sends', () => {
    expect(venueLabel({ name: 'Lusail Stadium', city_name: 'DOHA', country_code: 'QAT', country_name: 'Qatar' })).toBe(
      'Lusail Stadium · Doha, Catar',
    )
  })
})

describe('playerName', () => {
  const name = (n: string) => playerName({ name: n, short_name: '' })

  it("recases FIFA's upper-case words", () => {
    expect(name('Lionel MESSI')).toBe('Lionel Messi')
    expect(name('Kevin DE BRUYNE')).toBe('Kevin De Bruyne')
    expect(name('Riley McGREE')).toBe('Riley Mcgree')
    expect(name('NEYMAR JR')).toBe('Neymar Jr')
    expect(name('Ivan PERIŠIĆ')).toBe('Ivan Perišić')
  })

  it('keeps a curated name as it is', () => {
    for (const n of ['Virgil van Dijk', 'Ally McCoist', "Heather O'Reilly", 'Kim Jin-su', 'DeAndre Yedlin', 'CJ Bott']) {
      expect(name(n)).toBe(n)
    }
  })
})

describe('playerFullName', () => {
  const fullName = (name: string, full_name?: string) => playerFullName({ name, short_name: '', full_name })

  it('answers a name that says more than the usual one', () => {
    expect(fullName('Pelé', 'Edson Arantes do Nascimento')).toBe('Edson Arantes do Nascimento')
    expect(fullName('Lionel Messi', 'Lionel Andrés Messi')).toBe('Lionel Andrés Messi')
  })

  it('answers nothing when there is none or it repeats the usual one', () => {
    expect(fullName('Pelé')).toBeUndefined()
    expect(fullName('Ivan PERISIC', 'Ivan Perišić')).toBeUndefined()
    expect(fullName('Hee-chan Hwang', 'Hwang Hee-chan')).toBeUndefined()
    expect(fullName('Anne Dot Eggers Nielsen', 'Anne Nielsen')).toBeUndefined()
  })
})

it('changes the address of a stadium photo when its source changes', () => {
  const url = (photo_url?: string) => stadiumPhotoUrl({ stadium_id: 7, photo_url })

  expect(url('https://upload.wikimedia.org/a/A.jpg')).toBe('/api/stadiums/7/photo?v=A.jpg')
  expect(url('https://upload.wikimedia.org/a/B%20(1).jpg')).not.toBe(url('https://upload.wikimedia.org/a/A.jpg'))
  expect(url()).toBeUndefined()
})
