import {Trial} from './lab.js'
const $=id=>document.getElementById(id)
const label=(zh,en)=>document.documentElement.lang==='zh'?zh:en
const phases={tracking:['模拟跟踪','Simulating'],observing:['停后复测','Checking drift'],done:['完成','Done']}
const dialog=$('lab')
let trial
function render(stop=false){
 if(!dialog.open)return
 trial?.tick(performance.now(),stop)
 const busy=trial && trial.phase!=='done'
 $('duration').disabled=$('labStart').disabled=$('labExit').disabled=!!busy
 $('labShare').hidden=!trial || busy
 if(!trial)return
 $('labState').textContent=label(...phases[trial.phase])+' · '+trial.elapsed.toFixed(2)+' s'
 $('labDrift').textContent=trial.drift?trial.drift.join(' / '):'—'
 $('labData').textContent=''
 trial.axes.forEach((a,i)=>{
  const row=$('labData').insertRow()
  for(const value of [i?'DEC':'RA',a.count,...[a.theory,a.measured,a.error,a.mean,a.rateError].map(n=>n==null?'—':n.toFixed(4))])
   row.insertCell().textContent=value
 })
}
export function labStop(){render(true)}
export function openLab(){
 dialog.showModal()
 render()
}
$('labStart').onclick=()=>{
 trial=new Trial(Number($('duration').value),performance.now())
 trial.armedAt=Date.now()
 render()
}
$('labExit').onclick=()=>dialog.close()
dialog.oncancel=e=>{e.preventDefault();labStop()}
$('labStop').onclick=labStop
for(const name of ['blur','pagehide'])window.addEventListener(name,labStop)
document.addEventListener('visibilitychange',()=>{if(document.hidden)labStop()})
setInterval(()=>{if(dialog.open && trial && trial.phase!=='done')render()},200)
$('labShare').onclick=e=>{
 const log=JSON.stringify({...trial.report(),appVersion:$('version').textContent.slice(1)})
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
