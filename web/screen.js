// The Android host applies the saved option to its foreground WebView.
// In a standalone browser each visible page owns a screen wake lock.
export function screenOption(api,native){
 const button=document.getElementById('keepScreenOn')
 let supported=native || !!navigator.wakeLock
 let ready=false,enabled=false,saving=false,error='',lock=null,revision=0,visible=!document.hidden
 const text={
  label:['屏幕常亮','Keep screen on'], short:['常亮','Keep on'],
  unsupported:['此浏览器不支持屏幕常亮','Screen wake lock unavailable in this browser'],
  failed:['常亮已中断','Lock released'],save:['保存失败','Save failed'],
  help:['仅在前台保持屏幕常亮','Keep the display on while in the foreground']
 }
 const t=k=>text[k][document.documentElement.lang==='en'?1:0]
 function paint(){
  button.disabled=!ready || saving || !supported
  button.setAttribute('aria-pressed',String(enabled))
  button.setAttribute('aria-label',t('label'))
  button.dataset.error=error
  button.title=t(!supported?'unsupported':error || 'help')
  button.querySelector('.full').textContent=t(error || 'label')
  button.querySelector('.short').textContent=t(error || 'short')
 }
 async function sync(){
  if(native || !supported)return
  const id=++revision
  if(!enabled || !visible){
   const old=lock
   lock=null
   if(old)await old.release().catch(()=>{})
   return
  }
  if(lock && !lock.released)return
  try{
   const next=await navigator.wakeLock.request('screen')
   if(id!==revision){await next.release();return}
   lock=next
   error=''
   next.addEventListener('release',()=>{
    if(lock!==next)return
    lock=null
    if(visible && enabled){error='failed';paint()}
   })
  }catch{
   if(id===revision)error='failed'
  }
  paint()
 }
 function visibility(active){
  if(visible===active)return
  visible=active
  sync()
 }
 document.addEventListener('visibilitychange',()=>visibility(!document.hidden))
 window.addEventListener('pagehide',()=>visibility(false))
 window.addEventListener('pageshow',()=>visibility(!document.hidden))
 button.onclick=async()=>{
  if(button.disabled)return
  saving=true
  error=''
  paint()
  try{
   const response=await api('screen',{enabled:!enabled})
   enabled=response.enabled===true
   sync()
  }catch{error='save'}
  finally{saving=false;paint()}
 }
 return {
  paint,
  setNative(value){native=value;supported=native || !!navigator.wakeLock},
  load(value){ready=true;enabled=value===true;error='';paint();sync()},
  disconnect(){ready=false;paint()}
 }
}
