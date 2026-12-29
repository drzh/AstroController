import {screenOption} from './screen.js'
import {profiles} from './profiles.js'
import {inputs} from './input.js'

const $ = id => document.getElementById(id)
const strings = {
  diagnose:['输入诊断','Diagnostics'], day:['日间','Day'], night:['夜间','Night'],
  mode:['跟踪模式','Tracking mode'],
  calibrate:['校准','Calibrate'],calTitle:['RA 跟踪速率校准','RA rate calibration'],
  active:['当前','Active'],nominal:['标称速率','Nominal'],corrected:['校准后速率','Corrected'],
  drift:['30 分钟位移差','Change in 30 min'],correction:['修正量 (ppm)','Correction (ppm)'],
  resetPPM:['归零','Reset'],apply:['保存校准','Save calibration'],
  calHint:['所有模式共用。正值加快，负值减慢。1000 ppm = 0.1%。仅影响模拟 RA 跟踪。','Applies to all modes of simulated RA tracking. Positive speeds up, negative slows down. 1000 ppm = 0.1%.'],
  measure:['根据测量值计算','Calculate from a measurement'],
  measureHint:['使用当前模式在 0 ppm、无手动移动时的数据。输入 RA 累计转角的绝对值。','Use an uncorrected run in the selected mode at 0 ppm with no manual moves. Enter absolute RA travel.'],
  duration:['时长 (分钟)','Time (min)'],travel:['RA 转角 (°)','RA travel (°)'],calculate:['计算','Calculate'],
  invalid_measure:['请输入大于零的时间和转角。','Enter a positive time and angle.'],
  invalid_calibration:['请输入 −50000 至 50000 的整数。','Enter an integer from −50000 to 50000.'],
  calibrated_range:['校准后的倍率超出 0.1 至 2，请调整倍率或校准值。','Corrected factor outside 0.1–2. Adjust the factor or correction.'],
  calBusy:['请先停止运动并松开按键。','Stop motion and release controls to save.'],
  calChanged:['校准值已更新，请重新打开校准。','Calibration changed. Reopen this panel.'],
  save_failed:['本次已应用，但未能写入配置。','Applied for this session. Could not save to disk.'],
  manualDuringTracking:['跟踪时允许手动移动','Allow manual moves while tracking'],
  manual_disabled:['跟踪时手动移动已关闭','Manual moves during tracking are off'],
  nativeHint:['按住 L2 + 方向键 / 左摇杆 · 最长 2 秒','Hold L2 + D-pad / left stick · 2 s max'],
  mount:['模拟赤道仪','Virtual mount'], motion:['运动状态','Motion'],
  connect:['连接模拟器','Connect demo'], disconnect:['断开连接','Disconnect'], authorize:['取得控制权','Take control'],
  DISCONNECTED:['未连接','Disconnected'], READ_ONLY:['只读','Read only'], READY:['已授权','In control'],
  FAULT:['故障','Fault'], OFF:['已停止','Stopped'], MANUAL:['手动','Manual'], TRACKING:['跟踪中','Tracking'],
  UNKNOWN:['运动未知','Unknown'], tracking:['赤经跟踪','RA tracking'], manual:['手动控制','Manual control'],
  sidereal:['恒星','Sidereal'], lunar:['月球','Lunar'], solar:['太阳','Solar'], custom:['自定义','Custom'],
  off:['跟踪关闭','Tracking off'], unknown:['未知','Unknown'], factor:['倍率','Factor'], target:['目标速度','Target rate'],
  north:['北半球','North'], south:['南半球','South'], start:['开始跟踪','Start tracking'], end:['停止跟踪','Stop tracking'],
  position:['模拟轴位置','Simulated axes'], touch:['启用触控','Enable touch'], armed:['触控已启用','Touch enabled'],
  hint:['按住 Shift + 方向键，或 L2 + 方向键 / 左摇杆。单次最长 2 秒。','Hold Shift + arrows or L2 + D-pad / left stick. Max 2 s.'],
  stop:['全部停止','STOP ALL'], close:['关闭','Close'], diagHint:['仅诊断，方向输入不驱动模拟器。','Diagnostics only. Directional input is inhibited.'],
  pad:['手柄映射','Gamepad'], live:['状态与故障','Live & faults'], unmapped:['未映射，保存映射后启用','Unmapped · save a profile to enable'],
  mapped:['映射已启用','Mapped'], center:['请松开所有按钮并将摇杆回中','Release buttons and center sticks'],
  trimAxis:['倍率微调','Trim ×'],
  cycle:['切换模式','Cycle mode'],slower:['减速','Slower'],faster:['加速','Faster'],enable:['按住使能','Hold to enable'],
  theme:['主题','Theme'],stickX:['摇杆 X','Stick X'],stickY:['摇杆 Y','Stick Y'],hat8:['八向 HAT','8-way HAT'],
  deadZone:['死区','Dead zone'],hysteresis:['迟滞','Hysteresis'],invertRA:['反转 RA','Invert RA'],invertDEC:['反转 DEC','Invert DEC'],
  editHelp:['映射按设备保存。按钮与轴从 0 开始，— 表示禁用。八向 HAT 使用从上方开始的顺时针编码。Esc 始终全部停止。','Profiles are saved per device. Buttons and axes start at 0. Use — to disable. 8-way HAT starts at up and runs clockwise. Esc always stops.'],
  defaults:['恢复默认值','Load defaults'],save:['保存映射','Save profile'],saved:['映射已保存。请松开按键。','Saved. Release all controls.'],
  invalid_profile:['请检查重复项，保留停止和使能按钮，迟滞必须小于死区。','Use unique bindings, keep stop and enable, and set hysteresis below dead zone.'],
  faults:['模拟故障','Simulated faults'], 'lost-ack':['丢失停止回执','Lose stop ACK'], 'drop-heartbeats':['丢弃手动续租','Drop heartbeats'],
  'lost-ra-ack':['丢失 RA 停止回执','Lose RA stop ACK'], 'lost-dec-ack':['丢失 DEC 停止回执','Lose DEC stop ACK'],
  rate_failed:['速度未确认，已停止。请重新授权。','Rate unconfirmed. Stopped. Authorize again.'],
  'link-loss':['断线并停止','Disconnect and stop'], 'link-loss-running':['断线后继续运动','Disconnect and keep moving'], clearFault:['取消故障预设','Clear pending fault'],
  faultHelp:['断线立即生效，其他故障仅作用于下一次模拟操作。运动未知时需再次全部停止。','Disconnects happen immediately. Other faults apply once. If motion is unknown, press STOP ALL again.'],
  lease:['租约','Lease'],limit:['剩余时间','Time left'], failStop:['下次停止失败','Next stop will fail'],
  mapping:['标准映射 · L1/R1 调速 · A 开始 · B 停止 · X 切换 · Y 恒星 · Start 诊断 · Select 主题',
           'Standard mapping · L1/R1 speed · A start · B stop · X cycle · Y sidereal · Start diagnostics · Select theme'],
  fault:['模拟下次停止失败','Fail next stop'],
  idle:['仅模拟。连接后需取得控制权。','Demo only. Connect and take control to begin.'],
  ready:['仅模拟。不会向真实设备发送指令。','Demo only. No commands reach physical hardware.'],
  other:['其他窗口正在控制。仍可全部停止。','Another tab has control. STOP ALL is available.'],
  timeout:['已限时停止。请松开按键后重试。','Time limit reached. Release controls before retrying.'],
  stop_failed:['停止未确认，运动未知。请再次全部停止。','Stop unconfirmed. Motion unknown. Press STOP ALL again.'],
  offline:['会话已断开，运动未知。刷新页面以重连。','Session lost. Motion unknown. Reload to reconnect.'],
  stale:['指令过期，请松开后重试。','Expired command. Release and retry.'],
  error:['操作未完成，请检查连接和控制权。','Action rejected. Check connection and control.'],
  invalid_multiplier:['倍率范围为 0.1 至 2。','Enter a factor between 0.1 and 2.'],
  noPad:['未检测到手柄，请按手柄按钮。','No gamepad detected. Press a controller button.'],
  focus:['焦点','Focus'],keys:['按键','Keys'],axes:['轴','Axes'],buttons:['按钮','Buttons']
}
const demoKey = location.hash.slice(1)
if (demoKey) history.replaceState(null,'',location.pathname)
const android = !!demoKey
document.documentElement.classList.toggle('android',android || /Android/i.test(navigator.userAgent))
let lang = 'zh', theme = 'night', token, socket, state, seq = 0, selected = 'sidereal'
let speed = 1, touch = false, message = ''
const t = key => strings[key]?.[lang === 'en' ? 1 : 0] ?? key
const display=screenOption(api,android)
const modes = ['sidereal','solar','lunar','custom']
const rates = [15.041067,15,14.492]
const dialog = $('diagnostics')
const calibration = $('calibration')
const modalOpen = () => dialog.open || calibration.open

function preferences() {
  document.documentElement.lang = lang
  document.documentElement.classList.toggle('day',theme === 'day')
  for (const el of document.querySelectorAll('[data-i]')) el.textContent = t(el.dataset.i)
  $('lang').textContent = lang === 'zh' ? 'EN' : '中文'
  display.paint()
  $('theme').textContent = t(theme === 'night' ? 'day' : 'night')
  render()
}

function nominalRate() {
  const sign = $('hemi').value === 'north' ? 1 : -1
  return sign * (selected === 'custom' ? $('multiplier').valueAsNumber * rates[0] : rates[modes.indexOf(selected)])
}
function rateError(ppm) {
  if (!Number.isInteger(ppm) || Math.abs(ppm)>50000) return 'invalid_calibration'
  if (selected !== 'custom') return ''
  if (!$('multiplier').value || !$('multiplier').validity.valid) return 'invalid_multiplier'
  const factor = $('multiplier').valueAsNumber * (1 + ppm/1e6)
  return factor < .1 || factor > 2 ? 'calibrated_range' : ''
}
const formatRate = value => Number.isFinite(value) ? value.toFixed(6)+' ″/s' : '—'
const formatPPM = value => (value > 0 ? '+' : '') + value + ' ppm'
function rate() {
  const custom = selected === 'custom'
  const ppm = state?.calibrationPPM ?? 0
  $('multiplier').disabled = !custom
  if (!custom) $('multiplier').value = +(rates[modes.indexOf(selected)] / rates[0]).toFixed(5)
  $('rate').textContent = rateError(ppm) ? '—' : formatRate(nominalRate() * (1 + ppm/1e6))
  $('rate').title = t('target')
  $('calibrate').disabled = !state
  $('activePPM').textContent = ppm ? formatPPM(ppm) : ''
  if (calibration.open) preview()
}

function render() {
  $('modeSelect').value = selected
  for (const el of document.querySelectorAll('[data-mode]')) el.setAttribute('aria-pressed',el.dataset.mode === selected)
  rate()
  $('step').textContent = speed
  $('speed').textContent = speed * 60 + ' ″/s'
  const owner = !!state?.owner
  const manual = state?.motion === 'MANUAL'
  const tracking = state?.motion === 'TRACKING' || (manual && state.rate !== 0)
  const locked = tracking && !state.manualDuringTracking
  $('manualDuringTracking').checked = state?.manualDuringTracking ?? true
  $('manualDuringTracking').disabled = !state || manual || state.motion==='UNKNOWN' || (state.connection==='READY' && !owner)
  if (!owner || locked) touch = false
  $('touch').textContent = t(touch ? 'armed' : 'touch')
  $('touch').setAttribute('aria-pressed',touch)
  $('touch').disabled = !owner || locked
  $('slower').disabled = speed === 1 || manual
  $('faster').disabled = speed === 4 || manual
  $('track').disabled = !owner || manual || state.neutralRequired
  $('track').textContent = t(tracking ? 'end' : 'start')
  $('fault').disabled = !owner
  for (const b of document.querySelectorAll('[data-fault]')) b.disabled = !owner
  $('hint').textContent = manual ? t('lease')+' '+state.leaseMs+' ms  ·  '+t('limit')+' '+(state.limitMs/1000).toFixed(1)+' s' : mappings.hint()
  $('stop').disabled = !state
  $('emergency').disabled = !state
  const conn = state?.connection
  $('connect').disabled = !state || conn === 'FAULT' || (conn === 'READY' && !owner)
  $('connect').textContent = t(!conn || conn === 'DISCONNECTED' ? 'connect' : 'disconnect')
  $('authorize').disabled = conn !== 'READ_ONLY'
  $('connection').textContent = t(conn === 'READY' && !owner ? 'READ_ONLY' : conn || 'DISCONNECTED')
  $('firmware').textContent = state?.versions[0] ? state.versions.join(' / ') : '— / —'
  $('motion').textContent = t(state?.motion || 'UNKNOWN') + (manual ? ' · ' + state.direction.toUpperCase() : '')
  $('current').textContent = t(state?.mode || 'unknown') + (tracking ? ' · ' + state.rate.toFixed(5) + ' ″/s' : '')
  for (const axis of ['ra','dec']) $(axis).textContent = !conn || conn === 'DISCONNECTED' ? '—' : (state.position[axis].toFixed(4)==='360.0000'?'0.0000':state.position[axis].toFixed(4))+'°'
  for (const b of document.querySelectorAll('[data-dir]')) {
    b.disabled = !touch
    b.classList.toggle('active',state?.direction === b.dataset.dir)
  }
  const hint = conn === 'FAULT' ? 'stop_failed' : state?.neutralRequired ? 'timeout' :
    (state?.fault ? (state.fault==='fail-stop' ? 'failStop' : state.fault) : '') || message || (owner ? 'ready' : conn === 'READY' ? 'other' : 'idle')
  // Show the two virtual motor rates separately from the selected tracking
  // rate and manual speed. Keep all safety warnings above this readout.
  const rates = state?.axisRates
  const signed = value => (value>0 ? '+' : '') + (Number.isInteger(value) ? value : value.toFixed(3))
  const missing = conn==='FAULT' && state.confirmed.ra!==state.confirmed.dec ?
    (state.confirmed.ra?'DEC ':'RA ') : ''
  $('notice').textContent = hint === 'ready' && rates ?
    'RA '+signed(rates.ra)+'  ·  DEC '+signed(rates.dec)+' ″/s' : missing+t(hint)
}

async function api(path,body) {
  const response = await fetch('/api/v1/'+path, {
    method:body ? 'POST':'GET', headers:{...(path === 'session' && demoKey ? {'X-Demo-Key':demoKey} : {}),Authorization:'Bearer '+token,'Content-Type':'application/json'},
    body:body && JSON.stringify(body)
  })
  const data = await response.json()
  if (!response.ok) throw Error(data.error)
  return data
}
function problem(error) {
  message = strings[error.message] ? error.message : 'error'
  render()
}
function intent(extra) {
  return {generation:state.generation,seq:++seq,sentAt:Date.now(),...extra}
}
function send(action,extra) {
  if (state && socket.readyState === 1) socket.send(JSON.stringify(intent({action,...extra})))
}
async function command(path,extra) {
  if (!state) return
  message = ''
  try {
    const result = await api(path,intent(extra))
    if ((path==='manual-policy' || path==='calibration') && state && result.generation>state.generation) {
      state=result
      controls.reset()
    }
    render()
  } catch (error) { problem(error); return false }
  return true
}
function select(mode) {
  if (mode === 'custom' && selected !== mode) $('multiplier').value = 1
  selected = mode
  render()
}
function start() {
  if (!state?.owner || state.motion !== 'OFF' || state.neutralRequired) return
  if (selected === 'custom' && (!$('multiplier').value || !$('multiplier').reportValidity())) return problem(Error('invalid_multiplier'))
  const error = rateError(state.calibrationPPM)
  if (error) return problem(Error(error))
  command('tracking',{mode:selected,multiplier:$('multiplier').valueAsNumber,south:$('hemi').value === 'south'})
}
function save() {
  preferences()
  api('config',{schemaVersion:1,language:lang,theme}).catch(problem)
}

const mappings = profiles(api,t,()=>controls.reset(),android)
const controls = inputs({
  profiles:mappings,android,
  canMove:() => state?.owner && !state.neutralRequired && (['OFF','MANUAL'].includes(state.motion) || (state.motion==='TRACKING' && state.manualDuringTracking)) && !modalOpen(),
  move:direction => send('manual',{direction,speed}),
  release:() => {if (state?.owner) send('release')},
  stop:() => {message='';touch=false;send('stop');render()},
  interrupt:() => {if (state?.owner) {touch=false;send('interrupt');render()}},
  padAction:i => {
    if (i === 9) return modalOpen() ? document.querySelector('dialog[open]').close() : $('diagnose').click()
    if (modalOpen()) return
    if (i === 0) start()
    if (i === 2) select(modes[(modes.indexOf(selected)+1)%4])
    if (i === 3) select('sidereal')
    if (i === 4) $('slower').click()
    if (i === 5) $('faster').click()
    if (i === 8) $('theme').click()
    if ((i === 16 || i === 17) && selected === 'custom' && state?.motion==='OFF') {
      const input = $('multiplier')
      if (i===16) input.stepUp()
      else input.stepDown()
      rate()
    }
  },
  report:(pad,buttons,keys,status,dirs) => {
    const shortcut = 'ESC / '+mappings.stopButton()
    const kbd = document.querySelector('#stop kbd')
    if (kbd.textContent !== shortcut) kbd.textContent = shortcut
    if (state?.motion==='OFF' && $('hint').textContent!==mappings.hint()) $('hint').textContent=mappings.hint()
    if (dialog.open) $('report').textContent = [
      pad ? pad.id+' · '+(pad.mapping || 'raw')+' · '+t(status)+' '+dirs.join(' ') : t('noPad'),
      t('buttons')+'   '+buttons.join(', ')+'    '+t('keys')+'   '+keys.join(' ')+'    '+t('focus')+'   '+document.hasFocus(),
      t('axes')+'   '+(pad ? [...pad.axes].map(x=>x.toFixed(2)).join(', ') : '—')
    ].join('\n')
  }
})

let openedPPM, calError = '', saving = false
function preview() {
  const base = nominalRate()
  const ppm = $('ppm').valueAsNumber
  const invalid = rateError(ppm)
  const locked = !state ? 'offline' : state.motion==='UNKNOWN' ? 'stop_failed' :
    state.motion!=='OFF' || state.neutralRequired ? 'calBusy' :
    state.connection==='READY' && !state.owner ? 'other' :
    state.calibrationPPM!==openedPPM ? 'calChanged' : ''
  $('calStop').disabled = !state
  $('calMode').textContent = t(selected)+' · '+t($('hemi').value)
  $('calActive').textContent = t('active')+' '+formatPPM(state?.calibrationPPM ?? openedPPM)
  $('beforeRate').textContent = invalid === 'invalid_multiplier' ? '—' : formatRate(base)
  $('afterRate').textContent = invalid ? '—' : formatRate(base * (1+ppm/1e6))
  const delta = base * ppm/1e6 * 1800
  $('drift').textContent = invalid ? '—' : (delta>0 ? '+' : '')+delta.toFixed(3)+'″'
  $('calNote').textContent = t(calError==='save_failed' ? calError : locked || calError || invalid)
  $('saveCalibration').disabled = !!(locked || calError || invalid || saving)
}
$('calibrate').onclick = () => {
  controls.release()
  openedPPM = state.calibrationPPM
  $('ppm').value = openedPPM
  $('degrees').value = ''
  $('minutes').value = 30
  calibration.querySelector('details').open = false
  calError = ''
  preview()
  calibration.showModal()
  calibration.querySelector('.dialogBody').scrollTop = 0
}
$('ppm').oninput = () => {calError='';preview()}
$('zeroPPM').onclick = () => {$('ppm').value=0;calError='';preview()}
$('calculate').onclick = () => {
  const minutes = $('minutes').valueAsNumber
  const degrees = $('degrees').valueAsNumber
  if (rateError(0)) {
    calError = 'invalid_multiplier'
  } else if (!(minutes>0 && degrees>0)) {
    calError = 'invalid_measure'
  } else {
    const ppm = Math.round((Math.abs(nominalRate()) * minutes / 60 / degrees - 1) * 1e6)
    calError = rateError(ppm)
    if (Number.isFinite(ppm)) $('ppm').value = ppm
  }
  preview()
}
$('saveCalibration').onclick = async () => {
  saving = true
  preview()
  const ok = await command('calibration',{calibrationPPM:$('ppm').valueAsNumber})
  saving = false
  if (ok) calibration.close()
  else {calError = message || 'error';preview()}
}
$('cancelCalibration').onclick = () => calibration.close()

$('manualDuringTracking').onchange = event => {
  const enabled = event.target.checked
  event.target.disabled = true
  command('manual-policy',{enabled})
}
$('modeSelect').onchange = event => select(event.target.value)
$('theme').onclick = () => {theme = theme === 'night' ? 'day' : 'night';save()}
$('lang').onclick = () => {lang = lang === 'zh' ? 'en' : 'zh';save()}
$('connect').onclick = () => command(state.connection === 'DISCONNECTED' ? 'connect' : 'disconnect')
$('authorize').onclick = () => command('authorize')
$('fault').onclick = () => {command('fail-stop');dialog.close()}
for (const b of document.querySelectorAll('[data-fault]')) b.onclick = ()=>{command('simulate',{fault:b.dataset.fault});dialog.close()}
$('diagnose').onclick = () => {controls.release();mappings.show('live');dialog.showModal()}
calibration.onclose = dialog.onclose = ()=>controls.reset()
$('close').onclick = () => dialog.close()
$('calStop').onclick = $('stop').onclick = $('emergency').onclick = controls.stop
$('touch').onclick = () => {controls.release();touch = !touch;render()}
$('slower').onclick = () => {speed = Math.max(1,speed-1);render()}
$('faster').onclick = () => {speed = Math.min(4,speed+1);render()}
$('track').onclick = () => state.motion === 'TRACKING' ? command('tracking',{mode:'off'}) : start()
$('multiplier').oninput = $('hemi').onchange = rate
for (const b of document.querySelectorAll('[data-mode]')) b.onclick = () => select(b.dataset.mode)

async function init() {
  preferences()
  $('lang').disabled = $('theme').disabled = true
  token = (await api('session')).token
  socket = new WebSocket('ws://'+location.host+'/api/v1/ws')
  socket.onopen = () => socket.send(JSON.stringify({token}))
  socket.onclose = () => {display.disconnect();state=null;controls.reset();message='offline';render()}
  let initialized = false
  socket.onmessage = event => {
    const {state:next,error} = JSON.parse(event.data)
    if (state && next.generation < state.generation) return
    if (!initialized) {
      initialized=true
      Promise.all([api('config'),mappings.load()]).then(([p])=>{
        lang=p.language
        theme=p.theme
        if(socket.readyState===1)display.load(p.keepScreenOn)
      }).catch(problem).finally(()=>{
        preferences()
        $('lang').disabled = $('theme').disabled = false
        document.documentElement.dataset.ready = 'true'
      })
    }
    if (state?.generation !== next.generation) {controls.reset();message=''}
    if (state?.neutralRequired && !next.neutralRequired) message = ''
    state = next
    // A heartbeat sent just before timeout can arrive after the generation changes.
    if (error && !(error === 'stale' && next.reason === 'timeout')) problem(Error(error))
    render()
    if (next.owner && next.neutralRequired && controls.neutral()) send('release')
  }
}
init().catch(()=>{message='offline';render()})
