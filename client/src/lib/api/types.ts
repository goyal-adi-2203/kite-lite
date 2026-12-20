export type PublicUser = {
  id: number
  email: string
  status: string
  emailVerified: boolean
}

export type Account = {
  id: number
  externalId: string
  currency: string
  availableBalance: string
  status: string
  createdAt: string
}

export type Portfolio = {
  accountId: number
  currency: string
  availableBalance: string
  positions: PortfolioPosition[]
}

export type PortfolioPosition = {
  instrumentId: number
  exchange: string
  symbol: string
  name: string | null
  currency: string
  quantity: string
  averageCost: string | null
}