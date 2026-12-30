import {screenOption} from '/screen.js'

const $=id=>document.getElementById(id)
const strings={
 tracking:['跟踪清零','Tracking zero'],returnJog:['返回点动','Back to jog'],
 liveZero:['实机 · 清零','LIVE ZERO'],prepareZero:['准备清零','Check zeros'],
 zeroTitle:['实机 · 双轴跟踪清零','Clear both tracking rates'],
 zeroSequence:['先读双轴固件和位置，再依次发送 RA、DEC 跟踪零速。回执齐全后读两次位置。','Check versions and positions, then clear RA and DEC tracking rates in order. Sample twice after both replies.'],
 zeroRisk:['RA 清零帧由协议推导。回执无法证明停转，异常时立即物理断电。','RA zero is inferred from protocol documentation. Verify the physical stop. Cut power if unsafe.'],
 zeroConsent:['我已逐项核实以上条件，允许一次双轴跟踪清零和位置测量。','I confirm all items and allow one tracking zero per axis and position readings.'],
 sendZeros:['发送双轴跟踪零速','Send both tracking zeros'],abortZero:['取消检查 · B','CANCEL · B'],
 zeroIdle:['先核实两轴静止、跟踪关闭。每轴只发一次跟踪零速。','Verify both axes are stationary and tracking is off. One zero per axis.'],
 zeroCaution:['计数差为两次清零后读数的净变化。请现场确认是否静止。','Delta compares the two post-zero readings. Verify stillness at the mount.'],
 followTime:['间隔 5 秒复测','Recheck after 5 s'],beforeZero:['清零前','Before'],afterZero:['回执后','After'],later:['复测','Recheck'],
 postDelta:['复测计数差','Δ counts'],speedUnit:['平均角秒/秒','Mean arcsec/s'],
 zeroing:['发送跟踪零速','Sending zeros'],observing:['等待复测','Waiting to recheck'],sampling:['复测位置','Reading again'],
 observingInfo:['已收到两轴跟踪零速回执，正在测量位置变化。','Both tracking zeros acknowledged. Measuring position change.'],
 zeroInfo:['先 RA 后 DEC。取消会中断余下检查。','RA first, then DEC. Cancel interrupts remaining checks.'],
 zeroDone:['清零检查完成','Check complete'],zeroIncomplete:['测量不完整','Incomplete readings'],
 zeroFailed:['清零未确认','Zero unconfirmed'],zeroChecking:['核对固件和初始位置。','Checking firmware and baseline positions.'],
 zeroReview:['请核对两轴计数差，现场确认静止并保存日志。','Check both deltas, verify stillness and save the log.'],
 zeroChanged:['清零后计数有变化，请核实现场状态。异常立即断电。','Counts changed. Check the mount. Cut power if unsafe.'],
 zeroMissing:['读数不完整，请查日志。无法确认停转时立即断电。','Check the log. Cut power if the physical stop is uncertain.'],
 trackingAck:['跟踪零速回执','Tracking ACKs'],postEncoder:['清零后编码器','After zero'],stillness:['现场状态','At the mount'],
 stationarySeen:['观察到静止','Stationary'],reportEmpty:['暂无本轮记录。完成或取消检查后可在这里查看。','No results yet. Finish or cancel a check to see the log.'],
 rawOnly:['摘要显示失败，完整日志可在下方查看和分享。','Summary unavailable. View or share the full log below.'],
 real:['实机 · 点动','LIVE JOG'],day:['日间','Day'],night:['夜间','Night'],
 rate:['档位','Rate'],limit:['单轴 · 最长 10 秒','One axis · 10 s limit'],
 communication:['双轴通信','Both motors'],both_replied:['已回复','Replied'],replies:['启动及停止回执','Start & stop ACKs'],
 confirmed:['齐全','Confirmed'],not_sent:['未尝试','No attempt'],incomplete:['未确认','Unconfirmed'],
 encoder:['点动轴编码器','Axis encoder'],changed:['有变化','Changed'],unchanged:['无变化','Unchanged'],
 mechanical:['机械运动','Physical motion'],seen:['现场运动','Motion seen'],stopped:['松键后','After release'],
 unrecorded:['未记录','Not recorded'],observed:['看到运动','Observed'],not_seen:['未看到运动','Not seen'],
 unexpected:['运动异常','Unexpected'],observed_stop:['观察到停转','Stop observed'],continued:['仍在运动','Continued'],
 axis:['轴','Axis'],from:['点动前','Before'],to:['零速回执后','After zeros'],delta:['计数差','Δ counts'],
 frames:['完整报文与时间戳','Full trace and timestamps'],
 reportHint:['机械运动和停转由现场人员记录。位置差为两次读数间的净变化。','Record movement and stopping by sight. Counts show net change between samples.'],
 position_failed:['初始位置读取失败，未点动。','Baseline failed. No jog.'],
 measuring:['读取结束位置','Reading positions'],afterInfo:['两轴零速已回执，请现场核实停转。','Both zeros acknowledged. Check for a physical stop.'],
 afterFailed:['结束位置不完整。核实停转并查看日志。','Incomplete readings. Verify stop and check the log.'],
 hint:['按住方向键点动，或按住 L2 再按十字键','Hold an arrow or use L2 + D-pad'],
 unknown:['机械状态未知','Motion unknown'],warning:['断线可能持续运动。异常立即物理断电。','Motion may persist on link loss. Cut power if unsafe.'],
 stop:['停止点动 · B','STOP JOG · B'],arm:['准备点动','Prepare jog'],report:['验收与日志','Results & log'],share:['分享日志','Share log'],
 cancel:['取消','Cancel'],close:['关闭','Close'],confirm:['核对设备并允许一次点动','Check and arm once'],
 review:['实机点动 · 本轮现场确认','Real motion · on-site checklist'],
 sequence:['程序将核对双轴固件、零速回执和初始位置。通过后 15 秒内可按住一个方向点动一次。','The app checks both versions, zero replies and positions. Hold one direction within 15 s for one jog.'],
 clear:['镜筒和配重已卸下，两轴和线缆有足够空间。','Tube and weights removed. Both axes and cables have clearance.'],
 power:['我就在设备旁，能立即物理断电。','I am next to the power switch and can cut power immediately.'],
 exclusive:['已核对 CG-5 和 SkyPortal 热点，其他控制软件已退出。','Correct CG-5 and SkyPortal hotspot. Other control apps are closed.'],
 stationary:['已现场确认两轴静止、跟踪关闭。','I verified both axes are stationary and tracking is off.'],
 risk:['松键或断网后电机仍可能运动。异常时立即物理断电。','Motion may persist after release or disconnection. Cut power immediately if unsafe.'],
 acceptMotion:['我已逐项核实以上全部条件，并允许本档位的一次真实点动。','I confirm every item above and authorize one real jog at this rate.'],
 locked:['未解锁','Locked'],checking:['双轴预检中…','Checking both axes…'],ready:['等待按住方向','Ready to jog'],
 starting:['发送点动','Starting jog'],held:['点动指令已确认','Jog acknowledged'],stopping:['正在发零速','Sending zeros'],
 done:['两轴零速已回执','Zero replies received'],fault:['停止未确认','Stop unconfirmed'],offline:['本机会话断开','Session lost'],
 idle:['仅限已核实的 CG-5。点动停止只清除手动速度。','Verified CG-5 only. Jog stop clears manual rates only.'],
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
 cap:['已达 10 秒上限。请现场核实停转。','10 s limit reached. Verify a physical stop.'],
 failed:['偏好保存失败','Preference save failed']
}
const key=location.hash.slice(1)
if(key)history.replaceState(null,'',location.pathname)
let lang='zh',theme='night',token,socket,version,seq=0,online=false
let state={phase:'locked',versions:[],preflight:[],result:{}}
const t=id=>strings[id][lang==='zh'?0:1]
let selectedRate=6,zeroMode=false
const rateButtons=[]
for(let rate=1;rate<=9;rate++){
 const button=document.createElement('button')
 button.textContent=String(rate)
 button.disabled=true
 button.onclick=()=>{
  if(zeroMode || !usable() || waiting || engaged() || $('verify').open)return
  selectedRate=rate
  paint()
 }
 $('rates').append(button)
 rateButtons.push(button)
}
const arrows=[...document.querySelectorAll('[data-dir]')]
let active=null,physical=0,neutral=false,waiting=false,pulse
const display=screenOption(api,!!key)
const engaged=()=>['checking','ready','starting','held','stopping','measuring','zeroing','observing','sampling'].includes(state.phase)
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
 case 'measuring':return 'afterInfo'
 case 'fault':return 'unconfirmed'
 case 'done':return state.positionIssue?'afterFailed':state.reason==='limit'?'cap':state.reason==='lease'?'lease':'check'
 default:return strings[state.reason]?state.reason:state.reason?'cancelled':'idle'
 }
}
function fillTable(id,rows){
 const body=$(id)
 body.textContent=''
 for(const values of rows){
  const row=document.createElement('tr')
  for(const value of values){
   const cell=document.createElement('td')
   cell.textContent=value??'—'
   row.appendChild(cell)
  }
  body.appendChild(row)
 }
}
function setLabel(selector,name){
 const el=document.querySelector(selector)
 el.dataset.i=name
 el.textContent=t(name)
}
function configureMode(){
 $('mode').textContent=t(zeroMode?'liveZero':'real')
 $('switchMode').textContent=t(zeroMode?'returnJog':'tracking')
 $('manual').hidden=zeroMode
 $('zeroPanel').hidden=!zeroMode
 setLabel('#arm',zeroMode?'prepareZero':'arm')
 setLabel('#stop',zeroMode?'abortZero':'stop')
 setLabel('#title',zeroMode?'zeroTitle':'review')
 setLabel('#verify p',zeroMode?'zeroSequence':'sequence')
 setLabel('#conditions li:last-child',zeroMode?'zeroRisk':'risk')
 setLabel('#verify label span',zeroMode?'zeroConsent':'acceptMotion')
 setLabel('#confirm',zeroMode?'sendZeros':'confirm')
}
function zeroStatus(phase){
 switch(phase){
 case 'offline':return ['offline','disconnected']
 case 'checking':return [phase,'zeroChecking']
 case 'zeroing':return [phase,'zeroInfo']
 case 'stopping':return ['cancelled','zeroInfo']
 case 'measuring':case 'observing':case 'sampling':return [phase,'observingInfo']
 case 'fault':return ['zeroFailed','unconfirmed']
 case 'done':
  if(state.encoder==='unknown')return ['zeroIncomplete','zeroMissing']
  return ['zeroDone',state.encoder==='changed'?'zeroChanged':'zeroReview']
 default:
  if(!state.trackingZero || !state.reason)return ['locked','zeroIdle']
  return ['locked',strings[state.reason]?state.reason:'cancelled']
 }
}
const sameMode=()=>Boolean(state.trackingZero)===zeroMode
function paintZero(phase){
 const [label,note]=zeroStatus(phase)
 $('phase').textContent=t(label)
 $('note').textContent=t(note)
 const rows=[]
 for(const [i,id] of ['ra','dec'].entries()){
  const available=sameMode()
  const version=available?state.versions[i]:null
  const ack=available && state.trackingZeroAttempted[i]?t(state.trackingZeroAck[i]?'ack':'lost'):null
  $(id).textContent=[version||'—',ack].filter(Boolean).join(' · ')
  const delta=available && state.postChanges[i]
  $(id+'Drift').textContent=delta?signed(delta.deltaCounts)+'   /   '+delta.meanArcsecPerSec.toFixed(3):'—'
  rows.push([id.toUpperCase(),...['before','after','followUp'].map(key=>available?state[key][i]?.count:null)])
 }
 fillTable('zeroCounts',rows)
}
function paintManual(phase,busy){
 $('phase').textContent=t(phase)+(sameMode() && state.direction?' · '+state.direction.toUpperCase():'')
 $('note').textContent=t(sameMode()?info():'idle')
 for(const [i,id] of ['ra','dec'].entries()){
  if(!sameMode()){$(id).textContent='—';continue}
  const label=state.result.attempted?(state.result[id+'ZeroAck']?'ack':'lost'):state.preflight[i]?'pre':null
  const delta=state.changes?.[i]?.deltaCounts
  const count=state.before?.[i]?.count
  const value=delta!=null?'Δ '+signed(delta):state.result.attempted?'Δ —':count
  $(id).textContent=[state.versions[i]||'—',label?t(label):null,value].filter(x=>x!=null).join(' · ')
 }
 const rate=engaged()?state.rate:selectedRate
 $('rateLabel').textContent=t('rate')+' '+rate
 for(const [i,button] of rateButtons.entries()){
  button.disabled=$('arm').disabled
  button.setAttribute('aria-pressed',String(i+1===rate))
 }
 if(state.result.attempted && !busy){
  $('phase').textContent+=' · '+t('rate')+' '+state.rate
 }
}
function paint(){
 const phase=!online?'offline':sameMode()?state.phase:'locked'
 document.body.dataset.phase=phase
 const ms=state.remainingMs
 $('timer').textContent=ms>0?(ms/1000).toFixed(1)+' s':''
 const windowMs=phase==='ready'?15000:phase==='observing'?5000:10000
 $('bar').style.width=(ms>0?Math.min(100,100*ms/windowMs):0)+'%'
 const busy=waiting || engaged()
 $('arm').disabled=!online || busy || state.phase==='fault' || observedProblem()
 $('switchMode').disabled=$('arm').disabled
 $('report').disabled=busy
 $('theme').disabled=$('lang').disabled=!online || busy
 if(zeroMode)paintZero(phase)
 else paintManual(phase,busy)
 for(const b of arrows){
  const down=active?.direction===b.dataset.dir
  b.disabled=zeroMode || !online || (!down && (phase!=='ready' || !!active || waiting || !neutral))
  b.classList.toggle('down',down)
 }
}
$('switchMode').onclick=()=>{
 if(!usable() || $('switchMode').disabled || physical || $('verify').open || $('details').open)return
 zeroMode=!zeroMode
 clearHold()
 configureMode()
 paint()
}

function translate(){
 document.documentElement.lang=lang
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-i]'))el.textContent=t(el.dataset.i)
 $('lang').textContent=lang==='zh'?'EN':'中文'
 $('theme').textContent=t(theme==='day'?'night':'day')
 configureMode()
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
 if(zeroMode || !usable() || !neutral || waiting || active || state.phase!=='ready')return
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
 if(!online || zeroMode)return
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
 $('acceptMotion').checked=false
 $('roundRate').textContent=zeroMode?t('followTime'):t('rate')+' '+selectedRate+' · '+t('limit')
 $('confirm').disabled=true
 $('verify').showModal()
}
$('cancel').onclick=()=>$('verify').close()
const confirmed=()=>$('acceptMotion').checked
$('verify').onchange=()=>{$('confirm').disabled=!confirmed() || !!physical}
$('confirm').onclick=e=>{
 if(!e.isTrusted || !usable() || !confirmed() || !$('verify').open || $('arm').disabled || physical)return
 $('verify').close()
 const accepted=confirmed()
 $('acceptMotion').checked=false
 $('movement').value=$('stopped').value='unknown'
 waiting=true
 const conditions={clear:accepted,power:accepted,exclusive:accepted,stationary:accepted}
 if(zeroMode)send('tracking_zero',{...conditions,acceptTrackingZero:accepted})
 else send('arm',{...conditions,rate:selectedRate,acceptMotion:accepted})
 paint()
}
function signed(value){
 return value>0?'+'+value:String(value)
}
function observedProblem(){
 return $('movement').value==='unexpected' || $('stopped').value==='continued'
}
function updateReport(){
 const movement=$('movement').value
 const stop=$('stopped').value
 const label=zeroMode?stop:movement
 $('mechanical').textContent=t(label==='unknown'?'unrecorded':label)
 const warning=observedProblem() || state.phase==='fault'
 $('reportNote').textContent=t(warning?'warning':zeroMode?'zeroCaution':'reportHint')
 const log={source:'skyportal',scenario:zeroMode?'tracking_zero':'jog_once',appVersion:version,...state}
 if(zeroMode){
  delete log.rate
  delete log.preflight
  delete log.result
  log.observation={stillness:stop}
 }else{
  delete log.trackingZeroAttempted
  delete log.trackingZeroAck
  delete log.followUp
  delete log.postChanges
  log.observation={movement,stop}
 }
 $('log').textContent=JSON.stringify(log,null,2)
 paint()
}
$('movement').onchange=$('stopped').onchange=updateReport
function reportSummary(){
 const title=[t('report'),zeroMode?t('tracking'):t('rate')+' '+state.rate]
 if(state.direction)title.push(state.direction.toUpperCase())
 if(state.result.attempted)title.push(state.result.commandIntervalMs+' ms')
 $('reportTitle').textContent=title.join(' · ')
 setLabel('#evidence div:nth-child(2) span',zeroMode?'trackingAck':'replies')
 setLabel('#evidence div:nth-child(3) span',zeroMode?'postEncoder':'encoder')
 setLabel('#evidence div:nth-child(4) span',zeroMode?'stillness':'mechanical')
 $('communication').textContent=t(state.communication==='both_replied'?'both_replied':'incomplete')
 $('replies').textContent=t(state.acknowledgements==='unconfirmed'?'incomplete':state.acknowledgements)
 $('encoder').textContent=t(state.encoder==='unknown'?'incomplete':state.encoder)
 $('fromLabel').textContent=t(zeroMode?'beforeZero':'from')
 $('laterLabel').hidden=!zeroMode
 $('deltaLabel').textContent=t(zeroMode?'postDelta':'delta')
 const rows=['RA','DEC'].map((axis,i)=>{
  const delta=(zeroMode?state.postChanges:state.changes)[i]?.deltaCounts
  const cells=[axis,state.before[i]?.count,state.after[i]?.count]
  if(zeroMode)cells.push(state.followUp[i]?.count)
  cells.push(delta!=null?signed(delta):null)
  return cells
 })
 fillTable('samples',rows)
 $('motionField').hidden=zeroMode
 $('stopLabel').textContent=t(zeroMode?'stillness':'stopped')
 $('stopChoice').value=zeroMode?'stationarySeen':'observed_stop'
 $('stopChoice').textContent=t(zeroMode?'stationarySeen':'observed_stop')
 $('movement').disabled=$('stopped').disabled=zeroMode?!state.trackingZeroAttempted[0]:!state.result.attempted
}
function showSummary(visible){
 for(const el of document.querySelectorAll('#evidence,#details table,#details .observations,#reportNote')){
  el.hidden=!visible
 }
}
$('report').onclick=()=>{
 const dialog=$('details')
 if(dialog.open || engaged() || waiting)return
 const available=sameMode() && Boolean(state.armedAt)
 $('reportTitle').textContent=t('report')
 $('reportMessage').textContent=t('reportEmpty')
 $('reportMessage').hidden=available
 $('raw').open=false
 $('raw').hidden=$('share').hidden=!available
 $('log').textContent=''
 showSummary(false)
 // Open first. Even an older Android WebView must be able to access raw JSON
 // if it fails to render the summary table.
 try{
  dialog.showModal()
 }catch{
  document.body.classList.add('fallback')
  dialog.classList.add('fallback')
  dialog.setAttribute('open','')
 }
 dialog.scrollTop=0
 if(!available)return
 updateReport()
 try{
  reportSummary()
  showSummary(true)
 }catch{
  $('reportMessage').textContent=t('rawOnly')
  $('reportMessage').hidden=false
  $('raw').open=true
 }
}
$('close').onclick=()=>{
 const dialog=$('details')
 if(dialog.classList.contains('fallback')){
  document.body.classList.remove('fallback')
  dialog.classList.remove('fallback')
  dialog.removeAttribute('open')
 }else dialog.close()
}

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
  if(next.generation!==state.generation || next.phase==='locked' || next.phase==='fault' || next.phase==='done')waiting=false
  state=next
  translate()
 }
}
init().catch(disconnected)
