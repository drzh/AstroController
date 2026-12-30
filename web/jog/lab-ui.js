import {Session} from './lab.js'
const $=id=>document.getElementById(id)
const label=(zh,en)=>document.documentElement.lang==='zh'?zh:en
const phases={jogging:['模拟点动','Jogging'],unknown:['失联 · 运动未知','Lost · motion unknown'],check:['只读 · 仍在运动','Read only · still moving'],tracking:['模拟跟踪','Simulating'],observing:['停后复测','Checking drift'],done:['完成','Done']}
const dialog=$('lab')
const session=new Session()
let hold=null
function begin(direction=''){
 if(!dialog.open || document.hidden)return
 if(session.start(performance.now(),Number($('duration').value),direction)){
  session.trial.armedAt=Date.now()
  render()
 }
}
function render(){
 if(!dialog.open)return
 const {trial,phase}=session
 const busy=!['idle','done'].includes(phase)
 $('duration').disabled=$('labStart').disabled=$('labExit').disabled=busy
 $('labShare').hidden=!trial || busy
 $('labFault').hidden=!['tracking','jogging'].includes(phase)
 $('reconnectLab').hidden=phase!=='unknown'
 for(const button of document.querySelectorAll('[data-jog]'))
  button.disabled=busy && !(phase==='jogging' && button.dataset.jog===trial.manual)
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
 session.fault(performance.now(),'disconnect')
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
 session.tick(performance.now())
 render()},200)
$('labShare').onclick=e=>{
 const {trial,events}=session
 const log=JSON.stringify({...trial.report(),events,appVersion:$('version').textContent.slice(1)})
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
