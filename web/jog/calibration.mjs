// Display and offline comparison only. The supervisor and driver independently
// reject any profile outside the live allowlist.
export const words=new Map([['Original',15287],['Calibration B',15401],['Calibration C',15402],['Calibration A',15400]])
export const hex=word=>'0x'+word.toString(16).toUpperCase().padStart(6,'0')

export function summarize(log){
 if(log.scenario!=='sidereal_north' || !['simulation','skyportal'].includes(log.source))throw Error('Unsupported trial')
 const r=log.result, s=log.trackingStats||{}
 const profile=log.rateProfile||'Original'
 const duration=r.commandIntervalMs/1000
 const rate=s.steadyArcsecPerSec
 const percent=Number.isFinite(rate)?100*(rate-15.041067)/15.041067:null
 const stopped=!!(r.raZeroAck && r.decZeroAck && [0,1].every(i=>log.postChanges?.[i]?.deltaCounts===0 && log.postChanges[i].intervalMs>=5000))
 const sensitivity=s.fitSensitivityArcsecPerSec ?? (log.communicationLatency?.requestArcsecPerSec!=null && log.communicationLatency?.responseArcsecPerSec!=null
  ?Math.abs(log.communicationLatency.requestArcsecPerSec-log.communicationLatency.responseArcsecPerSec):0)
 const clean=stopped && s.recommendationEligible!==false && sensitivity<15.041067*.0005 && (!s.measurementQuality || s.measurementQuality==='nominal') &&
  !log.ambiguousAckCount && !log.lateAckCount && !log.unmatchedFrameCount && r.startAck && log.phase==='done' && log.reason==='limit' &&
  duration>=log.seconds-.5 && duration<=log.seconds && !r.sampleFault &&
  s.anomalyCount===0 && s.missingCount===0 && s.sampleCount>=log.seconds/5-1 &&
  log.changes?.[1]?.deltaCounts===0 && Array.isArray(s.positions) && !s.positions.some(p=>p.axis==='DEC' && p.actualArcsec!==0) &&
  r.zeroAttempts?.length===2 && r.zeroAttempts.every(n=>n===1) && words.has(profile) && words.get(profile)===log.rateWordDecimal &&
  log.observation?.movement!=='unexpected' && log.observation?.stop!=='continued' &&
  percent!==null && Number.isFinite(s.fitResidualRmsArcsec)
 return {id:log.armedAt,source:log.source,profile,duration,rate,percent,stopped,
  error:s.cumulativeErrorArcsec,rms:s.fitResidualRmsArcsec,count:s.sampleCount,clean:!!clean}
}

// Weight by actual observation time and fit count. Penalize spread between
// repeat runs and the rate uncertainty scale of a short, noisy fit.
export function recommend(rows){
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
