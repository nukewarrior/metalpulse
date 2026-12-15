/* UI contract smoke test. No Mac, update server, LAN port, or installed app needed. */
const { chromium } = require('playwright');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');

async function nativeHUD(page) {
  await page.click('[data-hud-preset="native"]');
  const gear = page.locator('#nativePresetGear'), dock = page.locator('#nativePresetDock');
  const stage = page.locator('#nativeHudStage');
  assert.equal(await stage.getAttribute('data-layout'), 'default');
  assert.ok(await page.isVisible('body.hud-focus #nativeHudStage'));
  assert.ok(await page.isHidden('.metal-primary-grid'));
  assert.equal(await stage.locator('img').count(), 0, 'game names must render as text');
  assert.equal(parseFloat(await page.textContent('#nativeFps')), 80);
  assert.equal(parseFloat(await page.textContent('#nativeGpu')), 9.75);
  assert.equal(parseFloat(await page.textContent('#nativeFrameInterval')), 12.5);

  await gear.hover();
  await dock.waitFor({state:'visible'});
  assert.equal(await gear.getAttribute('aria-expanded'), 'true');
  assert.equal(await dock.locator('[data-native-layout]').count(), 4);
  await page.mouse.move(1,1);
  await dock.waitFor({state:'hidden'});
  await gear.hover();
  await dock.waitFor({state:'visible'});
  await page.keyboard.press('Escape');
  assert.ok(await dock.isHidden() && await stage.isVisible());
  assert.ok(await page.isHidden('#overview'), 'first Escape should dismiss only the gear menu');
  await page.mouse.move(1,1);
  await gear.press('Enter');
  await dock.waitFor({state:'visible'});
  await page.keyboard.press('Home');
  await page.keyboard.press('Enter');
  assert.equal(await stage.locator('[data-native-metric]:visible').count(), 1);
  assert.ok(await page.isVisible('#nativeFps') && await page.isHidden('#nativeGpu'));
  assert.equal(await gear.getAttribute('aria-expanded'), 'false');

  for (const layout of ['default','rich','full']) {
    await gear.hover();
    const option = dock.locator('[data-native-layout="'+layout+'"]');
    await option.click();
    assert.equal(await stage.getAttribute('data-layout'), layout);
    assert.equal(await option.getAttribute('aria-pressed'), 'true');
    assert.ok(await dock.isHidden());
    assert.ok(await page.isVisible('#nativeGpu'));
    assert.equal(await page.isVisible('#nativeShaders'), layout !== 'default');
    assert.equal(await stage.locator('[data-native-metric]:visible').count(), {default:9,rich:5,full:23}[layout]);
  }
  // A snapshot average is not a per-frame distribution.
  assert.equal(await page.textContent('#nativeSampleCount'), '—');
  assert.ok(await page.isVisible('#nativeHistogramEmpty'));
  assert.equal(await page.textContent('#nativeMemory'), '— / —', 'system memory is not app or Metal memory');
  assert.equal(await page.textContent('#nativeMetalCpu'), '—');
  assert.match(await page.textContent('#nativeTimelineNote'), /采样/);
  for (const [width,height] of [[1440,900],[800,480],[534,320],[375,812]]) {
    await page.setViewportSize({width,height});
    await page.evaluate(()=>window.dispatchEvent(new Event('resize')));
    const bounds = await stage.evaluate(el => {
      const r = el.getBoundingClientRect();
      const clipped = [...document.querySelectorAll('[data-native-metric], #nativePresetGear, #nativeHudStage canvas, [data-hud-preset], #hudWakeLockBtn, #hudFocusBtn')]
        .filter(node => {
          const b = node.getBoundingClientRect();
          return b.width && b.height && (b.left < -1 || b.top < -1 || b.right > innerWidth+1 || b.bottom > innerHeight+1);
        }).map(node => node.id || node.dataset.nativeMetric || node.dataset.hudPreset);
      return {width:r.width, bottom:r.bottom, clipped, sw:document.documentElement.scrollWidth, sh:document.documentElement.scrollHeight};
    });
    const diag = JSON.stringify({width,height,bounds});
    assert.ok(bounds.sw <= width+1 && bounds.sh <= height+1, diag);
    assert.ok(bounds.width >= width*0.85 && bounds.bottom >= height*0.90, diag);
    assert.deepEqual(bounds.clipped, [], diag);
    if(process.env.MP_SCREENSHOTS) await page.screenshot({path:path.join(process.env.MP_SCREENSHOTS,'native-full-'+width+'.png')});
  }
  await page.setViewportSize({width:1440,height:900});
}

async function wakeLockTest(page, revoke) {
  // Use real secure/insecure origins; only mock the OS grant and lifecycle.
  await page.addInitScript(() => {
    const state = window.wakeTest = {requests:0, releases:0, outcome:'grant'};
    state.visibility = value => {
      Object.defineProperty(document,'visibilityState',{value,configurable:true});
      document.dispatchEvent(new Event('visibilitychange'));
    };
    const api = {async request(type) {
      if(type !== 'screen') throw new TypeError(type);
      state.requests++;
      if(state.outcome==='deny') throw new DOMException('blocked','NotAllowedError');
      if(state.outcome==='pending') await new Promise(resolve=>{state.finish=resolve;});
      const lock = state.lock = new EventTarget();
      lock.released=false;
      lock.release = async () => {
        if(lock.released)return;
        state.releases++;lock.released=true;
        lock.dispatchEvent(new Event('release'));
      };
      return lock;
    }};
    Object.defineProperty(navigator,'wakeLock',{get:()=>state.outcome==='missing'?undefined:api});
  });
  await page.goto('https://metalpulse.test/game');
  const top = page.locator('#wakeLockBtn'), hud = page.locator('#hudWakeLockBtn');
  const pressed = async on => {
    for(const button of [top,hud]) assert.equal(await button.getAttribute('aria-pressed'),String(on));
  };
  const counts = async (requests,releases) => assert.deepEqual(
    await page.evaluate(()=>[wakeTest.requests,wakeTest.releases]),[requests,releases]);
  await top.waitFor({state:'visible'});
  await counts(0,0);
  await top.click();await pressed(true);
  await page.click('[data-hud-preset="native"]');
  assert.ok(await top.isHidden()&&await hud.isVisible());
  await hud.click();await pressed(false);await counts(1,1);
  await hud.click();await pressed(true);
  await page.evaluate(()=>wakeTest.visibility('hidden'));
  await pressed(false);await counts(2,2);
  await page.evaluate(()=>{wakeTest.visibility('visible'); window.dispatchEvent(new Event('pageshow'));});
  await pressed(true);await counts(3,2);
  await page.evaluate(()=>window.dispatchEvent(new Event('pagehide')));
  await pressed(false);await counts(3,3);
  await page.evaluate(()=>window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true})));
  await pressed(true);await counts(4,3);
  await page.evaluate(()=>wakeTest.lock.release());
  await page.waitForFunction(()=>wakeTest.requests===5);
  await pressed(true);
  await page.evaluate(()=>wakeTest.lock.release());
  await pressed(false);await counts(5,5);
  assert.match(await page.textContent('#wakeNotice'),/系统已关闭/);
  await page.keyboard.press('Escape');
  assert.ok(await page.isHidden('#wakeNotice')&&await hud.isVisible());
  await page.evaluate(()=>{wakeTest.outcome='pending';});
  await hud.click();await pressed(false);await counts(6,5);
  await hud.click();await page.evaluate(()=>wakeTest.finish());
  await pressed(false);await counts(6,6);
  for(const [outcome,reason] of [['deny',/未允许/],['missing',/不支持/]]) {
    await page.evaluate(o=>{wakeTest.outcome=o;},outcome);
    await hud.click();await pressed(false);
    assert.match(await page.textContent('#wakeNotice'),reason);
    await page.click('#wakeDismiss');
  }
  await counts(7,6);
  await page.evaluate(()=>{wakeTest.outcome='grant';});
  await hud.click();await pressed(true);
  await page.goto('https://metalpulse.test/system');
  await top.waitFor({state:'visible'});await pressed(true);await counts(1,0);
  revoke();
  await page.waitForSelector('#pair');
  await counts(1,1);await pressed(false);
  assert.ok(await top.isHidden());
  assert.equal(await page.evaluate(()=>sessionStorage.getItem('metalpulse.awake')),null);
  console.log('Screen wake lock: secure origins, HUD, cancellation, release, lifecycle and pairing OK.');
}

async function test(browser) {
  const page = await browser.newPage({ locale: 'zh-CN' });
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('console', m => {if(m.type()==='error'&&/content.security.policy|refused to/i.test(m.text()))errors.push(m.text());});
  page.on('pageerror', error => errors.push(error.toString()));
  let demo = true, admin = true, paired = false, idle = false, configured, installCount = 0;
  let histogram;
  const release = { current: 'v0.1.0', latest: 'v0.2.0', channel: 'stable', source: 'test/repo', verified_updates: true,
    notes: '<img src=x onerror=alert(1)>', state: 'available', auto_check: true, auto_download: false };
  function samples(seconds = 0) {
    const at = new Date(Date.now() - seconds*1000).toISOString();
    return {
      game: idle ? {active:false,at} : {at,active:true,name:'<img src=x onerror=alert(1)>',backend:'Metal',layer:'Display',hud:{presented_frames:77,gpu_total_ms:19,interval_min_ms:8},runtime_seconds:123,pid:23,width:1920,height:1080,
        fps:80-seconds,avg_fps:75,frame_ms:12.5,gpu_ms:9.75,frame_histogram:histogram,detail:'Synthetic, not real'},
      system: { at,cpu_pct:54,cpu_cores_pct:[0,54],network_rx_bps:1600000,disk_write_bps:0, gpu_pct:80, memory_used_bytes:11408506880, memory_total_bytes:17179869184,
        cpu_temp_c:69,cpu_w:15,cpu_mhz:3500,gpu_temp_c:73,gpu_w:19,gpu_mhz:1200,fan_rpm:2100,system_w:38 }
    };
  }
  await page.addInitScript(() => {
    // Use the HTTP fallback here; the Go service tests exercise socket transport.
    window.WebSocket = undefined;
  });
  await page.route('**/*', async route => {
    const request = route.request(), url = new URL(request.url()), key = url.pathname;
    if (!['http://metalpulse.test','https://metalpulse.test'].includes(url.origin)) {errors.push('External request: '+url.origin);return route.abort();}
    const send = (json,status=200) => route.fulfill({json,status});
    if (key === '/api/status') return send({version:'v0.1.0',demo,admin,clients:1,lan:true});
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
  await page.waitForFunction(()=>document.querySelector('#transport').textContent==='HTTP');
  await page.click('#wakeLockBtn');
  assert.match(await page.textContent('#wakeNotice'),/HTTPS.*自动锁定/);
  assert.equal(await page.getAttribute('#wakeLockBtn','aria-pressed'),'false');
  await page.click('#wakeDismiss');
  assert.ok(await page.isHidden('#wakeNotice'));
  assert.equal(await page.textContent('#metalFps'),'80.0');
  assert.equal(await page.textContent('#metalLowFps'),'—');
  assert.equal(await page.textContent('#cpuValue'),'54.0');
  assert.equal(await page.textContent('#diskWrite'),'0 B/s');
  assert.equal(await page.textContent('#downloadValue'),'1.6 MB/s');
  assert.equal(await page.locator('#metalGameName img').count(),0);
  for (const [width,height] of [[534,320],[800,480],[1024,768],[1366,768],[375,812],[320,568]]) {
    await page.setViewportSize({width,height});
    await page.evaluate(()=>window.dispatchEvent(new Event('resize')));
    const rect = await page.evaluate(()=>({
      width:document.documentElement.scrollWidth,
      height:document.documentElement.scrollHeight,
      graph:document.getElementById('metalFpsChart').clientHeight,
      preset:document.getElementById('metalhud').dataset.preset,
      btnWidths:[...document.querySelectorAll('.preset-btn')].map(x=>x.getBoundingClientRect().width)
    }));
    assert.ok(rect.width<=width,JSON.stringify({width,height,rect}));
    assert.ok(rect.btnWidths.every(w=>w>=94),JSON.stringify({width,height,rect}));
    if(height<=480){
      assert.ok(rect.height<=height+1,JSON.stringify({width,height,rect}));
      assert.equal(rect.preset,'touch');
      assert.ok(await page.isVisible('#hudFeed'));
    }else{
      assert.equal(rect.preset,'gaming');
      assert.ok(rect.graph>=45,JSON.stringify({width,height,rect}));
    }
    if(process.env.MP_SCREENSHOTS){
      fs.mkdirSync(process.env.MP_SCREENSHOTS,{recursive:true});
      await page.screenshot({path:path.join(process.env.MP_SCREENSHOTS,'game-'+width+'.png'),fullPage:true});
    }
  }
  await page.setViewportSize({width:1440,height:900});
  for (const name of ['overlay','touch','gaming','debug']) {
    await page.locator('[data-hud-preset="'+name+'"]').click();
    assert.equal(await page.getAttribute('#metalhud','data-preset'),name);
    assert.equal(await page.isVisible('#debugFields'),name==='debug');
    assert.equal(await page.isVisible('#metalFpsChart'),name==='gaming'||name==='debug');
    if (name==='touch') {
      assert.ok(await page.isHidden('#overview'));
      await page.click('#hudFocusBtn');
    }
  }
  assert.equal(await page.textContent('#debug_layer'),'Display');
  assert.equal(await page.textContent('#debug_gpu_total_ms'),'19.00 ms');
  assert.equal(await page.textContent('#debug_runtime_seconds'),'00:02:03');
  assert.equal(await page.textContent('#debug_cpu_ms'),'—');
  await page.click('#hudFocusBtn');
  assert.ok(await page.isHidden('#overview'));
  await page.click('[data-metric="gpu_ms"]');
  assert.equal(await page.textContent('#modalTitle'),'GPU 耗时');
  assert.equal(await page.textContent('#modalValue'),'9.8 ms');
  await Promise.all([
    page.waitForResponse(r=>r.url().includes('/api/history?seconds=3600&limit=240')),
    page.click('#modalRanges [data-seconds="3600"]')
  ]);
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  assert.ok(await page.isVisible('#overview'));
  await page.click('#compactBtn');assert.ok(await page.isHidden('#performance'));
  await page.click('#compactBtn');assert.ok(await page.isVisible('#performance'));
  await page.click('#themeBtn');assert.ok(await page.locator('body.light').count());
  await page.click('#allSensors');
  assert.equal(await page.locator('#sensorRows tr:visible').count(),18);
  await page.locator('#cores button').first().click();assert.equal(await page.textContent('#modalValue'),'0.0%');
  await page.click('#closeModal');
  idle=true;
  await page.waitForSelector('#monitor.idle');
  await page.waitForFunction(()=>/^\d\d:\d\d:\d\d/.test(document.getElementById('overviewTitle').textContent));
  assert.equal(await page.textContent('#metalFps'),'—');
  idle=false;
  await page.waitForSelector('#monitor.game');
  demo=false;
  await go('game');
  await page.waitForFunction(()=>document.querySelector('#metalFps').textContent==='80.0');
  await nativeHUD(page);
  histogram=[0,3,4,12,2,0,1];
  await page.waitForFunction(()=>parseInt(document.querySelector('#nativeSampleCount').textContent,10)===22);
  assert.ok(await page.isHidden('#nativeHistogramEmpty'));
  for (const id of ['nativeFrameGraph','nativeFpsGraph','nativeHistogram','nativeGpuTimeline']) {
    assert.ok(await page.isVisible('#'+id), id+' should have space in Full');
  }
  idle=true;
  await page.waitForFunction(()=>document.querySelector('#nativeFps').textContent.trim()==='—');
  assert.ok(await page.isVisible('#nativeHistogramEmpty'));
  await page.click('[data-hud-preset="gaming"]');
  assert.ok(await page.isHidden('#nativeHudStage') && await page.isVisible('#metalFpsChart'));
  idle=false;
  await go('system');
  await page.waitForSelector('#monitor.system');
  assert.ok(await page.isHidden('#metalhud'));
  assert.ok(await page.isHidden('#demo'));
  await page.locator('#sensorRows button').nth(1).click();
  assert.equal(await page.textContent('#modalValue'),'73.0 °C');
  await page.click('#closeModal');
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
  assert.ok(await page.isHidden('#wakeLockBtn'));
  await wakeLockTest(page,()=>{paired=false;});
  assert.deepEqual(errors,[]);
  console.log('Dashboard: layout, polling, auto mode, settings, confirmation, untrusted notes, and pairing OK.');
}
(async()=>{
  const browser=await chromium.launch({headless:true,executablePath:process.env.MP_CHROMIUM||undefined});
  try { await test(browser); } finally { await browser.close(); }
})().catch(e=>{console.error(e);process.exitCode=1;});
