// Normalize all sources to one held direction. A new generation never
// inherits a held input. Re-arm only after the direction returns to neutral.
export function inputs(actions) {
  const mappings = actions.profiles
  const keys = new Set()
  // On Android, the Activity owns gamepad input. Do not merge the WebView's
  // duplicate Gamepad API stream with the native event snapshots.
  const nativePad = actions.android ? {
    id:'Android · Native',index:0,mapping:'standard',
    buttons:Array.from({length:32},()=>({pressed:false})),axes:[0,0,0,0]
  } : null
  let nativeExpiry, requireCenter=false
  let held = '', blocked = false, timer, pointer, touch = ''
  let padDirs = [], padEnable = false, buttons = [], device, stopHeld = false
  function neutral() {
    return !touch && !padDirs.length && !mappings.keyboard(keys).dirs.length
  }
  function reset() {
    clearInterval(timer)
    held = ''
    blocked = !neutral()
  }
  function release() {
    const active = !!held || blocked
    reset()
    if (active) actions.release()
  }
  function stop() {reset();actions.stop()}
  function update() {
    if (neutral()) {release();return}
    const dirs = []
    if (touch) dirs.push(touch)
    const keyboard = mappings.keyboard(keys)
    if (keyboard.enabled) dirs.push(...keyboard.dirs)
    if (padEnable) dirs.push(...padDirs)
    const dir = new Set(dirs).size === 1 ? dirs[0] : ''
    if (stopHeld || (dir && !actions.canMove())) {reset();return}
    if (held && held !== dir) {release();return}
    if (!dir || blocked || held || !actions.canMove() || !document.hasFocus()) return
    held = dir
    actions.move(dir)
    timer = setInterval(() => {
      if (!actions.canMove() || !document.hasFocus()) release()
      else actions.move(held)
    },100)
  }
  function interrupt() {
    keys.clear()
    pointer = undefined
    touch = ''
    reset()
    actions.interrupt()
  }
  window.addEventListener('keydown',e=>{
    if (e.repeat) {
      if (e.code === 'Enter' || e.code === 'Space') e.preventDefault()
      return
    }
    if (e.code === 'Escape') {stop();return}
    keys.add(e.code)
    const keyboard = mappings.keyboard(keys)
    if (keyboard.dirs.length && keyboard.enabled && !document.querySelector('dialog[open]')) e.preventDefault()
    update()
  })
  window.addEventListener('keyup',e=>{keys.delete(e.code);update()})
  for (const b of document.querySelectorAll('[data-dir]')) {
    b.onpointerdown = e=>{
      if (e.button !== 0 || b.disabled || pointer !== undefined) return
      b.setPointerCapture(e.pointerId)
      pointer = e.pointerId
      touch = b.dataset.dir
      update()
    }
    b.onpointerup = b.onlostpointercapture = e=>{
      if (pointer === e.pointerId) {pointer=undefined;touch='';update()}
    }
    b.onpointercancel = interrupt
  }
  window.addEventListener('blur',interrupt)
  window.addEventListener('pagehide',interrupt)
  if (!nativePad) window.addEventListener('gamepaddisconnected',interrupt)
  let pollTimer
  function poll() {
    if (document.hidden) return
    const pad = nativePad || Array.from(navigator.getGamepads?.() || []).find(p => p?.connected)
    const identity = pad && pad.index+'|'+mappings.identity(pad)
    if (device !== identity) {
      if (device) interrupt()
      device = identity
      buttons = []
      mappings.change(pad)
    }
    const pressed = []
    if (pad) pad.buttons.forEach((b,i)=>{if (b.pressed || b.value > .5) pressed.push(i)})
    const input = mappings.read(pad,pressed)
    padDirs = input.dirs
    padEnable = input.enabled
    stopHeld = input.actions.includes(1)
    if (!document.hasFocus()) blocked = !neutral()
    else if (stopHeld) {
      if (!buttons.includes(1)) stop()
      blocked = !neutral()
    } else {
      for (const i of input.actions) if (!buttons.includes(i)) actions.padAction(i)
      update()
    }
    buttons = input.actions
    actions.report(pad,pressed,[...keys],mappings.status(),padDirs)
    pollTimer = setTimeout(poll,held || pressed.length || padDirs.length ? 25 : pad ? 70 : 180)
  }
  if (nativePad) {
    function cancelNative() {
      clearTimeout(nativeExpiry)
      nativePad.buttons.forEach(b=>{b.pressed=false})
      nativePad.axes=[0,0,0,0]
      padDirs=[]
      padEnable=false
      buttons=[]
      requireCenter=true
      interrupt()
    }
    window.astroInput = (mask,axes,sentAt)=>{
      if (mask===null || document.hidden || Math.abs(Date.now()-sentAt)>300) {
        cancelNative()
        return
      }
      clearTimeout(nativeExpiry)
      const active = mask!==0 || axes.some(x=>Math.abs(x)>=.05)
      if (active) nativeExpiry=setTimeout(cancelNative,350)
      if (requireCenter && active) {
        // The stop button must still work while waiting for neutral.
        if (mappings.isStop(mask)) stop()
        return
      }
      requireCenter=false
      nativePad.buttons.forEach((b,i)=>{b.pressed=!!(mask & (1<<i))})
      nativePad.axes=axes
      clearTimeout(pollTimer)
      // Process even very short key presses immediately, between poll frames.
      poll()
    }
  }
  document.addEventListener('visibilitychange',()=>{
    clearTimeout(pollTimer)
    if (document.hidden) interrupt()
    else poll()
  })
  poll()
  return {neutral,reset,release,stop}
}
