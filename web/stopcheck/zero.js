import {screenOption} from '/screen.js'

const $=id=>document.getElementById(id)
const strings={
 version:['版本','MC'],zeroTime:['零速','Zero'],timeout:['超时','Timeout'],invalid_reply:['回包错误','Invalid reply'],connection_lost:['连接中断','Disconnected'],cancelled:['已取消','Cancelled'],
 title:['双轴手动零速回执测试','Manual zero-rate test'],
 unknown:['运动状态未知','Motion unknown'],
 warning:['回执不能证明已停转。本测试不关闭跟踪，不能用于急停。','A reply cannot confirm a physical stop. Tracking may continue. Never use as an emergency stop.'],
 trace:['记录本轮报文','Log frames'],report:['诊断日志','Log'],share:['分享日志','Share log'],
 prepare:['准备测试','Review test'],review:['现场确认 · CG-5 / SkyPortal','On-site checklist · CG-5 / SkyPortal'],
 sequence:['本次先查两轴 MC 版本。均为 5.07 后，依次向 RA、DEC 各发一次手动零速。失败即结束。','Both controllers must report 5.07. Send manual zero once to RA, then DEC. End on first failure.'],
 clearance:['镜筒和配重已卸下，两轴无碰撞或缠线风险。','Tube and weights removed. Both axes and cables have clearance.'],
 power:['我在设备旁，能立即物理断电。','I am at the mount and can cut power immediately.'],
 exclusive:['已接入指定 SkyPortal 热点，已退出其他控制软件。','Connected to the intended SkyPortal hotspot. Other control apps are closed.'],
 consent:['我确认设备静止且未跟踪，只测试零速回执。','The mount is stationary with tracking off. Test only the manual zero replies.'],
 cancel:['取消','Cancel'],once:['确认发送一次','Send once'],close:['关闭','Close'],
 idle:['尚未发送。仅限已核实的 CG-5，测试完成后断开。','Nothing sent. Use only with the verified CG-5. Disconnects after the test.'],
 busy:['正在核对固件和回执，请留意设备。','Checking firmware and replies. Watch the mount.'],
 checking:['核对中…','Checking…'],skipped:['未发送零速','Zero not sent'],ack:['已收到回执','Reply received'],
 unconfirmed:['回执未确认','Reply unconfirmed'],version_failed:['版本读取失败','Version unavailable'],mismatch:['版本不匹配','Firmware mismatch'],
 both:['本轮收到两轴回执。请核对日志及设备实际状态。','Both replies received. Check the log and the physical mount.'],
 partial:['本轮未完成，不自动重试。请检查日志及设备实际状态。','Incomplete. No automatic retry. Check the log and the mount.'],
 consent_required:['确认无效或已过期，未发送。','Invalid or expired confirmation. Nothing sent.'],
 wifi_required:['未找到匹配的 Wi-Fi，未发送。','Matching Wi-Fi unavailable. Nothing sent.'],
 incomplete:['结果未知，不自动重试。请检查设备。','Outcome unknown. No automatic retry. Check the mount.'],
 offline:['本机会话已断开，请检查设备。重新打开应用不会重试。','Local session lost. Check the mount. Reopening will not retry.'],
 save_failed:['设置保存失败。','Settings could not be saved.'],
 day:['日间','Day'],night:['夜间','Night']
}
const key=location.hash.slice(1)
if(key)history.replaceState(null,'',location.pathname)
let token,socket,report,generation,ready=false,busy=false,lang='zh',theme='night',status='idle'
const display=screenOption(api,!!key)
const t=k=>strings[k][lang==='en'?1:0]
const duration=ms=>(ms<.1?'<0.1':ms.toFixed(1))+' ms'
const checks=['safeSetup','powerReady','exclusive','confirmZeroOnly']

async function api(path,body){
 const res=await fetch('/api/v1/'+path,{
  method:body?'POST':'GET',
  headers:{'Content-Type':'application/json',Authorization:'Bearer '+token,...(path==='session' && key?{'X-Demo-Key':key}:{})},
  body:body && JSON.stringify(body)
 })
 const data=await res.json()
 if(!res.ok)throw Error(data.error)
 return data
}
function render(){
 document.documentElement.lang=lang
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-i]'))el.textContent=t(el.dataset.i)
 $('theme').textContent=t(theme==='night'?'day':'night')
 $('lang').textContent=lang==='zh'?'EN':'中文'
 display.paint()
 for(const id of ['open','theme','lang','trace'])$(id).disabled=!ready || busy
 $('report').disabled=!report || busy
 $('status').textContent=t(status)
 for(const id of ['ra','dec']){
  const axis=report?.[id]
  $(id).querySelector('output').textContent=axis?.version || '—'
  $(id).querySelector('strong').textContent=busy?t('checking'):axis?t(axis.status):'—'
  const timing=report?.timing?.[id]
  const durations=[]
  if(timing?.versionMs!=null)durations.push(t('version')+' '+duration(timing.versionMs))
  if(timing?.manualZeroMs!=null)durations.push(t('zeroTime')+' '+duration(timing.manualZeroMs))
  if(timing?.error)durations.push(t(timing.error))
  const detail=$(id).querySelector('small')
  detail.hidden=!durations.length
  detail.textContent=durations.join(' · ')
 }
}
function disconnected(){
 ready=busy=false
 display.disconnect()
 if($('verify').open)$('verify').close()
 status='offline'
 render()
}
function prefs(){
 render()
 api('config',{language:lang,theme}).catch(()=>{if(ready){status='save_failed';render()}})
}
$('theme').onclick=()=>{theme=theme==='night'?'day':'night';prefs()}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';prefs()}
$('report').onclick=()=>{
 $('log').textContent=JSON.stringify(report,null,2)
 $('details').showModal()
}
$('close').onclick=()=>$('details').close()
$('open').onclick=()=>{
 if(!ready || busy)return
 for(const id of checks)$(id).checked=false
 $('run').disabled=true
 $('verify').showModal()
}
$('cancel').onclick=()=>$('verify').close()
const confirmed=()=>checks.every(id=>$(id).checked)
$('verify').onchange=()=>{$('run').disabled=!confirmed()}
$('run').onclick=async event=>{
 if(!event.isTrusted || !ready || busy || !$('verify').open || !confirmed())return
 $('verify').close()
 $('run').disabled=true
 const input={generation,trace:$('trace').checked,sentAt:Date.now()}
 for(const id of checks){input[id]=$(id).checked;$(id).checked=false}
 report=null
 busy=true
 status='busy'
 render()
 try{
  const data=await api('zero-check',input)
  if(!ready)return
  generation=data.generation
  report=data.report
  status=report.ra.ack && report.dec.ack?'both':'partial'
 }catch(err){
  if(!ready)return
  status=['consent_required','wifi_required'].includes(err.message)?err.message:'incomplete'
  try{generation=(await api('status')).generation}catch{disconnected()}
 }finally{busy=false;render()}
}
async function init(){
 render()
 token=(await api('session')).token
 socket=new WebSocket('ws://'+location.host+'/api/v1/ws')
 socket.onopen=()=>socket.send(JSON.stringify({token}))
 socket.onclose=disconnected
 socket.onmessage=async event=>{
  if(ready)return
  try{
   const {state}=JSON.parse(event.data)
   if(!state?.zeroCheck || state.motion!=='UNKNOWN')return disconnected()
   const cfg=await api('config')
   if(socket.readyState!==1)return
   lang=cfg.language
   theme=cfg.theme
   generation=state.generation
   ready=true
   display.load(cfg.keepScreenOn)
   render()
   document.documentElement.dataset.ready='true'
  }catch{disconnected()}
 }
}
init().catch(disconnected)
