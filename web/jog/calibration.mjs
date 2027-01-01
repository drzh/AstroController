// Display and offline comparison only. The supervisor and driver independently
// reject any profile outside the live allowlist.
export const words=new Map([['Original',15287],['Calibration A',15400],['Calibration B',15401],['Calibration C',15402]])
export const hex=word=>'0x'+word.toString(16).toUpperCase().padStart(6,'0')

export function summarize(log){
 if(log.scenario!=='sidereal_north' || !['simulation','skyportal'].includes(log.source))throw Error('Unsupported trial')
 const r=log.result||{}, s=log.trackingStats||{}
 const modern=Boolean(s.calibrationQuality)
 const profile=log.rateProfile||'Original'
 const duration=r.commandIntervalMs/1000
 const primary=s.rateEstimates?.find(f=>f.method===s.primaryMethod)
 const rate=primary?.rateArcsecPerSec??(modern?s.robustArcsecPerSec:s.steadyArcsecPerSec)
 const percent=primary?.rateErrorPercent??(Number.isFinite(rate)?100*(rate-15.041067)/15.041067:null)
 const stopped=!!(r.raZeroAck && r.decZeroAck && [0,1].every(i=>log.postChanges?.[i]?.deltaCounts===0 && log.postChanges[i].intervalMs>=5000))
 const sensitivity=s.fitSensitivityArcsecPerSec ?? (log.communicationLatency?.requestArcsecPerSec!=null && log.communicationLatency?.responseArcsecPerSec!=null
  ?Math.abs(log.communicationLatency.requestArcsecPerSec-log.communicationLatency.responseArcsecPerSec):0)
 const verified=modern&&log.stopVerification?.status==='encoder_stationary_verified' && log.stopVerification.checks?.length===5 && !s.calibrationQuality.decChanged && !log.powerCycleRequired
 const clean=(!modern||verified) && stopped && s.recommendationEligible!==false && sensitivity<15.041067*.0005 && (!s.measurementQuality || ['nominal','acceptable','excellent'].includes(s.measurementQuality)) &&
  !log.ambiguousAckCount && !log.lateAckCount && !log.unmatchedFrameCount && r.startAck && log.phase==='done' && log.reason==='limit' &&
  duration>=log.seconds-.5 && duration<=log.seconds && !r.sampleFault &&
  s.anomalyCount===0 && s.missingCount===0 && s.sampleCount>=log.seconds/5-1 &&
  log.changes?.[1]?.deltaCounts===0 && Array.isArray(s.positions) && !s.positions.some(p=>p.axis==='DEC' && p.actualArcsec!==0) &&
  r.zeroAttempts?.length===2 && r.zeroAttempts.every(n=>n===1) && words.has(profile) && words.get(profile)===log.rateWordDecimal &&
  log.observation?.movement!=='unexpected' && log.observation?.stop!=='continued' &&
  percent!==null && Number.isFinite(s.fitResidualRmsArcsec)
 const exclusions=[]
 if(log.source!=='skyportal')exclusions.push('provenance')
 if(!verified||!stopped||log.observation?.stop==='continued')exclusions.push('stopEvidence')
 if(!Number.isFinite(duration)||duration<59.5||log.reason!=='limit')exclusions.push('durationEvidence')
 if(s.recommendationEligible!==true||!Number.isFinite(s.calibrationQuality?.rateUncertaintyArcsecPerSec))exclusions.push('rawQuality')
 return {id:log.armedAt,source:log.source,profile,duration,rate,percent,method:primary?.method??(modern?"theil_sen_response":"response_ols"),stopped,
  error:s.cumulativeErrorArcsec,rms:s.fitResidualRmsArcsec,count:s.sampleCount,clean:!!clean,modern,uncertainty:s.calibrationQuality?.rateUncertaintyArcsecPerSec,quality:s.measurementQuality,exclusions}
}

// Weight by actual observation time and fit count. Penalize spread between
// repeat runs and the rate uncertainty scale of a short, noisy fit.
export function recommend(rows){
 if(rows.some(row=>row.modern))return aggregateCalibration(rows).best
 const groups=new Map()
 for(const row of rows){
  if(!row.clean || row.source!=='skyportal' || row.profile==='Original')continue
  const runs=groups.get(row.profile)||[]
  if(!runs.some(r=>r.id===row.id))runs.push(row)
  groups.set(row.profile,runs)
 }
 let best=null, score=Infinity
 for(const [profile,runs] of groups){
  let sum=0,weight=0,noise=0
  for(const r of runs){
   const w=r.duration*r.count
   weight+=w
   sum+=w*Math.abs(r.percent)
   noise+=w*r.rms*100/(15.041067*r.duration*Math.sqrt(r.count))
  }
  const errors=runs.map(r=>r.percent)
  const cost=sum/weight+noise/weight+(Math.max(...errors)-Math.min(...errors))/2+.05/Math.sqrt(weight/600)
  if(cost<score){best=profile;score=cost}
 }
 return best
}

export const siderealTarget=15.041067
export function predictWord(measured){
 return Number.isFinite(measured)&&measured>0 ? 15287*siderealTarget/measured : null
}
export function predictRates(original=14.929){
 return [...words].map(([profile,word])=>({profile,word,rate:original*word/15287}))
}
const median=values=>{
 const sorted=[...values].sort((a,b)=>a-b)
 return (sorted[Math.floor(sorted.length/2)]+sorted[Math.floor((sorted.length-1)/2)])/2
}

export function aggregateCalibration(rows){
 const groups=new Map([...words.keys()].map(profile=>[profile,[]]))
 for(const row of rows){
  const group=groups.get(row.profile)
  if(group && !group.some(r=>r.id===row.id))group.push(row)
 }
 const summaries=[...groups].map(([profile,runs])=>{
  const valid=runs.filter(r=>r.modern && r.clean && r.source==='skyportal' && r.duration>=59.5 && Number.isFinite(r.uncertainty))
  const values=valid.map(r=>r.rate)
  const rate=values.length?median(values):null
  const mean=values.length?values.reduce((a,b)=>a+b,0)/values.length:null
  const spread=values.length?Math.max(...values)-Math.min(...values):null
  const uncertainty=values.length?Math.max(...valid.map(r=>r.uncertainty),spread/2):null
  const error=values.length?rate-siderealTarget:null
  let reason=valid.length<2?'needs_repeats':null
  if(!reason&&Math.abs(error)+uncertainty>siderealTarget*.0005)reason='outside_goal'
  return {profile,count:valid.length,total:runs.length,rate,mean,spread,uncertainty,exclusions:[...new Set(runs.flatMap(r=>r.exclusions??[]))],
   percent:error==null?null:error/siderealTarget*100,hourly:error==null?null:error*3600,reason}
 })
 const candidates=summaries.filter(r=>r.profile!=='Original'&&r.count>=2).sort((a,b)=>Math.abs(a.percent)-Math.abs(b.percent))
 const best=candidates[0]
 const indistinct=Boolean(best&&candidates.slice(1).some(row=>
  Math.abs(Math.abs(row.rate-siderealTarget)-Math.abs(best.rate-siderealTarget))<=row.uncertainty+best.uncertainty))
 return {summaries,indistinct,best:best&&!best.reason&&!indistinct?best.profile:null}
}
