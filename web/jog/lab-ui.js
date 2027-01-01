import {Session,preview} from './lab.js'
const $=id=>document.getElementById(id)
const label=(zh,en)=>document.documentElement.lang==='zh'?zh:en
const phases={jogging:['模拟点动','Jogging'],unknown:['失联 · 运动未知','Lost · motion unknown'],check:['只读 · 仍在运动','Read only · still moving'],tracking:['模拟跟踪','Simulating'],observing:['停后复测','Checking drift'],done:['完成','Done']}
const dialog=$('lab')
const session=new Session()
let hold=null
let saveSettings,saving=false,padAt=0
export function configureLab(cfg,save){
 saveSettings=save
 if(cfg){
  $('labMode').value=cfg.mode
  $('hemisphere').value=cfg.south?'south':'north'
  $('factor').value=cfg.multiplier
  $('duration').value=cfg.seconds
 }
}
function preferences(){
 return {mode:$('labMode').value,multiplier:$('factor').valueAsNumber,
  south:$('hemisphere').value==='south',seconds:Number($('duration').value)}
}
function updateSettings(busy){
 const cfg=preferences()
 const locked=busy || saving
 for(const id of ['labMode','hemisphere','factor','duration','labRecovery'])$(id).disabled=locked
 $('durationUnit').hidden=cfg.seconds===0
 $('factorLabel').hidden=cfg.mode!=='custom'
 let valid=true
 try{
  const p=preview(cfg.mode,cfg.multiplier,cfg.south)
  $('auxPreview').textContent=label('模拟 AUX','AUX model')+' · RA '+p.target.toFixed(6)+'″/s · '+p.opcode+' '+p.magnitude+' · Δ '+p.error.toFixed(6)+'″/s'
 }catch{
  $('auxPreview').textContent=label('倍率须在 0.1 到 2 之间','Use a multiplier from 0.1 to 2')
  valid=false
 }
 $('labStart').disabled=$('labSave').disabled=locked || !valid
}
$('labSettings').oninput=$('duration').onchange=()=>{
 $('saved').textContent=''
 if($('labMode').value!=='custom' && !$('factor').checkValidity())$('factor').value=1
 render()
}
$('labSave').onclick=async()=>{
 saving=true
 render()
 try{
  await saveSettings(preferences())
  $('saved').textContent=label('已保存','Saved')
 }catch{
  $('saved').textContent=label('保存失败','Save failed')
 }finally{
  saving=false
  render()
 }
}
export function labInput(bits,prior,at){
 if(bits==null || bits&2){labStop();return}
 if(document.hidden || !Number.isFinite(at))return
 if(Date.now()-at>200 || at>Date.now()){
  if(hold==='pad')labStop()
  return
 }
 const dir=({4160:'dec+',8256:'dec-',16448:'ra-',32832:'ra+'})[bits]
 if(hold==='pad'){
  if(dir!==session.trial.manual || performance.now()-padAt>500)labStop()
  else padAt=performance.now()
  return
 }
 if(hold!==null || saving || !['idle','done'].includes(session.phase))return
 if(bits===1 && prior===0 && !$('labStart').disabled)begin()
 if(dir && prior===64){
  padAt=performance.now()
  hold='pad'
  begin(dir)
 }
}

function begin(direction=''){
 if(!dialog.open || document.hidden)return
 if(session.start(performance.now(),Number($('duration').value),direction,{...preferences(),boundedRecovery:$('labRecovery').checked})){
  session.trial.armedAt=Date.now()
  render()
 }
}
function render(){
 if(!dialog.open)return
 const {trial,phase}=session
 const busy=!['idle','done'].includes(phase)
 updateSettings(busy)
 $('labExit').disabled=busy || saving
 $('labShare').hidden=!trial || busy
 $('labFault').hidden=!['tracking','jogging'].includes(phase)
 $('labFault').textContent=session.samplePolicy==='bounded_sample_recovery'?
  label('模拟采样超时','Inject sample timeout'):label('模拟断线','Drop link')
 $('reconnectLab').hidden=phase!=='unknown'
 for(const button of document.querySelectorAll('[data-jog]'))
  button.disabled=saving || busy && !(phase==='jogging' && button.dataset.jog===trial.manual)
 if(!trial)return
 $('labState').textContent=label(...phases[phase])+' · '+trial.elapsed.toFixed(2)+' s'
 $('labDrift').textContent=trial.drift?trial.drift.join(' / '):'—'
 $('labData').textContent=''
 trial.axes.forEach((a,i)=>{
  const row=$('labData').insertRow()
  for(const value of [i?'DEC':'RA',a.count,...[a.theory,a.measured,a.error,a.mean,a.rateError].map(n=>n==null?'—':n.toFixed(4))])
   row.insertCell().textContent=value
 })
}
export function labStop(){
 hold=null
 session.stop(performance.now())
 render()
}
export function openLab(){
 dialog.showModal()
 render()
}
$('labStart').onclick=()=>begin()
$('labFault').onclick=()=>{
 const now=performance.now()
 if(session.samplePolicy==='bounded_sample_recovery'){
  if(session.sampleTimeout(now))setTimeout(()=>{session.sampleRecovered(performance.now());render()},120)
 }else session.fault(now,'disconnected')
 hold=null
 render()
}
$('reconnectLab').onclick=()=>{
 session.reconnect(performance.now())
 render()
}
for(const button of document.querySelectorAll('[data-jog]')){
 button.onpointerdown=e=>{
  if(!e.isPrimary || e.button!==0 || hold!==null)return
  e.preventDefault()
  button.setPointerCapture(e.pointerId)
  hold=e.pointerId
  begin(button.dataset.jog)
 }
 button.onlostpointercapture=button.onpointercancel=button.onpointerup=e=>{
  if(hold===e.pointerId)labStop()
 }
 button.onpointermove=e=>{
  if(hold===e.pointerId && document.elementFromPoint(e.clientX,e.clientY)!==button)labStop()
 }
}
$('labExit').onclick=()=>dialog.close()
dialog.oncancel=e=>{e.preventDefault();labStop()}
$('labStop').onclick=labStop
for(const name of ['blur','pagehide'])window.addEventListener(name,labStop)
document.addEventListener('visibilitychange',()=>{if(document.hidden)labStop()})
setInterval(()=>{if(!dialog.open || !session.trial || session.phase==='done')return
 if(hold==='pad' && performance.now()-padAt>500)labStop()
 session.tick(performance.now())
 if(session.phase!=='jogging')hold=null
 render()},200)
$('labShare').onclick=e=>{
 const {trial,events}=session
 const log=JSON.stringify({...trial.report(),events,samplingPolicy:session.samplePolicy,sampleRecovery:session.lastFailure,appVersion:$('version').textContent.slice(1)})
 $('labLog').textContent=log
 if(!navigator.userAgent.includes('; wv)')){
  e.preventDefault()
  const a=document.createElement('a')
  a.download='AstroController_'+trial.armedAt+'_tracking_lab.txt'
  a.href=URL.createObjectURL(new Blob([log],{type:'text/plain'}))
  a.click()
  setTimeout(()=>URL.revokeObjectURL(a.href),1000)
 }
}
