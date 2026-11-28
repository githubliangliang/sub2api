import assert from 'node:assert/strict'
import { chromium } from '/tmp/sub2api-023-browser/node_modules/playwright/index.mjs'
const browser = await chromium.launch({ executablePath: '/usr/bin/google-chrome', headless: true, args: ['--no-sandbox'] })
const website = process.env.PORT026_URL || 'http://127.0.0.1:43626'
const results = []
const matches = (node, regex) => node.textContent().then(value => assert.match(value, regex))
try {
  for (const [device, viewport] of Object.entries({ desktop: { width: 1440, height: 900 }, mobile: { width: 390, height: 700 } })) {
    const context = await browser.newContext({ viewport, colorScheme: 'dark', locale: 'en-US', isMobile: device === 'mobile', hasTouch: device === 'mobile' })
    await context.addInitScript(() => localStorage.setItem('sub2api_locale', 'en'))
    const page = await context.newPage()
    const errors = []
    page.on('pageerror', error => errors.push(error.message))
    let settingsEmail = false, rejectCode = false, pendingEmail = 'port026@example.test'
    const bodies = []
    await context.route('**/api/v1/**', async route => {
      const request = route.request(), path = new URL(request.url()).pathname
      let data = {}, status = 200
      if (path.endsWith('/settings/public')) data = { email_verify_enabled: settingsEmail, site_name: 'Portal', registration_enabled: true, invitation_code_enabled: true, run_mode: 'standard' }
      else if (path.endsWith('/auth/oauth/pending/exchange')) data = { auth_result: 'pending_session', step: 'create_account', email: pendingEmail }
      else if (path.endsWith('/auth/oauth/pending/send-verify-code')) {
        bodies.push({ path, body: request.postDataJSON() })
        data = { countdown: 30 }
      } else if (path.endsWith('/auth/oauth/pending/create-account')) {
        bodies.push({ path, body: request.postDataJSON() })
        if (rejectCode) status = 400
        else data = { step: 'bind_login', email: pendingEmail }
      } else if (path.endsWith('/request-errors/12')) data = { request_id: 'request-fixture', phase: 'upstream', error_owner: 'provider', user_email: 'requester@example.test', account_name: 'fixture-provider', status_code: 502, error_body: '{"same":1}', upstream_error_detail: '{"same":1}', created_at: '2026-11-28T12:00:00Z' }
      else if (path.endsWith('/upstream-errors/12')) data = { request_id: 'upstream-fixture', phase: 'upstream', error_owner: 'provider', account_id: 971, status_code: 429, created_at: '2026-11-28T12:00:00Z' }
      else if (path.endsWith('/request-errors/12/upstream-errors')) data = { items: [] }
      return route.fulfill({ status, json: { code: status === 200 ? 0 : status, message: status === 200 ? 'ok' : 'Incorrect verification code', data } })
    })
    await page.goto(website + '/port026-browser-local.html')
    const tooltips = page.locator('[role="tooltip"]:visible')
    const getBox = async () => {
      await tooltips.waitFor()
      await page.waitForFunction(() => {
        const el = Array.from(document.querySelectorAll('[role="tooltip"]')).find(node => {
          const style = getComputedStyle(node)
          return style.display !== 'none' && style.visibility !== 'hidden'
        })
        if (!el) return false
        const rect = el.getBoundingClientRect()
        const { clientWidth, clientHeight } = document.documentElement
        return rect.left >= 7 && rect.top >= 7 && rect.right <= clientWidth - 7 && rect.bottom <= clientHeight - 7
      }, { timeout: 5000 })
      const box = await tooltips.boundingBox()
      const size = await page.evaluate(() => ({ width: document.documentElement.clientWidth, height: document.documentElement.clientHeight }))
      assert.ok(box.x >= 7 && box.y >= 7 && box.x + box.width <= size.width - 7 && box.y + box.height <= size.height - 7, JSON.stringify({ box, size }))
      return box
    }
    for (const edge of ['top-left', 'top-right', 'bottom-left', 'bottom-right']) {
      console.error(device, edge)
      const trigger = page.getByTestId(edge)
      await trigger.focus()
      const box = await getBox()
      const anchor = await trigger.boundingBox()
      assert.ok(edge.startsWith('top') ? box.y > anchor.y : box.y < anchor.y)
      assert.equal(await tooltips.evaluate(e => getComputedStyle(e).position), 'fixed')
      assert.equal(await tooltips.evaluate(e => e.parentElement === document.body), true)
      assert.equal(await tooltips.evaluate(e => getComputedStyle(e).backgroundColor), 'rgb(31, 41, 55)')
      await page.keyboard.press('Escape')
      await tooltips.waitFor({ state: 'hidden' })
    }
    await page.getByTestId('top-right').focus()
    await getBox()
    await page.setViewportSize({ width: viewport.width - 45, height: viewport.height - 35 })
    await getBox()
    await page.keyboard.press('Escape')
    await page.getByTestId('nested').getByRole('button').click()
    const before = await getBox()
    await page.getByTestId('scroller').evaluate(el => { el.scrollTop = 38 })
    await page.waitForFunction(y => Math.abs(document.querySelector('[role=tooltip]:not([style*="display: none"])').getBoundingClientRect().top - y) > 20, before.y)
    await tooltips.getByRole('button', { name: 'Close' }).click()
    await tooltips.waitFor({ state: 'hidden' })
    await page.getByTestId('top-left').focus()
    await getBox()
    await page.getByTestId('remove').evaluate(node => node.click())
    await tooltips.waitFor({ state: 'hidden' })
    assert.equal(await page.getByTestId('top-left').count(), 0)
    const quota = page.getByTestId('quota')
    await matches(quota, /0\.12%/)
    await matches(quota, /<100%/)
    assert.equal(await quota.locator('.gap-1').first().evaluate(row => {
      const [label, bar] = Array.from(row.children, child => child.getBoundingClientRect())
      return label.right < bar.left && label.width > 32
    }), true)
    await page.getByText('Cache: 34', { exact: true }).focus()
    await getBox()
    await page.keyboard.press('Escape')
    await page.locator('[aria-label="Cost Breakdown"], [aria-label="Cost Details"]').focus()
    await getBox()
    await page.keyboard.press('Escape')
    for (const type of ['request', 'upstream']) {
      await page.getByTestId(`ops-${type}`).click()
      const modal = page.locator('[role="dialog"]:visible')
      await modal.getByText(type + '-fixture', { exact: true }).waitFor()
      if (type === 'request') {
        await modal.getByText('requester@example.test').waitFor()
        await modal.getByText('fixture-provider').waitFor()
        assert.equal(await modal.locator('pre').count(), 1)
      } else {
        await modal.getByText('971', { exact: true }).waitFor()
        assert.equal(await modal.getByText('requester@example.test').count(), 0)
      }
      await modal.getByTestId('error-detail-back-to-list').click()
      await modal.waitFor({ state: 'hidden' })
    }
    for (const provider of ['linuxdo', 'oidc']) {
      settingsEmail = provider === 'oidc'
      rejectCode = true
      await page.goto(website + `/auth/${provider}/callback`)
      const p = suffix => page.getByTestId(`${provider}-create-account-${suffix}`)
      await p('send-code').click()
      await p('password').fill('synthetic-password')
      await p('verify-code').fill('123456')
      await p('invitation-code').fill('TEST-INVITE')
      await p('submit').click()
      await page.getByText('Incorrect verification code').first().waitFor()
      const send = bodies.at(-2), submit = bodies.at(-1)
      assert.equal(send.body.email, pendingEmail)
      assert.equal(submit.body.verify_code, '123456')
      assert.equal(submit.body.invitation_code, 'TEST-INVITE')
      rejectCode = false
      await p('submit').click()
      await page.getByTestId(`${provider}-bind-login-email`).waitFor()
    }
    assert.deepEqual(errors, [])
    results.push({ device, tooltipEdges: 4, resize: true, nestedScroll: true, dark: true, cleanup: true, usageStatsAndCost: true, quota: true, ops: 2, oauth: 2, calls: bodies.map(({ path, body }) => ({ path, code: body.verify_code, invitation: body.invitation_code })) })
    await context.close()
  }
  console.log(JSON.stringify(results, null, 2))
} finally {
  await browser.close()
}
