import { apiClient } from './client'

/** Aggregated, privacy-safe counters for one account pool slice. */
export interface AccountPoolStat {
  platform?: string
  type?: string
  total: number
  available: number
  rate_limited: number
  errored: number
  paused: number
  /** Sum of per-account concurrency slots (capacity). */
  concurrency: number
}

export interface AccountPoolPlatform {
  platform: string
  total: number
  available: number
  rate_limited: number
  errored: number
  paused: number
  concurrency: number
  types: AccountPoolStat[]
}

export interface AccountPoolSummary {
  generated_at: string
  totals: AccountPoolStat
  types: AccountPoolStat[]
  platforms: AccountPoolPlatform[]
}

export async function getAccountPool(signal?: AbortSignal): Promise<AccountPoolSummary> {
  const { data } = await apiClient.get<AccountPoolSummary>('/account-pool', { signal })
  return data
}
