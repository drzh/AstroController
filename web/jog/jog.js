import {screenOption} from '/screen.js'

const $=id=>document.getElementById(id)
const strings={
 real:['实机 · 点动','LIVE JOG'],day:['日间','Day'],night:['夜间','Night'],
 rate:['固定 1 档 · 单轴','Rate 1 · one axis'],limit:['每次 ≤ 2 秒','2 s maximum'],
 hint:['按住方向键点动，或按住 L2 再按十字键','Hold an arrow or use L2 + D-pad'],
 unknown:['机械状态未知','Motion unknown'],warning:['断线可能持续运动。异常立即物理断电。','Motion may persist on link loss. Cut power if unsafe.'],
 stop:['停止点动 · B','STOP JOG · B'],arm:['准备点动','Prepare jog'],report:['本轮日志','Log'],share:['分享日志','Share log'],
 cancel:['取消','Cancel'],close:['关闭','Close'],confirm:['核对设备并允许一次点动','Check and arm once'],
 review:['实机点动 · 本轮现场确认','Real motion · on-site checklist'],
 sequence:['先核对双轴 MC 5.07 和手动零速回执。通过后 15 秒内按住一个方向才会点动。','Check both MC 5.07 versions and manual zero replies. Hold one direction within 15 s to move.'],
 clear:['镜筒和配重已卸下，两轴和线缆有足够空间。','Tube and weights removed. Both axes and cables have clearance.'],
 power:['我就在设备旁，能立即物理断电。','I am next to the power switch and can cut power immediately.'],
 exclusive:['已核对 CG-5 和 SkyPortal 热点，其他控制软件已退出。','Correct CG-5 and SkyPortal hotspot. Other control apps are closed.'],
 stationary:['已现场确认两轴静止、跟踪关闭。','I verified both axes are stationary and tracking is off.'],
 acceptMotion:['允许一次真实点动。我知道松键和断线后仍可能继续运动。','Allow one real jog. Motion may continue after release or link loss.'],
 locked:['未解锁','Locked'],checking:['核对固件与零速…','Checking MC & zeros…'],ready:['等待按住方向','Ready to jog'],
 starting:['发送点动','Starting jog'],held:['点动指令已确认','Jog acknowledged'],stopping:['正在发零速','Sending zeros'],
 done:['两轴零速已回执','Zero replies received'],fault:['停止未确认','Stop unconfirmed'],offline:['本机会话断开','Session lost'],
 idle:['仅限已核实的 CG-5。不会关闭跟踪。','Verified CG-5 only. This cannot disable tracking.'],
 checkingInfo:['请勿操作方向键。按停止可取消。','Keep controls neutral. STOP cancels.'],
 fresh:['按下后复核所选轴固件。只允许一次点动。','One jog. The selected MC is checked again on press.'],
 neutral:['请先松开全部按键，再按住一个方向。','Release all controls before choosing a direction.'],
 hold:['松开立即请求停止。请观察设备。','Release to request stop. Watch the mount.'],
 ending:['正在核对回执。留意设备实际动作。','Checking replies. Watch the mount.'],
 check:['请现场核实已停转。再次点动需重新确认。','Verify a physical stop before arming again.'],
 unconfirmed:['立即检查设备，必要时物理断电。故障锁定，无法再次点动。','Check the mount. Cut power if needed. Further jogs locked.'],
 connect_failed:['连接失败，请核对 Wi-Fi、网关和其他客户端。','Connection failed. Check Wi-Fi, gateway and other apps.'],
 version_failed:['固件读取失败，未点动。','MC query failed. No jog.'],mismatch:['固件不匹配，未点动。','Firmware mismatch. No jog.'],
 zero_failed:['预检零速未确认，未点动。','Initial zeros unconfirmed. No jog.'],
 expired:['准备超时，请重新确认。','Arm window expired. Confirm again.'],
 stale:['操作过期，已撤销。','Stale input. Disarmed.'],invalid:['操作无效，已撤销。','Invalid input. Disarmed.'],
 cancelled:['已撤销本轮。','Disarmed.'],disconnected:['检查设备，必要时立即物理断电。','Check the mount. Cut power immediately if needed.'],
 pre:['预检 ✓','Check ✓'],ack:['零速 ✓','Zero ✓'],lost:['未确认','Unconfirmed'],
 lease:['输入中断，已请求零速。请核实停转。','Input lost. Zeros requested. Check the mount.'],
 cap:['已达 2 秒上限。请现场核实停转。','2 s limit reached. Verify a physical stop.'],
 failed:['偏好保存失败','Preference save failed']
}
const key=location.hash.slice(1)
if(key)history.replaceState(null,'',location.pathname)
let lang='zh',theme='night',token,socket,version,seq=0,online=false
let state={phase:'locked',versions:[],preflight:[],result:{}}
const t=id=>strings[id][lang==='zh'?0:1]
const checks=['clear','power','exclusive','stationary','acceptMotion']
const arrows=[...document.querySelectorAll('[data-dir]')]
let active=null,physical=0,neutral=false,waiting=false,pulse
const display=screenOption(api,!!key)
const engaged=()=>['checking','ready','starting','held','stopping'].includes(state.phase)
const usable=()=>online && !document.hidden && socket.readyState===1
async function api(path,body){
 const r=await fetch('/api/v1/'+path,{
  method:body?'POST':'GET',
  headers:{'Content-Type':'application/json',Authorization:'Bearer '+token,...(path==='session'?{'X-Demo-Key':key}:{})},
  body:body && JSON.stringify(body)
 })
 if(!r.ok)throw Error('local')
 return r.json()
}
function info(){
 if(!online)return 'disconnected'
 switch(state.phase){
 case 'checking':return 'checkingInfo'
 case 'ready':return neutral?'fresh':'neutral'
 case 'starting':case 'held':return 'hold'
 case 'stopping':return 'ending'
 case 'fault':return 'unconfirmed'
 case 'done':return state.reason==='limit'?'cap':state.reason==='lease'?'lease':'check'
 default:return strings[state.reason]?state.reason:state.reason?'cancelled':'idle'
 }
}
function paint(){
 const phase=online?state.phase:'offline'
 document.body.dataset.phase=phase
 $('phase').textContent=t(phase)+(state.direction?' · '+state.direction.toUpperCase():'')
 $('note').textContent=t(info())
 const ms=state.remainingMs
 $('timer').textContent=ms>0?(ms/1000).toFixed(1)+' s':''
 $('bar').style.width=(ms>0?Math.min(100,100*ms/(phase==='ready'?15000:2000)):0)+'%'
 for(const [i,id] of ['ra','dec'].entries()){
  const label=state.result.attempted?(state.result[id+'ZeroAck']?'ack':'lost'):state.preflight[i]?'pre':null
  $(id).textContent=(state.versions[i]||'—')+(label?' · '+t(label):'')
 }
 const busy=waiting || engaged()
 $('arm').disabled=!online || busy || phase==='fault'
 $('report').disabled=busy || (!state.reason && !state.result.attempted)
 $('theme').disabled=$('lang').disabled=!online || busy
 for(const b of arrows){
  const down=active?.direction===b.dataset.dir
  b.disabled=!online || (!down && (phase!=='ready' || !!active || waiting || !neutral))
  b.classList.toggle('down',down)
 }
}
function translate(){
 document.documentElement.lang=lang
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-i]'))el.textContent=t(el.dataset.i)
 $('lang').textContent=lang==='zh'?'EN':'中文'
 $('theme').textContent=t(theme==='day'?'night':'day')
 display.paint()
 paint()
}
function prefs(){
 translate()
 api('config',{language:lang,theme}).catch(()=>{$('note').textContent=t('failed')})
}
$('theme').onclick=()=>{theme=theme==='day'?'night':'day';prefs()}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';prefs()}
function send(action,extra={},at=Date.now()){
 if(socket?.readyState!==1)return
 socket.send(JSON.stringify({action,seq:++seq,sentAt:at,generation:state.generation,...extra}))
}
function clearHold(){
 clearInterval(pulse)
 active=null
 neutral=false
}
function halt(action='stop'){
 const ongoing=active || engaged() || waiting
 clearHold()
 if($('verify').open)$('verify').close()
 if(ongoing){
  waiting=true
  send(action)
 }
 paint()
}
function begin(direction,source,at=Date.now()){
 if(!usable() || !neutral || waiting || active || state.phase!=='ready')return
 active={direction,source}
 send('start',{direction},at)
 paint()
}
function renew(at=Date.now()){
 if(!active)return
 if(!usable() || socket.bufferedAmount>1024){halt();return}
 send('hold',{direction:active.direction},at)
}
// Touch uses capture and strictly stops when a finger leaves the button.
for(const b of arrows){
 b.onpointerdown=e=>{
  if(!e.isTrusted || !e.isPrimary || e.button!==0 || physical || active)return
  e.preventDefault()
  b.setPointerCapture(e.pointerId)
  begin(b.dataset.dir,e.pointerId)
  if(active)pulse=setInterval(()=>renew(),90)
 }
 b.onpointermove=e=>{
  if(active?.source!==e.pointerId)return
  const r=b.getBoundingClientRect()
  if(e.clientX<r.left || e.clientX>r.right || e.clientY<r.top || e.clientY>r.bottom)halt('release')
 }
 b.onlostpointercapture=e=>{if(active?.source===e.pointerId)halt('release')}
}
document.addEventListener('pointerdown',e=>{if(active)halt()},true)
for(const name of ['pointerup','pointercancel'])document.addEventListener(name,e=>{
 if(active?.source===e.pointerId)halt('release')
},true)
$('stop').onpointerdown=()=>halt()
$('stop').onclick=()=>halt()
window.addEventListener('blur',()=>halt())
window.addEventListener('pagehide',()=>halt())
document.addEventListener('visibilitychange',()=>{if(document.hidden)halt()})
document.addEventListener('keydown',e=>{if(e.key==='Escape')halt()})
document.addEventListener('contextmenu',e=>e.preventDefault())
// Only fresh native L2 + D-pad snapshots renew a physical hold. The page
// timer never fabricates an input heartbeat for a disconnected controller.
window.astroInput=(bits,axes,at)=>{
 const prior=physical
 physical=bits||0
 if($('verify').open)$('confirm').disabled=!confirmed() || !!physical
 if(bits==null || bits&2){halt();return}
 if(!online)return
 if(active && active.source!=='pad'){if(bits)halt();return}
 if(Date.now()-at>200 || at>Date.now()){if(active)halt();return}
 const dirs=(bits>>12)&15
 const direction=({1:'dec+',2:'dec-',4:'ra-',8:'ra+'})[dirs]
 if(active){
  if(!(bits&64) || direction!==active.direction || bits & ~0xf040)halt('release')
  else renew(at)
  return
 }
 if(state.phase!=='ready')return
 if(bits===0){neutral=true;paint();return}
 if(physical===64)return
 if(neutral && prior===64 && direction && (bits&64) && !(bits & ~0xf040))begin(direction,'pad',at)
 else {neutral=false;paint()}
}
$('arm').onclick=()=>{
 for(const id of checks)$(id).checked=false
 $('confirm').disabled=true
 $('verify').showModal()
}
$('cancel').onclick=()=>$('verify').close()
const confirmed=()=>checks.every(id=>$(id).checked)
$('verify').onchange=()=>{$('confirm').disabled=!confirmed() || !!physical}
$('confirm').onclick=e=>{
 if(!e.isTrusted || !usable() || !confirmed() || !$('verify').open || $('arm').disabled || physical)return
 $('verify').close()
 const consent={}
 for(const id of checks){consent[id]=true;$(id).checked=false}
 waiting=true
 send('arm',consent)
 paint()
}
$('report').onclick=()=>{
 $('log').textContent=JSON.stringify({source:'skyportal',scenario:'jog_once',appVersion:version,rate:1,...state},null,2)
 $('details').showModal()
}
$('close').onclick=()=>$('details').close()
function disconnected(){
 online=false
 waiting=false
 clearHold()
 display.disconnect()
 if($('verify').open)$('verify').close()
 paint()
}
async function init(){
 translate()
 token=(await api('session')).token
 const cfgSocket=new WebSocket('ws://'+location.host+'/api/v1/ws')
 socket=cfgSocket
 socket.onopen=()=>socket.send(JSON.stringify({token}))
 socket.onclose=disconnected
 socket.onmessage=async event=>{
  const data=JSON.parse(event.data)
  if(!data.jog)return
  if(!online){
   try{
    const cfg=await api('config')
    if(socket.readyState!==1)return
    lang=cfg.language
    theme=cfg.theme
    display.load(cfg.keepScreenOn)
    version=data.appVersion
    online=true
   }catch{socket.close();return}
  }
  const next=data.jog
  if(next.phase==='ready' && state.phase!=='ready')neutral=!physical
  if(!['ready','starting','held'].includes(next.phase))clearHold()
  if(next.generation!==state.generation || next.phase==='locked' || next.phase==='fault')waiting=false
  state=next
  translate()
 }
}
init().catch(disconnected)
