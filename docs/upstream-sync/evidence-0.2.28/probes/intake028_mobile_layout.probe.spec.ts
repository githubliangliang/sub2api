import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlatformUsageBreakdown from '../PlatformUsageBreakdown.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k: string) => k })
}))

describe('intake028 F13 mobile platform usage breakdown', () => {
  it('intake028 F13 renders clickable toggle button with aria-expanded for touch tooltip', () => {
    const wrapper = mount(PlatformUsageBreakdown, {
      props: {
        today: 1,
        total: 2,
        byPlatform: [
          { platform: 'openai', today_actual_cost: 1, total_actual_cost: 2 } as any
        ]
      },
      global: {
        stubs: { Icon: { template: '<span class="icon-stub" />' } }
      }
    })
    try {
      expect(wrapper.text()).toContain('$1.0000')
      const btn = wrapper.find('button[aria-expanded]')
      expect(btn.exists()).toBe(true)
    } finally {
      wrapper.unmount()
    }
  })

  it('intake028 F13 control renders totals when no platform breakdown exists', () => {
    const wrapper = mount(PlatformUsageBreakdown, {
      props: { today: 0.5, total: 1.5, byPlatform: [] },
      global: { stubs: { Icon: { template: '<span />' } } }
    })
    try {
      expect(wrapper.text()).toContain('$0.5000')
      expect(wrapper.text()).toContain('$1.5000')
    } finally {
      wrapper.unmount()
    }
  })
})
