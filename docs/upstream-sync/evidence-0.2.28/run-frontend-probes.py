#!/usr/bin/env python3
"""Add test-only temporary frontend probe files, retain exact sources/output, always remove them."""
import json
from pathlib import Path
import subprocess
import time

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
PROBES_DIR = OUT / "probes"
PROBES_DIR.mkdir(exist_ok=True)

temp_specs = {
    "frontend/src/api/__tests__/intake028_codex.probe.spec.ts": """import { describe, expect, it } from 'vitest'
import { buildCodexModelsManifestUrl } from '../codex'

describe('intake028 F04 codex manifest url', () => {
  it('intake028 F04 emits format=codex when clientVersion is omitted', () => {
    const url = buildCodexModelsManifestUrl('https://example.com/v1')
    expect(url).toBe('https://example.com/v1/models?format=codex')
  })

  it('intake028 F04 control preserves explicit clientVersion', () => {
    const url = buildCodexModelsManifestUrl('https://example.com/v1', '0.167.0')
    expect(url).toBe('https://example.com/v1/models?client_version=0.167.0')
  })
})
""",
    "frontend/src/components/user/__tests__/intake028_mobile_layout.probe.spec.ts": """import { describe, expect, it, vi } from 'vitest'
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
""",
}

# Reuse existing AccountUsageCell.spec.ts mocks into a standalone temp sibling probe for S11
ag_spec_src = (ROOT / "frontend/src/components/account/__tests__/AccountUsageCell.spec.ts").read_text()
ag_idx = ag_spec_src.rfind("})")
assert ag_idx != -1
ag_probe_body = """
  it('intake028 S11 distinguishes access_token_expired from generic usageQueryFailed on Antigravity', async () => {
    getUsage.mockResolvedValueOnce({
      updated_at: null,
      error_code: 'access_token_expired',
      error: 'Access token expired',
      needs_reauth: false
    })
    const wrapper = mount(AccountUsageCell, {
      props: { account: makeAccount({ id: 9233, platform: 'antigravity', type: 'oauth' }) },
      global: { stubs: { OpenAIQuotaResetCell: { template: '<span />' } } }
    })
    try {
      await flushPromises()
      expect(wrapper.text()).toContain('admin.accounts.accessTokenExpired')
    } finally {
      wrapper.unmount()
    }
  })
"""
temp_specs["frontend/src/components/account/__tests__/intake028_antigravity_auth.probe.spec.ts"] = (
    ag_spec_src[:ag_idx] + ag_probe_body + ag_spec_src[ag_idx:]
)

# Reuse existing UsersView.spec.ts mocks into a standalone temp sibling probe for S12
users_spec_src = (ROOT / "frontend/src/views/admin/__tests__/UsersView.spec.ts").read_text()
u_idx = users_spec_src.rfind("})")
assert u_idx != -1
users_probe_body = """
  it('intake028 S12 sends usage_total sort_by to backend API instead of local-only sorting', async () => {
    listUsers.mockClear()
    const wrapper = mount(UsersView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
          DataTable: {
            props: ['columns', 'data', 'serverSideSort', 'defaultSortKey'],
            emits: ['sort'],
            template: '<div><button data-test="sort-usage" @click="$emit(\\'sort\\', \\'usage\\', \\'desc\\')">sort</button></div>'
          },
          Pagination: true,
          Select: true,
          BaseDialog: true,
          ConfirmDialog: true,
          CreateUserModal: true,
          EditUserModal: true,
          UserApiKeysModal: true,
          UserAllowedGroupsModal: true,
          UserBalanceModal: true,
          UserAttributesConfigModal: true,
          UserBulkEditLimitsModal: true,
          PlatformUsageBreakdown: true,
          GroupReplaceModal: true,
          Icon: true,
          Teleport: true
        }
      }
    })
    try {
      await flushPromises()
      const initialCalls = listUsers.mock.calls.length
      await wrapper.get('[data-test="sort-usage"]').trigger('click')
      await flushPromises()
      const newCalls = listUsers.mock.calls.slice(initialCalls)
      expect(newCalls.length).toBeGreaterThan(0)
      const lastParams = newCalls[newCalls.length - 1]?.[3] ?? {}
      expect(String(lastParams.sort_by ?? '')).toMatch(/^usage_/)
    } finally {
      wrapper.unmount()
    }
  })
"""
temp_specs["frontend/src/views/admin/__tests__/intake028_users_sort.probe.spec.ts"] = (
    users_spec_src[:u_idx] + users_probe_body + users_spec_src[u_idx:]
)

created = []
started = time.time()
try:
    for rel, content in temp_specs.items():
        (PROBES_DIR / Path(rel).name).write_text(content)
        target = ROOT / rel
        target.write_text(content)
        created.append(rel)

    cmd = [
        "rtk", "proxy", "pnpm", "exec", "vitest", "run",
        "-t", "intake028",
        *[rel.removeprefix("frontend/") for rel in created],
    ]
    proc = subprocess.run(
        cmd,
        cwd=ROOT / "frontend",
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
    )
    (OUT / "frontend-probes.log").write_bytes(proc.stdout)
    out_text = proc.stdout.decode(errors="replace")
    meta = {
        "command": cmd,
        "exit_code": proc.returncode,
        "seconds": round(time.time() - started, 3),
        "temporary_files": created,
        "saved_sources": [f"probes/{Path(r).name}" for r in created],
    }
    (OUT / "frontend-probes.json").write_text(json.dumps(meta, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps(meta, ensure_ascii=False, indent=2))
    print(out_text[-3500:])
finally:
    for rel in created:
        p = ROOT / rel
        if p.exists():
            p.unlink()
