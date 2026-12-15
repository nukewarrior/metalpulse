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
  document.querySelector('nav [href="/'+page+'"]').setAttribute('aria-current','page');
  el('prefs').setAttribute('aria-label',t.settings);
  set('lang',lang==='zh'?'EN':'中文');
  el('lang').onclick=function(){
    try{localStorage.setItem('metalpulse.language',lang==='zh'?'en':'zh');location.reload();}catch(_){/* Optional preference only. */}
  };

  var skew=0, status={}, paired=false, mode='', current={game:{},system:{}}, history={game:[],system:[]}, connState='connecting', transport='';
  var socket=null, retryTimer=null, pollingTimer=null, failures=0, pollPending=false, lastMsg=0, era=0;
  function conn(state) {connState=state;set('conn',t[state]);el('conn').className='connection'+(state==='live'?' live':'');}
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
    liveStateReset();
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
    status=s;show('demo',s.demo===true);set('host','MetalPulse '+(s.version||'')+(s.clients!=null?' · '+s.clients+' '+t.devices:''));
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
      api('history',null,function(data){
        if(!data){conn('offline');retryTimer=setTimeout(start,3000);return;}
        paired=true;show('pair',false);show('monitor',true);
        ['game','system'].forEach(function(k){(Array.isArray(data[k])?data[k]:[]).slice(-180).forEach(function(x){remember(k,x);});});
        render();readUpdate(false);connect();poll();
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
    if(key==='game'&&(x.pid!==current[key].pid||x.active!==current[key].active||x.layer!==current[key].layer)) a.length=0;
    if(key==='system'&&valid(x.memory_total_bytes)&&x.memory_total_bytes>0&&valid(x.memory_used_bytes))
      x.ram_pct=x.memory_used_bytes*100/x.memory_total_bytes;
    current[key]=x;
    if(a.length&&at===time(a[a.length-1]))a.pop();
    a.push(x);if(a.length>180)a.shift();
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
  function clock(){
    if(mode!=='idle')return;
    var d=new Date();set('value',pad(d.getHours())+':'+pad(d.getMinutes())+':'+pad(d.getSeconds()));
    set('date',d.toLocaleDateString(lang==='zh'?'zh-CN':'en-US',{month:'short',day:'numeric',weekday:'short'}));
  }
  var rows={
    cpu:[['temp','cpu_temp_c',' °C',1],['power','cpu_w',' W',1],['freq','cpu_mhz',' MHz',0]],
    gpu:[['temp','gpu_temp_c',' °C',1],['power','gpu_w',' W',1],['freq','gpu_mhz',' MHz',0]],
    ram:[['free','free',' GiB',1],['overall','system_w',' W',1],['fan','fan_rpm',' RPM',0]]
  };
  var systemKeys=['cpu_pct','gpu_pct','ram_pct','cpu_temp_c','gpu_temp_c','cpu_w','gpu_w','cpu_mhz','gpu_mhz','system_w','fan_rpm'];
  var selected='fps', gameSelected='fps', systemSelected='cpu_pct';
  function buildCards(){
    var cards=el('cards');
    Object.keys(rows).forEach(function(part){
      var card=node('section',null,'card stat '+part),head=node('div',null,'statTop');
      var value=node('b'),num=node('span'),suffix=node('small');
      num.id=part+'Main';suffix.id=part+'Suffix';
      value.appendChild(num);value.appendChild(suffix);
      head.appendChild(node('span',part==='ram'?t.ram:part.toUpperCase()));head.appendChild(value);card.appendChild(head);
      rows[part].forEach(function(r){
        var box=node('div',null,'metric'),data=node('strong');data.id=r[1];
        box.appendChild(node('span',t[r[0]]));box.appendChild(data);card.appendChild(box);
      });
      cards.appendChild(card);
    });
  }
  function updateCards(s) {
    ['cpu','gpu','ram'].forEach(function(k){
      if(k==='ram'){
        set(k+'Main',fmt(gb(s.memory_used_bytes),1));set(k+'Suffix',valid(s.memory_total_bytes)?' / '+fmt(gb(s.memory_total_bytes),1)+' GiB':'');
      }else{
        set(k+'Main',fmt(s[k+'_pct']));set(k+'Suffix',valid(s[k+'_pct'])?' %':'');
      }
      rows[k].forEach(function(r){var n=s[r[1]];if(r[1]==='free')n=valid(s.memory_available_bytes)?s.memory_available_bytes:
        (valid(s.memory_total_bytes)&&valid(s.memory_used_bytes)?s.memory_total_bytes-s.memory_used_bytes:null);
        set(r[1],v(r[1]==='free'?gb(n):n,r[2],r[3]));});
    });
  }
  function layout(next){
    mode=next;
    el('monitor').className=next;
    var sum=el('summary'),sw=el('switch');
    sum.textContent='';sw.textContent='';
    function line(name,id){
      var d=node('div'),b=node('b');b.id=id;
      if(name)d.appendChild(node('small',name));
      d.appendChild(b);sum.appendChild(d);
    }
    if(next==='idle')line('','date');
    else if(next==='game'){line(t.avg,'avg');line(t.low,'low');}
    else {line('GPU','gpuBrief');line(t.ram,'memBrief');}
    selected=next==='game'?gameSelected:systemSelected;
    if(next==='game') {
      [['fps','FPS'],['gpu_ms','GPU ms'],['frame_ms','Frame ms']].forEach(function(m){
        var button=node('button',m[1]);
        button.type='button';button.setAttribute('aria-pressed',String(m[0]===selected));
        button.onclick=function(){
          selected=gameSelected=m[0];
          Array.prototype.forEach.call(sw.children,function(child){child.setAttribute('aria-pressed',String(child===button));});
          render();
        };
        sw.appendChild(button);
      });
    } else {
      var pick=node('select');pick.setAttribute('aria-label',t.clip);
      systemKeys.forEach(function(k){var opt=node('option',t[k]);opt.value=k;pick.appendChild(opt);});
      pick.value=selected;pick.onchange=function(){selected=systemSelected=pick.value;render();};sw.appendChild(pick);
    }
    clock();
  }
  function render(){
    if(!paired||isSettings)return;
    var g=fresh('game')?current.game:{},s=fresh('system')?current.system:{};
    var next=page==='auto'?(g.active?'game':'idle'):page;
    if(next!==mode)layout(next);
    if(mode==='game') {
      show('times',true);set('times','GPU '+v(g.gpu_ms,' ms',1)+'  ·  '+t.frame_ms+' '+v(g.frame_ms,' ms',1));
      set('name',g.active?(g.name||t.game):t.noGame);
      set('source',[g.backend,g.width&&g.height?g.width+'×'+g.height:'',g.pid?'PID '+g.pid:''].filter(Boolean).join(' · '));
      set('value',fmt(g.fps));set('unit','FPS');set('avg',fmt(g.avg_fps,1));set('low',fmt(g.low1_fps,1));
    }else{
      show('times',false);set('name',mode==='idle'?t.idle:t.hw);set('source',s.model||'');set('unit','');
      if(mode==='system'){set('value',fmt(s.cpu_pct));set('unit','% CPU');set('gpuBrief',v(s.gpu_pct,'%'));set('memBrief',v(s.ram_pct,'%'));}
      else clock();
    }
    updateCards(s);
    var details=[];
    ['game','system'].forEach(function(k){
      if(page!==k&&page!=='auto'&&k==='game')return;
      var x=current[k];
      if(!fresh(k)&&x.at)details.push(t[k]+': '+t.stale);
      else if(x.detail)details.push(t[k]+': '+x.detail);
      else if(x.state&&/error|unavailable|unsupported|ambiguous|denied/i.test(x.state))details.push(t[k]+': '+x.state);
    });
    set('detail',details.join(' · '));el('detail').title=el('detail').textContent;
    set('age',!fresh(mode==='game'?'game':'system')?((mode==='game'?current.game:current.system).at?t.stale:t.waiting):'');
    draw();
  }
  function draw(){
    var canvas=el('plot'),ctx=canvas.getContext('2d');
    if(!ctx)return;
    var w=canvas.clientWidth,h=canvas.clientHeight;
    if(!w||!h)return;
    var scale=Math.min(window.devicePixelRatio||1,2);
    if(canvas.width!==Math.round(w*scale)||canvas.height!==Math.round(h*scale)){
      canvas.width=Math.round(w*scale); canvas.height=Math.round(h*scale);
    }
    ctx.setTransform(scale,0,0,scale,0,0);ctx.clearRect(0,0,w,h);
    var key=mode==='game'?'game':'system', end=Date.now()+skew+900, duration=w>480?60000:30000;
    var unit=selected==='fps'?' FPS':selected.indexOf('_ms')>=0?' ms':selected.indexOf('_pct')>=0?'%':
      selected.indexOf('_temp')>=0?' °C':selected.indexOf('_mhz')>=0?' MHz':selected==='fan_rpm'?' RPM':' W';
    var points=history[key].filter(function(d){return time(d)>=end-duration&&time(d)<=end+1000;});
    var samples=points.filter(function(x){return valid(x[selected]);});
    var last=fresh(key)?current[key][selected]:null;
    set('chartName',key==='game'?t[selected]:v(last,unit,1));
    canvas.setAttribute('aria-label',t[selected]+' · '+v(last,unit,1));
    show('empty',!samples.length);
    set('span',duration/1000+(lang==='zh'?' 秒前':'s ago'));
    var max=unit==='%'?100:1;
    samples.forEach(function(x){max=Math.max(max,x[selected]);});
    var quantum=max<=10?2:max<=60?10:max<=200?20:max<=500?50:500;
    max=Math.ceil(max/quantum)*quantum;
    var top=9,bottom=h-9,tw=w-35;
    var tone=selected.indexOf('cpu')===0?'#99c8ff':selected==='ram_pct'?'#c4b0fc':'#8ff4c9';
    ctx.font=(h>120?'12':'10')+'px sans-serif';
    ctx.textAlign='right';ctx.textBaseline='middle';ctx.fillStyle='#98a8b7';ctx.lineWidth=1;
    var divs=h>120?4:2;
    for(var i=0;i<=divs;i++){
      var y=Math.round(top+(bottom-top)*i/divs)+.5;
      ctx.strokeStyle='#29323c';ctx.beginPath();ctx.moveTo(0,y);ctx.lineTo(tw,y);ctx.stroke();
      ctx.fillText(String(Math.round((1-i/divs)*max*10)/10),w-1,y);
    }
    var gradient=ctx.createLinearGradient(0,0,0,h);
    // Chromium 61 does not accept CSS #RRGGBBAA in every Canvas path.
    var rgb=[tone.slice(1,3),tone.slice(3,5),tone.slice(5)].map(function(x){return parseInt(x,16);}).join(',');
    gradient.addColorStop(0,'rgba('+rgb+',0.27)');gradient.addColorStop(1,'rgba('+rgb+',0)');
    var segment=[],prev=0;
    function flush(){
      if(!segment.length)return;
      var first=segment[0],last=segment[segment.length-1];
      ctx.beginPath();ctx.moveTo(first[0],first[1]);
      segment.slice(1).forEach(function(p){ctx.lineTo(p[0],p[1]);});
      ctx.lineWidth=2;ctx.lineJoin='round';ctx.strokeStyle=tone;ctx.stroke();
      ctx.lineTo(last[0],bottom);ctx.lineTo(first[0],bottom);ctx.closePath();ctx.fillStyle=gradient;ctx.fill();
      ctx.beginPath();ctx.arc(last[0],last[1],2.7,0,Math.PI*2);ctx.fillStyle=tone;ctx.fill();
      segment=[];
    }
    points.forEach(function(d){
      var at=time(d),n=d[selected];
      if(!valid(n)||at-prev>(key==='game'?3500:11000))flush();
      if(valid(n))segment.push([Math.min(tw,tw*(1-(end-at)/duration)),bottom-(bottom-top)*n/max]);
      prev=at;
    });
    flush();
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

  buildCards();start();
  window.addEventListener('resize',function(){if(!isSettings && paired)draw();});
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
