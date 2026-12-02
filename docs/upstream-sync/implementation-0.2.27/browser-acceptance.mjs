import assert from 'node:assert/strict'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { createRequire } from 'node:module'
import { chromium } from '/tmp/sub2api-023-browser/node_modules/playwright/index.mjs'

const ROOT = path.resolve(path.dirname(new URL(import.meta.url).pathname), '../../..')
const DIST = path.join(ROOT, 'backend/internal/web/dist')
const require = createRequire(import.meta.url)
const XLSX = require(path.join(ROOT, 'frontend/node_modules/xlsx'))

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.ico': 'image/x-icon',
  '.json': 'application/json; charset=utf-8',
  '.woff2': 'font/woff2',
}

const server = http.createServer((req, res) => {
  const urlPath = new URL(req.url, 'http://127.0.0.1').pathname
  let filePath = path.join(DIST, urlPath === '/' ? 'index.html' : urlPath)
  if (!fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) {
    filePath = path.join(DIST, 'index.html')
  }
  const ext = path.extname(filePath)
  res.writeHead(200, { 'Content-Type': MIME[ext] || 'application/octet-stream' })
  fs.createReadStream(filePath).pipe(res)
})

await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
const baseUrl = `http://127.0.0.1:${server.address().port}`
const browser = await chromium.launch({
  executablePath: '/usr/bin/google-chrome',
  headless: true,
  args: ['--no-sandbox'],
})

const summary = { base_url: baseUrl, devices: {} }

try {
  for (const [device, viewport] of Object.entries({
    desktop: { width: 1440, height: 900 },
    mobile: { width: 390, height: 700 },
  })) {
    const context = await browser.newContext({
      viewport,
      locale: 'en-US',
      acceptDownloads: true,
      isMobile: device === 'mobile',
      hasTouch: device === 'mobile',
    })
    await context.addInitScript(() => {
      localStorage.setItem('sub2api_locale', 'en')
      localStorage.setItem('admin_guide_1_admin_v4_interactive', 'true')
      localStorage.setItem('user_guide_1_admin_v4_interactive', 'true')
      localStorage.setItem('auth_token', 'browser-acceptance-token')
      localStorage.setItem('token_expires_at', String(Date.now() + 3600 * 1000))
      localStorage.setItem(
        'auth_user',
        JSON.stringify({
          id: 1,
          email: 'admin@example.test',
          username: 'admin',
          role: 'admin',
          status: 'active',
          balance: 100,
          concurrency: 10,
          run_mode: 'standard',
        }),
      )
    })

    let keysUsageShouldFail = true
    let userStatsShouldFail = false
    let createAccountPayloads = []

    await context.route('**/api/v1/**', async (route) => {
      const req = route.request()
      const url = new URL(req.url())
      const p = url.pathname
      const method = req.method()
      const ok = (data) => route.fulfill({ status: 200, json: { code: 0, message: 'ok', data } })

      if (p.endsWith('/settings/public')) {
        return ok({
          site_name: 'Sub2API',
          run_mode: 'standard',
          registration_enabled: false,
          email_verify_enabled: false,
          turnstile_enabled: false,
          api_base_url: 'https://gateway.example.test',
          user_error_view_enabled: true,
          hidden_menu_keys: [],
        })
      }
      if (p.endsWith('/auth/me')) {
        return ok({
          id: 1,
          email: 'admin@example.test',
          username: 'admin',
          role: 'admin',
          status: 'active',
          balance: 100,
          concurrency: 10,
          run_mode: 'standard',
        })
      }
      if (p.endsWith('/keys') && method === 'GET') {
        return ok({
          items: [
            {
              id: 101,
              user_id: 1,
              name: 'Codex Key',
              key: 'sk-codex-browser-test',
              group_id: 11,
              group: { id: 11, name: 'OpenAI Group', platform: 'openai', rate_multiplier: 1, subscription_type: 'standard' },
              status: 'active',
              quota: 0,
              quota_used: 0,
              created_at: '2026-12-02T00:00:00Z',
            },
          ],
          total: 1,
          page: 1,
          page_size: 20,
          pages: 1,
        })
      }
      if (p.endsWith('/groups/rates')) {
        return ok({})
      }
      if (p.endsWith('/subscriptions/active')) {
        return ok([])
      }
      if (p.endsWith('/announcements')) {
        return ok({ items: [], total: 0 })
      }
      if (p.endsWith('/groups/available')) {
        return ok([{ id: 11, name: 'OpenAI Group', platform: 'openai', rate_multiplier: 1 }])
      }
      if (p.endsWith('/usage/dashboard/api-keys-usage')) {
        if (keysUsageShouldFail) {
          return route.fulfill({ status: 500, json: { code: 500, message: 'stats down' } })
        }
        return ok({ stats: { 101: { api_key_id: 101, today_actual_cost: 0, total_actual_cost: 12 } } })
      }
      if (p.endsWith('/usage/stats')) {
        if (userStatsShouldFail) {
          return route.fulfill({ status: 500, json: { code: 500, message: 'stats timeout' } })
        }
        return ok({
          total_requests: 1,
          total_input_tokens: 100,
          total_output_tokens: 50,
          total_cache_tokens: 0,
          total_tokens: 150,
          total_cost: 0.08,
          total_actual_cost: 0.08,
          average_duration_ms: 120,
        })
      }
      if (p.endsWith('/usage') || p.endsWith('/admin/usage')) {
        return ok({
          items: [
            {
              id: 501,
              created_at: '2026-12-02T10:00:00Z',
              user: { id: 1, email: 'admin@example.test' },
              api_key: { id: 101, name: 'Codex Key' },
              account: { id: 7, name: 'Acc-1' },
              group: { id: 11, name: 'OpenAI Group' },
              model: 'gpt-5.6-sol',
              upstream_model: 'gpt-5.6-sol',
              input_tokens: 100,
              output_tokens: 50,
              cache_read_tokens: 0,
              cache_creation_tokens: 0,
              input_cost: 0.001,
              output_cost: 0.002,
              image_input_cost: 0.02,
              image_output_cost: 0.12,
              cache_read_cost: 0,
              cache_creation_cost: 0,
              rate_multiplier: 1,
              account_rate_multiplier: 1,
              total_cost: 0.143,
              actual_cost: 0.143,
              duration_ms: 420,
              request_id: 'req-027',
            },
          ],
          total: 1,
          page: 1,
          page_size: 20,
          pages: 1,
        })
      }
      if (p.endsWith('/admin/usage/stats')) {
        return ok({
          total_requests: 1,
          total_input_tokens: 100,
          total_output_tokens: 50,
          total_cache_tokens: 0,
          total_tokens: 150,
          total_cost: 0.143,
          total_actual_cost: 0.143,
          total_account_cost: 0.143,
          average_duration_ms: 420,
        })
      }
      if (p.endsWith('/admin/accounts') && method === 'POST') {
        createAccountPayloads.push(req.postDataJSON())
        return ok({ id: 99, platform: 'antigravity', type: 'oauth', name: 'AG RT' })
      }
      if (p.endsWith('/admin/antigravity/oauth/refresh-token') || p.endsWith('/admin/antigravity/refresh-token')) {
        return ok({ access_token: 'ag-access-token', expires_at: Math.floor(Date.now() / 1000) + 3600 })
      }
      if (p.includes('/admin/accounts/antigravity/default-model-mapping')) {
        return ok([])
      }
      if (p.includes('/admin/tls-fingerprint-profiles')) {
        return ok([])
      }
      if (p.includes('/admin/accounts/check-mixed-channel-risk')) {
        return ok({ has_risk: false })
      }
      if (p.endsWith('/admin/accounts') && method === 'GET') {
        return ok({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
      }
      if (p.includes('/admin/groups')) {
        return ok({ items: [{ id: 11, name: 'OpenAI Group', platform: 'openai' }], total: 1, page: 1, page_size: 100, pages: 1 })
      }
      if (p.includes('/admin/proxies')) {
        return ok({ items: [], total: 0, page: 1, page_size: 100, pages: 0 })
      }
      if (p.includes('/admin/settings')) {
        return ok({ enabled: false, providers: [] })
      }
      if (p.includes('/models') || p.includes('/model-stats') || p.includes('/dashboard/')) {
        return ok({ items: [], models: [], trend: [], groups: [], endpoints: [] })
      }
      return ok({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    })

    const page = await context.newPage()
    const pageErrors = []
    page.on('pageerror', (err) => pageErrors.push(err.message))

    // 1. S08 KeysView unavailable dash + recovery & F10 UseKeyModal Codex config
    await page.goto(`${baseUrl}/keys`, { waitUntil: 'networkidle' })
    await page.waitForSelector('text=Codex Key', { timeout: 10000 })
    // Verify unavailable dash when usage stats failed
    await page.waitForFunction(() => document.body.innerText.includes('—') && !document.body.innerText.includes('$0.0000'), { timeout: 10000 })
    // Switch to working stats and click refresh
    keysUsageShouldFail = false
    const refreshBtn = page.locator('button[title="Refresh"], button:has-text("Refresh")').first()
    await refreshBtn.click()
    await page.waitForFunction(() => document.body.innerText.includes('$12.0000'), { timeout: 10000 })

    // Open UseKeyModal (F10)
    const useBtn = page.locator('button[title*="Use"], button:has-text("Use")').first()
    await useBtn.click()
    await page.waitForSelector('pre code', { timeout: 10000 })
    const codexTab = page.locator('button:has-text("Codex")').first()
    if (await codexTab.count()) {
      await codexTab.click()
    }
    await page.waitForFunction(() => {
      const codes = Array.from(document.querySelectorAll('pre code')).map((n) => n.textContent || '')
      return codes.some((t) => t.includes('[sandbox_workspace_write]') && t.includes('network_access = true'))
    }, { timeout: 10000 })
    const codexConfigs = await page.locator('pre code').allTextContents()
    const toml = codexConfigs.find((t) => t.includes('[sandbox_workspace_write]'))
    assert.ok(toml, 'missing [sandbox_workspace_write] in rendered Codex config.toml')
    assert.ok(!toml.includes('disable_response_storage'), 'must not contain disable_response_storage')
    assert.ok(!toml.includes('windows_wsl_setup_acknowledged'), 'must not contain windows_wsl_setup_acknowledged')
    assert.ok(!/^network_access = "enabled"$/m.test(toml), 'must not contain legacy network_access = "enabled"')

    // 2. S08 User UsageView unavailable banner when stats fail
    userStatsShouldFail = true
    await page.goto(`${baseUrl}/usage`, { waitUntil: 'networkidle' })
    await page.waitForSelector('[role="status"]', { timeout: 10000 })
    const statusText = await page.locator('[role="status"]').first().textContent()
    assert.match(statusText || '', /Usage statistics unavailable/i)

    // 3. F12 Admin UsageView Excel export produces real .xlsx with numeric cost columns + image costs
    await page.goto(`${baseUrl}/admin/usage`, { waitUntil: 'networkidle' })
    await page.waitForSelector('text=gpt-5.6-sol', { timeout: 10000 })
    const exportBtn = page.locator('button:has-text("Export")').first()
    const [download] = await Promise.all([
      page.waitForEvent('download', { timeout: 15000 }),
      exportBtn.click(),
    ])
    const dlPath = await download.path()
    const wb = XLSX.readFile(dlPath)
    const sheet = wb.Sheets[wb.SheetNames[0]]
    const rows = XLSX.utils.sheet_to_json(sheet, { header: 1 })
    const headers = rows[0]
    const dataRow = rows[1]
    assert.ok(headers.includes('Image Input Cost'), `missing Image Input Cost in ${JSON.stringify(headers)}`)
    assert.ok(headers.includes('Image Output Cost'), `missing Image Output Cost in ${JSON.stringify(headers)}`)
    for (const [col, want] of [
      ['Input Cost', 0.001],
      ['Output Cost', 0.002],
      ['Image Input Cost', 0.02],
      ['Image Output Cost', 0.12],
      ['Cache Read Cost', 0],
      ['Cache Creation Cost', 0],
    ]) {
      const idx = headers.indexOf(col)
      assert.ok(idx >= 0, `missing column ${col}`)
      assert.equal(typeof dataRow[idx], 'number', `column ${col} should be number, got ${typeof dataRow[idx]}`)
      assert.equal(dataRow[idx], want)
    }

    // 4. F11 Admin Accounts CreateAccountModal Antigravity RT import preserves mixed_scheduling extra
    createAccountPayloads = []
    await page.goto(`${baseUrl}/admin/accounts`, { waitUntil: 'networkidle' })
    const dismissTour = async () => {
      const closeBtn = page.locator('.driver-popover-close-btn').first()
      if (await closeBtn.isVisible().catch(() => false)) {
        await closeBtn.click()
      }
    }
    await dismissTour()
    const createBtn = page.locator('button[data-tour="accounts-create-btn"], button:has-text("Add Account"), button:has-text("Create Account")').first()
    await createBtn.click()
    await page.waitForSelector('[data-tour="account-form-name"]', { timeout: 10000 })
    await dismissTour()
    const agBtn = page.locator('button:has-text("Antigravity")').first()
    await agBtn.click()
    await page.locator('[data-tour="account-form-name"]').fill('Antigravity Browser RT')
    const mixedCheckbox = page.locator('label:has-text("Use in /v1/messages") input[type="checkbox"]').first()
    await mixedCheckbox.check()
    await page.locator('#create-account-form button[type="submit"], button:has-text("Next")').first().click()
    await dismissTour()
    const rtRadio = page.locator('input[type="radio"][value="refresh_token"]').first()
    await rtRadio.waitFor({ timeout: 10000 })
    await dismissTour()
    await rtRadio.check()
    const rtTextarea = page.locator('textarea').last()
    await rtTextarea.fill('1//browser-refresh-token-one')
    const importBtn = page.locator('button.btn.btn-primary.w-full').first()
    await importBtn.click()
    await page.waitForTimeout(600)
    assert.equal(createAccountPayloads.length, 1, `expected 1 account create POST, got ${createAccountPayloads.length}`)
    assert.equal(createAccountPayloads[0]?.extra?.mixed_scheduling, true, `expected mixed_scheduling=true in extra, got ${JSON.stringify(createAccountPayloads[0]?.extra)}`)

    assert.deepEqual(pageErrors, [], `unexpected pageerrors on ${device}: ${pageErrors.join('; ')}`)
    summary.devices[device] = {
      viewport,
      keys_unavailable_dash_and_recovery: true,
      codex_config_toml_clean: true,
      user_usage_unavailable_status: true,
      admin_excel_numeric_image_costs: true,
      antigravity_rt_import_extra_preserved: true,
      page_errors: pageErrors.length,
    }
    await context.close()
  }
} finally {
  await browser.close()
  server.close()
}

fs.writeFileSync(
  path.join(ROOT, 'docs/upstream-sync/implementation-0.2.27/browser-acceptance.json'),
  JSON.stringify(summary, null, 2) + '\n',
)
console.log(JSON.stringify(summary, null, 2))
