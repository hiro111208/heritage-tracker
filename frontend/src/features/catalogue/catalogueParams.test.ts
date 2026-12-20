import { describe, expect, it } from 'vitest'
import { readCatalogueParams, writeCatalogueParams } from './catalogueParams'

describe('catalogueParams', () => {
  it('reads keyword, country, and page from the query string', () => {
    expect(readCatalogueParams('?keyword=fuji&country=JP&page=2')).toEqual({
      keyword: 'fuji',
      country: 'JP',
      page: 2,
    })
  })

  it('writes applied filters and page 1 for a new search', () => {
    expect(writeCatalogueParams({ keyword: ' fuji ', country: 'jp', page: 1 }).toString()).toBe(
      'keyword=fuji&country=jp&page=1',
    )
  })
})
