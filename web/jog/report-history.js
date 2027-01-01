import {words,hex,summarize,aggregateCalibration,predictRates,predictWord} from './calibration.mjs'

export const reportStrings={
 historyTitle:['历史记录','Report History'],historyShort:['历史','History'],historyRefresh:['刷新','Refresh'],
 historyImport:['导入 JSON/TXT','Import JSON/TXT'],historyDelete:['删除','Delete'],historyConfirm:['永久删除此条报告？','Permanently delete this report?'],
 historyEmpty:['暂无报告','No reports'],all:['全部','All'],storage:['存储','Storage'],damaged:['损坏记录','Damaged records'],
 savingShort:['保存中','Saving'],savedShort:['已保存','Saved'],failedShort:['保存失败','Save failed'],
 recording:['正在自动保存','Saving automatically'],saved:['报告已保存','Report saved'],save_failed:['报告保存失败','Report save failed'],
 calibrationTitle:['恒星校准','Sidereal Calibration'],calibrationCompare:['比较所选','Compare selected'],
 calibrationManual:['选择一轮后，仍需逐项确认并手动开始。','Select one run, then confirm the checklist and start manually.'],
 calibrationPrediction:['线性预测（角秒/秒），使用 Original 14.929 作为基准。','Linear predictions (″/s) using Original at 14.929.'],
 screenPlan:['快速筛选 · 60 秒','Quick Screening · 60 s'],precisionPlan:['精密校准 · 120 秒','Precision Calibration · 120 s'],
 finalPlan:['最终复验 · 300 秒','Final Validation · 300 s'],needs_repeats:['需要重复测量','Needs repeat runs'],
 outside_goal:['误差或不确定性超出目标','Error or uncertainty outside target'],
 provenance:['来源不符合要求','Ineligible evidence source'],
 stopEvidence:['停止证据不足','Insufficient stop evidence'],
 rawQuality:['采样质量不足','Measurement quality insufficient'],
 durationEvidence:['未完成自动限时或时长不足','Missing full automatic limit or sufficient duration'],
 indistinct:['候选速率无法可靠区分，需要更长或更多次测量。','Candidate rates cannot be resolved reliably. Use longer or repeated trials.'],
 acceptable:['可用','Acceptable'],excellent:['优','Excellent'],insufficient:['样本不足','Insufficient'],degraded:['质量下降','Degraded'],
 nominal:['正常','Nominal'],unknownReport:['未知','Unknown'],
 sidereal_north:['恒星短测','Sidereal trial'],tracking_zero:['跟踪清零','Tracking zero'],
 jog_once:['点动验收','Jog'],communication_diagnostics:['通信诊断','Link diagnostics'],tracking_lab:['离线模拟','Offline Lab'],
 positionChart:['RA 位置（展开计数）','RA position (unwrapped count)'],travelChart:['累计位移与理论值','Travel and target'],errorChart:['累计误差','Cumulative error'],latencyChart:['RTT（橙色点超过 100 ms）','RTT (orange above 100 ms)'],
}

export function setupCalibrationPlan({$,t,apply,close}){
 const kind=$('calibrationKind'),candidate=$('calibrationCandidate')
 for(const profile of [...words.keys()].slice(1))candidate.add(new Option(profile,profile))
 function render(){
  const names={screen:'screenPlan',precision:'precisionPlan',final:'finalPlan'}
  for(const option of kind.options)option.textContent=t(names[option.value])
  const final=kind.value==='final'
  candidate.hidden=!final
  const seconds=final?300:kind.value==='precision'?120:60
  const profiles=final?[candidate.value,candidate.value,candidate.value,'Original']:[...words.keys()]
  $('calibrationSteps').textContent=''
  for(const [i,profile] of profiles.entries()){
   const button=document.createElement('button')
   button.textContent=(final && i<3?String(i+1)+' · ':'')+profile+' · '+seconds+' s'
   button.onclick=()=>apply(profile,seconds)
   $('calibrationSteps').appendChild(button)
  }
  $('calibrationModel').textContent=predictRates().map(p=>p.profile+' '+hex(p.word)+' → '+p.rate.toFixed(6)).join(' · ')+
   ' · ≈ '+hex(Math.round(predictWord(14.929)))
 }
 $('calibrationClose').onclick=close
 kind.onchange=candidate.onchange=render
}

export function setupReportHistory({$,t,token,desktop,downloadFile,close}){
 let rows=[], selected=null
 const compared=new Set()
 const prefix='/api/v1/reports'
 const auth=()=>({Authorization:'Bearer '+token()})
 const message=text=>$('historyMessage').textContent=text
 function path(id,format){return prefix+'/file?id='+encodeURIComponent(id)+'&format='+format}
 async function request(url,options={}){
  const resp=await fetch(url,{...options,headers:{...auth(),...options.headers}})
  if(!resp.ok)throw Error('report')
  return resp
 }
 function option(select,value,label){
  select.add(new Option(label,value))
 }
 function render(){
  const type=$('historyType'),profile=$('historyProfile')
  const selectedType=type.value,selectedProfile=profile.value
  type.textContent=profile.textContent=''
  option(type,'',t('all'));option(profile,'',t('all'))
  for(const key of ['sidereal_north','tracking_zero','jog_once','communication_diagnostics','tracking_lab'])option(type,key,t(key))
  for(const key of words.keys())option(profile,key,key)
  type.value=selectedType;profile.value=selectedProfile
  const list=$('historyList')
  list.textContent=''
  const visible=rows.filter(row=>(!type.value||type.value===row.scenario)&&(!profile.value||profile.value===row.rateProfile))
  if(!visible.length)list.textContent=t('historyEmpty')
  for(const row of visible){
   const container=document.createElement('div');container.className='row filters'
   if(row.scenario==='sidereal_north'){
    const select=document.createElement('input')
    select.type='checkbox';select.checked=compared.has(row.id);select.setAttribute('aria-label',t('calibrationCompare'))
    select.onchange=()=>select.checked?compared.add(row.id):compared.delete(row.id)
    container.appendChild(select)
   }
   const button=document.createElement('button')
   button.textContent=[new Date(row.armedAt).toLocaleString(),t(row.scenario),row.rateProfile,(reportStrings[row.status]?t(row.status):row.status),row.evidence].filter(Boolean).join(' · ')
   button.onclick=()=>open(row)
   container.appendChild(button)
   list.appendChild(container)
  }
 }
 async function refresh(){
  try{
   const data=await (await request(prefix)).json()
   rows=data.reports
   render()
   message(t('storage')+' '+(data.bytes/1024).toFixed(1)+' KiB'+(data.damaged?' · '+t('damaged')+' '+data.damaged:'')+
    (data.write.status?' · '+t(data.write.status):''))
  }catch{message(t('save_failed'))}
 }
 async function open(row){
  try{
   const log=await (await request(path(row.id,'json'))).json()
   selected=row
   $('historyDetail').hidden=false
   const stats=log.trackingStats
   const stop=log.stopVerification
   const fit=stats?.rateEstimates?.find(f=>f.method===stats.primaryMethod)
   const q=stats?.calibrationQuality
   $('historySummary').textContent=[log.meta?.status??row.status,row.reason,row.evidence,log.stopStatus||(log.acknowledgements??t('unknownReport')),
    stop?.status??t('unknownReport'),log.observation?.stop??log.observation?.stillness??t('unknownReport'),stop?stop.checks?.length+'/'+stop.total:'',stop?.recovery?.outcome??'',
    stop?.recovery?'↻ '+stop.recovery.attempts?.length:'',
    ...(stats?[stats.measurementQuality,fit?fit.method+' '+fit.rateArcsecPerSec.toFixed(5)+'″/s · '+fit.expectedErrorArcsecPerHour.toFixed(2)+'″/h':
      Number.isFinite(stats.robustArcsecPerSec)?'Theil–Sen '+stats.robustArcsecPerSec.toFixed(5)+'″/s':'—',
     'n='+stats.sampleCount,'RTT '+stats.communicationLatency?.medianRttMs+' ms',
     q?.spanMs!=null?(q.spanMs/1000).toFixed(1)+' s':'']:[]),
    row.scenario==='communication_diagnostics'?String(log.completeReplies??'—')+'/'+String(log.queries??'—')+' · '+(log.recoveredEvents??0)+' ↻':''
   ].filter(Boolean).join(' · ')
   draw($('historyChart'),stats?.positions||[],t)
   const container=$('reportHistoryPanel')
   container.scrollTop+=$('historyDetail').getBoundingClientRect().top-container.getBoundingClientRect().top
  }catch{message(t('exportFailed'))}
 }
 $('historyRefresh').onclick=refresh
 $('historyClose').onclick=()=>{selected=null;$('historyDetail').hidden=true;close()}
 $('historyType').onchange=$('historyProfile').onchange=render
 $('historyImport').onclick=()=>{
  if(desktop())$('historyFile').click()
  else location.href='/pick-report'
 }
 $('historyFile').onchange=async e=>{
  const file=e.target.files[0];e.target.value=''
  if(!file)return
  try{
   await request(prefix+'/import',{method:'POST',body:file,headers:{'Content-Type':'application/json'}})
   await refresh()
  }catch{message(t('save_failed'))}
 }
 $('historyDelete').onclick=async()=>{
  if(!selected||!confirm(t('historyConfirm')))return
  try{
   await request(prefix+'/delete?id='+encodeURIComponent(selected.id)+'&confirmed=yes',{method:'POST',body:'{}'})
   compared.delete(selected.id)
   selected=null
   $('historyDetail').hidden=true
   await refresh()
  }catch{message(t('save_failed'))}
 }
 for(const format of ['json','csv']){
  $(format==='json'?'historyJSON':'historyCSV').onclick=async e=>{
   if(!desktop()||!selected)return
   e.preventDefault()
   try{
    const res=await request(path(selected.id,format))
    const name=res.headers.get('Content-Disposition')?.match(/"([^"]+)"/)?.[1]??'AstroController.'+format
    downloadFile(await res.blob(),name)
   }catch{message(t('exportFailed'))}
  }
 }
 window.astroHistoryExport=()=>selected?[token(),selected.id,selected.armedAt,selected.scenario]:null
 $('historyCompare').onclick=async()=>{
  const selectedRows=rows.filter(r=>compared.has(r.id))
  const trials=[]
  for(const row of selectedRows){
   try{
    const log=await (await request(path(row.id,'json'))).json()
    const trial=summarize(log)
    if(!['device_report','imported_device_report'].includes(row.evidence)){
     trial.clean=false
     trial.exclusions.push('provenance')
    }
    trials.push(trial)
   }catch{}
  }
  const comparison=aggregateCalibration(trials)
  const panel=$('historyComparison')
  panel.textContent=comparison.indistinct?t('indistinct'):comparison.best??'—'
  for(const group of comparison.summaries){
   const line=document.createElement('p')
   const num=(value,digits)=>value==null?'—':value.toFixed(digits)
   line.textContent=[group.profile,group.count+'/'+group.total,'Median '+num(group.rate,5),'Mean '+num(group.mean,5),
    'Δ '+num(group.spread,5),'±'+num(group.uncertainty,5),num(group.percent,3)+'%',num(group.hourly,1)+'″/h',group.reason?t(group.reason):'',...(group.exclusions??[]).map(t)].join(' · ')
   panel.appendChild(line)
  }
 }
 return {refresh}
}

function draw(canvas,points,t){
 const ra=points.filter(point=>point.axis==='RA' && Number.isFinite(point.elapsedMs)).slice(0,600)
 canvas.hidden=ra.length<2
 if(canvas.hidden)return
 const ctx=canvas.getContext('2d')
 if(!ctx)return
 const width=canvas.width, height=canvas.height/4
 ctx.clearRect(0,0,width,canvas.height)
 const panels=[
  [t('positionChart'),['unwrappedCount']],
  [t('travelChart'),['actualArcsec','targetArcsec']],
  [t('errorChart'),['errorArcsec']],
  [t('latencyChart'),['rttMs']]
 ]
 const end=ra.at(-1).elapsedMs
 if(end<=0)return
 panels.forEach(([name,series],i)=>{
  const top=i*height
  const vals=ra.flatMap(point=>series.map(key=>point[key])).filter(Number.isFinite)
  if(!vals.length)return
  const low=Math.min(...vals),range=Math.max(.001,Math.max(...vals)-low)
  ctx.fillStyle='#e8eefa';ctx.font='18px sans-serif';ctx.fillText(name,10,top+20)
  for(const [j,key] of series.entries()){
   ctx.strokeStyle=j?'#8fc2ff':'#a9f3b5'
   ctx.beginPath()
   let connect=false
   for(const point of ra){
    const value=point[key]
    if(!Number.isFinite(value)){connect=false;continue}
    const x=10+point.elapsedMs/end*(width-20)
    const y=top+height-10-(value-low)/range*(height-42)
    if(key==='rttMs'&&value>100){ctx.fillStyle='#f7a45b';ctx.fillRect(x-3,y-3,6,6)}
    if(connect)ctx.lineTo(x,y);else ctx.moveTo(x,y)
    connect=true
   }
   ctx.stroke()
  }
 })
}
