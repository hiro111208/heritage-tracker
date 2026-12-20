import { apiGet } from './client'
import type { CountryListResponse, SiteDetailResponse, SiteListResponse } from './types'

export type CatalogueQuery = {
  keyword?: string
  country?: string
  page?: number
  limit?: number
}

export const listSites = (query: CatalogueQuery = {}) => {
  const params = new URLSearchParams()
  if (query.keyword) params.set('keyword', query.keyword)
  if (query.country) params.set('country', query.country)
  params.set('page', String(query.page ?? 1))
  params.set('limit', String(query.limit ?? 20))
  return apiGet<SiteListResponse>(`/api/v1/sites?${params.toString()}`)
}

export const getSite = (siteID: string) => apiGet<SiteDetailResponse>(`/api/v1/sites/${siteID}`)

export const listCountries = () => apiGet<CountryListResponse>('/api/v1/countries')
