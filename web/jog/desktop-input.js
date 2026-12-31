// Standard browser mapping uses the same bits as the Retroid bridge.
// Poll only the selected controller and require a neutral sample before
// taking ownership, including after focus is regained or a cable is unplugged.
export function startDesktopInput(onInput) {
 let selected=null
 const buttonBits={0:1,1:2,6:64,12:4096,13:8192,14:16384,15:32768}
 function interrupt(){
  if(selected!==null)onInput(null,[],Date.now())
  selected=null
 }
 function read(){
  if(document.hidden || !document.hasFocus()){
   interrupt()
   return
  }
  const devices=Array.from(navigator.getGamepads?.()||[]).filter(p=>p?.connected && p.mapping==='standard')
  let pad=devices.find(p=>p.index===selected)
  if(selected!==null && !pad){
   interrupt()
   return
  }
  if(!pad){
   pad=devices.find(p=>p.buttons[1]?.pressed) || devices.find(p=>p.buttons.every(b=>!b.pressed))
   if(!pad)return
   selected=pad.index
  }
  let bits=0
  for(const [index,button] of pad.buttons.entries()){
   if(button.pressed)bits|=buttonBits[index]||1024
  }
  onInput(bits,pad.axes,Date.now())
 }
 window.addEventListener('blur',interrupt)
 window.addEventListener('pagehide',interrupt)
 document.addEventListener('visibilitychange',()=>{if(document.hidden)interrupt()})
 window.addEventListener('gamepaddisconnected',e=>{if(e.gamepad.index===selected)interrupt()})
 setInterval(read,50)
}
