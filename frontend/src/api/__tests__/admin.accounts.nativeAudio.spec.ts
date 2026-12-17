import { expect, it, vi } from 'vitest'
import { accountsAPI } from '@/api/admin/accounts'

const post = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({ apiClient: { post } }))

it('posts only the account ID for the server-generated native audio test', async () => {
  const result = { status: 'unavailable', checked_at: 1800000000, expires_at: 1800001800, http_status: 429 }
  post.mockResolvedValueOnce({ data: result })
  await expect(accountsAPI.probeNativeAudio(42)).resolves.toEqual(result)
  expect(post).toHaveBeenCalledTimes(1)
  expect(post).toHaveBeenCalledWith('/admin/accounts/42/native-audio', undefined, { timeout: 60_000 })
})
