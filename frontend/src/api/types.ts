export type Country = {
  code: string
  name: string
}

export type SiteSummary = {
  id: number
  name: string
  category: string
  countries: Country[]
  inscriptionYear: number | null
  visited: boolean
}

export type SiteDetail = SiteSummary & {
  shortDescription: string | null
  description: string | null
  justification: string | null
}

export type VisitedSite = SiteSummary & {
  visitedAt: string
}

export type Pagination = {
  page: number
  limit: number
  totalItems: number
  totalPages: number
}

export type SiteListResponse = {
  data: SiteSummary[]
  pagination: Pagination
}

export type SiteDetailResponse = {
  data: SiteDetail
}

export type CountryListResponse = {
  data: Country[]
}

export type VisitedSiteListResponse = {
  data: VisitedSite[]
  pagination: Pagination
}

export type ApiError = {
  error: {
    code: string
    message: string
  }
}
