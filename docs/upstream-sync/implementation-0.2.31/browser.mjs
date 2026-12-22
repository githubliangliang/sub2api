import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import fs from 'node:fs'
import http from 'node:http'
import os from 'node:os'
import path from 'node:path'

const ROOT = process.cwd()
const DIST = path.join(ROOT, 'backend/internal/web/dist')

const mime = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
  '.webmanifest': 'application/manifest+json',
  '.json': 'application/json',
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://127.0.0.1')
  const p = url.pathname
  if (p.startsWith('/api/v1/')) {
    const user = {
      id: 1, email: 'fixture@example.test', role: 'admin', status: 'active',
      balance: 100, concurrency: 10, run_mode: 'simple',
    }
    let data = { items: [], total: 0, page: 1, page_size: 20, pages: 0 }
    if (p.endsWith('/settings/public')) {
      data = {
        site_name: 'Sub2API', run_mode: 'simple', registration_enabled: false,
        api_base_url: 'https://fixture.example.test', hidden_menu_keys: [],
        available_channels_enabled: true, channel_monitor_enabled: true,
        ops_monitoring_enabled: false, payment_enabled: false,
      }
    } else if (p.endsWith('/auth/me')) {
      data = user
    } else if (p.endsWith('/admin/settings')) {
      data = {
        site_name: 'Sub2API', run_mode: 'simple', totp_enabled: false,
        passkey_enabled: false, session_binding_enabled: false, step_up_enabled: false,
        custom_menu_items: [], hidden_menu_keys: [],
      }
    } else if (p.endsWith('/admin/usage/stats')) {
      data = { total_requests: 0, total_tokens: 0, total_cost: 0, total_actual_cost: 0 }
    } else if (p.endsWith('/admin/usage/models')) {
      data = ['gpt-6.3-astra', 'claude-opus-5-5']
    }
    res.writeHead(200, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ code: 0, message: 'ok', data }))
    return
  }
  if (p === '/health') {
    res.writeHead(200, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ status: 'ok' }))
    return
  }
  let file = path.join(DIST, p)
  if (!fs.existsSync(file) || fs.statSync(file).isDirectory()) {
    file = path.join(DIST, 'index.html')
  }
  res.writeHead(200, { 'Content-Type': mime[path.extname(file)] || 'application/octet-stream' })
  fs.createReadStream(file).pipe(res)
})

await new Promise((r) => server.listen(0, '127.0.0.1', r))
const base = `http://127.0.0.1:${server.address().port}`

const userDataDir = fs.mkdtempSync(path.join(os.tmpdir(), 'sub2api-chrome-031-'))
const chrome = spawn('/usr/bin/google-chrome', [
  '--headless=new',
  '--no-sandbox',
  '--disable-gpu',
  '--remote-debugging-port=0',
  `--user-data-dir=${userDataDir}`,
  'about:blank',
], { stdio: ['ignore', 'pipe', 'pipe'] })

const wsEndpoint = await new Promise((resolve, reject) => {
  let buf = ''
  const timer = setTimeout(() => reject(new Error('chrome startup timeout: ' + buf)), 15000)
  chrome.stderr.on('data', (chunk) => {
    buf += chunk.toString()
    const m = buf.match(/DevTools listening on (ws:\/\/[^\s]+)/)
    if (m) {
      clearTimeout(timer)
      resolve(m[1])
    }
  })
  chrome.on('exit', (code) => {
    clearTimeout(timer)
    reject(new Error(`chrome exited early (${code}): ${buf}`))
  })
})

const debugPort = new URL(wsEndpoint).port

async function cdpSession(targetWsUrl) {
  const ws = new WebSocket(targetWsUrl)
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej })
  let nextId = 1
  const pending = new Map()
  const listeners = new Map()
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data)
    if (msg.id && pending.has(msg.id)) {
      const { res, rej } = pending.get(msg.id)
      pending.delete(msg.id)
      if (msg.error) rej(new Error(msg.error.message))
      else res(msg.result)
    } else if (msg.method && listeners.has(msg.method)) {
      for (const fn of listeners.get(msg.method)) fn(msg.params)
    }
  }
  const send = (method, params = {}) => new Promise((res, rej) => {
    const id = nextId++
    pending.set(id, { res, rej })
    ws.send(JSON.stringify({ id, method, params }))
  })
  const on = (method, fn) => {
    if (!listeners.has(method)) listeners.set(method, [])
    listeners.get(method).push(fn)
  }
  return { send, on, close: () => ws.close() }
}

const results = []
try {
  // Verify manifest endpoint directly
  const mfResp = await fetch(`${base}/manifest.webmanifest`)
  assert.equal(mfResp.status, 200)
  const mfJson = await mfResp.json()
  assert.deepEqual(mfJson, { scope: '/', display: 'standalone' })

  const pages = await (await fetch(`http://127.0.0.1:${debugPort}/json/list`)).json()
  const target = pages.find((t) => t.type === 'page')
  const cdp = await cdpSession(target.webSocketDebuggerUrl)
  await cdp.send('Page.enable')
  await cdp.send('Runtime.enable')

  const exceptions = []
  cdp.on('Runtime.exceptionThrown', (p) => exceptions.push(p.exceptionDetails?.text || 'exception'))

  await cdp.send('Page.addScriptToEvaluateOnNewDocument', {
    source: `
      localStorage.setItem('sub2api_locale', 'en');
      localStorage.setItem('auth_token', 'test-token');
      localStorage.setItem('token_expires_at', String(Date.now() + 3600000));
      localStorage.setItem('user_guide_1_admin_v4_interactive', 'true');
      localStorage.setItem('admin_guide_1_admin_v4_interactive', 'true');
      localStorage.setItem('auth_user', JSON.stringify({
        id: 1, email: 'fixture@example.test', role: 'admin', status: 'active',
        balance: 100, concurrency: 10, run_mode: 'simple'
      }));
    `,
  })

  for (const [device, vp] of Object.entries({
    desktop: { width: 1440, height: 900, mobile: false },
    mobile: { width: 390, height: 700, mobile: true },
  })) {
    exceptions.length = 0
    await cdp.send('Emulation.setDeviceMetricsOverride', {
      width: vp.width, height: vp.height, deviceScaleFactor: 1, mobile: vp.mobile,
    })
    await cdp.send('Page.navigate', { url: `${base}/admin/usage` })
    await new Promise((r) => setTimeout(r, 2500))

    const evalRes = await cdp.send('Runtime.evaluate', {
      returnByValue: true,
      expression: `(() => {
        const links = [...document.querySelectorAll('aside a[href], nav a[href]')].map(a => a.getAttribute('href'));
        const manifest = document.querySelector('link[rel="manifest"]')?.getAttribute('href') || null;
        return {
          title: document.title,
          path: location.pathname,
          manifest,
          links,
          hasAvailableChannels: links.includes('/available-channels'),
          hasChannelMonitor: links.includes('/admin/channels/monitor'),
          hasDeadMonitor: links.includes('/monitor'),
          hasMenuMgmt: links.includes('/admin/menu'),
          hasDashboard: links.includes('/dashboard'),
          overflowX: document.documentElement.scrollWidth > window.innerWidth + 2,
        };
      })()`,
    })
    const info = evalRes.result.value
    assert.equal(info.manifest, '/manifest.webmanifest')
    assert.equal(info.hasAvailableChannels, true, `${device}: expected /available-channels in simple sidebar, got ${JSON.stringify(info.links)}`)
    assert.equal(info.hasChannelMonitor, true, `${device}: expected /admin/channels/monitor in simple sidebar, got ${JSON.stringify(info.links)}`)
    assert.equal(info.hasDeadMonitor, false, `${device}: must NOT contain dead /monitor link`)
    assert.equal(info.hasMenuMgmt, true, `${device}: must preserve /admin/menu`)
    assert.equal(info.hasDashboard, true, `${device}: must preserve /dashboard`)
    assert.deepEqual(exceptions, [], `${device}: unexpected runtime exceptions`)

    const shot = await cdp.send('Page.captureScreenshot', { format: 'png' })
    fs.writeFileSync(`docs/upstream-sync/implementation-0.2.31/browser-${device}.png`, Buffer.from(shot.data, 'base64'))
    results.push({ device, viewport: vp, ...info, exceptions: [...exceptions] })
  }
  cdp.close()
  fs.writeFileSync('docs/upstream-sync/implementation-0.2.31/browser.json', JSON.stringify(results, null, 2) + '\n')
  console.log(JSON.stringify(results, null, 2))
} finally {
  chrome.kill('SIGTERM')
  await new Promise((r) => server.close(r))
  fs.rmSync(userDataDir, { recursive: true, force: true })
}
