/* Chromium 61-compatible. No remote assets, persistent metrics, or third-party code. */
(function () {
  'use strict';
  var langs = {
    zh: {
      auto:'自动',game:'游戏',system:'硬件',settings:'设置',demo:'演示',
      connecting:'连接中',live:'实时',offline:'离线',stale:'数据已过期',pairing:'未配对',retry:'重连中',
      pairTitle:'连接到这台 Mac',pairText:'输入 Mac 上 MetalPulse 终端显示的六位配对码。过期后请在 Mac 本机的设置页重新生成。',
      pairCode:'配对码',pairButton:'配对并查看',pairFail:'配对失败，请检查配对码是否正确或过期。',rate:'请求频繁，请稍后再试。',
      waiting:'等待采样',noGame:'等待游戏启动',idle:'待机',now:'现在',avg:'平均 FPS',low:'1% 低帧',
      fps:'帧率',gpu_ms:'GPU 耗时',frame_ms:'帧间隔',cpu_pct:'CPU 使用率',gpu_pct:'GPU 使用率',
      cpu_temp_c:'CPU 温度',gpu_temp_c:'GPU 温度',cpu_w:'CPU 功耗',gpu_w:'GPU 功耗',cpu_mhz:'CPU 频率',gpu_mhz:'GPU 频率',
      ram_pct:'内存占用',system_w:'整机功耗',fan_rpm:'风扇转速',
      use:'使用率',temp:'温度',power:'功耗',freq:'频率',ram:'内存',fan:'风扇',overall:'整机',used:'已用',free:'可用',
      delay:'秒前',devices:'个连接',session:'仅本次会话', updateTitle:'设置与更新',versions:'MetalPulse 版本',current:'当前版本',latest:'最新版本',
      check:'检查更新',install:'立即更新',cancel:'取消',yes:'确认并重启',confirm:'确认安装 {v} 并重启 MetalPulse？运行中的监控将短暂停止。',
      prefs:'更新偏好',autoCheck:'启动时及每天自动检查',autoDownload:'自动下载已签名的更新',channel:'更新通道',stable:'稳定版',preview:'预览版',
      repo:'GitHub 仓库 · 所有者/仓库名',advice:'自动下载不会自动安装。仅信任发布时固定的签名密钥。',save:'保存偏好',saved:'偏好已保存',notes:'版本说明',
      lock:'仅可在 Mac 上通过本机地址管理更新。此设备为只读模式。', unavailable:'当前构建未配置可信签名密钥或平台不支持，不能安装。',
      failed:'请求失败，请稍后重试。', changed:'版本状态已变化，请重新检查。', restart:'正在等待服务重启…', pending:'等待操作',checked:'已是最新版本',
      checking:'正在检查更新…',available:'发现新版本',downloading:'正在下载并校验…',ready:'已验证，可安装',installing:'正在安装…',updated:'更新完成',rolled_back:'更新失败，已回滚',error:'更新出错',
      pairTools:'局域网访问',rotate:'刷新配对码',revoke:'断开所有设备',revoking:'要吊销所有已配对设备的访问权限并刷新配对码吗？',rotated:'新配对码已显示在 Mac 的终端中。',
      hw:'硬件概览',clip:'查看此项历史曲线',diagnostic:'采集器'
    },
    en: {
      auto:'Auto',game:'Game',system:'System',settings:'Settings',demo:'DEMO',
      connecting:'Connecting',live:'Live',offline:'Offline',stale:'Stale',pairing:'Unpaired',retry:'Reconnecting',
      pairTitle:'Pair with this Mac',pairText:'Enter the six digits from the MetalPulse terminal on your Mac. Refresh an expired code in Settings on the Mac.',
      pairCode:'Pairing code',pairButton:'Pair & view',pairFail:'Pairing failed. Check the code and its expiry.',rate:'Too many attempts. Try again later.',
      waiting:'Waiting for samples',noGame:'Waiting for game',idle:'Standby',now:'Now',avg:'Avg FPS',low:'1% low',
      fps:'Frame rate',gpu_ms:'GPU time',frame_ms:'Frame time',cpu_pct:'CPU usage',gpu_pct:'GPU usage',
      cpu_temp_c:'CPU temp',gpu_temp_c:'GPU temp',cpu_w:'CPU power',gpu_w:'GPU power',cpu_mhz:'CPU frequency',gpu_mhz:'GPU frequency',
      ram_pct:'Memory usage',system_w:'System power',fan_rpm:'Fan speed',
      use:'Usage',temp:'Temp',power:'Power',freq:'Frequency',ram:'Memory',fan:'Fan',overall:'System',used:'Used',free:'Available',
      delay:'s ago',devices:'connected',session:'This session',updateTitle:'Settings & updates',versions:'MetalPulse version',current:'Installed',latest:'Latest',
      check:'Check for updates',install:'Update now',cancel:'Cancel',yes:'Install & restart',confirm:'Install {v} and restart MetalPulse? Monitoring will pause briefly.',
      prefs:'Preferences',autoCheck:'Check on startup and daily',autoDownload:'Download signed updates automatically',channel:'Release channel',stable:'Stable',preview:'Preview',
      repo:'GitHub repository · owner/repo',advice:'Downloads never install automatically. Only the embedded signing key is trusted.',save:'Save preferences',saved:'Preferences saved',notes:'Release notes',
      lock:'Manage updates using the loopback address on your Mac. This device is read-only.',unavailable:'Installation is unavailable without a trusted signing key or on this platform.',
      failed:'Request failed. Try again later.',changed:'Release status changed. Please check again.',restart:'Waiting for restart…',pending:'Idle',checked:'Up to date',
      checking:'Checking…',available:'Update available',downloading:'Downloading & verifying…',ready:'Verified, ready to install',installing:'Installing…',updated:'Update complete',rolled_back:'Update failed, rolled back',error:'Update failed',
      pairTools:'LAN access',rotate:'Refresh code',revoke:'Disconnect all',revoking:'Revoke access for all paired devices and refresh the pairing code?',rotated:'New pairing code printed in your Mac terminal.',
      hw:'System overview',clip:'View history for this metric',diagnostic:'Collector'
    }
  };
  Object.assign(langs.zh, {
    wake:'保持亮屏', awake:'已常亮', wakeWait:'申请中…', dismiss:'知道了',
    wakeHTTP:'此地址无法保持亮屏。请用受信任的 HTTPS 地址打开看板（Mac 启动参数 --tls-cert 和 --tls-key），并重新添加到主屏幕。',
    wakeMissing:'此浏览器不支持保持亮屏。iPad 主屏幕网页应用需要 iPadOS 18.4 或更新版本。',
    wakeDenied:'系统未允许保持亮屏。请检查低电量模式和浏览器权限，再点一次「保持亮屏」。',
    wakeLost:'系统已关闭常亮。需要时请重新点「保持亮屏」。',
    wakeManual:'也可在 iPad「设置 → 显示与亮度 → 自动锁定」选「永不」，看完后改回。',
    focus:'专注显示', exit:'退出专注', backend:'渲染后端', resolution:'渲染分辨率', density:'切换 HUD 信息密度',
    native:'Apple 原生样式', nativeMenu:'MetalHUD 预设', nativeFPSOnly:'只显示帧率', nativeDefault:'默认信息', nativeRich:'性能与着色器', nativeFull:'完整诊断',
    frameLog:'无逐帧日志数据', gpuSamples:'GPU TIME · 采样值', nativeData:'— 表示无读数 · 折线为采样均值，不是逐帧或编码器时间线',
    overlay:'精简叠加风格', gaming:'游戏监控', debug:'深度调试', touch:'小屏触控', avg_fps:'平均帧率', low1_fps:'低帧表现', cpu_ms:'CPU 耗时',
    missing:'仅显示采集器提供的数据。破折号表示暂无读数；CPU 和 GPU 使用率为整机数据。', timeline:'处理器负载与帧率趋势', thermal:'温度与散热状态',
    uptime:'开机时长', total:'交换区总量', network:'活跃网络接口的总吞吐量', sensorNote:'所选时间范围内的采样值', allSensors:'全部传感器 ↗', less:'收起',
    network_rx_bps:'网络接收', network_tx_bps:'网络发送', disk_read_bps:'磁盘读取', disk_write_bps:'磁盘写入', unknown:'暂无读数', cores:'核',
    memory_anonymous_bytes:'匿名页（不可清理）',memory_compressed_bytes:'压缩',memory_wired_bytes:'有线',samples:'个样本',dataVolume:'数据卷', historyFail:'历史记录加载失败', failedFull:'浏览器不支持全屏'
  });
  Object.assign(langs.en, {
    wake:'Keep awake', awake:'Awake', wakeWait:'Requesting…', dismiss:'Dismiss',
    wakeHTTP:'This address cannot keep the screen awake. Use trusted HTTPS (--tls-cert and --tls-key on the Mac) and add the HTTPS page to your Home Screen.',
    wakeMissing:'Screen Wake Lock is unavailable. iPad Home Screen web apps require iPadOS 18.4 or later.',
    wakeDenied:'The system denied the request. Check Low Power Mode and browser permissions, then tap Keep awake to retry.',
    wakeLost:'The system released the screen lock. Tap Keep awake to try again.',
    wakeManual:'On iPad you can also set Settings → Display & Brightness → Auto-Lock to Never. Restore it afterwards.',
    focus:'HUD focus', exit:'Exit focus', backend:'Renderer', resolution:'Resolution', density:'HUD density',
    native:'Apple HUD style', nativeMenu:'MetalHUD presets', nativeFPSOnly:'Frame rate', nativeDefault:'Standard HUD', nativeRich:'Performance & shaders', nativeFull:'Diagnostics',
    frameLog:'No per-frame log data', gpuSamples:'GPU TIME · SAMPLES', nativeData:'— Unavailable · Plots show sampled averages, not individual frames or encoder timings',
    overlay:'Lightweight overlay', gaming:'Game monitor', debug:'In-depth telemetry', touch:'Small displays', avg_fps:'Average FPS', low1_fps:'1% low', cpu_ms:'CPU time',
    missing:'Only reported metrics are shown. Dashes indicate unavailable readings. CPU and GPU usage are system-wide.', timeline:'Processor load and frame rate', thermal:'Temperature and cooling',
    uptime:'System uptime', total:'Swap total', network:'Active network interfaces', sensorNote:'Samples in selected range', allSensors:'ALL SENSORS ↗', less:'SHOW LESS',
    network_rx_bps:'Network in', network_tx_bps:'Network out', disk_read_bps:'Disk read', disk_write_bps:'Disk write', unknown:'No reading', cores:'cores',
    memory_anonymous_bytes:'Non-purgeable anonymous',memory_compressed_bytes:'Compressed',memory_wired_bytes:'Wired',samples:'samples',dataVolume:'Data volume',historyFail:'History unavailable',failedFull:'Fullscreen unavailable'
  });
  var lang = /^zh/i.test(navigator.language || 'zh') ? 'zh' : 'en';
  try { var pref = localStorage.getItem('metalpulse.language'); if (pref === 'en' || pref === 'zh') lang = pref; } catch (_) {}
  var t=langs[lang], page=location.pathname.slice(1)||'auto', isSettings=page==='settings';
  function el(id) {return document.getElementById(id);}
  function set(id,v) {
    var x=el(id),s=(v==null || v==='')?'':String(v);
    if(x.textContent!==s) x.textContent=s;
  }
  function show(id,visible) {el(id).hidden=!visible;}
  function node(tag,txt,cls) {
    var x=document.createElement(tag);
    if(txt!=null) x.textContent=txt;
    if(cls) x.className=cls;
    return x;
  }
  document.documentElement.lang=lang==='zh'?'zh-CN':'en';
  document.title=t[page]+' · MetalPulse';
  Array.prototype.forEach.call(document.querySelectorAll('[data-t]'),function(x){x.textContent=t[x.getAttribute('data-t')];});

  el('prefs').setAttribute('aria-label',t.settings);
  set('lang',lang==='zh'?'EN':'中文');
  el('lang').onclick=function(){
    try{localStorage.setItem('metalpulse.language',lang==='zh'?'en':'zh');location.reload();}catch(_){/* Optional preference only. */}
  };

  var skew=0, status={}, paired=false, mode='', current={game:{},system:{}}, history={game:[],system:[]}, connState='connecting', transport='';
  var socket=null, retryTimer=null, pollingTimer=null, failures=0, pollPending=false, lastMsg=0, era=0;
  function conn(state) {connState=state;set('conn',t[state]);el('livePill').classList.toggle('connected',state==='live');}
  function api(path,data,cb) {
    var xhr=new XMLHttpRequest(),called=false,epoch=era;
    function end(){
      if(called || epoch!==era) return;
      called=true;
      var serverTime=Date.parse(xhr.getResponseHeader('Date')||'');
      if (valid(serverTime)) skew=serverTime-Date.now();
      var res=null;
      try{ res=JSON.parse(xhr.responseText); }catch(_){}
      if(xhr.status===401 && path!=='pair'){unpair();return;}
      cb(xhr.status>=200 && xhr.status<300?(res||{}):null,xhr.status,res);
    }
    xhr.open(data===null?'GET':'POST','/api/'+path,true);
    xhr.timeout=5000;
    if(data!==null) xhr.setRequestHeader('Content-Type','application/json');
    xhr.onload=xhr.onerror=xhr.ontimeout=end;
    xhr.send(data===null?null:JSON.stringify(data));
  }
  function unpair() {
    era++; paired=false; pollPending=false; updateBusy=false; updateReading=false; dirty=false;
    clearTimeout(retryTimer);clearTimeout(pollingTimer);
    if(socket){var old=socket;socket=null;old.close();}
    stopWake(); closeDetail(); focusHUD(false); liveStateReset();
    show('monitor',false);show('settings',false);show('pair',true);show('notify',false);
    conn('pairing');set('transport','');set('pairErr','');el('pairButton').disabled=false;el('code').value='';
  }
  function liveStateReset(){
    current={game:{},system:{}}; history={game:[],system:[]}; mode=''; update=null;
  }
  el('pairForm').onsubmit=function(e){
    e.preventDefault();var code=el('code').value;
    if(!/^[0-9]{6}$/.test(code)) return;
    el('pairButton').disabled=true;set('pairErr','');
    api('pair',{code:code},function(ok,s){
      el('pairButton').disabled=false;el('code').value='';
      if(!ok){set('pairErr',s===429?t.rate:t.pairFail);return;}
      start();
    });
  };
  function server(s){
    status=s;show('footDemo',!!s.demo);show('demo',s.demo===true);set('host','MetalPulse '+(s.version||'')+(s.clients!=null?' · '+s.clients+' '+t.devices:''));
    show('lock',!s.admin);show('pairTools',s.admin && s.lan);
    set('platform',s.platform||'');
  }
  function start(){
    conn('connecting');
    api('status',null,function(s){
      if(!s){conn('offline');retryTimer=setTimeout(start,3000);return;}
      server(s);
      if(isSettings) {
        readUpdate(true);return;
      }
      api(historyPath(),null,function(data){
        if(!data){conn('offline');retryTimer=setTimeout(start,3000);return;}
        paired=true;show('pair',false);show('monitor',true);resumeWake();
        ['game','system'].forEach(function(k){(Array.isArray(data[k])?data[k]:[]).slice(-240).forEach(function(x){remember(k,x);});});
        render();openSection();readUpdate(false);connect();poll();
      });
    });
  }
  function valid(v){return typeof v==='number'&&isFinite(v);}
  function time(x){return x && x.at?Date.parse(x.at):NaN;}
  function remember(key,x){
    if(!x || typeof x!=='object')return;
    var a=history[key],at=time(x),prev=time(current[key]);
    if(!valid(at)||(valid(prev)&&at<prev))return;
    // Never draw a continuous trace between two games or across process restarts.
    if(key==='game'&&(x.pid!==current[key].pid||x.active!==current[key].active||x.layer!==current[key].layer||x.runtime_seconds<current[key].runtime_seconds)) a.length=0;
    if(key==='system'&&Array.isArray(x.cpu_cores_pct)){
      x.cpu_cores_pct.forEach(function(c,i){ x['core_'+i]=c; });
    }
    if(key==='system'&&valid(x.memory_total_bytes)&&x.memory_total_bytes>0&&valid(x.memory_used_bytes))
      x.ram_pct=x.memory_used_bytes*100/x.memory_total_bytes;
    current[key]=x;
    if(a.length&&at===time(a[a.length-1]))a.pop();
    a.push(x);if(a.length>384){a.splice(0,240,...a.slice(0,240).filter(function(_,i){return i%2===0;}));}
  }
  function receive(data,source){
    if(!paired)return;
    ['game','system'].forEach(function(k){if(data[k])remember(k,data[k]);});
    lastMsg=Date.now();transport=source;set('transport',transport);conn('live');render();
  }
  function poll(){
    clearTimeout(pollingTimer);
    if(!paired||pollPending||(socket && socket._received))return;
    pollPending=true;
    api('game',null,function(g){
      api('system',null,function(s){
        pollPending=false;
        if(socket && socket._received)return;
        if(g||s)receive({game:g,system:s},'HTTP');
        else conn('offline');
        pollingTimer=setTimeout(poll,g&&s?1200:3500);
      });
    });
  }
  function connect(){
    if(!paired||socket||!window.WebSocket)return;
    function reconnect(){
      clearTimeout(retryTimer);
      retryTimer=setTimeout(connect,Math.min(30000,1200*Math.pow(2,Math.min(5,failures++))));
      poll();
    }
    try {
      var ws=new WebSocket((location.protocol==='https:'?'wss://':'ws://')+location.host+'/ws');
      socket=ws;
      ws._started=Date.now();
      ws.onmessage=function(e){
        if(ws!==socket)return;
        var data;try{data=JSON.parse(e.data);}catch(_){return;}
        if(!data||(!data.game&&!data.system))return;
        failures=0;ws._received=true;clearTimeout(pollingTimer);receive(data,'WebSocket');
      };
      ws.onclose=function(){if(socket===ws){socket=null;reconnect();}};
      ws.onerror=function(){if(ws===socket)ws.close();};
    }catch(_){reconnect();}
  }
  function fmt(n,dec){return valid(n)?n.toFixed(dec||0):'—';}
  function v(n,unit,dec){return valid(n)?fmt(n,dec)+unit:'—';}
  function gb(b){return valid(b)?b/1073741824:null;}
  function pad(x){return ('0'+x).slice(-2);}
  function age(d){return valid(time(d))?(Date.now()+skew-time(d))/1000:Infinity;}
  function fresh(key){return age(current[key])<(key==='game'?5:12);}
  // UI state stays in this tab. Only display preferences are persisted.
  var body=document.body, preset='gaming', focused=false, userLayout=false, smallScreen;
  var span=60, historySeq=0, metric='', previousFocus, expanded=false, latest={game:{},system:{}};
  var visible={game:[],system:[]}, endTime, chartKeys;
  var gameKeys=['fps','avg_fps','low1_fps','frame_ms','gpu_ms','cpu_ms'];
  var sensors=['cpu_temp_c','gpu_temp_c','fan_rpm','system_w','cpu_pct','gpu_pct','cpu_w','gpu_w','cpu_mhz','gpu_mhz','ram_pct',
    'network_rx_bps','network_tx_bps','disk_read_bps','disk_write_bps','memory_anonymous_bytes','memory_wired_bytes','memory_compressed_bytes'];
  var debug=[
    ['GAME PROCESS','pid'],['RENDERING BACKEND','backend'],['LAYER','layer'],['RENDER RESOLUTION','resolution'],
    ['CPU TIME','cpu_ms'],['FRAME INTERVAL','frame_ms'],['SESSION UPTIME','runtime_seconds'],['PRESENTED FRAMES','presented_frames'],
    ['INTERVAL MIN','interval_min_ms'],['INTERVAL MAX','interval_max_ms'],['INTERVAL STD DEV','interval_stddev_ms'],['INTERVAL COUNT','interval_count'],
    ['GPU MIN','gpu_min_ms'],['GPU MAX','gpu_max_ms'],['GPU COUNT','gpu_count'],['CPU COUNT','cpu_count'],
    ['CPU MIN','cpu_min_ms'],['CPU MAX','cpu_max_ms'],['ACTIVE TIME','active_seconds'],["SOURCE","basis"],["GPU TOTAL","gpu_total_ms"],["BACKEND EVIDENCE","backend_evidence"],["GRAPHICS API","api"],["RENDERER NAME","name"]
  ];
  function each(q,fn){Array.prototype.forEach.call(document.querySelectorAll(q),fn);}
  function source(k){return gameKeys.indexOf(k)>=0?'game':'system';}
  function title(k){return t[k] || k.replace('core_','CPU ');}
  function unit(k){
    if(/fps$/.test(k))return ' FPS';
    if(/_ms$/.test(k))return ' ms';
    if(/_temp_c$/.test(k))return ' °C';
    if(/_w$/.test(k))return ' W';
    if(/_mhz$/.test(k))return ' MHz';
    if(/_bps$/.test(k))return ' B/s';
    if(/_bytes$/.test(k))return ' GiB';
    if(k==='fan_rpm')return ' RPM';
    return '%';
  }
  function format(k,n){
    if(!valid(n))return '—';
    if(/_bps$/.test(k)){
      var i=0;
      while(n>=1000&&i<3){n/=1000;i++;}
      return fmt(n,i?1:0)+' '+['B','kB','MB','GB'][i]+'/s';
    }
    var u=unit(k);
    return v(u===' GiB'?gb(n):n,u,/RPM|MHz/.test(u)?0:1);
  }
  function duration(n){
    if(!valid(n))return '—';
    n=Math.max(0,Math.floor(n));
    return (n>=86400?Math.floor(n/86400)+'d ':'')+pad(Math.floor(n/3600)%24)+':'+pad(Math.floor(n/60)%60)+':'+pad(n%60);
  }
  function stamp(d){return pad(d.getHours())+':'+pad(d.getMinutes())+':'+pad(d.getSeconds());}
  function clock(){
    var d=new Date();
    set('clock',stamp(d));
    if(mode==='idle')set('overviewTitle',stamp(d)+' · '+t.idle);
  }
  function timeLabel(){return span===3600?'1h':span/60+'m';}
  function historyPath(){return 'history?seconds='+span+'&limit=240';}
  function changeRange(next){
    if(next===span)return;
    span=next;
    var request=++historySeq;
    render();
    api(historyPath(),null,function(data){
      if(request!==historySeq)return;
      if(!data){set('footStatus',t.historyFail);set('modalSub',t.historyFail);return;}
      ['game','system'].forEach(function(k){
        // Preserve snapshots that arrived after the server assembled this response.
        var incoming=Array.isArray(data[k])?data[k].slice(-240):[];
        if(!incoming.length)return;
        var extra=history[k].filter(function(x){return time(x)>time(incoming[incoming.length-1]);});
        current[k]={};history[k]=[];
        incoming.concat(extra).forEach(function(x){remember(k,x);});
      });
      render();
    });
  }
  function ranges(box){
    [60,300,900,3600].forEach(function(n){
      var b=node('button',n===3600?'1h':n/60+'m','range-btn');
      b.dataset.seconds=n;b.onclick=function(){changeRange(n);};el(box).appendChild(b);
    });
  }
  // Layout only: switching presets never changes the Mac's capture settings.
  var nativeLayouts={
    fpsOnly:['fps'],
    default:['device','rosetta','layersize','memory','gamemode','fps','gputime','frameinterval','frameintervalgraph'],
    rich:['fps','gputime','memory','thermal','shaders'],
    full:null
  };
  var nativeLayout='default',nativePinned=false;
  function nativeMenu(open,pin){
    nativePinned=!!(open&&pin);
    show('nativePresetDock',open);
    el('nativePresetGear').setAttribute('aria-expanded',String(open));
  }
  function selectNative(layout){
    nativeLayout=layout;
    var fields=nativeLayouts[layout];
    el('nativeHudStage').dataset.layout=layout;
    each('[data-native-metric]',function(x){x.hidden=fields!==null&&fields.indexOf(x.dataset.nativeMetric)<0;});
    each('[data-native-group]',function(x){x.hidden=!x.querySelector('[data-native-metric]:not([hidden])');});
    each('[data-native-layout]',function(x){
      var active=x.dataset.nativeLayout===layout;
      x.setAttribute('aria-pressed',String(active));
      if(active)set('nativeStageLayout',x.firstChild.textContent.toUpperCase());
    });
    nativeMenu(false);
  }
  function initNative(){
    selectNative(nativeLayout);
    var control=el('nativePresetControl'),gear=el('nativePresetGear'),dock=el('nativePresetDock');
    gear.setAttribute('aria-label',t.nativeMenu);
    dock.setAttribute('aria-label',t.nativeMenu);
    // Ignore compatibility mouse events synthesized by taps on touch screens.
    control.addEventListener('pointerenter',function(e){
      if(e.pointerType==='mouse'&&!nativePinned)nativeMenu(true,false);
    });
    control.addEventListener('pointerleave',function(e){
      if(e.pointerType==='mouse'&&!nativePinned&&!dock.contains(document.activeElement))nativeMenu(false);
    });
    gear.onclick=function(e){
      if(nativePinned){nativeMenu(false);return;}
      nativeMenu(true,true);
      if(e.detail===0)dock.querySelector('[aria-pressed="true"]').focus();
    };
    document.addEventListener('click',function(e){if(!dock.hidden&&!control.contains(e.target))nativeMenu(false);});
    document.addEventListener('focusin',function(e){if(!dock.hidden&&!control.contains(e.target))nativeMenu(false);});
    control.addEventListener('keydown',function(e){
      if(e.key!=='ArrowDown'&&e.key!=='ArrowUp'&&e.key!=='Home'&&e.key!=='End')return;
      e.preventDefault();nativeMenu(true,true);
      var choices=dock.querySelectorAll('button'),n=choices.length,i=Array.prototype.indexOf.call(choices,e.target);
      if(e.key==='Home')i=0;
      else if(e.key==='End')i=n-1;
      else if(i<0)i=e.key==='ArrowDown'?0:n-1;
      else i=(i+(e.key==='ArrowDown'?1:-1)+n)%n;
      choices[i].focus();
    });
    each('[data-native-layout]',function(b){
      b.onclick=function(){selectNative(b.dataset.nativeLayout);gear.focus();render();};
    });
  }
  // Only use counts from the optional per-frame HUD log. Never bin averages.
  function nativeHistogram(bins){
    var c=el('nativeHistogram'),count=0;
    var ok=Array.isArray(bins)&&bins.length===7&&bins.every(function(n){
      if(!Number.isSafeInteger(n)||n<0)return false;
      count+=n;return true;
    })&&count>0;
    show('nativeHistogram',ok);show('nativeHistogramEmpty',!ok);
    set('nativeSampleCount',ok?count+' frames':'—');
    if(!ok)return;
    var labels=['8.33','12.5','16.67','20','25','33.33','>33.33'];
    var summary=labels.map(function(l,i){
      var range=i===0?'≤'+l:i===6?l:'('+labels[i-1]+', '+l+']';
      return range+' ms: '+bins[i];
    }).join(' · ');
    c.setAttribute('aria-label',summary);c.title=summary;
    var w=c.clientWidth,h=c.clientHeight,ctx=c.getContext('2d');
    if(!w||!h||!ctx)return;
    var scale=Math.min(window.devicePixelRatio||1,2),step=w/bins.length,peak=Math.max.apply(null,bins);
    if(c.width!==Math.round(w*scale)||c.height!==Math.round(h*scale)){
      c.width=Math.round(w*scale);c.height=Math.round(h*scale);
    }
    ctx.setTransform(scale,0,0,scale,0,0);ctx.clearRect(0,0,w,h);
    var font=w<340||h<70?8:11,bottom=h-font-3;
    var barRoom=Math.max(1,bottom-(h>32?font+5:1));
    ctx.font=font+'px monospace';ctx.textAlign='center';
    bins.forEach(function(n,i){
      var mid=step*(i+.5),bar=n?Math.max(1,barRoom*n/peak):0;
      ctx.fillStyle='#8fb8de';ctx.fillRect(mid-step*.39,bottom-bar,step*.78,bar);
      ctx.fillStyle='#cbd7e5';
      if(n&&h>32)ctx.fillText(String(n),mid,bottom-bar-3,step-2);
      ctx.fillText((i<6?'≤':'')+labels[i],mid,h-1,step-2);
    });
  }
  function renderNative(g,s,res){
    var feed=el('hudFeed').textContent;
    set('nativeState',!g.active&&connState==='live'&&fresh('game')?(status.demo?'DEMO · ':'')+t.noGame:feed);
    el('nativeState').classList.toggle('native-live',!!(g.active&&!status.demo&&connState==='live'));
    var name=g.active?(g.name||t.game):t.noGame;
    set('nativeSource',[name,g.backend,res!=='—'?res:'',valid(g.runtime_seconds)?duration(g.runtime_seconds):''].filter(Boolean).join(' · '));
    set('nativeClient',name);el('nativeClient').title=name;
    set('nativeFrameNumber','Frame '+fmt(g.frame_number));
    set('nativeLayerSize',res);
    set('nativeFps',fmt(g.fps,1));set('nativeGpu',v(g.gpu_ms,' ms',2));
    set('nativeFrameInterval',v(g.frame_ms,' ms',2));set('nativeMetalCpu',v(g.cpu_ms,' ms',2));
    var disk='R '+format('disk_read_bps',s.disk_read_bps)+' · W '+format('disk_write_bps',s.disk_write_bps);
    var compactDisk=disk.replace(/ /g,'').replace('·',' ');
    set('nativeDisk',window.innerWidth<=660?compactDisk:disk);el('nativeDisk').title=disk;
    // Missing fields in the native template stay unavailable. System memory is
    // not app memory; the app's system architecture is not the game's Rosetta state.
    if(nativeLayout==='default'||nativeLayout==='full'){
      set('nativeIntervalNow',v(g.frame_ms,' ms',2));
      draw('nativeFrameGraph',['frame_ms']);
    }
    if(nativeLayout==='full'){
      set('nativeFpsNow',format('fps',g.fps));set('nativeGpuNow',v(g.gpu_ms,' ms',2));
      nativeHistogram(g.frame_histogram);
      draw('nativeFpsGraph',['fps']);draw('nativeGpuTimeline',['gpu_ms']);
    }
  }
  function presetHUD(name){
    nativeMenu(false);
    show('nativeHudStage',name==='native');
    body.classList.toggle('native-mode',name==='native');
    preset=name;el('metalhud').dataset.preset=name;
    each('[data-hud-preset]',function(b){
      var on=b.dataset.hudPreset===name;
      b.setAttribute('aria-pressed',String(on));b.classList.toggle('active',on);
    });
  }
  // Keep intent separate from the actual grant. Safari can release a lock at
  // any time, and a grant may arrive after the user has already turned it off.
  var wakeKey='metalpulse.awake', wantWake=false, wakeLock=null, wakePending=false;
  var wakeEpoch=0, wakeRetry=null, wakeRetried=false, pageAway=false;
  function paintWake(){
    var active=!!wakeLock&&!wakeLock.released;
    each('.wake-lock',function(b){
      b.hidden=!paired||isSettings;
      b.setAttribute('aria-pressed',String(active));
      b.setAttribute('aria-label',t.wake);
      b.textContent=active?t.awake:wantWake?t.wakeWait:t.wake;
    });
  }
  function pauseWake(){
    wakeEpoch++;wakePending=false;
    clearTimeout(wakeRetry);wakeRetry=null;
    var old=wakeLock;wakeLock=null;
    if(old&&!old.released)old.release().catch(function(){});
    paintWake();
  }
  function stopWake(reason){
    wantWake=false;wakeRetried=false;
    try{sessionStorage.removeItem(wakeKey);}catch(_){}
    pauseWake();
    if(reason)set('wakeReason',reason+' '+t.wakeManual);
    show('wakeNotice',!!reason);
  }
  function canWake(){
    return paired&&!isSettings&&wantWake&&!pageAway&&document.visibilityState==='visible';
  }
  function requestWake(){
    if(!canWake()||wakeLock||wakePending||wakeRetry!==null)return;
    if(!window.isSecureContext)return stopWake(t.wakeHTTP);
    if(!navigator.wakeLock||typeof navigator.wakeLock.request!=='function')return stopWake(t.wakeMissing);
    var epoch=wakeEpoch;
    wakePending=true;paintWake();
    function denied(){
      if(epoch!==wakeEpoch)return;
      wakePending=false;
      if(canWake())stopWake(t.wakeDenied);
    }
    function granted(lock){
      if(epoch!==wakeEpoch||!canWake()){
        if(epoch===wakeEpoch)wakePending=false;
        lock.release().catch(function(){});return;
      }
      wakePending=false;wakeLock=lock;
      function released(){
        if(wakeLock!==lock)return;
        wakeLock=null;paintWake();
        if(!canWake())return;
        // At most one automatic retry per foreground visit, even if the OS
        // immediately revokes every grant (for example, low battery).
        if(wakeRetried)return stopWake(t.wakeLost);
        wakeRetried=true;
        wakeRetry=setTimeout(function(){wakeRetry=null;requestWake();},1000);
      }
      lock.addEventListener('release',released);
      if(lock.released)return released();
      try{sessionStorage.setItem(wakeKey,'1');}catch(_){}
      paintWake();
    }
    try{navigator.wakeLock.request('screen').then(granted,denied);}catch(_){denied();}
  }
  function resumeWake(){
    if(!paired||isSettings)return;
    try{wantWake=sessionStorage.getItem(wakeKey)==='1';}catch(_){}
    paintWake();requestWake();
  }
  function initWake(){
    each('.wake-lock',function(b){
      b.onclick=function(){
        if(wantWake)return stopWake();
        show('wakeNotice',false);wantWake=true;requestWake();
      };
    });
    el('wakeDismiss').onclick=function(){show('wakeNotice',false);};
    document.addEventListener('visibilitychange',function(){
      if(document.visibilityState!=='visible')return pauseWake();
      wakeRetried=false;requestWake();
    });
    window.addEventListener('pagehide',function(){pageAway=true;pauseWake();});
    window.addEventListener('pageshow',function(e){
      pageAway=false;
      if(e.persisted){wakeRetried=false;resumeWake();}
      else requestWake();
    });
  }
  function focusHUD(on){
    var wasFocused=focused;focused=on;body.classList.toggle('hud-focus',on);
    el('hudFocusBtn').setAttribute('aria-pressed',String(on));set('hudFocusBtn','▣ '+(on?t.exit:t.focus));
    if(on)window.scrollTo(0,0);
    else if(wasFocused&&paired&&mode==='game')el('metalhud').scrollIntoView();
  }
  function navigate(id){
    each('.nav a',function(a){
      var active=a.dataset.section===id || (id==='auto'&&a.pathname==='/auto') || (id==='settings'&&a.id==='prefs');
      a.classList.toggle('active',active);
      if(active)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current');
    });
  }
  function openSection(){
    var hash=location.hash.slice(1);
    if(/^(performance|metalhud|network|sensors|overview)$/.test(hash)&&!el(hash).hidden){
      navigate(hash);el(hash).scrollIntoView();
    }
  }
  function initUI(){
    var probe=node('div');probe.className='gap-probe';probe.appendChild(node('i'));probe.appendChild(node('i'));body.appendChild(probe);
    body.classList.toggle('no-flex-gap',probe.scrollHeight!==1);body.removeChild(probe);
    navigate(isSettings?'settings':page==='game'?'metalhud':page==='system'?'performance':location.pathname==='/'?'overview':'auto');
    show('compactBtn',!isSettings);
    show('metalhud',page!=='system');show('fpsLegend',page!=='system');
    if(page==='game')el('monitor').insertBefore(el('metalhud'),el('overview'));
    each('a[data-section]',function(a){
      a.onclick=function(e){
        if(!paired||isSettings||e.ctrlKey||e.metaKey||e.shiftKey||e.altKey)return;
        var id=a.dataset.section;
        if(el(id).hidden||id==='overview'&&page!=='auto')return;
        e.preventDefault();navigate(id);
        if(id==='overview')window.scrollTo(0,0);else el(id).scrollIntoView();
      };
    });
    initWake();initNative();
    ranges('ranges');ranges('modalRanges');
    each('[data-hud-preset]',function(b){
      b.onclick=function(){
        var wasNative=preset==='native';
        userLayout=true;presetHUD(b.dataset.hudPreset);
        if(preset==='native'||preset==='touch')focusHUD(true);
        else if(wasNative)focusHUD(false);
        render();
      };
    });
    debug.forEach(function(pair){
      var box=node('div',null,'metal-debug-item'),value=node('strong');
      value.id='debug_'+pair[1];box.appendChild(node('span',pair[0]));box.appendChild(value);
      el('debugFields').appendChild(box);
    });
    el('hudFocusBtn').onclick=function(){userLayout=true;focusHUD(!focused);render();};
    el('compactBtn').onclick=function(){
      var on=body.classList.toggle('compact');this.setAttribute('aria-pressed',String(on));
      this.textContent=on?'▣ Overview':'▣ Compact';render();
    };
    try{body.classList.toggle('light',localStorage.getItem('metalpulse.theme')==='light');}catch(_){}
    el('themeBtn').onclick=function(){
      var light=body.classList.toggle('light');this.setAttribute('aria-pressed',String(light));
      try{localStorage.setItem('metalpulse.theme',light?'light':'dark');}catch(_){}
      render();
    };
    el('fullscreenBtn').onclick=function(){
      var doc=document.documentElement,active=document.fullscreenElement||document.webkitFullscreenElement;
      var fn=active?(document.exitFullscreen||document.webkitExitFullscreen):(doc.requestFullscreen||doc.webkitRequestFullscreen);
      function unsupported(){set('conn',t.failedFull);}
      if(!fn){unsupported();return;}
      try{var p=fn.call(active?document:doc);if(p&&p.catch)p.catch(unsupported);}catch(_){unsupported();}
    };
    el('allSensors').onclick=function(){expanded=!expanded;set('allSensors',expanded?t.less:t.allSensors);render();};
    each('[data-metric]',function(item){
      item.onclick=function(){openDetail(item.dataset.metric,item);};
      item.onkeydown=function(e){if(e.key==='Enter'||e.key===' '){e.preventDefault();item.click();}};
    });
    el('closeModal').onclick=closeDetail;
    el('detailOverlay').onclick=function(e){if(e.target===this)closeDetail();};
    document.addEventListener('keydown',function(e){
      if(e.key==='Escape'){
        if(!el('wakeNotice').hidden){show('wakeNotice',false);return;}
        if(!el('nativePresetDock').hidden){nativeMenu(false);el('nativePresetGear').focus();return;}
        if(metric)closeDetail();else if(focused){userLayout=true;focusHUD(false);render();}
        else if(body.classList.contains('compact'))el('compactBtn').click();
      }
      if(metric&&e.key==='Tab'){
        var first=el('closeModal'),last=el('modalRanges').lastChild;
        if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus();}
        else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus();}
      }
    });
    each('canvas',function(c){
      c.onmousemove=function(e){inspectChart(c,e);};
      c.onmouseleave=function(){show('tooltip',false);};
    });
    window.addEventListener('scroll',function(){show('tooltip',false);});
  }
  function openDetail(key,trigger){
    metric=key;previousFocus=trigger;show('tooltip',false);
    el('detailOverlay').classList.add('open');body.classList.add('modal-open');
    el('closeModal').focus();render();
  }
  function closeDetail(){
    metric='';show('tooltip',false);el('detailOverlay').classList.remove('open');body.classList.remove('modal-open');
    if(previousFocus&&paired)previousFocus.focus();previousFocus=null;
  }
  function stats(k){
    var min,max,sum=0,count=0;
    visible[source(k)].forEach(function(x){
      if(!valid(x[k]))return;
      min=count?Math.min(min,x[k]):x[k];max=count?Math.max(max,x[k]):x[k];sum+=x[k];count++;
    });
    return {min:min,max:max,avg:count?sum/count:null,count:count};
  }
  function updateDetail(){
    var summary=stats(metric);
    set('modalTitle',title(metric));
    set('modalSub',[status.demo?'DEMO':'',source(metric)==='game'?'MetalHUD':t.overall,timeLabel(),summary.count+' '+t.samples].filter(Boolean).join(' · '));
    set('modalValue',format(metric,latest[source(metric)][metric]));
    set('modalAvg',format(metric,summary.avg));set('modalPeak',format(metric,summary.max));set('modalMin',format(metric,summary.min));
    draw('detailChart',[metric]);
  }
  function info(k){
    var x=current[k];
    if(x.at&&!fresh(k))return t.stale;
    return x.detail||x.state||t.waiting;
  }
  function delta(k){
    var stream=visible[source(k)],n=stream.length;
    var a=latest[source(k)][k],b=n>1?stream[n-2][k]:null;
    if(!valid(a)||!valid(b)||time(stream[n-1])-time(stream[n-2])>11000)return '';
    var diff=a-b;
    return (diff>0?'↑ ':diff<0?'↓ ':'')+fmt(Math.abs(diff),1)+(unit(k)==='%'?' pp':unit(k));
  }
  function updateHUD(g,s){
    var res=g.width&&g.height?g.width+' × '+g.height:'—';
    set('metalGameName',g.active?g.name||t.game:t.noGame);set('metalBackend',g.backend||'—');set('metalResolution',res);
    set('metalProcess',[g.pid?'PID '+g.pid:'',g.layer?'Layer '+g.layer:'',valid(g.runtime_seconds)?duration(g.runtime_seconds):''].filter(Boolean).join(' · ')||info('game'));
    set('gameDetail',info('game'));
    set('sessionState',g.active?'● IN GAME':current.game.at&&!fresh('game')?t.stale:t.idle);
    el('sessionState').classList.toggle('inactive',!g.active);
    set('hudFeed',(status.demo?'DEMO · ':'')+(connState==='live'&&current.game.at&&!fresh('game')?t.stale:t[connState]));
    el('hudFeed').classList.toggle('real',!status.demo&&g.active&&connState==='live');
    if(preset==='native'){renderNative(g,s,res);return;}
    ['metalFps','metalAvgFps','metalLowFps','metalGpuTime','metalFrameTime'].forEach(function(id,i){
      var k=['fps','avg_fps','low1_fps','gpu_ms','frame_ms'][i];
      set(id,fmt(g[k],1));set(k+'Delta',delta(k));
    });
    ['cpu_pct','gpu_pct','cpu_temp_c','gpu_temp_c','cpu_w','gpu_w'].forEach(function(k){set('hud_'+k,format(k,s[k]));});
    debug.forEach(function(pair){
      var k=pair[1],n=g[k]==null?(g.hud||{})[k]:g[k];
      if(k==='resolution')n=res;
      if(k==="api"&&g.active&&(g.backend||g.basis==="metalperftrace"))n="Apple Metal";
      if(k==='pid')n=[g.name,g.pid].filter(Boolean).join(' · ');
      if(/_ms$/.test(k))n=v(n,' ms',2);
      if(/_seconds$/.test(k))n=duration(n);
      var id='debug_'+k;
      set(id,n==null||n===''?'—':n);el(id).title=el(id).textContent;
    });
    draw('metalFpsMini',['fps'],true);
    ['Fps','Gpu','Frame'].forEach(function(tag,i){
      var k=['fps','gpu_ms','frame_ms'][i];
      set('metal'+tag+'ChartNow',format(k,g[k]));
      draw('metal'+tag+'Chart',[k]);
    });
  }
  function percent(x){return Math.max(0,Math.min(100,valid(x)?x:0));}
  function width(id,x){el(id).style.width=percent(x)+'%';}
  function updateSystem(s){
    [['cpu','cpu_pct'],['gpu','gpu_pct'],['memory','ram_pct'],['temp','cpu_temp_c']].forEach(function(pair){
      var k=pair[1];
      set(pair[0]+'Value',fmt(s[k],1));set(k+'Delta',delta(k));draw(pair[0]+'Spark',[k],true);
    });
    set('cpu_pctInfo',[s.cpu_cores_pct?s.cpu_cores_pct.length+' '+t.cores:'',v(s.cpu_mhz,' MHz')].filter(Boolean).join(' · '));
    set('gpu_pctInfo',v(s.gpu_mhz,' MHz'));
    set('ram_pctInfo',fmt(gb(s.memory_used_bytes),1)+' / '+v(gb(s.memory_total_bytes),' GiB',1));
    set('cpu_temp_cInfo','GPU '+v(s.gpu_temp_c,' °C',1));
    set('thermalRingValue',v(s.cpu_temp_c,'°'));
    el('thermalRing').setAttribute('stroke-dashoffset',String(251-2.51*percent(s.cpu_temp_c)));
    set('gpuTemp',v(s.gpu_temp_c,' °C',1));set('fanSpeed',v(s.fan_rpm,' RPM'));set('uptime',duration(s.uptime_seconds));
    set('powerValue',fmt(s.system_w,1));
    var other=valid(s.system_w)&&valid(s.cpu_w)&&valid(s.gpu_w)?s.system_w-s.cpu_w-s.gpu_w:null;
    if(other<0)other=null;
    [s.cpu_w,s.gpu_w,other].forEach(function(w,i){
      var key=['CPU','GPU','Other'][i]+'Power';
      set(key,v(w,' W',1));width(key+'Bar',s.system_w>0&&valid(w)?100*w/s.system_w:0);
    });
    set('memoryTitle',v(gb(s.memory_total_bytes),' GiB',1));
    set('memUsedLarge',v(s.ram_pct,'%',1));width('memUsedBar',s.ram_pct);
    set('memUsed',v(gb(s.memory_used_bytes),' GiB',1));set('memFree',v(gb(s.memory_available_bytes),' GiB',1));
    set('swapUsed',v(gb(s.swap_used_bytes),' GiB',1));set('swapTotal',v(gb(s.swap_total_bytes),' GiB',1));
    set('downloadValue',format('network_rx_bps',s.network_rx_bps));set('uploadValue',format('network_tx_bps',s.network_tx_bps));
    set('diskTitle',t.dataVolume+' · '+t.free+' '+fmt(gb(s.disk_free_bytes),1)+' / '+v(gb(s.disk_total_bytes),' GiB',1));
    set('diskRead',format('disk_read_bps',s.disk_read_bps));set('diskWrite',format('disk_write_bps',s.disk_write_bps));
    draw('performanceChart',page==='system'?['cpu_pct','gpu_pct']:['cpu_pct','gpu_pct','fps']);
    draw('memoryChart',['ram_pct']);draw('networkChart',['network_rx_bps','network_tx_bps']);draw('diskChart',['disk_read_bps','disk_write_bps']);
    updateSensors(s);
  }
  function updateSensors(s){
    var cores=el('cores'),rows=el('sensorRows'),values=s.cpu_cores_pct||[];
    if(cores.children.length!==values.length){
      cores.textContent='';
      values.forEach(function(_,i){
        var b=node('button'),k='core_'+i;
        b.appendChild(node('span','CPU '+i));b.appendChild(node('strong'));b.appendChild(node('i'));
        b.onclick=function(){openDetail(k,b);};cores.appendChild(b);
      });
    }
    values.forEach(function(n,i){
      var b=cores.children[i];b.children[1].textContent=v(n,'%');b.lastChild.style.width=percent(n)+'%';
    });
    if(!rows.children.length){
      sensors.forEach(function(k){
        var tr=node('tr'),name=node('td'),b=node('button',title(k),'sensor-name');
        b.onclick=function(){openDetail(k,b);};name.appendChild(b);tr.appendChild(name);
        for(var i=0;i<4;i++)tr.appendChild(node('td'));
        rows.appendChild(tr);
      });
    }
    sensors.forEach(function(k,i){
      var tr=rows.children[i];tr.hidden=!expanded&&i>=4;
      if(tr.hidden)return;
      var summary=stats(k),available=valid(s[k]);
      tr.children[1].textContent=format(k,s[k]);tr.children[2].textContent=format(k,summary.min);tr.children[3].textContent=format(k,summary.max);
      tr.children[4].textContent=available?(status.demo?'DEMO':t.live):t.unknown;
      tr.children[4].className=available?'sensor-status':'';
    });
  }
  function render(){
    if(!paired||isSettings)return;
    endTime=Date.now()+skew+900;
    ['game','system'].forEach(function(k){
      latest[k]=fresh(k)?current[k]:{};
      visible[k]=history[k].filter(function(x){var ts=time(x);return ts>=endTime-span*1000&&ts<=endTime+1500;});
    });
    var g=latest.game,s=latest.system;
    var next=page==='auto'?(g.active?'game':'idle'):page;
    var small=window.innerHeight<=520&&window.innerWidth<=900&&window.innerWidth>window.innerHeight;
    if(next!==mode||small!==smallScreen){
      mode=next;smallScreen=small;
      el('monitor').className=next;
      if(!userLayout){
        presetHUD(small?'touch':'gaming');
        focusHUD(small&&next==='game');
      }
    }
    if(mode!=='idle')set('overviewTitle',t.hw);
    clock();
    set('device',s.model||status.platform||'MetalPulse '+(status.version||''));
    set('detail',info('system'));
    set('updateLabel',fresh('system')?stamp(new Date(time(s))):info('system'));
    set('footStatus',[transport,t[connState],timeLabel()].filter(Boolean).join(' · '));
    each('[data-seconds]',function(b){
      var on=Number(b.dataset.seconds)===span;b.classList.toggle('active',on);b.setAttribute('aria-pressed',String(on));
    });
    each('.range-label',function(x){x.textContent=timeLabel();});
    chartKeys=getComputedStyle(body);
    if(page!=='system')updateHUD(g,s);
    if(!focused)updateSystem(s);
    if(metric)updateDetail();
  }
  function seriesColor(k,multi){
    if(multi&&k==='fps')return 'green';
    if(k==='frame_ms'||/_temp_c$/.test(k))return 'amber';
    if(k==='ram_pct'||/_bytes$/.test(k))return 'blue';
    if(/^gpu|_tx_|_write_/.test(k))return 'purple';
    return 'cyan';
  }
  // Timestamp-based plots. Missing fields and sampling gaps always break the line.
  function draw(id,keys,mini){
    var c=el(id),w=c.clientWidth,h=c.clientHeight;
    if(!w||!h)return;
    var ctx=c.getContext('2d');if(!ctx)return;
    var scale=Math.min(window.devicePixelRatio||1,2);
    if(c.width!==Math.round(w*scale)||c.height!==Math.round(h*scale)){
      c.width=Math.round(w*scale);c.height=Math.round(h*scale);
    }
    ctx.setTransform(scale,0,0,scale,0,0);ctx.clearRect(0,0,w,h);
    var nativeChart=id.indexOf('native')===0;
    if(nativeChart&&h<55)mini=true;
    var top=mini?3:10,bottom=h-(mini?3:17),left=mini?1:34,right=w-5;
    var count=0,max=0,min=Infinity,divisions=h>=160?4:2;
    keys.forEach(function(k){
      var s=stats(k);
      if(s.count){count+=s.count;max=Math.max(max,s.max);min=Math.min(min,s.min);}
    });
    if(!mini&&unit(keys[0])==='%')max=Math.max(100,max);
    var quantum=Math.pow(10,Math.floor(Math.log10(Math.max(1,max))))/5;
    max=Math.max(1,Math.ceil(max/quantum)*quantum);
    min=mini&&count?Math.max(0,min-1):0;
    if(mini&&count)max=Math.max(max,min+2);
    var muted=nativeChart?'#a6b1bf':chartKeys.getPropertyValue('--muted').trim();
    if(!mini){
      ctx.font='10px -apple-system, sans-serif';ctx.textAlign='right';ctx.textBaseline='middle';ctx.fillStyle=muted;
      ctx.strokeStyle=nativeChart?'#262b30':chartKeys.getPropertyValue('--line').trim();
      for(var i=0;i<=divisions;i++){
        var y=Math.round(top+(bottom-top)*i/divisions)+.5,n=max*(1-i/divisions);
        ctx.beginPath();ctx.moveTo(left,y);ctx.lineTo(right,y);ctx.stroke();
        var label=n>=1e9?fmt(n/1e9,1)+'G':n>=1e6?fmt(n/1e6,1)+'M':n>=1000?fmt(n/1000,1)+'k':fmt(n,n%1?1:0);
        ctx.fillText(label,left-5,y,left-5);
      }
      ctx.fillText(t.now,right,h-5);ctx.textAlign='left';ctx.fillText('−'+timeLabel(),left,h-5);
      if(!count){ctx.textAlign='center';ctx.fillText(t.unknown,(left+right)/2,h/2);}
    }
    if(nativeChart&&mini&&!count){ctx.fillStyle=muted;ctx.font='10px sans-serif';ctx.textAlign='center';ctx.fillText(t.unknown,w/2,h/2+3);}
    c._plot={left:left,right:right,keys:keys};
    c.setAttribute('aria-label',keys.map(function(k){return title(k)+' '+format(k,latest[source(k)][k]);}).join(', '));
    keys.forEach(function(k){
      var group=source(k),color=chartKeys.getPropertyValue('--'+seriesColor(k,keys.length>1)).trim();
      if(nativeChart)color=k==='fps'?'#d7e6f6':k==='gpu_ms'?'#b5d7bc':'#8abef0';
      var gradient=ctx.createLinearGradient(0,top,0,bottom);
      var rgb=[1,3,5].map(function(i){return parseInt(color.slice(i,i+2),16);}).join(',');
      gradient.addColorStop(0,'rgba('+rgb+',0.19)');gradient.addColorStop(1,'rgba('+rgb+',0.01)');
      var points=[],prev=0;
      function flush(){
        if(!points.length)return;
        var first=points[0],last=points[points.length-1];
        ctx.beginPath();ctx.moveTo(first[0],first[1]);
        for(var m=1;m<points.length;m++)ctx.lineTo(points[m][0],points[m][1]);
        ctx.lineWidth=mini?1.5:1.8;ctx.lineJoin='round';ctx.strokeStyle=color;ctx.stroke();
        ctx.lineTo(last[0],bottom);ctx.lineTo(first[0],bottom);ctx.closePath();ctx.fillStyle=gradient;ctx.fill();
        ctx.beginPath();ctx.arc(last[0],last[1],mini?1.8:2.6,0,Math.PI*2);ctx.fillStyle=color;ctx.fill();points=[];
      }
      visible[group].forEach(function(x){
        var at=time(x),n=x[k];
        var maxGap=span>=900?Math.max(26000,span*1000/100):group==='game'?3500:11000;
        if(!valid(n)||at-prev>maxGap)flush();
        if(valid(n))points.push([left+(right-left)*Math.min(1,1-(endTime-at)/(span*1000)),bottom-(bottom-top)*(n-min)/(max-min)]);
        prev=at;
      });
      flush();
    });
  }
  function inspectChart(c,e){
    var plot=c._plot;if(!plot)return;
    var x=e.clientX-c.getBoundingClientRect().left;
    var at=endTime-span*1000*(plot.right-x)/(plot.right-plot.left);
    var lines=[];
    plot.keys.forEach(function(k){
      var nearest,dist=Math.max(2050,span*1000/140);
      visible[source(k)].forEach(function(sample){
        var d=Math.abs(time(sample)-at);if(d<dist){dist=d;nearest=sample;}
      });
      if(nearest&&valid(nearest[k]))lines.push(stamp(new Date(time(nearest)))+'  '+title(k)+'  '+format(k,nearest[k]));
    });
    var tip=el('tooltip');show('tooltip',lines.length>0);set('tooltip',lines.join('\n'));
    tip.style.left=Math.max(4,Math.min(e.clientX+10,window.innerWidth-tip.offsetWidth-5))+'px';
    tip.style.top=Math.max(4,e.clientY-tip.offsetHeight-12)+'px';
  }
  var update=null,updateBusy=false,updateReading=false,dirty=false,approval='',restarting=0,renewTimer;
  function actionAllowed(x){
    return !!(status.admin&&x&&x.verified_updates===true&&x.latest&&(x.state==='available'||x.state==='ready'));
  }
  function buttons(){
    var running=updateBusy||!status.admin||!update||/^(checking|downloading|installing)$/.test(update.state);
    el('fields').disabled=running;el('save').disabled=running||!dirty;
    el('check').disabled=running||dirty;el('install').disabled=running||dirty||!actionAllowed(update);
    el('doInstall').disabled=el('install').disabled||!approval;
  }
  function displayUpdate(x){
    update=x;
    var offer=!!(x.latest && /^(available|ready|downloading)$/.test(x.state));
    show('notify',offer);
    if(!isSettings)return;
    if(approval&&(!actionAllowed(x)||x.latest!==approval)){approval='';show('confirm',false);set('errors',t.changed);}
    set('current',x.current||status.version||'—');set('latest',x.latest||'—');set('notes',x.notes||'—');
    var label=x.state==='idle'?t.pending:x.state==='current'?t.checked:t[x.state]||x.state||'';
    set('updateState',label+(x.verified_updates===false?' · '+t.unavailable:''));
    set('lastAction',x.last_install&&x.last_install!==x.state?(t[x.last_install]||x.last_install):'');
    if(x.error)set('errors',x.error);
    if(!dirty){
      el('repo').value=x.source||'';el('channel').value=x.channel||'stable';
      el('autoCheck').checked=x.auto_check===true;el('autoDownload').checked=x.auto_download===true;
    }
    buttons();
  }
  function readUpdate(initial){
    if(updateBusy||updateReading||(!isSettings&&!status.admin))return;
    clearTimeout(renewTimer);updateReading=true;
    api('update',null,function(x,code){
      updateReading=false;
      if(!x && !(code===403&&!status.admin)){
        if(isSettings){
          conn('offline');
          if(Date.now()<restarting)set('updateState',t.restart);
          else {set('errors',t.failed);set('updateState','');}
          renewTimer=setTimeout(function(){readUpdate(initial);},3000);
        }
        return;
      }
      if(isSettings){
        paired=true;show('pair',false);show('settings',true);conn('live');
        if(!status.admin){
          set('current',status.version);show('config',false);show('check',false);show('install',false);
          return;
        }
        if(restarting&&x.state!=='installing')restarting=0;
      }
      if(x && !updateBusy)displayUpdate(x);
      if(isSettings)renewTimer=setTimeout(function(){readUpdate(false);},
        /^(checking|downloading|installing)$/.test(x.state)||restarting?1100:5500);
    });
  }
  function act(name,payload){
    if(updateBusy||!status.admin)return;
    set('errors','');set('saved','');
    updateBusy=true;buttons();approval='';show('confirm',false);
    api('update/'+name,payload,function(ok,code,res){
      updateBusy=false;
      if(!ok){set('errors',res&&res.error||t.failed);}
      else if(name==='config'){dirty=false;set('saved',t.saved);}
      else if(name==='install'){restarting=Date.now()+35000;set('updateState',t.restart);}
      buttons();readUpdate(false);
    });
  }
  el('config').oninput=el('config').onchange=function(){dirty=true;set('saved','');approval='';show('confirm',false);buttons();};
  el('config').onsubmit=function(e){
    e.preventDefault();
    if(!dirty)return;
    act('config',{auto_check:el('autoCheck').checked,auto_download:el('autoDownload').checked,channel:el('channel').value,source:el('repo').value.trim()});
  };
  el('check').onclick=function(){act('check',{});};
  el('install').onclick=function(){
    if(!actionAllowed(update))return;
    approval=update.latest;
    set('question',t.confirm.replace('{v}',approval));show('confirm',true);buttons();el('cancel').focus();
  };
  el('cancel').onclick=function(){approval='';show('confirm',false);buttons();el('install').focus();};
  el('doInstall').onclick=function(){
    if(approval&&update.latest===approval&&actionAllowed(update)) act('install',{confirm:true});
  };
  function pairing(revoke){
    if(!status.admin||!status.lan||(revoke&&!window.confirm(t.revoking)))return;
    el('rotate').disabled=el('revoke').disabled=true;
    api('pair/rotate',{revoke:revoke},function(ok){
      el('rotate').disabled=el('revoke').disabled=false;set('pairStatus',ok?t.rotated:t.failed);
    });
  }
  el('rotate').onclick=function(){pairing(false);};
  el('revoke').onclick=function(){pairing(true);};

  initUI();start();
  window.addEventListener('resize',function(){if(!isSettings && paired)render();});
  setInterval(function(){
    if(!paired||isSettings)return;
    clock();
    if(socket&&Date.now()-(socket._received?lastMsg:socket._started)>6500) {
      var old=socket;socket=null;old.close();connect();poll();
    }
    if(Date.now()-lastMsg>6000&&connState==='live')conn('retry');
    if(Date.now()-lastMsg>1800)render();
  },1000);
  setInterval(function(){
    if(paired)api('status',null,function(s){if(s)server(s);});
  },15000);
  setInterval(function(){if(paired&&!isSettings)readUpdate(false);},60000);
})();
