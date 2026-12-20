let pendingOpenSiteId: string | null = null

export const rememberOpenSiteId = (siteID: string) => {
  pendingOpenSiteId = siteID
}

export const peekOpenSiteId = () => pendingOpenSiteId

export const clearOpenSiteId = () => {
  pendingOpenSiteId = null
}
