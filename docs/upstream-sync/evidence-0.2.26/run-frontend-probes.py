#!/usr/bin/env python3
"""Add test-only temporary files, retain exact sources/output, always remove them."""
from pathlib import Path
import subprocess, json, time

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
additions = {
 'frontend/src/components/auth/__tests__/PendingOAuthCreateAccountForm.spec.ts': '''
  it('intake026 keeps verification available with global email verification disabled', async () => {
    getPublicSettings.mockResolvedValue({ email_verify_enabled: false, turnstile_enabled: false })
    const wrapper = mount(PendingOAuthCreateAccountForm, {
      props: { testIdPrefix: 'intake026', initialEmail: 'user@example.test', isSubmitting: false },
      global: { stubs: { TurnstileWidget: true } }
    })
    try {
      await flushPromises()
      expect(wrapper.find('[data-testid="intake026-create-account-verify-code"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="intake026-create-account-send-code"]').exists()).toBe(true)
    } finally { wrapper.unmount() }
  })
''',
 'frontend/src/utils/__tests__/accountUsageRefresh.spec.ts': '''
  it('intake026 refreshes Gemini quota after the canonical tier changes', () => {
    const before = { id: 101, platform: 'gemini', type: 'oauth', credentials: { oauth_type: 'code_assist', tier_id: 'free-tier' }, extra: {} } as any
    const after = { ...before, credentials: { ...before.credentials, tier_id: 'standard-tier' } }
    expect(buildAccountUsageRefreshKey(after)).not.toBe(buildAccountUsageRefreshKey(before))
  })
''',
 'frontend/src/components/account/__tests__/UsageProgressBar.spec.ts': '''
  it('intake026 preserves a small nonzero quota percentage', () => {
    const wrapper = mount(UsageProgressBar, {
      props: { label: 'Gemini', utilization: 0.1234, precisePercent: true, color: 'indigo' } as any
    })
    try { expect(wrapper.text()).toContain('0.12%') } finally { wrapper.unmount() }
  })
''',
 'frontend/src/views/admin/ops/components/__tests__/OpsErrorDetailModal.spec.ts': '''
  it('intake026 shows both the requester and the upstream account', async () => {
    mocks.getRequestErrorDetail.mockResolvedValue({
      id: 26, created_at: '2026-11-28T00:00:00Z', phase: 'upstream', error_owner: 'provider', type: 'upstream_error',
      message: 'synthetic', resolved: false, status_code: 502, upstream_status_code: 429,
      user_id: 26, user_email: 'requester@example.test', account_id: 27, account_name: 'provider-account'
    })
    const wrapper = shallowMount(OpsErrorDetailModal, {
      props: { show: true, errorId: 26, errorType: 'request' },
      global: { stubs: { BaseDialog: { template: '<div><slot /></div>' }, Icon: true } }
    })
    try {
      await flushPromises()
      expect(wrapper.text()).toContain('requester@example.test')
      expect(wrapper.text()).toContain('provider-account')
    } finally { wrapper.unmount() }
  })
'''
}
temporary = []
try:
 for relative, addition in additions.items():
  original = ROOT / relative
  target = original.with_name('Intake026.assessment.spec.ts')
  assert not target.exists()
  source = original.read_text()
  position = source.rfind('})')
  assert position >= 0
  source = source[:position] + addition + source[position:]
  retained = OUT / 'probes' / (original.stem + '.ts.txt')
  retained.write_text(source)
  target.write_text(source)
  temporary.append(target)
 command = ['rtk','proxy','pnpm','exec','vitest','run',*[str(p.relative_to(ROOT/'frontend')) for p in temporary],'-t','intake026']
 started = time.time()
 result = subprocess.run(command,cwd=ROOT/'frontend',stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 (OUT/'frontend-probes.log').write_bytes(result.stdout)
 summary = {'command':command,'seconds':round(time.time()-started,3),'exit_code':result.returncode,'temporary_files':[str(p.relative_to(ROOT)) for p in temporary]}
 (OUT/'frontend-probes.json').write_text(json.dumps(summary,indent=2)+'\n')
 print(json.dumps(summary))
 print(result.stdout.decode(errors='replace')[-7500:])
finally:
 for target in temporary: target.unlink(missing_ok=True)
