import { afterEach, describe, expect, it, vi } from 'vitest'
import { hostName, regionName, teamName, titleCaseCity, venueLabel } from '@/lib/format'
import type { Team } from '@/lib/types'

describe('country names', () => {
  afterEach(() => vi.restoreAllMocks())

  it('calls China "China" whatever the browser calls it', () => {
    vi.spyOn(Intl.DisplayNames.prototype, 'of').mockReturnValue('China continental')

    expect(regionName('CN')).toBe('China')
    expect(regionName('cn')).toBe('China')
    expect(hostName({ country_code: 'CHN', iso_2_code: 'CN' })).toBe('China')
    expect(teamName({ country_code: 'CHN', name: 'China PR' } as Team)).toBe('China')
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
})
