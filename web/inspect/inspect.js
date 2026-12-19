const $ = id => document.getElementById(id)
const messages = {
 trace:['记录本次测试报文','Include sample packets in log'],
 title:['实机 · 只读','READ ONLY'],equipment:['设备','Equipment'],edit:['管理档案','Profiles'],
 profile:['设备档案','Device profile'],model:['赤道仪型号','Mount model'],adapter:['通信接口','Adapter'],
 test:['离线测试场景','Offline scenario'],normal:['两轴正常','Both axes respond'],missing:['DEC 无响应','DEC timeout'],corrupt:['RA 回包错误','Invalid RA reply'],
 run:['运行离线测试','Run offline test'],running:['正在读取…','Reading…'],results:['模拟回读','Sample readings'],
 link:['本机回环','Loopback'],idle:['未测试','Not tested'],ok:['两轴响应','Both responded'],partial:['部分响应','Partial response'],
 failed:['无有效回包','No valid replies'],timeout:['超时','Timeout'],invalid_reply:['无效回包','Invalid reply'],
 clear:['清除','Clear'],cancel:['取消','Cancel'],report:['诊断日志','Diagnostic log'],export:['导出 JSON','Download JSON'],share:['分享日志','Share log'],
 blocked:['实机连接未开放','Hardware unavailable'],warning:['仅测试本机样例，无法控制或停止实机。','Local samples only. Cannot move or stop a mount.'],
 connect:['连接实机','Connect mount'],close:['关闭','Close'],day:['日间','Day'],night:['夜间','Night'],
 name:['设备名称','Device name'],address:['IPv4 地址（可留空）','IPv4 address (optional)'],port:['端口','Port'],
 metadata:['地址仅保存，测试不会访问。相同型号、接口和名称的档案将被更新。','Address stored only. Saving the same model, adapter and name updates its profile.'],
 save:['保存','Save'],forget:['删除','Delete'],confirm:['确认删除','Confirm delete'],duplicate:['新建','New'],
 redact:['仅含离线结果，已省略设备名称、地址及会话信息。','Offline results only. Name, address and session details omitted.'],
 invalid_device:['请检查名称、IPv4 地址和端口。','Check name, IPv4 address and port.'],
 invalid_config:['档案最多 32 个。','Maximum 32 profiles.'],save_failed:['未能保存设置。','Unable to save.'],
 offline:['会话已断开，请重新打开。','Session closed. Reopen to continue.'],
 sample_failed:['测试未完成，请重试。','Test incomplete. Try again.'],age:[' 秒前',' s ago'],expired:['数据已过期','Expired'],
 error:['操作失败，请重试。','Action failed. Try again.']
}
const key=location.hash.slice(1)
if(key) history.replaceState(null,'',location.pathname)
let token,ws,config,combos,profiles,selected,report,blobURL
let generation=0,epoch=0,busy=false,ready=false,lang='zh',theme='night',deleting=false
const t=k=>messages[k]?.[lang==='zh'?0:1] || k
const combo=d=>combos.find(c=>c.model===d.model && c.adapter===d.adapter)
const put=(id,value)=>$(id).textContent=value

async function api(path,body) {
 const res=await fetch('/api/v1/'+path,{
  method:body?'POST':'GET',
  headers:{Authorization:'Bearer '+token,'Content-Type':'application/json',...(path==='session' && key?{'X-Demo-Key':key}:{})},
  body:body && JSON.stringify(body)
 })
 const data=await res.json()
 if(!res.ok) throw Error(data.error)
 return data
}
function problem(err) {
 const id=$('editor').open?'help':'notice'
 put(id,t(ready ? messages[err.message]?err.message:'error' : 'offline'))
}
function translate(){
 document.documentElement.lang=lang
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-t]'))el.textContent=t(el.dataset.t)
 put('lang',lang==='zh'?'EN':'中文')
 put('theme',t(theme==='night'?'day':'night'))
 if(key)put('export',t('share'))
 render()
}
function setProfiles(preferred) {
 profiles=[...combos.map(c=>({model:c.model,adapter:c.adapter,name:c.name,ip:'',port:c.port,builtin:true})),...config.devices]
 selected=profiles.find(d=>!d.builtin && d.model===preferred?.model && d.adapter===preferred.adapter && d.name===preferred.name) || profiles[0]
 $('device').replaceChildren(...profiles.map((d,i)=>new Option(d.builtin?d.name:d.name+' · '+d.model.toUpperCase(),i)))
 $('device').value=profiles.indexOf(selected)
}
function displayAxis(id,data,expired){
 const el=$(id)
 el.dataset.error=!!data?.error
 el.querySelector('strong').textContent=!data || expired?'—':data.error?t(data.error):data.degrees.toFixed(4)+'°'
 el.querySelector('small').textContent=data && !expired?data.elapsedMs.toFixed(2)+' ms':''
 el.querySelector('.spec b').textContent=!expired && data?.version || '—'
}
function render(){
 for(const id of ['device','manage','scenario','trace','theme','lang','scan'])$(id).disabled=!ready || busy
 $('clear').disabled=!ready || (!report && !busy)
 $('report').disabled=!report
 put('clear',t(busy?'cancel':'clear'))
 put('scan',t(busy?'running':'run'))
 if(selected){
  put('interface',combo(selected).interface)
  put('network',combo(selected).network.toUpperCase())
 }
 const age=report?Math.max(0,Math.floor((Date.now()-report.dec.sampledAt)/1000)):0
 const expired=age>=30
 put('age',!report?'':expired?t('expired'):age+t('age'))
 const successes=report?[report.ra,report.dec].filter(a=>!a.error).length:0
 put('link',t(busy?'running':!report?'idle':expired?'expired':['failed','partial','ok'][successes]))
 displayAxis('ra',report?.ra,expired)
 displayAxis('dec',report?.dec,expired)
}
function reset(){
 epoch++
 report=null
 busy=false
 put('notice','')
 if(blobURL){URL.revokeObjectURL(blobURL);blobURL=null}
 put('log','')
 render()
}
async function scan(){
 const ticket=++epoch
 const scenario=$('scenario').value
 put('notice','')
 busy=true
 report=null
 render()
 try{
  const data=await api('sample',{model:selected.model,adapter:selected.adapter,scenario,generation,trace:$('trace').checked})
  if(ticket!==epoch)return
  report=data.report
  generation=data.generation
 }catch(err){
  if(ticket!==epoch)return
  problem(err)
  try{const state=await api('status');if(ticket===epoch)generation=state.generation}catch{ready=false}
 }finally{if(ticket===epoch){busy=false;render()}}
}
$('scan').onclick=scan
$('clear').onclick=async()=>{
 ++epoch
 $('clear').disabled=true
 try{generation=(await api('disconnect',{})).generation;reset()}
 catch(err){ready=false;reset();problem(err)}
}
$('device').onchange=()=>{selected=profiles[+$('device').value];reset()}
$('trace').onchange=$('scenario').onchange=reset
function adapters(d){
 const list=combos.filter(c=>c.model===$('model').value)
 $('adapter').replaceChildren(...list.map(c=>new Option(c.interface,c.adapter)))
 if(d)$('adapter').value=d.adapter
 $('port').value=d?.port || list[0].port
 $('ip').value=d?.ip || ''
}
function edit(d){
 deleting=false
 put('forget',t('forget'))
 put('help',t('metadata'))
 $('model').replaceChildren(...combos.filter((c,i,all)=>all.findIndex(x=>x.model===c.model)===i).map(c=>new Option(c.name,c.model)))
 $('model').value=d.model
 adapters(d)
 $('name').value=d.builtin?'':d.name
 $('forget').hidden=$('duplicate').hidden=!!d.builtin
}
$('manage').onclick=()=>{edit(selected);$('editor').showModal()}
$('model').onchange=()=>adapters()
$('adapter').onchange=()=>{
 $('ip').value=''
 $('port').value=combo({model:$('model').value,adapter:$('adapter').value}).port
}
$('profileForm').oninput=()=>{deleting=false;put('forget',t('forget'));$('forget').hidden=true}
$('duplicate').onclick=()=>{edit({...selected,builtin:true,ip:'',port:combo(selected).port});$('name').focus()}
async function update(path,d){
 $('save').disabled=$('forget').disabled=true
 try{
  config=await api(path,d)
  setProfiles(d)
  reset()
  $('editor').close()
 }catch(err){problem(err)}
 finally{$('save').disabled=$('forget').disabled=false}
}
$('profileForm').onsubmit=e=>{
 e.preventDefault()
 update('device',{name:$('name').value.trim(),model:$('model').value,adapter:$('adapter').value,ip:$('ip').value.trim(),port:$('port').valueAsNumber})
}
$('forget').onclick=()=>{
 if(!deleting){deleting=true;put('forget',t('confirm'));return}
 update('forget',selected)
}
$('report').onclick=()=>{
 const log=JSON.stringify(report,null,2)
 put('log',log)
 const link=$('export')
 if(key)link.href='/share'
 else{
  if(blobURL)URL.revokeObjectURL(blobURL)
  blobURL=URL.createObjectURL(new Blob([log],{type:'application/json'}))
  link.href=blobURL
  link.download='astrocontroller-'+report.model+'.json'
 }
 $('logView').showModal()
}
for(const b of document.querySelectorAll('[data-close]'))b.onclick=()=>b.closest('dialog').close()
function prefs(){
 translate()
 api('config',{language:lang,theme}).catch(problem)
}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';prefs()}
$('theme').onclick=()=>{theme=theme==='night'?'day':'night';prefs()}
async function init(){
 translate()
 token=(await api('session')).token
 ws=new WebSocket('ws://'+location.host+'/api/v1/ws')
 ws.onopen=()=>ws.send(JSON.stringify({token}))
 ws.onclose=()=>{ready=false;reset();problem(Error('offline'))}
 ws.onmessage=async e=>{
  const data=JSON.parse(e.data)
  if(!data.state?.readOnly || ready)return
  generation=data.state.generation
  try{
   const [cap,cfg]=await Promise.all([api('capabilities'),api('config')])
   if(ws.readyState!==1)return
   combos=cap.combinations
   config=cfg
   lang=cfg.language
   theme=cfg.theme
   setProfiles()
   ready=true
   translate()
   document.documentElement.dataset.ready='true'
  }catch(err){problem(err)}
 }
}
setInterval(()=>{if(report)render()},1000)
init().catch(problem)
