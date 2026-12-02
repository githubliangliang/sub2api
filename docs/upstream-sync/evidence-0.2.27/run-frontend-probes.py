#!/usr/bin/env python3
"""Add test-only temporary frontend probe files, retain exact sources/output, always remove them."""
import json
from pathlib import Path
import subprocess
import time

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]

probes = [
    (
        "frontend/src/components/keys/__tests__/UseKeyModal.spec.ts",
        None,
        """
  it('intake027 F10 generates Codex config without removed keys and with sandbox_workspace_write', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai',
      },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
          Icon: { template: '<span />' },
        },
      },
    })
    try {
      const tab = wrapper.findAll('button').find((b) => b.text().trim() === 'keys.useKeyModal.cliTabs.codexCli')
      expect(tab).toBeDefined()
      await tab!.trigger('click')
      await nextTick()
      const configToml = wrapper.findAll('pre code').map((c) => c.text()).find((t) => t.includes('model_provider = "OpenAI"'))!
      expect(configToml).not.toContain('disable_response_storage')
      expect(configToml).not.toContain('windows_wsl_setup_acknowledged')
      expect(configToml).not.toMatch(/^network_access = "enabled"$/m)
      expect(configToml).toContain('[sandbox_workspace_write]\\nnetwork_access = true')
    } finally {
      wrapper.unmount()
    }
  })
""",
    ),
    (
        "frontend/src/components/account/__tests__/CreateAccountModal.spec.ts",
        (
            "createOpenAICodexPAT: createOpenAICodexPATMock,",
            "createOpenAICodexPAT: createOpenAICodexPATMock,\n    },\n    antigravity: {\n      refreshAntigravityToken: vi.fn().mockResolvedValue({ access_token: 'intake027-access-token' }),",
        ),
        """
  it('intake027 F11 preserves Antigravity extra options on refresh token import', async () => {
    const wrapper = mountModal()
    try {
      await selectButtonByText(wrapper, 'Antigravity')
      await wrapper.get('[data-tour="account-form-name"]').setValue('Antigravity RT')
      const mixedLabel = wrapper.findAll('label').find((l) => l.text() === 'admin.accounts.mixedScheduling')
      expect(mixedLabel).toBeDefined()
      await mixedLabel!.get('input').setValue(true)
      await wrapper.get('#create-account-form').trigger('submit.prevent')
      await flushPromises()
      wrapper.getComponent(OAuthAuthorizationFlowStub).vm.$emit('validate-refresh-token', 'rt-one')
      await flushPromises()
      expect(createAccountMock).toHaveBeenCalledTimes(1)
      expect(createAccountMock.mock.calls[0]?.[0]?.extra).toMatchObject({ mixed_scheduling: true })
    } finally {
      wrapper.unmount()
    }
  })
""",
    ),
    (
        "frontend/src/views/admin/__tests__/UsageView.spec.ts",
        None,
        """
  it('intake027 F12 exports numeric cost columns including image costs', async () => {
    aoaToSheet.mockClear()
    sheetAddAoa.mockClear()
    exportList.mockResolvedValueOnce({
      items: [
        { input_cost: 0.001, output_cost: 0.002, image_input_cost: 0.02, image_output_cost: 0.12, cache_read_cost: 0, cache_creation_cost: 0, total_cost: 0.143 },
      ],
      total: 1,
    })
    const wrapper = mountRouteFilteredUsageView()
    try {
      await flushPromises()
      await (wrapper.vm as any).exportToExcel()
      const headers = aoaToSheet.mock.calls[0][0][0]
      const rows = sheetAddAoa.mock.calls[0][1]
      expect(headers).toContain('usage.imageInputCost')
      expect(headers).toContain('usage.imageOutputCost')
      const inputIdx = headers.indexOf('admin.usage.inputCost')
      expect(typeof rows[0][inputIdx]).toBe('number')
    } finally {
      wrapper.unmount()
    }
  })
""",
    ),
    (
        "frontend/src/views/user/__tests__/KeysView.spec.ts",
        None,
        """
  it('intake027 S08 displays unavailable dash instead of $0.0000 when usage stats fail', async () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    getDashboardApiKeysUsage.mockRejectedValueOnce(new Error('network error'))
    const wrapper = await mountView()
    try {
      const usageText = wrapper.get('[data-test="usage"]').text()
      expect(usageText).not.toContain('$')
      expect(usageText).toContain('—')
    } finally {
      consoleError.mockRestore()
      wrapper.unmount()
    }
  })
""",
    ),
]

temporary = []
try:
    for relative, patch_pair, addition in probes:
        original = ROOT / relative
        target = original.with_name(f"Intake027.{original.stem}.spec.ts")
        assert not target.exists(), target
        source = original.read_text()
        if patch_pair is not None:
            old, new = patch_pair
            assert old in source, (relative, old)
            # Replace only the block carefully: handle the closing brace
            if "antigravity:" in new:
                old_block = "      syncUpstreamModels: syncUpstreamModelsMock,\n    },"
                assert old_block in source, relative
                source = source.replace(old_block, "      syncUpstreamModels: syncUpstreamModelsMock,\n    },\n    antigravity: {\n      refreshAntigravityToken: vi.fn().mockResolvedValue({ access_token: 'intake027-access-token' }),\n    },", 1)
                source = source.replace(
                    "emits: ['import-codex-session', 'import-codex-pat'],",
                    "emits: ['import-codex-session', 'import-codex-pat', 'validate-refresh-token'],",
                    1,
                )
        pos = source.rfind("})")
        assert pos >= 0, relative
        source = source[:pos] + addition + source[pos:]
        (OUT / "probes" / (original.stem + ".ts.txt")).write_text(source)
        target.write_text(source)
        temporary.append(target)

    command = [
        "rtk", "proxy", "pnpm", "exec", "vitest", "run",
        *[str(p.relative_to(ROOT / "frontend")) for p in temporary],
        "-t", "intake027",
    ]
    started = time.time()
    result = subprocess.run(command, cwd=ROOT / "frontend", stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    (OUT / "frontend-probes.log").write_bytes(result.stdout)
    summary = {
        "command": command,
        "seconds": round(time.time() - started, 3),
        "exit_code": result.returncode,
        "temporary_files": [str(p.relative_to(ROOT)) for p in temporary],
    }
    (OUT / "frontend-probes.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps(summary))
    print(result.stdout.decode(errors="replace")[-5000:])
finally:
    for target in temporary:
        target.unlink(missing_ok=True)
