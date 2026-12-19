// Persist each controller layout separately, including nonstandard button counts.
const $ = id => document.getElementById(id)
const directions = ['dec+','dec-','ra-','ra+']
const defaults = () => ({
  schemaVersion:1, buttons:[0,1,2,3,4,5,6,8,9,12,13,14,15],
  axes:[0,1,-1,-1,-1,-1], invertRA:false, invertDEC:false, deadZone:.2, hysteresis:.05
})
const keyboard = () => ({schemaVersion:1,keys:['ShiftLeft','ArrowUp','ArrowDown','ArrowLeft','ArrowRight']})
const buttons = ['start','stop','cycle','sidereal','slower','faster','enable','theme','diagnose',...directions]
const axes = ['stickX','stickY','HAT X','HAT Y','hat8','trimAxis']
const codes = ['ShiftLeft','ShiftRight','ControlLeft','ControlRight','ArrowUp','ArrowDown','ArrowLeft','ArrowRight',
  ...[...'ABCDEFGHIJKLMNOPQRSTUVWXYZ'].map(c=>'Key'+c), ...[...'0123456789'].flatMap(c=>['Digit'+c,'Numpad'+c])]

function decodeAxes(pad, config, previous) {
  const result = new Set()
  config.axes.forEach((index,i)=>{
    if (index < 0 || !Number.isFinite(pad.axes[index])) return
    const value = pad.axes[index]
    if (i === 5) return
    if (i === 4) {
      // Eight compass points from -1 to +1, clockwise from up. Out of range is centered.
      const scaled = (value+1)*3.5
      const n = Math.round(scaled)
      if (n>=0 && n<=7 && Math.abs(scaled-n)<.2) {
        for (const d of [[0],[0,3],[3],[1,3],[1],[1,2],[2],[0,2]][n]) result.add(d)
      }
      return
    }
    const sign = Math.sign(value)
    const threshold = config.deadZone - (previous[i] === sign ? config.hysteresis : 0)
    previous[i] = Math.abs(value)>threshold ? sign : 0
    if (previous[i]) result.add((i%2 ? 0 : 2) + (value>0 ? 1 : 0))
  })
  return result
}

export function profiles(api,t,reset,android) {
  let keys = keyboard(), padConfig, previous = [], current, id, active = false, ready = false
  let tab = 'live'
  const path = key=>'profile?id='+key
  const identity = pad => JSON.stringify([pad.id,pad.mapping,pad.buttons.length,pad.axes.length])
  const isPad = () => tab === 'pad'
  function field(name,key,values,value) {
    const label = document.createElement('label')
    label.textContent = t(name)
    const select = document.createElement('select')
    select.id = key
    for (const option of values) select.add(new Option(option === -1 ? '—' : String(option),option))
    select.value = values.includes(value) ? value : -1
    label.append(select)
    $('bindings').append(label)
  }
  function edit(config) {
    $('bindings').replaceChildren()
    $('mappingNote').textContent = ''
    $('tuning').hidden = !isPad()
    $('saveProfile').disabled = !ready || (isPad() && !id)
    $('defaults').disabled = $('saveProfile').disabled
    $('editor').hidden = $('saveProfile').disabled
    $('missing').hidden = !$('editor').hidden
    if ($('editor').hidden) return
    if (!isPad()) {
      ['enable',...directions].forEach((name,i)=>field(name,'key'+i,codes,config.keys[i]))
      return
    }
    const indexes = (count,max)=>Array.from({length:Math.min(count,max)+1},(_,i)=>i-1)
    buttons.forEach((name,i)=>field(name,'button'+i,indexes(current.buttons.length,128),config.buttons[i]))
    axes.forEach((name,i)=>field(name,'axis'+i,indexes(current.axes.length,32),config.axes[i]))
    for (const k of ['invertRA','invertDEC']) $(k).checked = config[k]
    for (const k of ['deadZone','hysteresis']) $(k).value = config[k]
  }
  function show(name) {
    tab = name
    document.querySelector('.dialogBody').scrollTop = 0
    for (const b of document.querySelectorAll('[data-tab]')) b.setAttribute('aria-pressed',name===b.dataset.tab)
    $('live').hidden = name!=='live'
    $('mappingEditor').hidden = !['pad','keys'].includes(name)
    if (!$('mappingEditor').hidden) edit(isPad() ? padConfig || defaults() : keys)
  }
  for (const b of document.querySelectorAll('[data-tab]')) b.onclick = ()=>show(b.dataset.tab)
  $('defaults').onclick = ()=>edit(isPad() ? defaults() : keyboard())
  $('saveProfile').onclick = async()=>{
    const device = isPad() ? id : 'keyboard'
    const config = isPad() ? defaults() : keyboard()
    if (isPad()) {
      config.buttons = buttons.map((_,i)=>Number($('button'+i).value))
      config.axes = axes.map((_,i)=>Number($('axis'+i).value))
      for (const k of ['invertRA','invertDEC']) config[k] = $(k).checked
      for (const k of ['deadZone','hysteresis']) {
        if (!$(k).reportValidity()) return
        config[k] = $(k).valueAsNumber
      }
    } else config.keys = config.keys.map((_,i)=>$('key'+i).value)
    try {
      await api(path(device),config)
      if (device==='keyboard') keys=config
      else if (device===id) {padConfig=config;previous=[];active=false}
      else return
      reset()
      $('mappingNote').textContent = t('saved')
    } catch (e) {
      $('mappingNote').textContent = t(e.message==='invalid_profile' ? 'invalid_profile':'error')
    }
  }
  async function change(pad) {
    current=pad
    padConfig=null
    previous=[]
    active=false
    id=null
    if (isPad()) edit(null)
    if (!pad || !ready) return
    try {
      const bytes = await crypto.subtle.digest('SHA-256',new TextEncoder().encode(identity(pad)))
      const hash = [...new Uint8Array(bytes)].map(n=>n.toString(16).padStart(2,'0')).join('')
      const stored = await api(path(hash))
      if (current!==pad) return
      id=hash
      padConfig=stored || (pad.mapping==='standard' ? defaults() : null)
      if (android) read(pad,pad.buttons.flatMap((b,i)=>b.pressed ? [i] : []))
      if (isPad()) edit(padConfig || defaults())
    } catch { if (current===pad) $('mappingNote').textContent=t('error') }
  }
  async function load() {
    keys = await api(path('keyboard')) || keyboard()
    ready=true
    await change(current)
    if (tab==='keys') edit(keys)
  }
  function read(pad,pressed) {
    if (!pad || !padConfig) return {actions:[],dirs:[],enabled:false}
    const mapped = padConfig.buttons.map(n=>pressed.includes(n))
    const trim = pad.axes[padConfig.axes[5]] || 0
    const dirs = decodeAxes(pad,padConfig,previous)
    for (let i=0;i<4;i++) if (mapped[i+9]) dirs.add(i)
    // Never inherit held inputs after plugging in or editing a profile.
    if (!active && !mapped.includes(true) && !dirs.size && Math.abs(trim)<.25) active=true
    const actions = []
    for (const [i,action] of [0,1,2,3,4,5,6,8,9].entries()) {
      if (mapped[i] && (active || action===1)) actions.push(action)
    }
    // A trim step is an edge, never an automatic repeat or motion command.
    if (Math.abs(trim)<.25) previous[5]=0
    if (active && Math.abs(trim)>.65 && !previous[5]) previous[5]=Math.sign(trim)
    if (previous[5]) actions.push(previous[5]>0 ? 16 : 17)
    return {actions,enabled:active&&mapped[6],dirs:[...dirs].map(i=>
      directions[(i<2 ? padConfig.invertDEC : padConfig.invertRA) ? i^1 : i])}
  }
  return {change,load,read,show,identity,
    keyboard:held=>({
      enabled:held.has(keys.keys[0]) || (keys.keys[0]==='ShiftLeft' && held.has('ShiftRight') && !keys.keys.includes('ShiftRight')),
      dirs:directions.filter((_,i)=>held.has(keys.keys[i+1]))
    }),
    hint:()=>keys.keys.join(' ') === keyboard().keys.join(' ') && (!padConfig || padConfig.buttons[6] === 6 && padConfig.buttons[1] === 1) ? t(android ? 'nativeHint':'hint') :
      keys.keys[0]+' + '+keys.keys.slice(1).join(' / ') + (padConfig ? ' · '+t('enable')+' #'+padConfig.buttons[6] : ''),
    isStop:mask=>!!(mask & (1 << (padConfig?.buttons[1] ?? 1))),
    stopButton:()=>padConfig ? '#'+padConfig.buttons[1] : 'B',
    status:()=>!padConfig ? 'unmapped' : active ? 'mapped':'center'
  }
}
