import {screenOption} from '/screen.js'

const $ = id => document.getElementById(id)
const messages = {
 pairScenario:['CG-5 抓包 · 位置对比','CG-5 captured positions'],capture:['抓包样例','Capture sample'],captured:['历史数据','Historical'],pairReady:['两次位置读取','Two position samples'],
 compare:['位置对比','Compare'],viewPair:['查看对比','View changes'],again:['再次读取…','Read again…'],unknown:['运动状态未知','Motion unknown'],
 reference:['已取得一次完整读数。请保持同一设备与热点，在 30 秒内手动确认下一次读取。','First reading ready. Stay on the same mount and hotspot and confirm another read within 30 seconds.'],
 measure:['轴位置','Axis position'],from:['上次计数 · 十六进制','Earlier · hex'],to:['本次计数 · 十六进制','Later · hex'],
 interval:['回复间隔','Reply interval'],counts:['计数变化','Count change'],delta:['角度变化','Angle change'],mean:['平均变化率','Mean change'],
 compareNote:['按短弧计算，假定两次间隔内转动不足半圈。读数相同也不能证明已停转。','Assumes less than half a turn between replies. Equal readings cannot confirm a stop.'],
 slow:['位置回复耗时至少 1 秒，平均变化率可能有偏差。','A position reply took at least 1 s. Timing may skew the mean rate.'],
 example:['来自官方 App 的历史抓包。仅离线计算，不连接设备。','Recorded by the official app. Offline example only. No mount connection.'],
 redactCapture:['仅含历史位置样例，不含当前设备数据或报文。','Historical example only. No current device readings or frames.'],
 incomplete:['读数不完整，无法对比。','Incomplete readings. Cannot compare.'],
 firmware_changed:['固件版本有变化，未对比。','Firmware changed. No comparison.'],
 interval_invalid:['两次读取间隔无效或已达 30 秒。','Invalid interval or at least 30 seconds apart.'],
 ambiguous:['两次读数相隔半圈，方向不确定。','Half a turn apart. Direction is ambiguous.'],
 trace:['记录本次查询报文','Include packets in log'],
 verifyTitle:['确认只读查询','Confirm read-only scan'],
 scopeHelp:['仅查询两轴版本和轴位置，完成后断开。不能控制或停止赤道仪。轴角度不能直接用作天球坐标。','Reads motor versions and axis positions once, then disconnects. Cannot move or stop the mount. Axis angles are not sky coordinates.'],
 verified:['已连接 SkyPortal 热点，已退出官方 App 和其他控制软件。','I joined the SkyPortal hotspot and closed all other mount apps.'],
 readOnce:['确认读取一次','Read once'],live:['实机轴位置','Mount axis angles'],
 available:['仅限 CG-5','CG-5 only'],limited:['仅限内置 CG-5 档案','Built-in CG-5 only'],
 warningLive:['只读，无法控制或停止赤道仪。','Read only. Cannot move or stop the mount.'],
 redactLive:['含实机读数，已省略设备名称、地址及会话信息。','Mount readings included. Name, address and session details omitted.'],
 wifi_required:['未找到匹配的 SkyPortal Wi-Fi。请检查热点、网关和子网。','SkyPortal Wi-Fi not found. Check the hotspot, gateway and subnet.'],
 connect_failed:['连接失败。请退出其他控制软件，检查 Wi-Fi 和模块。','Could not connect. Close other mount apps and check Wi-Fi and the adapter.'],
 skipped:['未读取','Skipped'],stale:['查询忙或已取消。','Scan busy or cancelled.'],
 title:['实机 · 只读','READ ONLY'],equipment:['设备','Equipment'],edit:['管理档案','Profiles'],
 profile:['设备档案','Device profile'],model:['赤道仪型号','Mount model'],adapter:['通信接口','Adapter'],
 test:['离线测试场景','Offline scenario'],normal:['两轴正常','Both axes respond'],missing:['DEC 无响应','DEC timeout'],corrupt:['RA 回包错误','Invalid RA reply'],
 run:['运行离线测试','Run offline test'],running:['正在读取…','Reading…'],results:['模拟回读','Sample readings'],
 link:['本机回环','Loopback'],idle:['未测试','Not tested'],ok:['两轴响应','Both responded'],partial:['部分响应','Partial response'],
 failed:['无有效回包','No valid replies'],timeout:['超时','Timeout'],invalid_reply:['无效回包','Invalid reply'],
 clear:['清除','Clear'],cancel:['取消','Cancel'],report:['诊断日志','Diagnostic log'],export:['导出 JSON','Download JSON'],share:['分享日志','Share log'],
 starting:['正在启动 Inspect…','Starting Inspect…'],retry:['重试启动','Retry startup'],
 sessionFailed:['本机会话创建失败','Local session failed'],
 socketFailed:['本机通信连接失败','Local connection failed'],
 configFailed:['无法加载设备设置','Cannot load device settings'],
 profilesFailed:['设备列表加载失败','Cannot load device list'],
 disconnected:['本机会话已断开','Local session closed'],
 blocked:['仅支持离线测试','Offline tests only'],desktop:['桌面版仅支持离线测试','Desktop · offline tests only'],warning:['仅测试本机样例，无法控制或停止实机。','Local samples only. Cannot move or stop a mount.'],
 connect:['读取实机','Read mount'],close:['关闭','Close'],day:['日间','Day'],night:['夜间','Night'],
 name:['设备名称','Device name'],address:['IPv4 地址（可留空）','IPv4 address (optional)'],port:['端口','Port'],
 metadata:['地址仅保存，测试不会访问。相同型号、接口和名称的档案将被更新。','Address stored only. Saving the same model, adapter and name updates its profile.'],
 save:['保存','Save'],forget:['删除','Delete'],confirm:['确认删除','Confirm delete'],duplicate:['新建','New'],
 redact:['仅含离线结果，已省略设备名称、地址及会话信息。','Offline results only. Name, address and session details omitted.'],
 invalid_device:['请检查名称、IPv4 地址和端口。','Check name, IPv4 address and port.'],
 invalid_config:['档案最多 32 个。','Maximum 32 profiles.'],save_failed:['未能保存设置。','Unable to save.'],
 offline:['会话已断开，请重新打开。','Session closed. Reopen to continue.'],
 sample_failed:['测试未完成，请重试。','Test incomplete. Try again.'],age:[' 秒前',' s ago'],expired:['数据已过期','Expired'],
 error:['操作失败，请重试。','Action failed. Try again.']
}
const key=location.hash.slice(1)
if(key) history.replaceState(null,'',location.pathname)
let token,ws,config,combos,profiles,selected,report,blobURL
let hardware=false,readingMount=false,scanIssue=''
let attempt=0,startTimer,startError=''
let generation=0,epoch=0,busy=false,ready=false,lang='zh',theme='night',deleting=false
const t=k=>messages[k]?.[lang==='zh'?0:1] || k
const combo=d=>combos.find(c=>c.model===d.model && c.adapter===d.adapter)
const put=(id,value)=>$(id).textContent=value
const display=screenOption(api,!!key)

async function api(path,body) {
 const res=await fetch('/api/v1/'+path,{
  method:body?'POST':'GET',
  headers:{Authorization:'Bearer '+token,'Content-Type':'application/json',...(path==='session' && key?{'X-Demo-Key':key}:{})},
  body:body && JSON.stringify(body)
 })
 const data=await res.json()
 if(!res.ok) throw Error(data.error)
 return data
}
function problem(err) {
 const id=$('editor').open?'help':'notice'
 put(id,t(ready ? messages[err.message]?err.message:'error' : 'offline'))
}
function translate(){
 document.documentElement.lang=lang
 display.paint()
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-t]'))el.textContent=t(el.dataset.t)
 put('lang',lang==='zh'?'EN':'中文')
 put('theme',t(theme==='night'?'day':'night'))
 if(key)put('export',t('share'))
 render()
}
// Use the original select API for WebViews without Element.replaceChildren.
function setOptions(id,options){
 const select=$(id)
 select.options.length=0
 for(const option of options)select.add(option)
}
function setProfiles(preferred) {
 profiles=[...combos.map(c=>({model:c.model,adapter:c.adapter,name:c.name,ip:'',port:c.port,builtin:true})),...config.devices]
 selected=profiles.find(d=>!d.builtin && d.model===preferred?.model && d.adapter===preferred.adapter && d.name===preferred.name) || profiles[0]
 setOptions('device',profiles.map((d,i)=>new Option(d.builtin?d.name:d.name+' · '+d.model.toUpperCase(),i)))
 $('device').value=profiles.indexOf(selected)
}
function axisAngle(degrees){
 // Preserve a near-wrap reading without displaying a full turn as 360°.
 const rounded=degrees.toFixed(4)
 return (rounded==='360.0000' ? degrees.toFixed(6) : rounded)+'°'
}
function displayAxis(id,data,expired){
 const el=$(id)
 el.dataset.error=!!data?.error
 el.dataset.partial=!!data?.versionError
 el.querySelector('strong').textContent=!data || expired?'—':data.error?t(data.error):axisAngle(data.degrees)
 el.querySelector('small').textContent=data && !expired && !capture()?data.elapsedMs.toFixed(2)+' ms':''
 el.querySelector('.spec b').textContent=expired?'—':data?.version || (data?.versionError?t(data.versionError):'—')
}
function capture(){
 return report?.source==='capture'
}
function ageSeconds(){
 const times=report?[report.ra.sampledAt,report.dec.sampledAt].filter(Boolean):[]
 return times.length?Math.max(0,Math.floor((Date.now()-Math.min(...times))/1000)):null
}
function canCompare(){
 return report?.source==='skyportal' && ageSeconds()!==null && ageSeconds()<30 &&
  [report.ra,report.dec].every(a=>a.position && a.version && !a.error && !a.versionError)
}
function signed(value,digits){
 return (value>0?'+':'')+value.toFixed(digits)
}
function showChanges(){
 const pair=report.comparison
 put('compareSource',t(capture()?'capture':'live'))
 $('changes').hidden=!pair
 $('again').hidden=capture()
 const slow=pair?.ra.slowReply || pair?.dec.slowReply
 put('reference',capture()?t('example'):slow?t('slow'):pair?'':t('reference'))
 if(pair){
  const format={
   fromCount:n=>n.toString(16).toUpperCase().padStart(6,'0'),
   toCount:n=>n.toString(16).toUpperCase().padStart(6,'0'),
   deltaCounts:n=>signed(n,0),intervalMs:n=>(n/1000).toFixed(3)+' s',
   deltaArcsec:n=>signed(n,3)+'″',meanArcsecPerSec:n=>signed(n,3)+'″/s'
  }
  for(const row of $('changes').querySelectorAll('tr[data-field]')){
   const field=row.dataset.field
   for(const [i,axis] of ['ra','dec'].entries())row.cells[i+1].textContent=format[field](pair[axis][field])
  }
 }
 $('comparison').showModal()
}
function render(){
 for(const id of ['device','manage','scenario','trace','theme','lang','scan'])$(id).disabled=!ready || busy
 const allowed=hardware && selected?.builtin && selected.model==='cg5' && selected.adapter==='skyportal'
 const live=report?.source==='skyportal' || (readingMount && (busy || !!scanIssue))
 if(scanIssue || report?.comparisonIssue)put('notice',t(scanIssue || report.comparisonIssue))
 const cg5=selected?.model==='cg5'
 $('pairScenario').disabled=$('pairScenario').hidden=!cg5
 if(!cg5 && $('scenario').value==='position_pair')$('scenario').value=''
 const comparable=capture() || canCompare()
 $('compare').hidden=!comparable
 $('compare').disabled=!ready || busy || !comparable
 if(!comparable && $('comparison').open)$('comparison').close()
 put('compare',t(report?.comparison?'viewPair':'compare'))
 $('connect').disabled=!ready || busy || !allowed
 $('retry').hidden=!startError
 $('connect').hidden=!!startError
 const scope=!ready ? startError || 'starting' : !hardware ? (key?'blocked':'desktop') : allowed?'available':'limited'
 put('scope',t(scope))
 put('warning',t(!ready || hardware?'warningLive':'warning'))
 put('source',t(capture()?'capture':live?'live':'results'))
 $('source').dataset.live=live
 put('transport',capture()?'CG-5 · SkyPortal':live?'SkyPortal':t('link'))
 put('redact',t(capture()?'redactCapture':live?'redactLive':'redact'))
 put('connect',t(busy && readingMount?'running':'connect'))
 $('clear').disabled=!ready || (!report && !busy && !scanIssue)
 $('report').disabled=!report
 put('clear',t(busy?'cancel':'clear'))
 put('scan',t(busy && !readingMount?'running':'run'))
 if(selected){
  put('interface',combo(selected).interface)
  put('network',combo(selected).network.toUpperCase())
 }
 const age=ageSeconds()
 const expired=age>=30
 put('age',capture()?t('captured'):age===null?'':expired?t('expired'):age+t('age'))
 const axes=report?[report.ra,report.dec]:[]
 const successes=axes.every(a=>!a.error && !a.versionError)?2:axes.some(a=>a.version || a.degrees!=null)?1:0
 put('link',t(capture()?'pairReady':busy?'running':scanIssue?'failed':!report?'idle':expired?'expired':['failed','partial','ok'][successes]))
 displayAxis('ra',report?.ra,expired)
 displayAxis('dec',report?.dec,expired)
}
function reset(){
 if($('verify').open)$('verify').close()
 epoch++
 scanIssue=''
 report=null
 busy=false
 put('notice','')
 if(blobURL){URL.revokeObjectURL(blobURL);blobURL=null}
 put('log','')
 render()
}
async function scan(live){
 scanIssue=''
 readingMount=live
 const comparePrevious=live && canCompare()
 const ticket=++epoch
 const scenario=live?'':$('scenario').value
 put('notice','')
 busy=true
 report=null
 render()
 try{
  const data=await api(live?'connect':'sample',{...(comparePrevious?{comparePrevious:true}:{}),confirm:live,model:selected.model,adapter:selected.adapter,scenario,generation,trace:$('trace').checked})
  if(ticket!==epoch)return
  report=data.report
  generation=data.generation
 }catch(err){
  if(ticket!==epoch)return
  scanIssue=messages[err.message]?err.message:'error'
  try{const state=await api('status');if(ticket===epoch)generation=state.generation}catch{if(ticket===epoch)failSession('disconnected')}
 }finally{
  if(ticket===epoch){
   busy=false
   render()
   if(report?.comparison && !$('compare').disabled)showChanges()
  }
 }
}
$('compare').onclick=showChanges
$('again').onclick=()=>{
 $('comparison').close()
 if(canCompare())$('connect').click()
}
$('scan').onclick=()=>scan(false)
$('connect').onclick=()=>{
 $('checked').checked=false
 $('readOnce').disabled=true
 $('verify').showModal()
}
$('checked').onchange=()=>{$('readOnce').disabled=!$('checked').checked}
$('readOnce').onclick=()=>{
 if(!$('verify').open || !$('checked').checked || $('connect').disabled)return
 $('verify').close()
 scan(true)
}
$('clear').onclick=async()=>{
 ++epoch
 $('clear').disabled=true
 try{generation=(await api('disconnect',{})).generation;reset()}
 catch(err){failSession('disconnected')}
}
$('device').onchange=()=>{selected=profiles[+$('device').value];reset()}
$('trace').onchange=$('scenario').onchange=reset
function adapters(d){
 const list=combos.filter(c=>c.model===$('model').value)
 setOptions('adapter',list.map(c=>new Option(c.interface,c.adapter)))
 if(d)$('adapter').value=d.adapter
 $('port').value=d?.port || list[0].port
 $('ip').value=d?.ip || ''
}
function edit(d){
 deleting=false
 put('forget',t('forget'))
 put('help',t('metadata'))
 setOptions('model',combos.filter((c,i,all)=>all.findIndex(x=>x.model===c.model)===i).map(c=>new Option(c.name,c.model)))
 $('model').value=d.model
 adapters(d)
 $('name').value=d.builtin?'':d.name
 $('forget').hidden=$('duplicate').hidden=!!d.builtin
}
$('manage').onclick=()=>{edit(selected);$('editor').showModal()}
$('model').onchange=()=>adapters()
$('adapter').onchange=()=>{
 $('ip').value=''
 $('port').value=combo({model:$('model').value,adapter:$('adapter').value}).port
}
$('profileForm').oninput=()=>{deleting=false;put('forget',t('forget'));$('forget').hidden=true}
$('duplicate').onclick=()=>{edit({...selected,builtin:true,ip:'',port:combo(selected).port});$('name').focus()}
async function update(path,d){
 $('save').disabled=$('forget').disabled=true
 try{
  config=await api(path,d)
  setProfiles(d)
  reset()
  $('editor').close()
 }catch(err){problem(err)}
 finally{$('save').disabled=$('forget').disabled=false}
}
$('profileForm').onsubmit=e=>{
 e.preventDefault()
 update('device',{name:$('name').value.trim(),model:$('model').value,adapter:$('adapter').value,ip:$('ip').value.trim(),port:$('port').valueAsNumber})
}
$('forget').onclick=()=>{
 if(!deleting){deleting=true;put('forget',t('confirm'));return}
 update('forget',selected)
}
$('report').onclick=()=>{
 const log=JSON.stringify(report,null,2)
 put('log',log)
 const link=$('export')
 if(key)link.href='/share'
 else{
  if(blobURL)URL.revokeObjectURL(blobURL)
  blobURL=URL.createObjectURL(new Blob([log],{type:'application/json'}))
  link.href=blobURL
  link.download='astrocontroller-'+report.model+'.json'
 }
 $('logView').showModal()
}
for(const b of document.querySelectorAll('[data-close]'))b.onclick=()=>b.closest('dialog').close()
function prefs(){
 translate()
 api('config',{language:lang,theme}).catch(problem)
}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';prefs()}
$('theme').onclick=()=>{theme=theme==='night'?'day':'night';prefs()}
// Restart only the local session. Never resume a read or its confirmation.
function failSession(reason){
 ++attempt
 clearTimeout(startTimer)
 display.disconnect()
 ready=hardware=false
 delete document.documentElement.dataset.ready
 startError=reason
 if(ws)ws.close()
 ws=null
 selected=null
 for(const id of ['editor','logView'])if($(id).open)$(id).close()
 reset()
}

async function init(){
 const id=++attempt
 let stage='sessionFailed'
 startError=''
 translate()
 const fail=()=>{if(id===attempt)failSession(ready?'disconnected':stage)}
 startTimer=setTimeout(fail,8000)
 try{
  const session=await api('session')
  if(id!==attempt)return
  token=session.token
  stage='socketFailed'
  const socket=new WebSocket('ws://'+location.host+'/api/v1/ws')
  ws=socket
  socket.onopen=()=>{if(id===attempt)socket.send(JSON.stringify({token}))}
  socket.onclose=fail
  socket.onmessage=async e=>{
   if(id!==attempt || stage!=='socketFailed')return
   try{
    const data=JSON.parse(e.data)
    if(!data.state?.readOnly)return fail()
    generation=data.state.generation
    stage='configFailed'
    const [cap,cfg]=await Promise.all([api('capabilities'),api('config')])
    if(id!==attempt || socket.readyState!==1)return
    combos=cap.combinations
    config=cfg
    lang=cfg.language
    theme=cfg.theme
    stage='profilesFailed'
    setProfiles()
    display.load(cfg.keepScreenOn)
    hardware=cap.hardware===true && cap.readOnly===true && cap.motion===false
    ready=true
    translate()
    clearTimeout(startTimer)
    document.documentElement.dataset.ready='true'
   }catch{fail()}
  }
 }catch{fail()}
}
$('retry').onclick=init
setInterval(()=>{if(report)render()},1000)
init()
