/* Run against the actual MetalPulse HTTP handler, not the UI fixture server. */
const {chromium} = require('playwright');
const {spawn} = require('node:child_process');
const {createServer} = require('node:net');
const {mkdtempSync, rmSync} = require('node:fs');
const {tmpdir} = require('node:os');
const {resolve, join} = require('node:path');
const assert = require('node:assert/strict');

const sleep = ms => new Promise(r => setTimeout(r, ms));

async function sparePort() {
  const listener = createServer();
  await new Promise((res, rej) => listener.listen(0, '127.0.0.1', res).once('error', rej));
  const port = listener.address().port;
  await new Promise((res, rej) => listener.close(e => e ? rej(e) : res()));
  return port;
}

async function main() {
  const dir = mkdtempSync(join(tmpdir(), 'metalpulse-browser-'));
  const port = await sparePort();
  const base = `http://127.0.0.1:${port}`;
  const bin = resolve(process.argv[2] || 'metalpulse');
  const child = spawn(bin, ['--config=', '--demo', '--no-update-check', '--port', String(port), '--idle-seconds', '2'],
    {env: {...process.env, HOME:dir, XDG_CONFIG_HOME:dir}, stdio:['ignore','ignore','pipe']});
  let output = '';
  child.stderr.on('data', c => {output = (output + c.toString()).slice(-8000);});
  child.on('error', e => {output = e.message;});
  let browser;
  try {
    let ready = false;
    for (let i = 0; i < 50 && !ready; i++) {
      try { const res=await fetch(base+'/api/status'); ready=res.ok && (await res.json()).demo === true; }
      catch (_) { /* server not listening yet */ }
      if (!ready) await sleep(100);
    }
    assert(ready, 'actual demo binary did not start');
    browser = await chromium.launch({headless:true, executablePath:process.env.MP_CHROMIUM || undefined});
    const failures = [];
    const desktop = await browser.newPage({viewport:{width:1440,height:900}});
    const touch = await browser.newPage({viewport:{width:534,height:320},hasTouch:true});
    await touch.addInitScript(() => {window.WebSocket = undefined;window.ResizeObserver = undefined;});
    for (const p of [desktop,touch]) {
      p.on('pageerror', e => failures.push(e.message));
      p.on('console', m => { if (m.type() === 'error' && /content.security.policy|refused to/i.test(m.text())) failures.push(m.text()); });
    }
    let frames = 0, polls = 0;
    desktop.on('websocket', ws => { if(ws.url().endsWith('/ws')) ws.on('framereceived', () => frames++); });
    touch.on('response', r => { if (/\/api\/(system|game)$/.test(r.url()) && r.ok()) polls++; });
    const res=await desktop.goto(base+'/');
    assert(res.ok() && res.headers()['content-security-policy'].includes("script-src 'self'"), 'must retain restrictive CSP');
    await desktop.locator('#overviewTitle').waitFor({state:'visible'});
    await desktop.locator('[data-metric="cpu_pct"]').first().click();
    await desktop.locator('#detailOverlay.open').waitFor({state:'visible'});
    await desktop.keyboard.press('Escape');
    await desktop.locator('#detailOverlay.open').waitFor({state:'hidden'});
    await touch.goto(base+'/game');
    const preset=desktop.getByRole('button',{name:/Debug Lab/i}).first();
    await preset.waitFor({state:'attached'});
    await desktop.goto(base+'/game');
    assert.equal(await desktop.locator('#metalhud .metal-shell > .metal-primary-grid').count(),1,'HUD grids must not be nested in the preset toolbar');
    await desktop.locator('[data-hud-preset="debug"]').click();
    await desktop.waitForFunction(() => document.querySelector('#metalhud').getAttribute('data-preset') === 'debug');
    await Promise.all([desktop,touch].map(p=>p.waitForFunction(() =>
      /^\d+(\.\d+)?$/.test(document.querySelector('#metalFps').textContent.trim()))));

    let metrics;
    for (let i = 0; i < 70; i++) {
      // Status does not raise demand, so socket count proves a consumer linked.
      if (frames > 0 && polls >= 2) {
        const s=await fetch(base+'/api/status').then(r=>r.json());
        if(s.clients > 0) {
          const g=await fetch(base+'/api/game').then(r=>r.json());
          if (g.fps > 0) {metrics=g;break;}
        }
      }
      await sleep(150);
    }
    assert(metrics && metrics.state==='demo', 'both browser transports must show actual demo telemetry');
    const hist=await fetch(base+'/api/history?seconds=3600&limit=4').then(r=>r.json());
    assert(hist.game.length>0 && hist.game.length<=4 && Array.isArray(hist.system), 'bounded history response');
    await touch.locator('body.hud-focus #metalhud[data-preset="touch"]').waitFor({state:'visible'});
    assert(await touch.evaluate(()=>document.documentElement.scrollWidth <= innerWidth+1), 'LX04 viewport horizontal overflow');
    if(process.env.MP_SCREENSHOTS){
      await desktop.screenshot({path:join(process.env.MP_SCREENSHOTS,'desktop-debug.png'), fullPage:true});
      await touch.screenshot({path:join(process.env.MP_SCREENSHOTS,'lx04-touch.png')});
    }
    // Enter the new mode through the real toolbar on a touch-only HTTP client.
    await touch.locator('[data-hud-preset="native"]').tap();
    const gear = touch.locator('#nativePresetGear');
    await gear.tap();
    await touch.locator('#nativePresetDock [data-native-layout="full"]').tap();
    await touch.locator('body.hud-focus #nativeHudStage[data-layout="full"]').waitFor({state:'visible'});
    assert.equal(await gear.getAttribute('aria-expanded'),'false');
    await touch.waitForFunction(()=>parseFloat(document.querySelector('#nativeFps').textContent)>0 &&
      parseInt(document.querySelector('#nativeSampleCount').textContent,10)>0);
    assert(await touch.evaluate(()=>document.documentElement.scrollWidth <= innerWidth+1 &&
      document.documentElement.scrollHeight <= innerHeight+1), 'LX04 Native HUD must fit one screen');
    if(process.env.MP_SCREENSHOTS) await touch.screenshot({path:join(process.env.MP_SCREENSHOTS,'lx04-native.png')});
    await gear.tap();
    await touch.touchscreen.tap(8,8);
    assert(await touch.isHidden('#nativePresetDock'), 'outside tap should dismiss presets');
    await desktop.goto(base+'/settings');
    assert.equal((await fetch(base+'/api/update').then(r=>r.json())).auto_check, false, 'smoke must not enable automatic checks');
    assert.deepEqual(failures, [], 'unexpected browser/CSP errors');
    console.log('Real binary: overview, Native HUD touch menu, WebSocket, HTTP fallback, LX04 viewport, history and settings passed.');
  } catch (err) {
    console.error(output);
    throw err;
  } finally {
    if (browser) await browser.close();
    child.kill('SIGTERM');
    if (child.exitCode === null && child.signalCode === null && child.pid) {
      await Promise.race([new Promise(r=>child.once('exit',r)),sleep(3000)]);
      if (child.exitCode===null && child.signalCode===null) child.kill();
    }
    rmSync(dir,{recursive:true,force:true});
  }
}
main().catch(err=>{console.error(err);process.exitCode=1;});
