export type CatalogueParams = {
  keyword: string
  country: string
  page: number
}

export const readCatalogueParams = (search: string): CatalogueParams => {
  const params = new URLSearchParams(search)
  const pageValue = Number.parseInt(params.get('page') ?? '1', 10)
  return {
    keyword: params.get('keyword') ?? '',
    country: params.get('country') ?? '',
    page: Number.isFinite(pageValue) && pageValue > 0 ? pageValue : 1,
  }
}

export const writeCatalogueParams = ({ keyword, country, page }: CatalogueParams) => {
  const params = new URLSearchParams()
  if (keyword.trim()) params.set('keyword', keyword.trim())
  if (country.trim()) params.set('country', country.trim())
  params.set('page', String(page))
  return params
}
