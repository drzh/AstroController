// Offline encoder model. No network, controller bridge or hardware command API.
const turn=2**24, scale=1296000/turn
export const wrap=n=>((n%turn)+turn)%turn
export function delta(a,b){
 const d=wrap(b-a)
 if(d===turn/2)throw RangeError('ambiguous half turn')
 return d>turn/2?d-turn:d
}
export class Trial {
 constructor(seconds,now){
  if(![30,60,300,600,1800].includes(seconds))throw RangeError('duration')
  this.seconds=seconds
  this.start=now
  this.phase='tracking'
  this.samples=[]
  this.rate=[15.041067,0]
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
  this.samples.push([t,...next])
 }
 tick(now,stop=false){
  const t=(now-this.start)/1000
  if(this.phase==='tracking'){
   const end=Math.min(t,this.seconds)
   for(let s=Math.floor(this.elapsed??-1)+1;s<=end;s++)this.sample(s)
   if(stop || t>=this.seconds){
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
