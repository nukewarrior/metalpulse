/* UI contract smoke test. No Mac, update server, LAN port, or installed app needed. */
const { chromium } = require('playwright');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');

async function test(browser) {
  const page = await browser.newPage({ locale: 'zh-CN' });
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.toString()));
  let admin = true, paired = false, idle = false, configured, installCount = 0;
  const release = { current: 'v0.1.0', latest: 'v0.2.0', channel: 'stable', source: 'test/repo', verified_updates: true,
    notes: '<img src=x onerror=alert(1)>', state: 'available', auto_check: true, auto_download: false };
  function samples(seconds = 0) {
    const at = new Date(Date.now() - seconds*1000).toISOString();
    return {
      game: idle ? {active:false,at} : {at,active:true,name:'Demo',backend:'Metal',pid:23,width:1920,height:1080,
        fps:80-seconds,avg_fps:75,frame_ms:12.5,gpu_ms:9.75,detail:'Synthetic, not real'},
      system: { at,cpu_pct:54, gpu_pct:80, memory_used_bytes:11408506880, memory_total_bytes:17179869184,
        cpu_temp_c:69,cpu_w:15,cpu_mhz:3500,gpu_temp_c:73,gpu_w:19,gpu_mhz:1200,fan_rpm:2100,system_w:38 }
    };
  }
  await page.addInitScript(() => {
    // Use the HTTP fallback here; the Go service tests exercise socket transport.
    window.WebSocket = undefined;
  });
  await page.route('**/*', async route => {
    const request = route.request(), url = new URL(request.url()), key = url.pathname;
    if (url.origin !== 'http://metalpulse.test') {errors.push('External request: '+url.origin);return route.abort();}
    const send = (json,status=200) => route.fulfill({json,status});
    if (key === '/api/status') return send({version:'v0.1.0',demo:true,admin,clients:1,lan:true});
    if (key === '/api/pair') {
      paired = request.postDataJSON().code === '012345';
      return send({paired},paired?200:401);
    }
    if (key.startsWith('/api/')&&!admin&&!paired) return send({error:'pair'},401);
    if (key === '/api/history') return send({game:[samples(2).game,samples(1).game],system:[samples(2).system]});
    if (key === '/api/game') return send(samples().game);
    if (key === '/api/system') return send(samples().system);
    if (key.startsWith('/api/update')&&!admin) return send({error:'local only'},403);
    if (key === '/api/update') return send(release);
    if (key === '/api/update/install') {
      assert.equal(request.postDataJSON().confirm,true);
      installCount++; return send({},202);
    }
    if (key === '/api/update/config') {
      configured=request.postDataJSON();Object.assign(release,configured);return send({},202);
    }
    const file = {'/assets/style.css':'style.css','/assets/mark.svg':'mark.svg','/assets/app.js':'app.js'}[key] || 'index.html';
    return route.fulfill({path:path.join(__dirname,'..','assets',file),
      headers:{'Content-Security-Policy':"default-src 'self'; frame-ancestors 'none'; base-uri 'none'"}});
  });
  const go = part=>page.goto('http://metalpulse.test/'+part);
  await go('auto');
  await page.waitForFunction(()=>document.querySelector('#value').textContent==='80');
  assert.equal(await page.textContent('#low'),'—');
  assert.equal(await page.textContent('#cpuMain'),'54');
  assert.equal(await page.textContent('#transport'),'HTTP');
  for (const [width,height] of [[534,320],[800,480],[1024,768],[1366,768],[375,812]]) {
    await page.setViewportSize({width,height});
    await page.evaluate(()=>window.dispatchEvent(new Event('resize')));
    const rect = await page.evaluate(()=>({
      width:document.documentElement.scrollWidth,
      footer:document.getElementById('detail').getBoundingClientRect().bottom,
      graph:document.getElementById('plot').clientHeight,
      card:document.getElementById('cards').getBoundingClientRect().bottom
    }));
    assert.ok(rect.width<=width,JSON.stringify({width,height,rect}));
    assert.ok(rect.graph>=45,JSON.stringify({width,height,rect}));
    if(height<=480)assert.ok(Math.max(rect.footer,rect.card)<=height+1,JSON.stringify({width,height,rect}));
    if(process.env.MP_SCREENSHOTS){
      fs.mkdirSync(process.env.MP_SCREENSHOTS,{recursive:true});
      await page.screenshot({path:path.join(process.env.MP_SCREENSHOTS,'game-'+width+'.png'),fullPage:true});
    }
  }
  await page.locator('#switch button').nth(1).click();
  assert.equal(await page.textContent('#chartName'),'GPU 耗时');
  idle=true;
  await page.waitForSelector('#monitor.idle');
  await page.waitForFunction(()=>/^\d\d:\d\d:\d\d$/.test(document.getElementById('value').textContent));
  idle=false;
  await page.waitForSelector('#monitor.game');
  await go('system');
  await page.locator('#switch select').selectOption('gpu_temp_c');
  await page.waitForFunction(()=>document.getElementById('chartName').textContent==='73.0 °C');
  await go('settings');
  await page.waitForSelector('#settings');
  assert.equal(await page.locator('#notes img').count(),0);
  assert.equal(await page.textContent('#notes'),release.notes);
  await page.check('#autoDownload');await page.click('#save');
  await page.waitForFunction(()=>document.querySelector('#saved').textContent.length>0);
  assert.equal(configured.auto_download,true);
  await page.click('#install');await page.click('#cancel');assert.equal(installCount,0);
  await page.click('#install');
  await Promise.all([page.waitForResponse(resp=>resp.url().endsWith('/api/update/install')&&resp.status()===202),page.click('#doInstall')]);
  assert.equal(installCount,1);
  admin=false;
  await go('game');await page.fill('#code','999999');await page.click('#pairButton');
  await page.waitForFunction(()=>document.querySelector('#pairErr').textContent.length>0);
  await page.fill('#code','012345');await page.click('#pairButton');
  await page.waitForSelector('#monitor.game');
  await go('settings');await page.waitForSelector('#lock');
  assert.ok(await page.isHidden('#install'));assert.ok(await page.isHidden('#pairTools'));
  assert.deepEqual(errors,[]);
  console.log('Dashboard: layout, polling, auto mode, settings, confirmation, untrusted notes, and pairing OK.');
}
(async()=>{
  const browser=await chromium.launch({headless:true,executablePath:process.env.MP_CHROMIUM||undefined});
  try { await test(browser); } finally { await browser.close(); }
})().catch(e=>{console.error(e);process.exitCode=1;});
