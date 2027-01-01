import {words,hex,summarize,aggregateCalibration} from './calibration.mjs'
import {setupReportHistory,setupCalibrationPlan,reportStrings} from './report-history.js'
import {openLab,configureLab,labInput} from './lab-ui.js'
import {screenOption} from '/screen.js'
import {startDesktopInput} from './desktop-input.js'

const $=id=>document.getElementById(id)
const strings={
 ...reportStrings,
 recovering:['停止后只读恢复','Read-only recovery after stop'],
 recovering_read_only:['仅恢复位置读取','Recovering position reads'],
 encoder_stationary_verified_after_recovery:['恢复后观察静止','Stationary after recovery'],
 stationary_baseline_missing:['原始基线缺失，保持锁定','Original baseline missing. Locked.'],
 stationary_verification_failed:['静止验证失败','Stationary verification failed'],
 HEALTHY:['通信正常','Healthy link'],DEGRADED:['通信延迟或缺样','Degraded link'],
 SAMPLE_TIMEOUT:['采样超时','Sample timeout'],RECOVERING_READ_ONLY:['只读重连','Read-only reconnect'],
 STOPPING:['正在停止','Stopping'],STOP_CONFIRMED:['停止 ACK 已确认','Stop ACKs confirmed'],
 VERIFYING_STATIONARY:['复查编码器','Verifying encoders'],CONNECTION_LOST:['连接中断','Link lost'],
 FAULT_LOCKED:['故障锁定','Fault locked'],remainingAttempts:['剩余','left'],
 simRecovery:['模拟一次采样恢复','Simulate one sample recovery'],
 simTimeout:['模拟采样超时','Inject sample timeout'],
 boundedDuration:['连续模拟 · 最长 3600 秒','Simulation · up to 3600 s'],
 diag:['诊断','Link'],diagTitle:['通信诊断','Communication Diagnostics'],
 diagInfo:['仅查位置，每轮各选定轴一次。B 取消查询，不能让电机停转。异常立即物理断电。','One position read per selected axis per round. B cancels reads only. Cut power if motion is unexpected.'],
 diagConsent:['已确认双轴静止、跟踪关闭，且无其他控制端。','Both axes are stationary, tracking is off and other controllers are disconnected.'],
 rounds:['轮数','Rounds'],interval:['间隔','Interval'],diagStart:['开始 · A','Start · A'],diagStop:['取消诊断 · B','Cancel · B'],
 diagnosing:['只读查询中','Reading positions'],completed:['查询完成','Finished'],encoder_motion:['编码器变化，终止诊断。立即检查并物理断电。','Encoder changed. Check mount and cut power now.'],
 exportFailed:['导出失败','Export failed'],diagRetry:['重连','Reconnect'],diagBackoff:['等待重连','Waiting'],diagConnecting:['连接中','Connecting'],
 diagValidating:['校验双轴','Verifying both axes'],diagRetesting:['补测中','Retesting'],
 diagRecovered:['已恢复','Recovered'],diagExhausted:['重连次数已用尽','Reconnect attempts exhausted'],
 diagTimeout:['只读超时','Read timeout'],diagQuality:['当前 / 最大 RTT','Current / max RTT'],
 diagHigh:['高延迟','High latency'],diagRecent:['最近异常','Last issue'],
 diagFieldNote:['还需单独验收运动停止。','Motion stop requires separate field verification.'],
 diagRates:['完整 / 按时 / 超旧阈值 / 迟到','Complete / on time / past old limit / late'],diagFailed:['查询失败，请检查链路','Query failed. Check link'],
 start_timeout:['启动超时，已清零并复测。请核实停转。','Start timed out. Zeros and recheck complete. Verify stop.'],
 insufficient:['样本不足，结果不可靠','Insufficient samples · unreliable'],degraded:['测量质量受限','Degraded quality'],nominal:['测量质量正常','Nominal quality'],
 preferred:['首选','Preferred'],alternate:['备选','Backup'],robust:['稳健速率','Robust rate'],
 original:['原始 Original','Original'],experimental:['实验性 · Experimental','Experimental'],
 compare:['本次会话 · 对照结果','Compare session trials'],
 suggest:['建议复测（不自动应用）','Retest candidate (manual only)'],
 excluded:['仅供参考','Reference only'],sampleN:['稳态样本','Fit samples'],
 positionError:['累计误差','Travel error'],verified:['双轴回执及复测 ✓','Both ACKs + recheck ✓'],
 incomplete:['停止证据不全','Stop evidence incomplete'],
 recover:['断电后解锁','Unlock after power cycle'],
 cutPower:['停止未确认。立即物理断电。恢复供电后确认双轴静止、跟踪关闭。','Stop unconfirmed. Cut mount power now. After restoring power, verify both axes are stationary and tracking is off.'],
 powerCycled:['我已切断并恢复赤道仪电源，确认双轴静止且跟踪关闭。','I cycled mount power and verified both axes are stationary with tracking off.'],
 interlock_failed:['无法保存运动安全记录，启动已阻止。','Cannot save the motion safety record. Start blocked.'],
 sample_failed:['采样异常，已请求双轴清零。请核实停转。','Sampling failed. Both zeros requested. Verify stop.'],
 steady:['稳态','Steady'],delay:['估算启动延迟','Est. delay'],travelTime:['估算运动时间','Est. motion'],
 stageInfo:['跟踪期间每 5 秒采样。读取失败会提前停止。','Samples every 5 s. Read failure triggers stop.'],
 continuous:['持续','Continuous'],loseLink:['模拟断线','Drop link'],checkLab:['只读重连','Read status'],
 labHold:['复测后点动 · L2 + 方向 · 10 s','Jog after recheck · L2 + D-pad · 10 s'],
 lab:['模拟','Lab'],labTitle:['离线模拟 · 无实机连接','Offline simulation · no mount'],
 simulate:['开始模拟 · A','Simulate · A'],seconds:['秒','s'],
 northLab:['北半球','North'],southLab:['南半球','South'],starLab:['恒星时','Sidereal'],
 solarLab:['太阳时','Solar'],lunarLab:['近似月球','Mean lunar'],customLab:['自定义','Custom'],
 labSave:['保存设置','Save'],
 count24:['位置','Count'],theory:['理论 ″','Target ″'],measured:['实测 ″','Encoder ″'],diff:['误差 ″','Error ″'],
 avg:['均速 ″/s','Mean ″/s'],rateDiff:['速差 ″/s','Error ″/s'],
 recheck:['停后 5 秒计数差 · RA / DEC','5 s drift · RA / DEC'],exportLab:['导出模拟日志','Export simulation'],
 sidereal:['恒星短测','Sidereal'],north:['北半球 · 恒星跟踪','Sidereal · North'],
 liveTrack:['实机 · 跟踪','LIVE TEST'],trackLimit:['最长 30 秒','30 s max'],
 trackTitle:['北半球恒星跟踪 · 实机短测','Northern sidereal test · live mount'],
 trackSequence:['先核对固件、双轴跟踪零速和位置。预检通过后 15 秒内点开始或按 A。','Check versions, both tracking zeros and positions. Tap Start or press A within 15 s of readiness.'],
 trackRisk:['跟踪中可按 B 停止。断线后可能持续运动，异常立即物理断电。','B requests stop. Tracking may persist on link loss. Cut power immediately if unsafe.'],
 trackConsent:['我已逐项核实以上条件，授权一次最长 30 秒的 RA 恒星跟踪。','I confirm all items and authorize one RA sidereal test of up to 30 seconds.'],
 trackArm:['准备短测','Prepare test'],trackCheck:['确认并预检','Confirm & check'],
 targetRate:['目标速率','Target rate'],startTrack:['开始跟踪 · A','Start tracking · A'],
 stopTrack:['停止跟踪 · B','STOP · B'],trackingNow:['启动已回执','Start acknowledged'],
 trackReady:['等待开始','Ready to start'],trackStarting:['复核与启动','Verifying start'],
 trackIdle:['本轮只启动 RA 正向跟踪。预检通过后需手动开始。','RA positive only. Start manually after preflight.'],
 trackGo:['点开始或按 A 启动一次。点停止或按 B 可取消。','Tap Start or press A once. STOP or B cancels.'],
 trackWatch:['请观察两轴。按 B 或点停止，倒计时结束自动请求清零。','Watch both axes. STOP, B or the timer requests both zeros.'],
 trackStopped:['两轴跟踪零速已回执。请核实停转，等待复测。','Zero replies received. Verify stop and wait for the recheck.'],
 trackDone:['复测完成','Recheck complete'],trackReview:['请核对方向和停转，填写现场观察并导出日志。','Check direction and stop, record observations and export.'],
 trackFault:['测试锁定','Test locked'],recheck_failed:['复测缺失或计数变化。核实停转，异常立即断电。','Missing or changed readings. Check stop. Cut power if unsafe.'],
 trackUnconfirmed:['停止未确认，请立即物理断电。禁止继续运动。','Stop unconfirmed. Disconnect mount power immediately. Further motion is blocked.'],
 stopRequested:['正在发送停止指令','Sending stop commands'],
 stopAwait:['等待双轴 ACK','Waiting for both zero ACKs'],
 equivalent_zero_ack:['收到等价零速率 ACK','Equivalent zero ACK received'],
 zero_ack_ambiguous:['零速 ACK 归属不明','Zero ACK attribution ambiguous'],
 encoder_verification_pending:['正在验证编码器静止','Verifying encoder stationarity'],
 encoder_stationary_verified:['编码器静止已验证','Encoder stationary verified'],
 encoder_motion_detected:['检测到编码器变化','Encoder motion detected'],
 stop_unconfirmed:['停止未确认','Stop unconfirmed'],
 stopProgress:['停止验证','Stop verification'],
 trackVersion:['固件复核失败，跟踪未启动。','MC recheck failed. Tracking did not start.'],
 trackBaseline:['初始位置读取失败，跟踪未启动。','Baseline failed. Tracking did not start.'],
 trackMismatch:['固件不匹配，跟踪未启动。','MC mismatch. Tracking did not start.'],
 trackLink:['连接异常，立即检查设备。','Link error. Check the mount immediately.'],
 runDelta:['启动至清零 Δ','Run Δ'],afterDelta:['停后复测 Δ','Recheck Δ'],stopDrift:['停后 Δ','Post Δ'],
 estimate:['RA 估算速率','RA estimate'],trackBefore:['启动前','Before'],trackAfter:['停止后','After stop'],
 trackEncoder:['RA 编码器','RA encoder'],trackNote:['速率按 RA 计数差和指令时长估算。请独立记录实际运动与停转。','RA estimate uses count change and command duration. Record physical motion and stop separately.'],
 firmware:['固件查询','MC query'],timeout:['超时','Timeout'],connection_lost:['连接中断','Connection lost'],
 exchange_failed:['通信失败','Exchange failed'],noTrackingZero:['未发送跟踪零速。','No tracking zeros sent.'],
 noJog:['未点动。','No jog.'],zeroMismatch:['固件不匹配，未发送跟踪零速。','Firmware mismatch. No tracking zeros sent.'],
 zeroPositionFailed:['初始位置读取失败，未发送跟踪零速。','Baseline failed. No tracking zeros sent.'],
 tracking:['跟踪清零','Tracking zero'],returnJog:['返回点动','Back to jog'],
 liveZero:['实机 · 清零','LIVE ZERO'],prepareZero:['准备清零','Check zeros'],
 zeroTitle:['实机 · 双轴跟踪清零','Clear both tracking rates'],
 zeroSequence:['先读双轴固件和位置，再依次发送 RA、DEC 跟踪零速。回执齐全后读两次位置。','Check versions and positions, then clear RA and DEC tracking rates in order. Sample twice after both replies.'],
 zeroRisk:['请现场核实两轴静止。异常时立即物理断电。','Verify that both axes are stationary. Cut power immediately if unsafe.'],
 zeroConsent:['我已逐项核实以上条件，允许一次双轴跟踪清零和位置测量。','I confirm all items and allow one tracking zero per axis and position readings.'],
 sendZeros:['发送双轴跟踪零速','Send both tracking zeros'],abortZero:['取消检查 · B','CANCEL · B'],
 zeroIdle:['先核实两轴静止、跟踪关闭。每轴只发一次跟踪零速。','Verify both axes are stationary and tracking is off. One zero per axis.'],
 zeroCaution:['计数差为两次清零后读数的净变化。请现场确认是否静止。','Delta compares the two post-zero readings. Verify stillness at the mount.'],
 followTime:['间隔 5 秒复测','Recheck after 5 s'],beforeZero:['清零前','Before'],afterZero:['回执后','After'],later:['复测','Recheck'],
 postDelta:['复测计数差','Δ counts'],speedUnit:['平均角秒/秒','Mean arcsec/s'],
 zeroing:['发送跟踪零速','Sending zeros'],observing:['等待复测','Waiting to recheck'],sampling:['复测位置','Reading again'],
 observingInfo:['已收到两轴跟踪零速回执，正在测量位置变化。','Both tracking zeros acknowledged. Measuring position change.'],
 zeroInfo:['先 RA 后 DEC。取消会中断余下检查。','RA first, then DEC. Cancel interrupts remaining checks.'],
 zeroDone:['清零检查完成','Check complete'],zeroIncomplete:['测量不完整','Incomplete readings'],
 zeroFailed:['清零未确认','Zero unconfirmed'],zeroChecking:['核对固件和初始位置。','Checking firmware and baseline positions.'],
 zeroReview:['请核对两轴计数差，现场确认静止并保存日志。','Check both deltas, verify stillness and save the log.'],
 zeroChanged:['清零后计数有变化，请核实现场状态。异常立即断电。','Counts changed. Check the mount. Cut power if unsafe.'],
 zeroMissing:['读数不完整，请查日志。无法确认停转时立即断电。','Check the log. Cut power if the physical stop is uncertain.'],
 trackingAck:['跟踪零速回执','Tracking ACKs'],postEncoder:['清零后编码器','After zero'],stillness:['现场状态','At the mount'],
 stationarySeen:['观察到静止','Stationary'],reportEmpty:['暂无本轮记录。完成或取消检查后可在这里查看。','No results yet. Finish or cancel a check to see the log.'],
 rawOnly:['摘要显示失败，完整日志可在下方查看和分享。','Summary unavailable. View or share the full log below.'],
 real:['实机 · 点动','LIVE JOG'],day:['日间','Day'],night:['夜间','Night'],
 rate:['档位','Rate'],limit:['单轴 · 最长 10 秒','One axis · 10 s limit'],
 communication:['双轴通信','Both motors'],both_replied:['已回复','Replied'],replies:['启动及停止回执','Start & stop ACKs'],
 confirmed:['齐全','Confirmed'],not_sent:['未尝试','No attempt'],incomplete:['未确认','Unconfirmed'],
 encoder:['点动轴编码器','Axis encoder'],changed:['有变化','Changed'],unchanged:['无变化','Unchanged'],
 mechanical:['机械运动','Physical motion'],seen:['现场运动','Motion seen'],stopped:['松键后','After release'],
 unrecorded:['未记录','Not recorded'],observed:['看到运动','Observed'],not_seen:['未看到运动','Not seen'],
 unexpected:['运动异常','Unexpected'],observed_stop:['观察到停转','Stop observed'],continued:['仍在运动','Continued'],
 axis:['轴','Axis'],from:['点动前','Before'],to:['零速回执后','After zeros'],delta:['计数差','Δ counts'],
 frames:['完整报文与时间戳','Full trace and timestamps'],
 reportHint:['机械运动和停转由现场人员记录。位置差为两次读数间的净变化。','Record movement and stopping by sight. Counts show net change between samples.'],
 position_failed:['初始位置读取失败，未点动。','Baseline failed. No jog.'],
 measuring:['读取结束位置','Reading positions'],afterInfo:['两轴零速已回执，请现场核实停转。','Both zeros acknowledged. Check for a physical stop.'],
 afterFailed:['结束位置不完整。核实停转并查看日志。','Incomplete readings. Verify stop and check the log.'],
 hint:['按住方向键点动，或按住 L2 再按十字键','Hold an arrow or use L2 + D-pad'],
 unknown:['机械状态未知','Motion unknown'],warning:['断线可能持续运动。异常立即物理断电。','Motion may persist on link loss. Cut power if unsafe.'],
 stop:['停止点动 · B','STOP JOG · B'],arm:['准备点动','Prepare jog'],report:['验收与日志','Results & log'],share:['分享日志','Share log'],
 cancel:['取消','Cancel'],close:['关闭','Close'],confirm:['核对设备并允许一次点动','Check and arm once'],
 review:['实机点动 · 本轮现场确认','Real motion · on-site checklist'],
 sequence:['程序将核对双轴固件、零速回执和初始位置。通过后 15 秒内可按住一个方向点动一次。','The app checks both versions, zero replies and positions. Hold one direction within 15 s for one jog.'],
 clear:['镜筒和配重已卸下，两轴和线缆有足够空间。','Tube and weights removed. Both axes and cables have clearance.'],
 power:['我就在设备旁，能立即物理断电。','I am next to the power switch and can cut power immediately.'],
 exclusive:['已核对 CG-5 和 SkyPortal 热点，其他控制软件已退出。','Correct CG-5 and SkyPortal hotspot. Other control apps are closed.'],
 stationary:['已现场确认两轴静止、跟踪关闭。','I verified both axes are stationary and tracking is off.'],
 risk:['松键或断网后电机仍可能运动。异常时立即物理断电。','Motion may persist after release or disconnection. Cut power immediately if unsafe.'],
 acceptMotion:['我已逐项核实以上全部条件，并允许本档位的一次真实点动。','I confirm every item above and authorize one real jog at this rate.'],
 locked:['未解锁','Locked'],checking:['双轴预检中…','Checking both axes…'],ready:['等待按住方向','Ready to jog'],
 starting:['发送点动','Starting jog'],held:['点动指令已确认','Jog acknowledged'],stopping:['正在发零速','Sending zeros'],
 done:['两轴零速已回执','Zero replies received'],fault:['停止未确认','Stop unconfirmed'],offline:['本机会话断开','Session lost'],
 idle:['仅限已核实的 CG-5。点动停止只清除手动速度。','Verified CG-5 only. Jog stop clears manual rates only.'],
 checkingInfo:['请勿操作方向键。按停止可取消。','Keep controls neutral. STOP cancels.'],
 fresh:['按下后复核所选轴固件。只允许一次点动。','One jog. The selected MC is checked again on press.'],
 neutral:['请先松开全部按键，再按住一个方向。','Release all controls before choosing a direction.'],
 hold:['松开立即请求停止。请观察设备。','Release to request stop. Watch the mount.'],
 ending:['正在核对回执。留意设备实际动作。','Checking replies. Watch the mount.'],
 check:['请现场核实已停转。再次点动需重新确认。','Verify a physical stop before arming again.'],
 unconfirmed:['立即检查设备，必要时物理断电。故障锁定，无法再次点动。','Check the mount. Cut power if needed. Further jogs locked.'],
 connect_failed:['连接失败，请核对 Wi-Fi、网关和其他客户端。','Connection failed. Check Wi-Fi, gateway and other apps.'],
 version_failed:['固件读取失败，未点动。','MC query failed. No jog.'],mismatch:['固件不匹配，未点动。','Firmware mismatch. No jog.'],
 zero_failed:['预检零速未确认，未点动。','Initial zeros unconfirmed. No jog.'],
 expired:['准备超时，请重新确认。','Arm window expired. Confirm again.'],
 stale:['操作过期，已撤销。','Stale input. Disarmed.'],invalid:['操作无效，已撤销。','Invalid input. Disarmed.'],
 cancelled:['已撤销本轮。','Disarmed.'],disconnected:['检查设备，必要时立即物理断电。','Check the mount. Cut power immediately if needed.'],
 pre:['预检 ✓','Check ✓'],ack:['零速 ✓','Zero ✓'],lost:['未确认','Unconfirmed'],
 lease:['输入中断，已请求零速。请核实停转。','Input lost. Zeros requested. Check the mount.'],
 cap:['已达 10 秒上限。请现场核实停转。','10 s limit reached. Verify a physical stop.'],
 failed:['偏好保存失败','Preference save failed']
}
let key=location.hash.slice(1)
try{
 if(key)sessionStorage.setItem('astro-jog-local-key',key)
 else key=sessionStorage.getItem('astro-jog-local-key')??''
}catch{}
if(location.hash)history.replaceState(null,'',location.pathname)
let lang='zh',theme='night',token,socket,version,seq=0,online=false
let desktopJog=false
let reportWrite={}
let extraPanel=null
let state={phase:'locked',versions:[],preflight:[],result:{}}
const t=id=>{
 const text=strings[id][lang==='zh'?0:1]
 return id==='trackLimit' || id==='trackConsent'?text.replace('30',$('stage').value):text
}
const historyRows=new Map()
for(const name of words.keys())$('profile').add(new Option(name,name))
function rateLabel(name){
 return name==='Original'?t('original'):t('experimental')+' '+name.slice(-1)+(name.endsWith('B')?' · '+t('preferred'):name.endsWith('C')?' · '+t('alternate'):'')
}
function wordLabel(name){
 const word=words.get(name)
 return hex(word)+' · '+word
}
function values(row){
 const number=(x,n)=>Number.isFinite(x)?x.toFixed(n):'—'
 return number(row.rate,5)+'″/s · '+number(row.percent,4)+'% · '+number(row.error,2)+'″ · RMS '+number(row.rms,2)+'″'
}
function compareTrials(log){
 const row=summarize(log)
 historyRows.set(row.id,row)
 const rows=Array.from(historyRows.values()).reverse()
 const best=aggregateCalibration(rows).best
 $('candidate').textContent=t('suggest')+' · '+(best||'—')
 $('history').textContent=''
 for(const r of rows){
  const line=document.createElement('p')
  line.textContent=[r.source,r.profile,words.has(r.profile)?hex(words.get(r.profile)):'—',r.duration.toFixed(3)+' s',values(r),
   t('sampleN')+' '+(r.count??0),t(r.stopped?'verified':'incomplete'),r.clean?'':t('excluded')].filter(Boolean).join(' · ')
  $('history').appendChild(line)
 }
}
let selectedRate=6,zeroMode=false,siderealMode=false
const rateButtons=[]
for(let rate=1;rate<=9;rate++){
 const button=document.createElement('button')
 button.textContent=String(rate)
 button.disabled=true
 button.onclick=()=>{
  if(zeroMode || siderealMode || !usable() || waiting || engaged() || $('verify').open)return
  selectedRate=rate
  paint()
 }
 $('rates').append(button)
 rateButtons.push(button)
}
const arrows=[...document.querySelectorAll('[data-dir]')]
let active=null,physical=0,neutral=false,waiting=false,pulse
const display=screenOption(api,!!key)
const engaged=()=>['diagnosing','checking','ready','starting','held','tracking','stopping','measuring','zeroing','observing','sampling','recovering'].includes(state.phase)
const usable=()=>online && !document.hidden && socket.readyState===1
async function api(path,body){
 const r=await fetch('/api/v1/'+path,{
  method:body?'POST':'GET',
  headers:{'Content-Type':'application/json',Authorization:'Bearer '+token,...(path==='session'?{'X-Demo-Key':key}:{})},
  body:body && JSON.stringify(body)
 })
 if(!r.ok)throw Error('local')
 return r.json()
}
function info(){
 if(!online)return 'disconnected'
 switch(state.phase){
 case 'checking':return 'checkingInfo'
 case 'ready':return neutral?'fresh':'neutral'
 case 'starting':case 'held':return 'hold'
 case 'stopping':return 'ending'
 case 'measuring':return 'afterInfo'
 case 'fault':return 'unconfirmed'
 case 'done':return state.positionIssue?'afterFailed':state.reason==='limit'?'cap':state.reason==='lease'?'lease':'check'
 default:return strings[state.reason]?state.reason:state.reason?'cancelled':'idle'
 }
}
function fillTable(id,rows){
 const body=$(id)
 body.textContent=''
 for(const values of rows){
  const row=document.createElement('tr')
  for(const value of values){
   const cell=document.createElement('td')
   cell.textContent=value??'—'
   row.appendChild(cell)
  }
  body.appendChild(row)
 }
}
function setLabel(selector,name){
 const el=document.querySelector(selector)
 el.dataset.i=name
 el.textContent=t(name)
}
function configureMode(){
 $('mode').textContent=t(siderealMode && state.source==='simulation'?'lab':siderealMode?'liveTrack':zeroMode?'liveZero':'real')
 $('siderealMode').hidden=zeroMode
 $('siderealMode').textContent=t(siderealMode?'returnJog':'sidereal')
 $('switchMode').hidden=siderealMode
 $('siderealPanel').hidden=!siderealMode
 $('switchMode').textContent=t(zeroMode?'returnJog':'tracking')
 $('manual').hidden=zeroMode || siderealMode
 $('zeroPanel').hidden=!zeroMode
 if(extraPanel){
  $('manual').hidden=$('siderealPanel').hidden=$('zeroPanel').hidden=true
 }
 $('reportHistoryPanel').hidden=extraPanel!=='history'
 $('calibrationPanel').hidden=extraPanel!=='calibration'
 if(siderealMode){
  setLabel('#arm','trackArm')
  setLabel('#stop','stopTrack')
  setLabel('#title','trackTitle')
  setLabel('#verify p','trackSequence')
  setLabel('#conditions li:last-child','trackRisk')
  setLabel('#verify label span','trackConsent')
  setLabel('#confirm','trackCheck')
  return
 }
 setLabel('#arm',zeroMode?'prepareZero':'arm')
 setLabel('#stop',zeroMode?'abortZero':'stop')
 setLabel('#title',zeroMode?'zeroTitle':'review')
 setLabel('#verify p',zeroMode?'zeroSequence':'sequence')
 setLabel('#conditions li:last-child',zeroMode?'zeroRisk':'risk')
 setLabel('#verify label span',zeroMode?'zeroConsent':'acceptMotion')
 setLabel('#confirm',zeroMode?'sendZeros':'confirm')
}
function firmwareNote(){
 const issue=state.firmwareIssue
 if(!issue || state.reason!=='version_failed')return ''
 return [issue.axis,t('firmware'),t(issue.kind),issue.elapsedMs+' ms',t(zeroMode||siderealMode?'noTrackingZero':'noJog')].join(' · ')
}
function zeroStatus(phase){
 switch(phase){
 case 'offline':return ['offline','disconnected']
 case 'checking':return [phase,'zeroChecking']
 case 'zeroing':return [phase,'zeroInfo']
 case 'stopping':return ['cancelled','zeroInfo']
 case 'measuring':case 'observing':case 'sampling':return [phase,'observingInfo']
 case 'fault':return ['zeroFailed','unconfirmed']
 case 'done':
  if(state.encoder==='unknown')return ['zeroIncomplete','zeroMissing']
  return ['zeroDone',state.encoder==='changed'?'zeroChanged':'zeroReview']
 default:
  if(!state.trackingZero || !state.reason)return ['locked','zeroIdle']
  if(state.reason==='mismatch')return ['locked','zeroMismatch']
  if(state.reason==='position_failed')return ['locked','zeroPositionFailed']
  return ['locked',strings[state.reason]?state.reason:'cancelled']
 }
}
const sameMode=()=>!state.diagnostics && Boolean(state.trackingZero)===zeroMode && Boolean(state.siderealNorth)===siderealMode
function paintZero(phase){
 const [label,note]=zeroStatus(phase)
 $('phase').textContent=t(label)
 $('note').textContent=t(note)
 const rows=[]
 for(const [i,id] of ['ra','dec'].entries()){
  const available=sameMode()
  const version=available?state.versions[i]:null
  const ack=available && state.trackingZeroAttempted[i]?t(state.trackingZeroAck[i]?'ack':'lost'):null
  $(id).textContent=[version||'—',ack].filter(Boolean).join(' · ')
  const delta=available && state.postChanges[i]
  $(id+'Drift').textContent=delta?signed(delta.deltaCounts)+'   /   '+delta.meanArcsecPerSec.toFixed(3):'—'
  rows.push([id.toUpperCase(),...['before','after','followUp'].map(key=>available?state[key][i]?.count:null)])
 }
 fillTable('zeroCounts',rows)
}
function siderealStatus(phase){
 switch(phase){
 case 'offline':return ['offline','disconnected']
 case 'checking':case 'zeroing':return [phase,'checkingInfo']
 case 'ready':return ['trackReady','trackGo']
 case 'starting':return ['trackStarting','checkingInfo']
 case 'tracking':return ['trackingNow','trackWatch']
 case 'recovering':return [phase,'recovering_read_only']
 case 'stopping':return ['stopping',state.result?.stopAxes?.every(axis=>axis.writtenAt)?'stopAwait':'stopRequested']
 case 'measuring':case 'observing':case 'sampling':return [phase,'encoder_verification_pending']
 case 'fault':return ['trackFault',state.powerCycleRequired?'trackUnconfirmed':state.reason==='start_timeout'?'start_timeout':state.reason==='sample_failed'?'sample_failed':state.reason==='recheck_failed'?'recheck_failed':'trackUnconfirmed']
 case 'done':return ['trackDone',state.reason==='lease'?'lease':'trackReview']
 default:{
  if(!sameMode() || !state.reason)return ['locked','trackIdle']
  const failure={version_failed:'trackVersion',mismatch:'trackMismatch',position_failed:'trackBaseline',link:'trackLink'}
  return ['locked',failure[state.reason] || (strings[state.reason]?state.reason:'cancelled')]
 }
 }
}
function paintSidereal(phase){
 const [label,note]=siderealStatus(phase)
 $('phase').textContent=t(label)
 $('note').textContent=t(note)
 $('profile').disabled=$('stage').disabled=waiting || engaged() || state.phase==='fault' || !online || observedProblem() || $('verify').open
 for(const opt of $('profile').options){
  const label=rateLabel(opt.value)
  if(opt.text!==label)opt.text=label
 }
 $('word').textContent=wordLabel($('profile').value)
 const stats=sameMode() && state.rateProfile===$('profile').value && state.seconds===Number($('stage').value)?state.trackingStats:null
 const primary=stats?.rateEstimates?.find(f=>f.method===stats.primaryMethod)
 const speed=primary?.rateArcsecPerSec??stats?.robustArcsecPerSec??stats?.steadyArcsecPerSec
 const method=primary?.method??(stats?.robustArcsecPerSec!=null?'theil_sen_response':'response_ols')
 const health=state.communicationHealth
 if(health?.state){
  const recovery=state.stopVerification?.recovery
  const details=[t(health.state),'RTT '+(health.latestQueryAt?health.rttMs:'—')+' ms',
   'P95₆₀ '+(health.windowSamples?health.p95RttMs:'—')+' ms','Gen '+health.connectionGeneration,
   '✓ '+health.successfulSamples,'Ø '+health.missingSamples,'TO '+health.consecutiveTimeouts,'↻ '+health.reconnects]
  if(health.recoveryStage)details.push(health.recoveryStage,t('remainingAttempts')+' '+health.remainingAttempts)
  if(recovery?.outcome)details.push(recovery.outcome)
  $('linkHealth').textContent=$('linkHealth').title=details.join(' · ')
 }else{
  $('linkHealth').textContent=$('linkHealth').title=''
 }
 $('liveFit').textContent=(speed==null?'—':method+' '+speed.toFixed(4)+'″/s · '+((speed-15.041067)/15.041067*100).toFixed(3)+'%')+
  ' · Δ '+(stats?.positions?.length?stats.cumulativeErrorArcsec.toFixed(2)+'″':'—')+' · n='+(stats?.sampleCount??0)+(stats?' · '+t(stats.measurementQuality)+' · RTT '+(stats.positions?.at(-1)?.rttMs??'—')+' ms':'')
 if(phase==='locked' && !state.reason)$('note').textContent=t('stageInfo')
 $('startTrack').disabled=phase!=='ready' || waiting || !!physical || pulse!=null
 const current=sameMode()?state:null
 const verification=current?.stopVerification
 const checks=verification?.checks??[]
 const points=checks.at(-1)?.axes
 for(const [i,id] of ['ra','dec'].entries()){
  const version=current?.versions[i]
  const result=current?.result
  let ack=''
  if(result?.zeroAt){
   const ackStatus=result.stopAxes?.[i]?.ackStatus
   ack=ackStatus==='equivalent_zero_ack'||ackStatus==='zero_ack_ambiguous'?t(ackStatus):
    result[id+'ZeroAck']?t('ack'):phase==='stopping'?'':t('lost')
  }
  else if(current?.trackingZeroAttempted[i])ack=t(current.trackingZeroAck[i]?'pre':'lost')
  const count=points?.[i]?.count
  $(id).textContent=[version||'—',ack,count==null?'':t('count24')+' '+count].filter(Boolean).join(' · ')
 }
 function pair(changes){
  return ['RA','DEC'].map((axis,i)=>{
   const delta=changes?.[i]?.deltaCounts
   return axis+' '+(delta==null?'—':signed(delta))
  }).join(' · ')
 }
 $('runCounts').textContent=pair(current?.changes)
 $('driftCounts').textContent=pair(current?.postChanges)
 const completed=checks.filter(check=>check.axes.every(axis=>axis?.count!=null)).length
 const status=verification?.status
 $('trackRate').hidden=!!status
 $('stopVerifyRow').hidden=!status
 const verificationLabel=status && strings[status]?t(status):status?t('stop_unconfirmed'):''
 $('stopChecks').textContent=status?[verificationLabel,completed+'/'+verification.total].join(' · '):'—'
 const estimate=current?.estimatedRaArcsecPerSec
 $('estimate').textContent=estimate==null?'—':estimate.toFixed(3)+'″/s'
}

function paintManual(phase,busy){
 $('phase').textContent=t(phase)+(sameMode() && state.direction?' · '+state.direction.toUpperCase():'')
 $('note').textContent=t(sameMode()?info():'idle')
 for(const [i,id] of ['ra','dec'].entries()){
  if(!sameMode()){$(id).textContent='—';continue}
  const label=state.result.attempted?(state.result[id+'ZeroAck']?'ack':'lost'):state.preflight[i]?'pre':null
  const delta=state.changes?.[i]?.deltaCounts
  const count=state.before?.[i]?.count
  const value=delta!=null?'Δ '+signed(delta):state.result.attempted?'Δ —':count
  $(id).textContent=[state.versions[i]||'—',label?t(label):null,value].filter(x=>x!=null).join(' · ')
 }
 const rate=engaged()?state.rate:selectedRate
 $('rateLabel').textContent=t('rate')+' '+rate
 for(const [i,button] of rateButtons.entries()){
  button.disabled=$('arm').disabled
  button.setAttribute('aria-pressed',String(i+1===rate))
 }
 if(state.result.attempted && !busy){
  $('phase').textContent+=' · '+t('rate')+' '+state.rate
 }
}
function paint(){
 const phase=!online?'offline':sameMode()?state.phase:'locked'
 document.body.dataset.phase=online && state.diagnostics?state.phase:phase
 const history=$('reportHistory')
 if(reportWrite.status && strings[reportWrite.status])history.title=t(reportWrite.status)
 const savedLabel={recording:'savingShort',saved:'savedShort',save_failed:'failedShort'}[reportWrite.status]
 history.textContent=t('historyShort')+(savedLabel?' · '+t(savedLabel):'')
 const ms=state.remainingMs
 $('timer').textContent=ms>0?(ms/1000).toFixed(1)+' s':''
 const windowMs=phase==='ready'?15000:phase==='observing'?5000:siderealMode?Number($('stage').value)*1000:10000
 $('bar').style.width=(ms>0?Math.min(100,100*ms/windowMs):0)+'%'
 const busy=waiting || engaged()
 $('reportHistory').disabled=!online || busy
 $('calibrationPlan').disabled=!online || busy || state.phase==='fault'
 $('arm').disabled=!online || Boolean(extraPanel) || busy || state.phase==='fault' || observedProblem()
 $('siderealMode').disabled=$('switchMode').disabled=$('arm').disabled
 $('openLab').disabled=$('arm').disabled
 $('openDiag').disabled=$('arm').disabled && !state.diagnostics
 if(state.diagnostics){
  $('phase').textContent=diagLabel()
  $('note').textContent=t('diagInfo')
 }
 paintDiagnostics()
 $('recover').hidden=!online || !state.powerCycleRequired
 $('report').disabled=busy
 $('theme').disabled=$('lang').disabled=!online || busy
 if(siderealMode)paintSidereal(phase)
 else if(zeroMode)paintZero(phase)
 else paintManual(phase,busy)
 if(reportWrite.status==='save_failed')$('note').textContent+=' '+t('save_failed')
 if(state.powerCycleRequired)$('note').textContent=t('cutPower')+(reportWrite.status==='save_failed'?' '+t('save_failed'):'')
 if(phase==='locked' && sameMode() && firmwareNote())$('note').textContent=firmwareNote()
 for(const b of arrows){
  const down=active?.direction===b.dataset.dir
  b.disabled=zeroMode || siderealMode || !online || (!down && (phase!=='ready' || !!active || waiting || !neutral))
  b.classList.toggle('down',down)
 }
}
function changeMode(zero,sidereal){
 if(!usable() || $('switchMode').disabled || physical || $('verify').open || $('details').open)return
 zeroMode=zero
 siderealMode=sidereal
 clearHold()
 configureMode()
 paint()
}

$('switchMode').onclick=()=>changeMode(!zeroMode,false)
$('siderealMode').onclick=()=>changeMode(false,!siderealMode)

function translate(){
 document.documentElement.lang=lang
 document.documentElement.classList.toggle('day',theme==='day')
 for(const el of document.querySelectorAll('[data-i]'))el.textContent=t(el.dataset.i)
 $('lang').textContent=lang==='zh'?'EN':'中文'
 $('theme').textContent=t(theme==='day'?'night':'day')
 configureMode()
 display.paint()
 paint()
}
function prefs(){
 translate()
 api('config',{language:lang,theme}).catch(()=>{$('note').textContent=t('failed')})
}
$('theme').onclick=()=>{theme=theme==='day'?'night':'day';prefs()}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';prefs()}
function send(action,extra={},at=Date.now()){
 if(socket?.readyState!==1)return
 socket.send(JSON.stringify({action,seq:++seq,sentAt:at,generation:state.generation,...extra}))
}
function clearHold(){
 clearInterval(pulse)
 pulse=null
 active=null
 neutral=false
}
function halt(action='stop'){
 const ongoing=active || engaged() || waiting
 clearHold()
 if($('verify').open)$('verify').close()
 if(ongoing){
  waiting=true
  send(action)
 }
 paint()
}
function startSidereal(at){
 if(!siderealMode || !usable() || !document.hasFocus() || state.phase!=='ready' || waiting || pulse!=null)return
 send('start_sidereal',{},at)
 pulse=setInterval(()=>{
  if(!usable() || !document.hasFocus() || socket.bufferedAmount>1024){halt();return}
  send('keepalive')
 },90)
 paint()
}
$('startTrack').onclick=e=>{
 if(e.isTrusted && !physical)startSidereal(Date.now())
}

function begin(direction,source,at=Date.now()){
 if(zeroMode || siderealMode || !usable() || !neutral || waiting || active || state.phase!=='ready')return
 active={direction,source}
 send('start',{direction},at)
 paint()
}
function renew(at=Date.now()){
 if(!active)return
 if(!usable() || socket.bufferedAmount>1024){halt();return}
 send('hold',{direction:active.direction},at)
}
// Touch uses capture and strictly stops when a finger leaves the button.
for(const b of arrows){
 b.onpointerdown=e=>{
  if(!e.isTrusted || !e.isPrimary || e.button!==0 || physical || active)return
  e.preventDefault()
  b.setPointerCapture(e.pointerId)
  begin(b.dataset.dir,e.pointerId)
  if(active)pulse=setInterval(()=>renew(),90)
 }
 b.onpointermove=e=>{
  if(active?.source!==e.pointerId)return
  const r=b.getBoundingClientRect()
  if(e.clientX<r.left || e.clientX>r.right || e.clientY<r.top || e.clientY>r.bottom)halt('release')
 }
 b.onlostpointercapture=e=>{if(active?.source===e.pointerId)halt('release')}
}
document.addEventListener('pointerdown',e=>{if(active)halt()},true)
for(const name of ['pointerup','pointercancel'])document.addEventListener(name,e=>{
 if(active?.source===e.pointerId)halt('release')
},true)
$('stop').onpointerdown=()=>halt()
$('stop').onclick=()=>halt()
window.addEventListener('blur',()=>halt())
window.addEventListener('pagehide',()=>halt())
document.addEventListener('visibilitychange',()=>{if(document.hidden)halt()})
document.addEventListener('keydown',e=>{if(e.key==='Escape')halt()})
document.addEventListener('contextmenu',e=>e.preventDefault())
// Fresh L2 + D-pad snapshots renew a physical hold on either input path.
window.astroInput=(bits,axes,at)=>{
 const prior=physical
 physical=bits||0
 if($('verify').open)$('confirm').disabled=!confirmed() || !!physical
 if($('diagDialog').open){
  if(bits==null || bits&2)halt()
  else if(bits===1 && prior===0 && at<=Date.now() && Date.now()-at<=200)beginDiagnostics()
  return
 }
 if($('lab').open){labInput(bits,prior,at);return}
 if(bits==null || bits&2){halt();return}
 if(!online || zeroMode)return
 if(siderealMode){
  if(bits===1 && prior===0 && Date.now()-at<=200 && at<=Date.now())startSidereal(at)
  if(state.phase==='ready')paint()
  return
 }
 if(active && active.source!=='pad'){if(bits)halt();return}
 if(Date.now()-at>200 || at>Date.now()){if(active)halt();return}
 const dirs=(bits>>12)&15
 const direction=({1:'dec+',2:'dec-',4:'ra-',8:'ra+'})[dirs]
 if(active){
  if(!(bits&64) || direction!==active.direction || bits & ~0xf040)halt('release')
  else renew(at)
  return
 }
 if(state.phase!=='ready')return
 if(bits===0){neutral=true;paint();return}
 if(physical===64)return
 if(neutral && prior===64 && direction && (bits&64) && !(bits & ~0xf040))begin(direction,'pad',at)
 else {neutral=false;paint()}
}
$('openLab').onclick=()=>{if(!physical && !engaged() && !waiting)openLab()}
$('recover').onclick=()=>{
 $('powerCycled').checked=false
 $('confirmRecovery').disabled=true
 $('recoverDialog').showModal()
}
$('powerCycled').onchange=()=>{$('confirmRecovery').disabled=!$('powerCycled').checked}
$('cancelRecovery').onclick=()=>$('recoverDialog').close()
$('confirmRecovery').onclick=e=>{
 if(!e.isTrusted || !$('recoverDialog').open || !$('powerCycled').checked || !state.powerCycleRequired)return
 send('recover_power_cycle',{powerCycled:true,stationary:true})
 $('recoverDialog').close()
}
$('profile').onchange=$('stage').onchange=()=>translate()
$('arm').onclick=()=>{
 if(siderealMode)configureMode()
 $('acceptMotion').checked=false
 $('roundRate').textContent=siderealMode?[t('trackLimit'),rateLabel($('profile').value),wordLabel($('profile').value)].join(' · '):zeroMode?t('followTime'):t('rate')+' '+selectedRate+' · '+t('limit')
 $('confirm').disabled=true
 $('verify').showModal()
}
$('cancel').onclick=()=>$('verify').close()
const confirmed=()=>$('acceptMotion').checked
$('verify').onchange=()=>{$('confirm').disabled=!confirmed() || !!physical}
$('confirm').onclick=e=>{
 if(!e.isTrusted || !usable() || !confirmed() || !$('verify').open || $('arm').disabled || physical)return
 $('verify').close()
 const accepted=confirmed()
 $('acceptMotion').checked=false
 $('movement').value=$('stopped').value='unknown'
 waiting=true
 const conditions={clear:accepted,power:accepted,exclusive:accepted,stationary:accepted}
 if(siderealMode)send('arm_sidereal',{...conditions,acceptSidereal:accepted,rateProfile:$('profile').value,seconds:Number($('stage').value)})
 else if(zeroMode)send('tracking_zero',{...conditions,acceptTrackingZero:accepted})
 else send('arm',{...conditions,rate:selectedRate,acceptMotion:accepted})
 paint()
}
function signed(value){
 return value>0?'+'+value:String(value)
}
function observedProblem(){
 return $('movement').value==='unexpected' || $('stopped').value==='continued'
}
function updateReport(){
 const movement=$('movement').value
 const stop=$('stopped').value
 const label=zeroMode?stop:movement
 $('mechanical').textContent=t(label==='unknown'?'unrecorded':label)
 const warning=observedProblem() || state.phase==='fault'
 $('reportNote').textContent=t(warning?'warning':siderealMode?'trackNote':zeroMode?'zeroCaution':'reportHint')
 const start=new Date(state.armedAt)
 const scenario=siderealMode?'sidereal_north':zeroMode?'tracking_zero':'jog_once'
 const log={scenario,appVersion:version,startedAtUtc:start.toISOString(),...state}
 $('share').textContent=t('share')+' · '+start.toLocaleString()
 if(zeroMode){
  delete log.rate
  delete log.preflight
  delete log.result
  log.observation={stillness:stop}
 }else if(siderealMode){
  delete log.rate
  delete log.preflight
  const {firstStopTxAt,raZeroAckAt,decZeroAckAt,trackingSamples}=log.result
  Object.assign(log,{firstStopTxAt,raZeroAckAt,decZeroAckAt,trackingSamples})
  const stats=log.trackingStats
  if(stats){
   if(!stats.positions?.length)stats.cumulativeErrorArcsec=null
   if(stats.steadyArcsecPerSec==null){
    for(const key of ['rateErrorArcsecPerSec','rateErrorPercent','fitResidualRmsArcsec','maxResidualArcsec','startupOffsetArcsec'])stats[key]=null
   }
   for(const key of ['communicationLatency','sampleCount','estimatedStartupMs','steadyArcsecPerSec','cumulativeErrorArcsec','anomalyCount','missingCount'])log[key]=stats[key]??null
   for(const key of ['rateErrorArcsecPerSec','rateErrorPercent','fitResidualRmsArcsec','maxResidualArcsec'])log[key]=stats.steadyArcsecPerSec==null?null:stats[key]
  }
  log.preflightTrackingZero={attempted:log.trackingZeroAttempted,ack:log.trackingZeroAck}
  delete log.trackingZeroAttempted
  delete log.trackingZeroAck
  log.observation={movement,stop}
 }else{
  delete log.trackingZeroAttempted
  delete log.trackingZeroAck
  delete log.followUp
  delete log.postChanges
  log.observation={movement,stop}
 }
 if(siderealMode){
  const {startAckAt,stopLatencyMs}=log.result
  Object.assign(log,{startAckAt,stopLatencyMs:stopLatencyMs??0})
  for(const k of ['startTxAt','startEchoAt','startAckAt','stopRequestedAt','firstStopTxAt','raZeroTxAt','raZeroEchoAt','raZeroAckAt','decZeroTxAt','decZeroEchoAt','decZeroAckAt','stopVerificationCompletedAt','timeoutReason','faultReason'])if(log[k]==null)log[k]=null
 }
 $('log').textContent=JSON.stringify(log,null,siderealMode?0:2)
 if(siderealMode && log.result.attempted)compareTrials(log)
 paint()
}
$('movement').onchange=$('stopped').onchange=()=>{
 updateReport()
 if(!reportWrite.id || engaged() || state.diagnostics)return
 const {observation}=JSON.parse($('log').textContent)
 api('reports/observation?id='+encodeURIComponent(reportWrite.id),observation).catch(()=>{
  $('reportNote').textContent=t('save_failed')
 })
}
function reportSummary(){
 const title=[t('report'),siderealMode?t('sidereal'):zeroMode?t('tracking'):t('rate')+' '+state.rate]
 if(state.direction)title.push(state.direction.toUpperCase())
 if(state.result.attempted)title.push(state.result.commandIntervalMs+' ms')
 $('reportTitle').textContent=title.join(' · ')
 setLabel('#evidence div:nth-child(2) span',zeroMode?'trackingAck':'replies')
 setLabel('#evidence div:nth-child(3) span',zeroMode?'postEncoder':siderealMode?'trackEncoder':'encoder')
 setLabel('#evidence div:nth-child(4) span',zeroMode?'stillness':'mechanical')
 $('communication').textContent=t(state.communication==='both_replied'?'both_replied':'incomplete')
 $('replies').textContent=t(state.acknowledgements==='unconfirmed'?'incomplete':state.acknowledgements)
 $('encoder').textContent=t(state.encoder==='unknown'?'incomplete':state.encoder)
 $('fromLabel').textContent=t(siderealMode?'trackBefore':zeroMode?'beforeZero':'from')
 setLabel('#toLabel',siderealMode?'trackAfter':'to')
 $('laterLabel').hidden=!zeroMode && !siderealMode
 $('driftLabel').hidden=!siderealMode
 $('deltaLabel').textContent=t(zeroMode?'postDelta':'delta')
 const rows=['RA','DEC'].map((axis,i)=>{
  const delta=(zeroMode?state.postChanges:state.changes)[i]?.deltaCounts
  const cells=[axis,state.before[i]?.count,state.after[i]?.count]
  if(zeroMode || siderealMode)cells.push(state.followUp[i]?.count)
  cells.push(delta!=null?signed(delta):null)
  if(siderealMode){
   const drift=state.postChanges[i]?.deltaCounts
   cells.push(drift!=null?signed(drift):null)
  }
  return cells
 })
 fillTable('samples',rows)
 $('motionField').hidden=zeroMode
 $('stopLabel').textContent=t(siderealMode?'trackAfter':zeroMode?'stillness':'stopped')
 $('stopChoice').value=zeroMode?'stationarySeen':'observed_stop'
 $('stopChoice').textContent=t(zeroMode?'stationarySeen':'observed_stop')
 $('movement').disabled=$('stopped').disabled=zeroMode?!state.trackingZeroAttempted[0]:!state.result.attempted
}
function showSummary(visible){
 for(const el of document.querySelectorAll('#evidence,#details table,#details .observations,#reportNote')){
  el.hidden=!visible
 }
}
$('report').onclick=()=>{
 const dialog=$('details')
 if(dialog.open || engaged() || waiting)return
 const available=sameMode() && Boolean(state.armedAt)
 $('reportTitle').textContent=t('report')
 $('reportMessage').textContent=t('reportEmpty')
 $('reportMessage').hidden=available
 $('comparisons').hidden=!available || !siderealMode || !state.result.attempted
 $('comparisons').open=false
 $('raw').open=false
 $('raw').hidden=$('share').hidden=!available
 $('log').textContent=''
 showSummary(false)
 // Open first. Even an older Android WebView must be able to access raw JSON
 // if it fails to render the summary table.
 try{
  dialog.showModal()
 }catch{
  document.body.classList.add('fallback')
  dialog.classList.add('fallback')
  dialog.setAttribute('open','')
 }
 dialog.scrollTop=0
 if(!available)return
 updateReport()
 try{
  reportSummary()
  if(siderealMode && state.result.attempted){
   const estimate=state.estimatedRaArcsecPerSec
   const text=estimate==null?'—':estimate.toFixed(3)+'″/s'
   $('reportMessage').textContent=t('estimate')+'  '+text+' · '+t('targetRate')+'  +15.041067″/s · '+state.rateProfile+' '+(state.rateWordHex||'—')
   const stats=state.trackingStats
   if(!stats)$('reportMessage').textContent+=' · '+t('insufficient')
   if(stats){
    $('reportMessage').textContent+=' · '+t(stats.measurementQuality)
    if(stats.robustArcsecPerSec!=null)$('reportMessage').textContent+=' · '+t('robust')+' '+stats.robustArcsecPerSec.toFixed(5)+'″/s · RTT P95 '+stats.communicationLatency.p95RttMs+' ms'
    const steady=stats.steadyArcsecPerSec
    const primary=stats.rateEstimates?.find(f=>f.method===stats.primaryMethod)
    if(primary)$('reportMessage').textContent+=' · '+primary.method+' '+primary.rateErrorPercent.toFixed(4)+'% · '+primary.expectedErrorArcsecPerHour.toFixed(2)+'″/h'
    if(steady!=null)$('reportMessage').textContent+=' · Response OLS '+stats.rateErrorPercent.toFixed(4)+'% · '+t('positionError')+' '+stats.cumulativeErrorArcsec.toFixed(2)+'″ · RMS '+stats.fitResidualRmsArcsec.toFixed(2)+'″'
    const delay=stats.estimatedStartupMs
    const duration=stats.estimatedMotionMs
    $('reportMessage').textContent+=' · '+t('steady')+' '+(steady==null?'—':steady.toFixed(4)+'″/s')+
     ' · '+t('delay')+' '+(delay==null?'—':delay.toFixed(0)+' ms')+
     ' · '+t('travelTime')+' '+(duration==null?'—':duration.toFixed(0)+' ms')
   }
   $('reportMessage').hidden=false
  }else if(firmwareNote()){
   $('reportMessage').textContent=firmwareNote()
   $('reportMessage').hidden=false
  }
  showSummary(true)
 }catch{
  $('reportMessage').textContent=t('rawOnly')
  $('reportMessage').hidden=false
  $('raw').open=true
 }
}
$('close').onclick=()=>{
 const dialog=$('details')
 if(dialog.classList.contains('fallback')){
  document.body.classList.remove('fallback')
  dialog.classList.remove('fallback')
  dialog.removeAttribute('open')
 }else dialog.close()
}

function disconnected(){
 online=false
 waiting=false
 clearHold()
 display.disconnect()
 if($('verify').open)$('verify').close()
 paint()
}
async function init(){
 translate()
 token=(await api('session')).token
 const cfgSocket=new WebSocket('ws://'+location.host+'/api/v1/ws')
 socket=cfgSocket
 socket.onopen=()=>socket.send(JSON.stringify({token}))
 socket.onclose=disconnected
 socket.onmessage=async event=>{
  const data=JSON.parse(event.data)
  if(!data.jog)return
  if(!online){
   try{
    const cfg=await api('config')
    if(socket.readyState!==1)return
    lang=cfg.language
    theme=cfg.theme
    configureLab(cfg.lab,lab=>api("config",{language:lang,theme,lab}))
    if(data.desktopJog && !desktopJog){
     desktopJog=true
     display.setNative(false)
     startDesktopInput((...input)=>window.astroInput(...input))
    }
    display.load(cfg.keepScreenOn)
    version=data.appVersion
    siderealMode=Boolean(data.jog.siderealNorth)
    zeroMode=Boolean(data.jog.trackingZero)
    if(data.jog.rateProfile && data.jog.phase!=='done')$('profile').value=data.jog.rateProfile
    if(data.jog.seconds)$('stage').value=data.jog.seconds
    online=true
   }catch{socket.close();return}
  }
  reportWrite=data.reportWrite??{}
  const next=data.jog
  if(next.phase==='ready' && state.phase!=='ready')neutral=!physical
  if(!['ready','starting','held','tracking'].includes(next.phase))clearHold()
  if(state.powerCycleRequired && !next.powerCycleRequired && next.phase==='locked'){
   $('movement').value=$('stopped').value='unknown'
  }
  if(next.generation!==state.generation || next.phase==='locked' || next.phase==='fault' || next.phase==='done')waiting=false
  if(next.phase!==state.phase && next.siderealNorth && next.result.attempted && ['done','fault'].includes(next.phase)){
   const row=summarize({...next,scenario:'sidereal_north'})
   historyRows.set(row.id,row)
  }
  state=next
  translate()
 }
}
function showPanel(panel){
 extraPanel=panel
 document.body.classList.toggle('extra-open',Boolean(panel))
 translate()
}
const reportHistory=setupReportHistory({$,t,token:()=>token,desktop:()=>desktopJog,downloadFile,close:()=>showPanel(null)})
$('reportHistory').onclick=()=>{
 if($('reportHistory').disabled)return
 showPanel('history')
 reportHistory.refresh()
}
setupCalibrationPlan({$,t,apply:(profile,seconds)=>{
 if(!usable() || engaged() || state.phase==='fault' || extraPanel!=='calibration')return
 $('profile').value=profile
 $('stage').value=String(seconds)
 showPanel(null)
},close:()=>showPanel(null)})
$('calibrationPlan').onclick=()=>{
 if($('calibrationPlan').disabled)return
 showPanel('calibration')
 $('calibrationKind').dispatchEvent(new Event('change'))
}
init().catch(disconnected)

function diagLabel(){
 if(engaged())return t('diagnosing')
 if(['completed','encoder_motion','cancelled'].includes(state.reason))return t(state.reason)
 if(state.reason==='recovery_exhausted')return t('diagExhausted')
 return t('diagFailed')+' · '+state.reason
}
function paintDiagnostics(){
 const d=state.diagnostics
 const busy=waiting || engaged()
 for(const id of ['diagConsent','diagAxes','rounds','interval','diagTimeout','diagClose'])$(id).disabled=busy
 $('diagStart').disabled=!online || busy || state.phase==='fault' || !$('diagConsent').checked || observedProblem()
 $('diagStop').disabled=!busy
 $('diagJSON').hidden=$('diagCSV').hidden=busy || !d
 const pct=n=>(n*100).toFixed(1)+'%'
 const recovery={backoff:'diagBackoff',connecting:'diagConnecting',validating:'diagValidating',retesting:'diagRetesting',
  recovered:'diagRecovered',recovery_exhausted:'diagExhausted',cancelled:'cancelled',encoder_motion:'encoder_motion'}
 const phase=recovery[d?.recoveryStatus]
 const retry=phase?[t('diagRetry')+' '+d.recoveryAttempt+'/5',t(phase),(d.recoveryDurationMs/1000).toFixed(2)+' s'] : []

 $('diagStatus').textContent=d?[state.source,diagLabel(),d.queries+'/'+d.total,t('diagRates'),
  [d.completeRate,d.successRate,d.timeoutRate,d.lateRate].map(pct).join(' / '),...retry].join(' · '):''
 const states={ok:['正常','Normal'],late:['迟到','Late'],timeout:['超时','Timeout'],
  tcp_disconnected:['断线','Disconnected'],write_failed:['写入失败','Write failed'],invalid:['帧不匹配','Invalid reply'],
  frame_or_transport_error:['读取失败','Read failed'],cancelled:['已取消','Cancelled']}
 const label=value=>states[value]?.[lang==='zh'?0:1]||value||'—'
 $('diagQuality').textContent=d?[label(d.lastStatus),t('diagQuality')+' '+(d.queries?d.lastRttMs:'—')+' / '+(d.completeReplies?d.rtt.maxRttMs:'—')+' ms',
  t('diagHigh')+' '+d.highLatencyCount,t('diagTimeout')+' '+d.timeoutMs+' ms',t('diagRecent')+' '+label(d.lastError),t('diagFieldNote')].join(' · '):t('diagFieldNote')
}
// Android fetches the finished report directly from the authenticated
// loopback session to avoid size limits on evaluateJavascript responses.
window.astroDiagnosticExport=()=>state.diagnostics && !engaged() && !waiting?[token,state.armedAt]:null

function downloadFile(blob,filename){
 const url=URL.createObjectURL(blob)
 const link=document.createElement('a')
 link.href=url
 link.download=filename
 link.click()
 setTimeout(()=>URL.revokeObjectURL(url),1000)
}
function reportFilename(scenario,ext){
 const started=new Date(state.armedAt).toISOString().replaceAll('-','').replaceAll(':','').replace('T','_').replace('.','_').replace('Z','')
 return 'AstroController_'+started+'_'+scenario+'.'+ext
}
for(const [id,format] of [['diagJSON','json'],['diagCSV','csv']]){
 $(id).onclick=async e=>{
  if(!desktopJog)return
  e.preventDefault()
  if(!window.astroDiagnosticExport())return
  const filename=reportFilename('communication_diagnostics',format)
  try{
   const res=await fetch('/api/v1/diagnostic-report?format='+format+'&armedAt='+state.armedAt,{
    headers:{Authorization:'Bearer '+token}
   })
   if(!res.ok)throw Error('export')
   downloadFile(await res.blob(),filename)
  }catch{$('diagQuality').textContent=t('exportFailed')}
 }
}
$('share').onclick=e=>{
 if(!desktopJog)return
 e.preventDefault()
 const raw=$('log').textContent
 if(!raw)return
 const {scenario}=JSON.parse(raw)
 downloadFile(new Blob([raw],{type:'application/json'}),reportFilename(scenario,'json'))
}

function beginDiagnostics(){
 if($('diagStart').disabled || !$('diagDialog').open || !usable() || !document.hasFocus())return
 waiting=true
 $('diagConsent').checked=false
 send('diagnose',{stationary:true,trackingOff:true,exclusive:true,rounds:Number($('rounds').value),
  intervalMs:Number($('interval').value),timeoutMs:Number($('diagTimeout').value),axes:$('diagAxes').value})
 paint()
}
$('openDiag').onclick=()=>{
 if(engaged() || waiting || physical)return
 $('diagConsent').checked=false
 paintDiagnostics()
 $('diagDialog').showModal()
}
$('diagConsent').onchange=paintDiagnostics
$('diagStart').onclick=e=>{if(e.isTrusted && !physical)beginDiagnostics()}
$('diagClose').onclick=()=>$('diagDialog').close()
$('diagDialog').oncancel=e=>{if(engaged() || waiting){e.preventDefault();halt()}}
$('diagStop').onclick=()=>halt()
