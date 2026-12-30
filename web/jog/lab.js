// Offline encoder model. No network, controller bridge or hardware command API.
const turn=2**24, scale=1296000/turn
export const wrap=n=>((n%turn)+turn)%turn
export function delta(a,b){
 const d=wrap(b-a)
 if(d===turn/2)throw RangeError('ambiguous half turn')
 return d>turn/2?d-turn:d
}
export class Trial {
 constructor(seconds,now,manual=""){
  if(manual ? !(directions[manual] && seconds===10) : ![0,30,60,300,600,1800].includes(seconds))throw RangeError('duration')
  this.seconds=seconds
  this.start=now
  this.phase='tracking'
  this.samples=[]
  this.manual=manual
  this.rate=manual?directions[manual]:[15.041067,0]
  this.origin=[turn-10,0]
  this.counts=this.origin
  this.travel=[0,0]
  this.tick(now)
 }
 read(t){
  return this.origin.map((n,i)=>wrap(n+Math.round(this.rate[i]*t/scale)))
 }
 sample(t){
  const next=this.read(t)
  this.axes=next.map((count,i)=>{
   this.travel[i]+=delta(this.counts[i],count)
   const measured=this.travel[i]*scale, theory=t*this.rate[i]
   return {count,theory,measured,error:measured-theory,mean:t?measured/t:null,rateError:t?measured/t-this.rate[i]:null}
  })
  this.counts=next
  this.elapsed=t
  if(this.samples.length>=7200){
   this.samples.splice(1,1)
   this.omitted=(this.omitted||0)+1
  }
  this.samples.push([t,...next])
 }
 tick(now,stop=false){
  const t=(now-this.start)/1000
  if(this.phase==='tracking'){
   const end=Math.min(t,this.seconds || Infinity)
   for(let s=Math.floor(this.elapsed??-1)+1;s<=end;s++)this.sample(s)
   if(stop || (this.seconds && t>=this.seconds)){
    if(this.elapsed!==end)this.sample(end)
    this.phase='observing'
    this.reason=stop?'stop':'limit'
   }
  }
  if(this.phase==='observing' && t>=this.elapsed+5){
   const later=this.read(this.elapsed)
   this.drift=later.map((n,i)=>delta(this.counts[i],n))
   this.samples.push([this.elapsed+5,...later])
   this.phase='done'
  }
 }
 report(){
  return {...this,source:'simulation',scenario:'tracking_lab',motion:'UNKNOWN',
   columns:['seconds','ra24','dec24'],units:'arcsec, arcsec/s'}
 }
}

// The link and the drive are separate. Losing a reply never zeros the drive.
// This simulator has no transport or motor API. Times are monotonic milliseconds.
const directions={'ra+':[30,0],'ra-':[-30,0],'dec+':[0,30],'dec-':[0,-30]}
export class Session {
 constructor(){
  this.phase='idle'
  this.events=[]
 }
 event(now,reason){
  if(this.events.length===256)this.events.shift()
  this.events.push([now,this.phase,reason])
 }
 start(now,seconds,manual=''){
  if(!['idle','done'].includes(this.phase))return false
  if(manual && !Object.prototype.hasOwnProperty.call(directions,manual))return false
  const trial=new Trial(manual?10:seconds,now,manual)
  if(this.trial){
   trial.origin=this.trial.counts
   trial.counts=trial.origin
   trial.samples=[]
   trial.sample(0)
  }
  this.trial=trial
  this.phase=manual?'jogging':'tracking'
  this.last=now
  this.event(now,manual || 'start')
  return true
 }
 tick(now){
  if(this.phase==='observing'){
   this.trial.tick(now)
   if(this.trial.phase==='done'){
    this.phase='done'
    this.event(now,'rechecked')
   }
  }else if(['tracking','jogging'].includes(this.phase)){
   if(now-this.last>500)return this.fault(now,'timeout')
   this.last=now
   this.trial.tick(now)
   if(this.trial.phase==='observing'){
    this.phase='observing'
    this.event(now,'limit')
   }
  }
 }
 fault(now,kind){
  if(!['tracking','jogging'].includes(this.phase))return
  this.phase='unknown'
  this.event(now,kind)
 }
 reconnect(now){
  if(this.phase!=='unknown')return
  // A status read does not reissue the old rate. Model a still-running motor.
  this.trial.sample((now-this.trial.start)/1000)
  this.phase='check'
  this.event(now,'read_only')
 }
 stop(now,reason='stop'){
  if(this.phase==='unknown'){
   this.event(now,'stop_unconfirmed')
   return
  }
  if(!['tracking','jogging','check'].includes(this.phase))return
  if(this.phase==='check'){
   this.trial.sample((now-this.trial.start)/1000)
   this.trial.phase='observing'
  }else this.trial.tick(now,true)
  this.trial.reason=reason
  this.phase='observing'
  this.event(now,reason)
 }
}
