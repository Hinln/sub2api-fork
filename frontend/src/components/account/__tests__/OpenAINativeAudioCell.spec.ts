import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import OpenAINativeAudioCell from '../OpenAINativeAudioCell.vue'
import type { AccountListItem, NativeAudioState } from '@/types'

vi.mock('vue-i18n', () => ({ useI18n: () => ({
  t: (key: string, data?: Record<string, unknown>) => [key, ...Object.values(data || {})].join(' ')
}) }))
vi.mock('@/utils/format', () => ({ formatDateTime: (date: Date) => date.toISOString() }))

const now = 1800000000
const account = (extra: Partial<AccountListItem> = {}) => ({
  id: 123, name: 'Sample', platform: 'openai', type: 'oauth', status: 'active', schedulable: true,
  native_audio_eligible: true, ...extra
}) as AccountListItem

function mountCell(row: AccountListItem) {
  return mount(OpenAINativeAudioCell, {
    props: { account: row, probing: false },
    global: { stubs: { teleport: true } }
  })
}

describe('native audio probe cell', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(now * 1000)
  })
  afterEach(() => vi.useRealTimers())

  it('asks before sending, handles cancellation and ignores repeated confirmations', async () => {
    const wrapper = mountCell(account())
    await wrapper.get('button').trigger('click')
    expect(wrapper.text()).toContain('nativeAudio.confirm Sample 123')
    expect(wrapper.emitted('probe')).toBeFalsy()
    wrapper.getComponent({ name: 'ConfirmDialog' }).vm.$emit('cancel')
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('probe')).toBeFalsy()
    await wrapper.get('button').trigger('click')
    const dialog = wrapper.getComponent({ name: 'ConfirmDialog' })
    dialog.vm.$emit('confirm')
    dialog.vm.$emit('confirm')
    expect(wrapper.emitted('probe')).toHaveLength(1)
    await wrapper.setProps({ probing: true })
    expect(wrapper.text()).toContain('nativeAudio.probing')
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('enforces cooldown and expires a positive result without refreshing the page', async () => {
    const native_audio: NativeAudioState = {
      status: 'supported', checked_at: now, expires_at: now + 60, http_status: 200, latency_ms: 1234
    }
    const wrapper = mountCell(account({ extra: { native_audio } }))
    expect(wrapper.text()).toContain('nativeAudio.supported')
    expect(wrapper.get('span').attributes('title')).toContain('HTTP 200 · 1234 ms')
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    await vi.advanceTimersByTimeAsync(30_000)
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    await vi.advanceTimersByTimeAsync(30_000)
    expect(wrapper.text()).toContain('nativeAudio.expired')
    expect(wrapper.get('span').attributes('title')).toContain('nativeAudio.supported')
    expect(wrapper.emitted('probe')).toBeFalsy()
    wrapper.unmount()
  })

  it.each(['unknown', 'unsupported', 'mismatch', 'unavailable'] as const)('shows %s distinctly', (status) => {
    const native_audio: NativeAudioState = { status, checked_at: now - 60 }
    const wrapper = mountCell(account({ extra: { native_audio } }))
    expect(wrapper.text()).toContain('nativeAudio.' + status)
    wrapper.unmount()
  })

  it('does not display a passing state without a valid expiry', () => {
    const native_audio: NativeAudioState = { status: 'supported', checked_at: now - 60 }
    const wrapper = mountCell(account({ extra: { native_audio } }))
    expect(wrapper.text()).toContain('nativeAudio.expired')
    wrapper.unmount()
  })

  it.each([
    { checked_at: now, http_status: 400 },
    { checked_at: now - 30 },
    { checked_at: now + 60, http_status: 200 }
  ])('rejects inconsistent positive test results %o', (fields) => {
    const native_audio: NativeAudioState = { status: 'supported', expires_at: now + 600, ...fields }
    const wrapper = mountCell(account({ extra: { native_audio } }))
    expect(wrapper.text()).toContain('nativeAudio.unknown')
    wrapper.unmount()
  })

  it.each([
    { status: 'error' as const }, { schedulable: false }, { auto_pause_on_expired: true, expires_at: now - 2 },
    { rate_limit_reset_at: new Date((now + 60) * 1000).toISOString() },
    { temp_unschedulable_until: new Date((now + 60) * 1000).toISOString() },
    { overload_until: new Date((now + 60) * 1000).toISOString() }
  ])('blocks tests during account restrictions %o', (restriction) => {
    const wrapper = mountCell(account(restriction))
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    expect(wrapper.get('button').attributes('title')).toContain('nativeAudio.notReady')
    wrapper.unmount()
  })
})
