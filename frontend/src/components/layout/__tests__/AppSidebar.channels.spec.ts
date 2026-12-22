import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import AppSidebar from '../AppSidebar.vue'

const auth = reactive({ isAdmin: true, isSimpleMode: true })
const app = reactive<{
  sidebarScrollTop: number
  sidebarCollapsed: boolean
  mobileOpen: boolean
  backendModeEnabled: boolean
  publicSettingsLoaded: boolean
  cachedPublicSettings: {
    available_channels_enabled: boolean
    channel_monitor_enabled: boolean
    hidden_menu_keys?: string[]
  }
}>({
  sidebarScrollTop: 0,
  sidebarCollapsed: false,
  mobileOpen: false,
  backendModeEnabled: false,
  publicSettingsLoaded: true,
  cachedPublicSettings: {
    available_channels_enabled: true,
    channel_monitor_enabled: true,
    hidden_menu_keys: []
  }
})
const adminSettings = reactive<{
  customMenuItems: Array<{ id: string; label: string; visibility: string; sort_order: number; icon_svg?: string }>
  hiddenMenuKeys: string[]
  opsMonitoringEnabled: boolean
  fetch: ReturnType<typeof vi.fn>
}>({
  customMenuItems: [],
  hiddenMenuKeys: [],
  opsMonitoringEnabled: false,
  fetch: vi.fn()
})

vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => adminSettings }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => adminSettings
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/admin/channels/monitor' }),
  useRouter: () => ({})
}))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))

enableAutoUnmount(afterEach)

function renderLinks() {
  const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
  return () => wrapper.findAllComponents(RouterLinkStub).map((link) => link.props('to'))
}

describe('channel navigation', () => {
  beforeEach(() => {
    auth.isAdmin = true
    auth.isSimpleMode = true
    app.cachedPublicSettings = {
      available_channels_enabled: true,
      channel_monitor_enabled: true,
      hidden_menu_keys: []
    }
    adminSettings.hiddenMenuKeys = []
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it.each([true, false])('honors local channel switches independently in simple mode without dead /monitor link (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    const links = renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
    expect(links()).not.toContain('/admin/channels/pricing')
    expect(links()).not.toContain('/subscriptions')
    if (isAdmin) {
      expect(links()).toContain('/dashboard')
      expect(links()).toContain('/keys')
      expect(links()).toContain('/admin/menu')
      expect(links()).toContain('/admin/settings')
    }

    app.cachedPublicSettings.channel_monitor_enabled = false
    await nextTick()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links()).not.toContain('/admin/channels/monitor')

    app.cachedPublicSettings = {
      available_channels_enabled: false,
      channel_monitor_enabled: true,
      hidden_menu_keys: []
    }
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
  })

  it('still respects hidden_menu_keys in simple mode', async () => {
    auth.isAdmin = true
    auth.isSimpleMode = true
    const links = renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).toContain('/admin/channels/monitor')

    adminSettings.hiddenMenuKeys = ['/available-channels', '/admin/channels/monitor']
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).not.toContain('/admin/channels/monitor')
    expect(links()).toContain('/admin/menu')
    expect(links()).toContain('/admin/settings')
  })

  it('keeps one copy of each local valid channel link in the full admin sidebar', () => {
    auth.isSimpleMode = false
    const links = renderLinks()
    for (const path of ['/available-channels', '/admin/channels/monitor', '/admin/channels/pricing']) {
      expect(links().filter((link) => link === path)).toHaveLength(1)
    }
    expect(links()).not.toContain('/monitor')
  })
})
