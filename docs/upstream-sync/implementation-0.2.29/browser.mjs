import assert from 'node:assert/strict'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { chromium } from '/tmp/sub2api-023-browser/node_modules/playwright/index.mjs'
const ROOT = process.cwd()
const DIST = path.join(ROOT, 'backend/internal/web/dist')
const server = http.createServer((req,res)=>{
 const url = new URL(req.url,'http://127.0.0.1');let file=path.join(DIST,url.pathname)
 if(!fs.existsSync(file)||fs.statSync(file).isDirectory())file=path.join(DIST,'index.html')
 const mime={'.html':'text/html','.js':'application/javascript','.css':'text/css','.svg':'image/svg+xml','.woff2':'font/woff2'}
 res.writeHead(200,{'Content-Type':mime[path.extname(file)]||'application/octet-stream'});fs.createReadStream(file).pipe(res)
})
await new Promise(r=>server.listen(0,'127.0.0.1',r))
const base=`http://127.0.0.1:${server.address().port}`
const browser=await chromium.launch({executablePath:'/usr/bin/google-chrome',headless:true,args:['--no-sandbox']})
const results=[]
try {
 for(const [device,viewport] of Object.entries({desktop:{width:1440,height:900},mobile:{width:390,height:700}})) {
  const ctx=await browser.newContext({viewport,isMobile:device==='mobile',hasTouch:device==='mobile',locale:'en-US'})
  await ctx.addInitScript(()=>{
   localStorage.setItem('sub2api_locale','en');localStorage.setItem('auth_token','test-token');localStorage.setItem('token_expires_at',String(Date.now()+3600000));
   localStorage.setItem('user_guide_1_admin_v4_interactive','true');localStorage.setItem('admin_guide_1_admin_v4_interactive','true');
   localStorage.setItem('auth_user',JSON.stringify({id:1,email:'fixture@example.test',role:'admin',status:'active',balance:100,concurrency:10,run_mode:'standard'}))
  })
  await ctx.route('**/api/v1/**',route=>{
   const p=new URL(route.request().url()).pathname
   const user={id:1,email:'fixture@example.test',role:'admin',status:'active',balance:100,concurrency:10,run_mode:'standard'}
   const group={id:11,name:'OpenAI',platform:'openai',rate_multiplier:1,subscription_type:'standard'}
   let data={items:[],total:0,page:1,page_size:20,pages:0}
   if(p.endsWith('/settings/public'))data={site_name:'Sub2API',run_mode:'standard',registration_enabled:false,api_base_url:'https://fixture.example.test',hidden_menu_keys:[]}
   else if(p.endsWith('/auth/me'))data=user
   else if(p.endsWith('/keys'))data={items:[{id:101,user_id:1,name:'Astra Key',key:'sk-test-fixture',group_id:11,group,status:'active',quota:0,quota_used:0,created_at:'2026-12-12T00:00:00Z'}],total:1,page:1,page_size:20,pages:1}
   else if(p.endsWith('/groups/available'))data=[group]
   else if(p.endsWith('/groups/rates'))data={}
   else if(p.endsWith('/subscriptions/active'))data=[]
   else if(p.includes('api-keys-usage'))data={stats:{101:{api_key_id:101,today_actual_cost:0,total_actual_cost:0}}}
   return route.fulfill({status:200,json:{code:0,message:'ok',data}})
  })
  const page=await ctx.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message))
  await page.goto(base+'/keys',{waitUntil:'networkidle'})
  await page.getByText('Astra Key',{exact:true}).first().waitFor()
  await page.locator('button[title*="Use"],button:has-text("Use")').first().click()
  await page.locator('button:has-text("OpenCode")').first().click()
  await page.waitForFunction(()=>[...document.querySelectorAll('pre code')].some(e=>e.textContent.includes('gpt-6.3-astra')))
  const codes=await page.locator('pre code').allTextContents();const raw=codes.find(c=>c.includes('gpt-6.3-astra'));const config=JSON.parse(raw)
  const model=config.provider.openai.models['gpt-6.3-astra']
  assert.deepEqual(model.limit,{context:1050000,output:128000});assert.deepEqual(Object.keys(model.variants),['low','medium','high','xhigh','max']);assert.equal(model.name,'GPT-6.3 Astra')
  assert.deepEqual(errors,[]);await page.screenshot({path:`docs/upstream-sync/implementation-0.2.29/browser-${device}.png`,fullPage:true})
  results.push({device,viewport,model,pageerrors:errors});await ctx.close()
 }
 fs.writeFileSync('docs/upstream-sync/implementation-0.2.29/browser.json',JSON.stringify(results,null,2))
} finally {await browser.close();await new Promise(r=>server.close(r))}
