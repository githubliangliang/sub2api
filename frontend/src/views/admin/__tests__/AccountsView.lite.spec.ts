import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'

import AccountsView from '../AccountsView.vue'
import { adminAPI } from '@/api/admin'
import * as accountApi from '@/api/admin/accounts'
import AccountActionMenu from '@/components/admin/account/AccountActionMenu.vue'
import AccountTableFilters from '@/components/admin/account/AccountTableFilters.vue'
import AccountBulkActionsBar from '@/components/admin/account/AccountBulkActionsBar.vue'
import Pagination from '@/components/common/Pagination.vue'

const {
  listAccounts,
  listWithEtag,
  getById,
  updateAccount,
  getBatchTodayStats,
  getBatchUsage,
  getUpstreamBillingProbeSettings,
  getAllProxies,
  getAllGroups,
  refreshCredentials,
  showError,
  showWarning
} = vi.hoisted(() => ({
  listAccounts: vi.fn(),
  listWithEtag: vi.fn(),
  getById: vi.fn(),
  updateAccount: vi.fn(),
  getBatchTodayStats: vi.fn(),
  getBatchUsage: vi.fn(),
  getUpstreamBillingProbeSettings: vi.fn(),
  getAllProxies: vi.fn(),
  getAllGroups: vi.fn(),
  refreshCredentials: vi.fn(),
  showError: vi.fn(),
  showWarning: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listAccounts,
      getById,
      update: updateAccount,
      checkMixedChannelRisk: vi.fn().mockResolvedValue({ has_risk: false }),
      listWithEtag,
      getBatchTodayStats,
      getBatchUsage,
      getUpstreamBillingProbeSettings,
      delete: vi.fn(),
      batchClearError: vi.fn(),
      batchRefresh: vi.fn(),
      toggleSchedulable: vi.fn(),
      refreshCredentials
    },
    proxies: { getAll: getAllProxies },
    groups: { getAll: getAllGroups },
    settings: {
      getSettings: vi.fn().mockResolvedValue({ account_quota_notify_enabled: false }),
      getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] })
    },
    tlsFingerprintProfiles: { list: vi.fn().mockResolvedValue([]) }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showWarning, showSuccess: vi.fn(), showInfo: vi.fn() })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', isSimpleMode: false })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const DataTableStub = defineComponent({
  props: { data: { type: Array, default: () => [] }, loading: Boolean },
  template: `
    <div>
      <div v-for="row in (loading ? [] : data)" :key="row.id" :data-account-name="row.name">
        <slot name="cell-status" :row="row" />
        <slot name="cell-schedulable" :row="row" />
        <slot name="cell-groups" :row="row" />
        <slot name="cell-usage" :row="row" />
        <slot name="cell-actions" :row="row" />
      </div>
    </div>
  `
})

const AccountGroupsCellStub = defineComponent({
  props: { groups: { type: Array, default: () => [] } },
  template: '<span data-test="account-groups">{{ groups.map(group => group.name).join(",") }}</span>'
})

const EditAccountModalStub = defineComponent({
  props: { show: Boolean, account: { type: Object, default: null } },
  template: '<div data-test="edit-account">{{ show ? account?.name : "" }}</div>'
})

const AccountTestModalStub = defineComponent({
  props: { show: Boolean, account: { type: Object, default: null } },
  template: '<div data-test="test-account">{{ show ? account?.name : "" }}</div>'
})

const AccountStatsModalStub = defineComponent({
  props: { show: Boolean, account: { type: Object, default: null } },
  template: '<div data-test="stats-account">{{ show ? account?.name : "" }}</div>'
})

function mountView(stubActionMenu = true, realEditor = false, realUsageCell = false) {
  return mount(AccountsView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
        DataTable: DataTableStub,
        AccountTableActions: { template: `<div><button data-test="manual-refresh" @click="$emit('refresh')">refresh</button><slot name="after" /></div>` },
        AccountTableFilters: true,
        AccountBulkActionsBar: true,
        Pagination: true,
        ConfirmDialog: true,
        AccountActionMenu: stubActionMenu,
        ImportDataModal: true,
        ReAuthAccountModal: true,
        AccountTestModal: AccountTestModalStub,
        AccountStatsModal: AccountStatsModalStub,
        ScheduledTestsPanel: true,
        SyncFromCrsModal: true,
        TempUnschedStatusModal: true,
        ErrorPassthroughRulesModal: true,
        TLSFingerprintProfilesModal: true,
        CreateAccountModal: true,
        EditAccountModal: realEditor ? false : EditAccountModalStub,
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        BulkEditAccountModal: true,
        PlatformTypeBadge: true,
        AccountCapacityCell: true,
        AccountStatusIndicator: !realUsageCell,
        AccountTodayStatsCell: true,
        AccountGroupsCell: AccountGroupsCellStub,
        AccountUsageCell: !realUsageCell,
        UpstreamBillingRateCell: true,
        HelpTooltip: true,
        Icon: true,
        Teleport: stubActionMenu
      }
    }
  })
}

const listRow = {
  id: 42,
  name: 'compact row',
  platform: 'openai',
  type: 'apikey',
  status: 'active',
  schedulable: true,
  concurrency: 2,
  priority: 1,
  proxy_id: null,
  group_ids: [7],
  extra: {},
  credentials: {}
}

const fullAccount = {
  ...listRow,
  groups: [{ id: 7, name: 'codex', platform: 'openai' }],
  account_groups: [{ account_id: 42, group_id: 7 }],
  credentials: { base_url: 'https://api.openai.com/v1', model_mapping: { 'private-alias': 'gpt-6-astra' } },
  credentials_status: { has_api_key: true },
  extra: { detail_only: true }
}

describe('admin AccountsView lite account list', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.mocked(adminAPI.settings.getWebSearchEmulationConfig).mockResolvedValue({ enabled: false, providers: [] } as any)
    vi.mocked(adminAPI.settings.getSettings).mockResolvedValue({ account_quota_notify_enabled: false } as any)
    vi.mocked(adminAPI.tlsFingerprintProfiles.list).mockResolvedValue([])
    listAccounts.mockReset().mockResolvedValue({ items: [listRow], total: 1, page: 1, page_size: 20, pages: 1 })
    listWithEtag.mockReset().mockResolvedValue({ notModified: true, etag: 'compact-etag', data: null })
    getById.mockReset().mockResolvedValue(fullAccount)
    updateAccount.mockReset().mockResolvedValue(fullAccount)
    getBatchTodayStats.mockReset().mockResolvedValue({ stats: {} })
    getBatchUsage.mockReset().mockResolvedValue({ usage: { '42': { five_hour: { utilization: 21 }, seven_day: { utilization: 31 } } }, errors: {} })
    getUpstreamBillingProbeSettings.mockReset().mockResolvedValue({ enabled: true })
    getAllProxies.mockReset().mockResolvedValue([])
    getAllGroups.mockReset().mockResolvedValue([{ id: 7, name: 'codex', platform: 'openai' }])
    refreshCredentials.mockReset()
    showError.mockReset()
    showWarning.mockReset()
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it.each([
    {},
    { rate_limit_reset_at: '2099-01-01T00:00:00Z' },
    { overload_until: '2099-01-01T00:00:00Z' },
    { temp_unschedulable_until: '2099-01-01T00:00:00Z' }
  ])('shows the error and disables scheduling immediately on count query revocation %j', async (previousState) => {
    vi.useFakeTimers()
    listAccounts.mockResolvedValue({ items: [{ ...listRow, type: 'oauth', ...previousState }], total: 1, page: 1, page_size: 20, pages: 1 })
    const message = 'Token revoked (401)'
    const refresh = vi.spyOn(accountApi, 'refreshOpenAIQuota').mockRejectedValue({
      status: 401, reason: 'OPENAI_QUOTA_UPSTREAM_ERROR', message, metadata: { account_error_id: '42' }
    })
    const wrapper = mountView(true, false, true)
    await flushPromises()
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(wrapper.find('button[title="admin.accounts.schedulableEnabled"]').exists()).toBe(true)
    await wrapper.get('button[title="admin.accounts.openaiQuotaReset.countTooltipLoad"]').trigger('click')
    await flushPromises()

    expect(refresh).toHaveBeenCalledTimes(1)
    expect(refresh).toHaveBeenCalledWith(42)
    expect(wrapper.findComponent({ name: 'AccountUsageCell' }).props('account')).toMatchObject({
      id: 42, status: 'error', schedulable: false, error_message: message
    })
    expect(wrapper.text()).toContain('admin.accounts.needsReauth')
    expect(wrapper.get('.badge-danger').text()).toBe('admin.accounts.status.error')
    expect(wrapper.find('button[title="admin.accounts.schedulableDisabled"]').exists()).toBe(true)
    expect(listAccounts).toHaveBeenCalledTimes(1)
    expect(getById).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([
    ['anthropic', 'oauth'], ['anthropic', 'setup-token'], ['gemini', 'oauth']
  ])('updates %s %s usage on auto-refresh without force or unrelated probes', async (platform, type) => {
    vi.useFakeTimers()
    vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
    vi.spyOn(window, 'matchMedia').mockImplementation(() => ({
      matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn()
    }) as unknown as MediaQueryList)
    localStorage.setItem('account-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 5 }))
    const account = { ...listRow, platform, type }
    listAccounts.mockResolvedValue({ items: [account], total: 1, page: 1, page_size: 20, pages: 1 })
    const wrapper = mountView(true, false, true)
    await flushPromises()
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(getBatchUsage).toHaveBeenCalledTimes(1)
    expect(getBatchUsage).toHaveBeenCalledWith([42], false)

    const next = { ...account, extra: { session_window_utilization: 0.44, passive_usage_7d_utilization: 0.54 }, last_used_at: platform === 'gemini' ? '2026-11-16T10:00:00Z' : null }
    getBatchUsage.mockResolvedValue({ usage: { '42': { five_hour: { utilization: 44 }, seven_day: { utilization: 54 } } }, errors: {} })
    listWithEtag.mockResolvedValue({ notModified: false, etag: 'new', data: { items: [next], total: 1, pages: 1 } })
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(getBatchUsage).toHaveBeenCalledTimes(2)
    expect(getBatchUsage).toHaveBeenLastCalledWith([42], false)
    const cell = wrapper.findComponent({ name: 'AccountUsageCell' })
    expect(cell.props('account').last_used_at).toBe(next.last_used_at)
    expect(cell.props('batchedUsage').seven_day.utilization).toBe(54)
    cell.props('requestBatchedUsage')(cell.props('account'))
    await vi.advanceTimersByTimeAsync(1)
    expect(getBatchUsage).toHaveBeenCalledTimes(2)

    listWithEtag.mockResolvedValue({ notModified: false, etag: 'unrelated', data: { items: [{ ...next, updated_at: 'new', current_concurrency: 2, extra: { ...next.extra, unrelated: true } }], total: 1, pages: 1 } })
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(getBatchUsage).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('ignores a late usage batch from an older same-id snapshot', async () => {
    vi.useFakeTimers()
    vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
    vi.spyOn(window, 'matchMedia').mockImplementation(() => ({ matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() }) as unknown as MediaQueryList)
    localStorage.setItem('account-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 5 }))
    const account = { ...listRow, platform: 'anthropic', type: 'oauth' }
    listAccounts.mockResolvedValue({ items: [account], total: 1, page: 1, page_size: 20, pages: 1 })
    let finishOld!: (value: unknown) => void
    getBatchUsage.mockReturnValueOnce(new Promise(resolve => { finishOld = resolve }))
    const wrapper = mountView(true, false, true)
    await flushPromises()
    await vi.advanceTimersByTimeAsync(1)
    expect(getBatchUsage).toHaveBeenCalledTimes(1)
    const next = { ...account, last_used_at: '2026-11-21T10:00:00Z', extra: { passive_usage_7d_utilization: 0.54 } }
    listWithEtag.mockResolvedValue({ notModified: false, etag: 'newer', data: { items: [next], total: 1, pages: 1 } })
    getBatchUsage.mockResolvedValue({ usage: { '42': { seven_day: { utilization: 54 } } }, errors: {} })
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    const cell = wrapper.findComponent({ name: 'AccountUsageCell' })
    expect(cell.props('batchedUsage').seven_day.utilization).toBe(54)
    finishOld({ usage: { '42': { seven_day: { utilization: 99 } } }, errors: {} })
    await flushPromises()
    expect(cell.props('batchedUsage').seven_day.utilization).toBe(54)
    wrapper.unmount()
  })

  it('waits for full details and preserves configuration through a real editor save', async () => {
    let finishDetails!: (account: typeof fullAccount) => void
    getById.mockReturnValueOnce(new Promise((resolve) => { finishDetails = resolve }))
    const wrapper = mountView(true, true)
    await flushPromises()
    const edit = wrapper.findAll('button').find(button => button.text().includes('common.edit'))!
    await edit.trigger('click')
    await flushPromises()
    expect(wrapper.find('form#edit-account-form').exists()).toBe(false)
    finishDetails(fullAccount)
    await flushPromises()
    await wrapper.get('form#edit-account-form input[type="text"]').setValue('renamed account')
    await wrapper.get('form#edit-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(updateAccount).toHaveBeenCalledTimes(1)
    const [id, payload] = updateAccount.mock.calls[0]
    expect(id).toBe(42)
    expect(payload.name).toBe('renamed account')
    expect(payload.credentials.model_mapping).toEqual({ 'private-alias': 'gpt-6-astra' })
    expect(payload.extra.detail_only).toBe(true)
    expect(payload.group_ids).toEqual([7])
    wrapper.unmount()
  })

  it('keeps lite=1 on the initial list request', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(listAccounts).toHaveBeenCalledWith(
      1,
      20,
      expect.objectContaining({ lite: '1' }),
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
    wrapper.unmount()
  })

  it('restores platform and status in the first request and saves clearing without extra filters', async () => {
    localStorage.setItem('account-filter-values', JSON.stringify({ platform: 'openai', status: 'error' }))
    const wrapper = mountView()
    await flushPromises()
    expect(listAccounts.mock.calls[0][2]).toMatchObject({ platform: 'openai', status: 'error', search: '', group: '' })
    const filters = wrapper.findComponent(AccountTableFilters)
    filters.vm.$emit('update:filters', { ...filters.props('filters'), platform: '', status: 'active', search: 'not-persisted' })
    filters.vm.$emit('change')
    await flushPromises()
    expect(JSON.parse(localStorage.getItem('account-filter-values')!)).toEqual({ platform: '', status: 'active' })
    wrapper.unmount()
  })

  it('opens and filters when storage fails specifically for the saved account filters', async () => {
    const getItem = Storage.prototype.getItem
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(function (key) {
      if (key === 'account-filter-values') throw new Error('disabled')
      return getItem.call(this, key)
    })
    const wrapper = mountView()
    await flushPromises()
    expect(listAccounts.mock.calls[0][2]).toMatchObject({ platform: '', status: '' })
    const setItem = Storage.prototype.setItem
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(function (key, value) {
      if (key === 'account-filter-values') throw new Error('full')
      return setItem.call(this, key, value)
    })
    const filters = wrapper.findComponent(AccountTableFilters)
    filters.vm.$emit('update:filters', { ...filters.props('filters'), platform: 'grok' })
    filters.vm.$emit('change')
    await flushPromises()
    expect(filters.props('filters').platform).toBe('grok')
    wrapper.unmount()
  })

  it('returns to page one and clears selected accounts when remembered filters change', async () => {
    vi.useFakeTimers()
    listAccounts.mockResolvedValue({ items: [listRow], total: 100, page: 1, page_size: 20, pages: 5 })
    const wrapper = mountView()
    await flushPromises()
    wrapper.findComponent(Pagination).vm.$emit('update:page', 5)
    await flushPromises()
    expect(listAccounts.mock.lastCall?.[0]).toBe(5)
    const bulk = wrapper.findComponent(AccountBulkActionsBar)
    bulk.vm.$emit('select-page')
    await flushPromises()
    expect(bulk.props('selectedIds')).toEqual([42])
    const filters = wrapper.findComponent(AccountTableFilters)
    filters.vm.$emit('update:filters', { ...filters.props('filters'), platform: 'grok', status: 'active' })
    filters.vm.$emit('change')
    await vi.advanceTimersByTimeAsync(301)
    await flushPromises()
    expect(listAccounts.mock.lastCall?.[0]).toBe(1)
    expect(bulk.props('selectedIds')).toEqual([])
    expect(JSON.parse(localStorage.getItem('account-filter-values')!)).toEqual({ platform: 'grok', status: 'active' })
    wrapper.unmount()
  })

  it('maps group_ids through the group catalog for the table cell', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-test="account-groups"]').text()).toBe('codex')
    wrapper.unmount()
  })

  it('keeps the action menu open during internal scrolling but closes it on table scrolling', async () => {
    const wrapper = mountView(false)
    await flushPromises()

    const trigger = wrapper.findAll('button').find(button => button.text() === 'common.more')!
    await trigger.trigger('click')
    const menu = new DOMWrapper(document.body.querySelector('.action-menu-content')!)
    menu.element.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(wrapper.findComponent(AccountActionMenu).props('show')).toBe(true)

    menu.get('button').element.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(wrapper.findComponent(AccountActionMenu).props('show')).toBe(true)

    wrapper.getComponent(DataTableStub).element.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(wrapper.findComponent(AccountActionMenu).props('show')).toBe(false)
    wrapper.unmount()
  })

  it('keeps lite=1 on automatic ETag refreshes', async () => {
    vi.useFakeTimers()
    vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
    localStorage.setItem('account-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 5 }))
    const wrapper = mountView()
    await flushPromises()

    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()

    expect(listWithEtag).toHaveBeenCalledWith(
      1,
      20,
      expect.objectContaining({ lite: '1' }),
      expect.objectContaining({ etag: null })
    )
    wrapper.unmount()
  })

  it('loads the full account by id before opening edit, test, and stats actions', async () => {
    const wrapper = mountView()
    await flushPromises()

    const editButton = wrapper.findAll('button').find(button => button.text().includes('common.edit'))
    expect(editButton).toBeTruthy()
    await editButton!.trigger('click')
    await flushPromises()
    expect(getById).toHaveBeenCalledWith(42)
    expect(wrapper.get('[data-test="edit-account"]').text()).toBe('compact row')

    const menu = wrapper.findComponent(AccountActionMenu)
    menu.vm.$emit('test', listRow)
    await flushPromises()
    expect(getById).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-test="test-account"]').text()).toBe('compact row')

    menu.vm.$emit('stats', listRow)
    await flushPromises()
    expect(getById).toHaveBeenCalledTimes(3)
    expect(wrapper.get('[data-test="stats-account"]').text()).toBe('compact row')
    wrapper.unmount()
  })

  it('shows the warning and patches the account after a partial Antigravity refresh', async () => {
    refreshCredentials.mockResolvedValue({
      account: { ...fullAccount, name: 'refreshed account' },
      message: 'Token refreshed, but project_id is temporarily unavailable',
      warning: 'missing_project_id_temporary'
    })
    const wrapper = mountView(false)
    await flushPromises()

    wrapper.findComponent(AccountActionMenu).vm.$emit('refresh-token', listRow)
    await flushPromises()

    expect(refreshCredentials).toHaveBeenCalledWith(42)
    expect(wrapper.get('[data-account-name]').attributes('data-account-name')).toBe('refreshed account')
    expect(showWarning).toHaveBeenCalledWith('Token refreshed, but project_id is temporarily unavailable')
    wrapper.unmount()
  })

  it('shows an error and keeps the modal closed when detail loading fails', async () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    getById.mockRejectedValueOnce(new Error('detail failed'))
    const wrapper = mountView()
    await flushPromises()

    const editButton = wrapper.findAll('button').find(button => button.text().includes('common.edit'))
    await editButton!.trigger('click')
    await flushPromises()

    expect(showError).toHaveBeenCalledWith('detail failed')
    expect(wrapper.get('[data-test="edit-account"]').text()).toBe('')
    consoleError.mockRestore()
    wrapper.unmount()
  })
  it('keeps existing rows mounted and busy while a manual list refresh is pending', async () => {
    const wrapper = mountView()
    await flushPromises()
    const row = wrapper.get('[data-account-name="compact row"]').element
    let finish: (value: unknown) => void = () => {}
    listAccounts.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    await wrapper.get('[data-test="manual-refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.getComponent(DataTableStub).props('loading')).toBe(false)
    expect(wrapper.get('[data-account-name="compact row"]').element).toBe(row)
    expect(wrapper.find('[aria-busy="true"]').attributes()).toHaveProperty('inert')
    finish({ items: [{ ...listRow, name: 'updated row' }], total: 1, page: 1, page_size: 20, pages: 1 })
    await flushPromises()
    expect(wrapper.get('[data-account-name="updated row"]').element).toBe(row)
    expect(wrapper.find('[aria-busy="true"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('still shows initial loading when no rows are available', async () => {
    let finish: (value: unknown) => void = () => {}
    listAccounts.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.getComponent(DataTableStub).props('loading')).toBe(true)
    finish({ items: [listRow], total: 1, page: 1, page_size: 20, pages: 1 })
    await flushPromises()
    wrapper.unmount()
  })

})
