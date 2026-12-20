import { apiFetch, apiGet } from './client'
import type { VisitedSiteListResponse } from './types'

export const listVisitedSites = (page = 1, limit = 20) =>
  apiGet<VisitedSiteListResponse>(`/api/v1/me/visited-sites?page=${page}&limit=${limit}`)

export const markVisited = async (siteID: number) => {
  await apiFetch(`/api/v1/me/visited-sites/${siteID}`, { method: 'PUT' })
}

export const unmarkVisited = async (siteID: number) => {
  await apiFetch(`/api/v1/me/visited-sites/${siteID}`, { method: 'DELETE' })
}
