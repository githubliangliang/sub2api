import { flushPromises, shallowMount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import OpsErrorDetailModal from '../OpsErrorDetailModal.vue'

const mocks = vi.hoisted(() => ({
  getRequestErrorDetail: vi.fn(),
  getUpstreamErrorDetail: vi.fn(),
  listRequestErrorUpstreamErrors: vi.fn()
}))

vi.mock('@/api/admin/ops', () => ({
  opsAPI: {
    getRequestErrorDetail: mocks.getRequestErrorDetail,
    getUpstreamErrorDetail: mocks.getUpstreamErrorDetail,
    listRequestErrorUpstreamErrors: mocks.listRequestErrorUpstreamErrors
  }
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError: vi.fn() })
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

describe('OpsErrorDetailModal', () => {
  beforeEach(() => {
    mocks.getRequestErrorDetail.mockReset()
    mocks.getUpstreamErrorDetail.mockReset()
    mocks.listRequestErrorUpstreamErrors.mockReset()
    mocks.listRequestErrorUpstreamErrors.mockResolvedValue({ items: [] })
  })

  it('prioritizes upstream root cause and deduplicates diagnostic payloads', async () => {
    mocks.getRequestErrorDetail.mockResolvedValue({
      id: 1,
      created_at: '2026-08-19T00:00:00Z',
      phase: 'request',
      type: 'upstream_error',
      error_owner: 'provider',
      error_source: 'gateway',
      severity: 'P1',
      status_code: 502,
      upstream_status_code: 429,
      platform: 'openai',
      model: 'gpt-5.6',
      resolved: false,
      request_id: 'rid-1',
      message: 'All available accounts exhausted',
      error_body: '{"error":"same"}',
      upstream_error_message: 'provider rate limit exhausted',
      upstream_error_detail: '{"error":"same"}',
      upstream_errors: '[]',
      account_name: 'account',
      group_name: 'group',
      is_business_limited: false
    })

    const wrapper = shallowMount(OpsErrorDetailModal, {
      props: { show: true, errorId: 1, errorType: 'request' },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /></div>' },
          Icon: true
        }
      }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('provider rate limit exhausted')
    expect(wrapper.text()).toContain('admin.ops.errorDetail.upstreamStatus')
    expect(wrapper.text()).toContain('429')
    expect(wrapper.findAll('pre')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('admin.ops.errorDetail.payloads.upstream_detail')
  })

  it('emits back when returning to the filtered list', async () => {
    mocks.getRequestErrorDetail.mockResolvedValue({
      id: 2,
      created_at: '2026-08-19T00:00:00Z',
      phase: 'request',
      type: 'upstream_error',
      message: 'ok',
      resolved: false
    })

    const wrapper = shallowMount(OpsErrorDetailModal, {
      props: { show: true, errorId: 2, errorType: 'request', backToList: true },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
          Icon: true
        }
      }
    })
    await flushPromises()

    await wrapper.get('[data-testid="error-detail-back-to-list"]').trigger('click')
    expect(wrapper.emitted('back')).toHaveLength(1)
  })

  it.each([
    ['request', 'upstream', 'provider', 'requester@example.test', 'provider-account'],
    ['request', 'request', 'gateway', '', ''],
    ['upstream', 'upstream', 'provider', '', 'provider-account'],
  ] as const)('shows identities for %s / %s / %s', async (errorType, phase, errorOwner, email, accountName) => {
    const fetchDetail = errorType === 'request' ? mocks.getRequestErrorDetail : mocks.getUpstreamErrorDetail
    fetchDetail.mockResolvedValue({
      id: 3, created_at: '2026-11-28T00:00:00Z', phase, error_owner: errorOwner,
      user_id: 321, user_email: email, account_id: 654, account_name: accountName,
    })
    const wrapper = shallowMount(OpsErrorDetailModal, {
      props: { show: true, errorId: 3, errorType },
      global: { stubs: { BaseDialog: { template: '<div><slot /></div>' }, Icon: true } },
    })
    await flushPromises()
    const text = wrapper.text()
    if (errorType === 'request') {
      expect(text).toContain(email || '321')
    } else {
      expect(text).not.toContain('321')
    }
    expect(text).toContain(accountName || '654')
    wrapper.unmount()
  })

  it('ignores a delayed requester when the same ID switches to standalone upstream details', async () => {
    let finishRequest!: (value: { user_email: string }) => void
    mocks.getRequestErrorDetail.mockImplementation(() => new Promise(resolve => { finishRequest = resolve }))
    mocks.getUpstreamErrorDetail.mockResolvedValue({
      id: 3, created_at: '2026-11-28T00:00:00Z', phase: 'upstream', error_owner: 'provider', account_id: 654,
    })
    const wrapper = shallowMount(OpsErrorDetailModal, {
      props: { show: true, errorId: 3, errorType: 'request' },
      global: { stubs: { BaseDialog: { template: '<div><slot /></div>' }, Icon: true } },
    })
    await wrapper.setProps({ errorType: 'upstream' })
    await flushPromises()
    finishRequest({ user_email: 'late@requester.example' })
    await flushPromises()
    expect(wrapper.text()).not.toContain('late@requester.example')
    expect(wrapper.text()).toContain('654')
    wrapper.unmount()
  })
})
