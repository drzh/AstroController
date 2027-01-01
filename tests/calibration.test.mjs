import {test} from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync,readdirSync} from 'node:fs'
import {summarize,recommend,words} from '../web/jog/calibration.mjs'

test('archived v0.7.1 through v0.7.3 trials retain their source and original profile',()=>{
 const dir='docs/acceptance/'
 const versions=new Set()
 for(const file of readdirSync(dir).filter(name=>name.endsWith('_sidereal_north.txt'))){
  const log=JSON.parse(readFileSync(dir+file))
  if(!/^0\.7\.[123]$/.test(log.appVersion))continue
  versions.add(log.appVersion)
  const row=summarize(log)
  assert.equal(row.profile,'Original')
  assert.equal(row.source,'skyportal')
  assert.equal(row.clean,false)
  if(log.appVersion==='0.7.3')assert.equal(row.stopped,true)
  for(const frame of log.trace){
   const raw=Buffer.from(frame.hex,'hex')
   assert.equal(raw[0],0x3b)
   assert.equal(raw[1]+3,raw.length)
   assert.equal(raw.subarray(1).reduce((a,b)=>a+b,0)%256,0)
  }
 }
 assert.deepEqual([...versions].sort(),['0.7.1','0.7.2','0.7.3'])
})

// Synthetic records exercise real-source filtering only. Never export them.
function example(profile='Calibration B'){
 return {scenario:'sidereal_north',source:'skyportal',armedAt:1,reason:'limit',phase:'done',
  seconds:60,rateProfile:profile,rateWordDecimal:words.get(profile),
  result:{commandIntervalMs:59800,startAck:true,raZeroAck:true,decZeroAck:true,zeroAttempts:[1,1]},
  postChanges:[0,1].map(()=>({deltaCounts:0,intervalMs:5050})),changes:[{}, {deltaCounts:0}],
  trackingStats:{steadyArcsecPerSec:15.041,fitResidualRmsArcsec:.1,sampleCount:11,positions:[{axis:'DEC',actualArcsec:0}],anomalyCount:0,missingCount:0}}
}
test('unknown stops, communication faults, drift and simulation cannot nominate a candidate',()=>{
 assert.equal(recommend([summarize(example())]),'Calibration B')
 for(const mutate of [
  l=>l.source='simulation',l=>l.reason='interrupt',l=>l.result.raZeroAck=false,
  l=>l.result.decZeroAck=false,l=>l.postChanges[0]=null,l=>l.postChanges[1].deltaCounts=1,
  l=>l.result.sampleFault=true,l=>l.trackingStats.missingCount=1,l=>l.trackingStats.anomalyCount=1,
  l=>l.trackingStats.positions[0].actualArcsec=.1,l=>l.result.zeroAttempts[0]++,
  l=>l.observation={stop:'continued'},l=>l.result.commandIntervalMs=30000,l=>l.rateWordDecimal=0
 ]){
  const log=example()
  mutate(log)
  assert.equal(recommend([summarize(log)]),null,String(mutate))
 }
})
test('duration, duplicate exports and repeatability affect comparison without changing defaults',()=>{
 const b=summarize(example()),c=summarize(example('Calibration C'))
 const long={...c,duration:299.8,count:59,percent:.01}
 assert.equal(recommend([b,b,long]),c.profile)
 assert.equal(recommend([b,long,{...long,id:2,percent:-.12}]),b.profile)
 assert.equal(words.get('Original'),15287)
})

test('v0.7.4 field trials remain readable without nominating interrupted or timing-sensitive runs',()=>{
 const rows=['163536_951','163710_665','163903_217','164011_021'].map(id=>summarize(JSON.parse(readFileSync('docs/acceptance/AstroController_20261230_'+id+'_sidereal_north.txt'))))
 assert.deepEqual(rows.map(r=>r.profile),['Original','Calibration B','Calibration B','Calibration C'])
 assert.deepEqual(rows.map(r=>r.stopped),[true,false,true,true])
 assert.equal(recommend(rows),null)
})

test('legacy Android diagnostics archives retain the old timeout semantics',()=>{
 const dir='docs/acceptance/'
 const files=readdirSync(dir).filter(name=>name.endsWith('_communication_diagnostics.json') && name.startsWith('AstroController_20261230_19'))
 assert.equal(files.length,9)
 const totals={ok:0,late:0,timeout:0}
 for(const file of files){
  const log=JSON.parse(readFileSync(dir+file))
  assert.equal(log.appVersion,'0.7.5')
  assert.equal(log.source,'skyportal')
  assert.equal(log.queries,log.rows.length)
  assert.equal(log.timeouts,log.rows.filter(row=>row.timeout).length)
  for(const row of log.rows){
   totals[row.status]++
   assert.equal(row.deltaCounts,0)
   assert.equal(row.tx,row.axis==='RA'?'3b03201001cc':'3b03201101cb')
   for(const text of [row.tx,row.echo,row.rx].filter(Boolean)){
    const wire=Buffer.from(text,'hex')
    assert.equal(wire[0],0x3b)
    assert.equal(wire[1]+3,wire.length)
    assert.equal(wire[4],1)
    assert.equal(wire.subarray(1).reduce((sum,byte)=>sum+byte,0)%256,0)
   }
  }
 }
 assert.deepEqual(totals,{ok:715,late:5,timeout:8})
})

test('v0.7.6 hard deadlines keep late replies and partial frames distinct',()=>{
 const ids=['215806_528','220854_829','222210_102']
 const logs=ids.map(id=>JSON.parse(readFileSync('docs/acceptance/AstroController_20261230_'+id+'_communication_diagnostics.json')))
 assert.deepEqual(logs.map(d=>[d.queries,d.completeReplies,d.noReplyCount,d.rtt.maxRttMs]),
  [[600,600,0,4029],[25,24,1,225],[527,526,1,4254]])
 for(const d of logs){
  assert.equal(d.schemaVersion,2)
  assert.equal(d.timeoutMs,5000)
  assert.equal(d.queries,d.rows.length)
  assert.equal(d.rtt.histogram.reduce((a,b)=>a+b),d.completeReplies)
  assert.ok(d.rows.every(r=>r.deltaCounts===0))
 }
 assert.equal(logs[2].rows.at(-1).remainingHex,'3b0610')
})

test('multi-run calibration keeps close candidates tied and rejects simulation',async()=>{
 const {aggregateCalibration,predictWord,predictRates}=await import('../web/jog/calibration.mjs')
 const row=(id,profile,rate,source='skyportal')=>({id,profile,rate,source,clean:true,modern:true,duration:119.9,uncertainty:.002})
 const a=row(1,'Calibration A',15.0400)
 const simulation=row(4,'Calibration C',15.041067,'simulation')
 assert.equal(aggregateCalibration([a,simulation]).best,null)
 const chosen=[a,row(2,'Calibration A',15.0403),simulation]
 assert.equal(aggregateCalibration(chosen).best,'Calibration A')
 assert.equal(aggregateCalibration([...chosen,row(5,'Calibration B',15.0410),row(6,'Calibration B',15.0412)]).indistinct,true)
 assert.equal(aggregateCalibration([...chosen,a]).summaries.find(r=>r.profile==='Calibration A').count,2)
 assert.equal(Math.round(predictWord(14.929)),15402)
 assert.deepEqual(predictRates().map(p=>p.word),[15287,15400,15401,15402])
})

test('3600 second offline trial keeps lease, finite duration and one bounded sample recovery', async()=>{
 const {Session}=await import('../web/jog/lab.js')
 const model=new Session()
 assert.equal(model.start(0,3600,'',{mode:'sidereal',multiplier:1,south:false,boundedRecovery:true}),true)
 for(let t=250;t<=3600000;t+=250){
  model.tick(t)
  if(t===1004750)assert.equal(model.sampleTimeout(t),true)
  if(t===1005000)assert.equal(model.sampleRecovered(t),true)
 }
 assert.equal(model.trial.elapsed,3600)
 assert.equal(model.phase,'observing')
 assert.equal(model.trial.missingSamples,1)
 assert.equal(model.trial.samples.some(row=>row[0]===1005),false)
 model.tick(3605000)
 assert.equal(model.phase,'done')
 assert.deepEqual(model.trial.drift,[0,0])
 assert.equal(model.trial.samples.length,3601)
 const strict=new Session()
 strict.start(0,3600)
 strict.tick(250)
 assert.equal(strict.sampleTimeout(250),false)
 assert.equal(strict.phase,'observing')
 const lost=new Session()
 lost.start(0,3600)
 lost.tick(501)
 assert.equal(lost.phase,'unknown')
})
