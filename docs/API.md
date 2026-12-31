# 本地接口 v1

## 会话

仅允许 http://localhost 或 http://127.0.0.1 配合同一端口。浏览器先 GET /api/v1/session 取得一次性随机 token，30 秒内连接同源 /api/v1/ws，首条 JSON 为 `{"token":"…"}`。服务器发回第一个 state 后，REST 以 `Authorization: Bearer <token>` 认证。WebSocket 关闭使令牌过期，控制者离开触发断开。令牌不放在 URL。POST 和 WebSocket 必须提供同源 Origin，不开放 CORS。此机制只隔离浏览器来源和会话，本机程序仍可创建新会话。

## Demo REST 路径（均相对 /api/v1）

| 方法 | 路径 | 行为 |
|---|---|---|
| GET | status | 当前会话视角的状态 |
| GET | capabilities | demo、hardware、version、leaseMs、limitMs |
| GET / POST | config | 读取偏好或更新语言与主题，如 `{"schemaVersion":1,"language":"zh","theme":"night"}`，可选 en 与 day |
| POST | connect | 从断开进入只读，取得两轴模拟版本 |
| POST | authorize | 从只读进入 READY，独占控制 |
| POST | disconnect | 控制者或只读状态下断开 |
| POST | calibration | 修改模拟跟踪速率修正量 calibrationPPM，详见 v0.4 扩展 |
| POST | tracking | mode 取 sidereal / solar / lunar / custom / off。south 为布尔值。custom 需 multiplier 0.1–2 |
| POST | fail-stop | 控制者注入一次停止失败，虚拟电机保持旧速率 |
| POST | stop | 任一认证客户端全部停止，无需请求体 |

除 stop 和偏好外，POST 发送 JSON。动作名由路径指定。示意数据中的代次和时间须替换为实时值。

```json
{"generation":3,"seq":8,"sentAt":1797612345000,"mode":"custom","south":false,"multiplier":1.25}
```

## WebSocket

认证后的 JSON 输入使用 action。manual 额外携带 direction（ra+、ra-、dec+、dec-）与 speed（整数 1–4）。每 100 ms 重发同方向同速度续租，必须递增 seq。release 结束手动操作并确认回中。interrupt 为控制者失焦等事件，stop 为所有已认证会话的紧急停止。停止类事件 stop 和 interrupt 不受序号和时钟限制。

其余控制消息共用会话内严格递增的正整数 seq、最新 state.generation 及 Unix 毫秒 sentAt，时间差不得超过 500 ms。代次用于拦截停止前发出、停止后到达的消息。租约本身依据服务器单调时钟。消息上限 4096 字节。

输出为 `{"state":{…},"error":"可选错误码"}`。connection 为 DISCONNECTED、READ_ONLY、READY 或 FAULT。owner 表示本会话有控制权。motion 为 OFF、TRACKING、MANUAL 或 UNKNOWN。neutralRequired 表示需松开。mode 与 rate 表示当前跟踪模式和有符号角秒/秒，direction、speed 表示手动方向和档位。position.ra、position.dec 为虚拟轴机械角度 [0,360)，versions 按 RA、DEC 排列。UNKNOWN 时不得将空方向或零速率解释为已停止。所有值均来自模拟，没有传感器可信度。

REST 失败返回 `{"error":"…"}`。400 请求格式、401 未认证、403 来源或主机、404 未知路径、409 控制拒绝（stale、not_owner、busy、stop_failed 等）、429 会话数上限、500 配置保存失败。运动请求不自动重试。

## v0.2 扩展

GET 和 POST /api/v1/profile?id=… 共用现有会话。id 为 keyboard 或设备标识、映射标签、按钮和轴数量组成的 JSON 数组的 SHA-256（64 位小写十六进制）。不存在时返回 null。相同签名共用一份配置。POST 完整保存，schemaVersion 为 1。键盘 keys 按使能、上、下、左、右排列，使用 KeyboardEvent.code。

手柄 buttons 的 13 项依次为开始、停止、切换模式、恒星、减速、加速、使能、主题、诊断、上、下、左、右。axes 的 6 项依次为摇杆 X/Y、HAT X/Y、八向 HAT、倍率微调。各自从零开始，-1 表示禁用，停止和使能必须保留。invertRA、invertDEC 为布尔值。deadZone 为 0.05 至 0.9，hysteresis 非负且小于 deadZone。按钮、轴各自不得重复，禁用项除外。

POST /api/v1/simulate 仅限控制者。除通用控制字段外传 fault。fail-stop、lost-ack、drop-heartbeats 预设单次故障，空字符串取消。link-loss 和 link-loss-running 立即生效，后者返回 409 stop_failed 并推送 UNKNOWN。原 fail-stop 端点保留。WebSocket 状态中 fault 为预设值，leaseMs 和 limitMs 为手动租约与连续上限剩余毫秒。Android 宿主创建会话需 X-Demo-Key。

## v0.3 扩展

POST /api/v1/manual-policy 使用控制消息字段 generation、seq、sentAt 和布尔值 enabled。设置保存于偏好文件。无控制者时可预设，已授权时只允许控制者变更，MANUAL 或 UNKNOWN 时拒绝。更改后代次递增。GET config、GET status 及 WebSocket 状态提供 manualDuringTracking，旧配置缺失该字段时默认 true。通用配置写入不会改变该策略。

MANUAL 状态的非零 rate 和 mode 表示基础跟踪仍在运行，direction 和 speed 表示临时调整。跟踪中关闭该选项时，manual 返回 manual_disabled。其他运动约束见 SAFETY.md。

## v0.3.1 轴速度

运动状态中的 axisRates.ra 和 axisRates.dec 为虚拟电机对轴位置积分时使用的有符号速度，单位为角秒/秒。与 rate（跟踪分量）和 speed（手动档位）区分。停止或状态未知时省略 axisRates，未知状态不得推断为零速。位置和倒计时各按 200 ms 周期推送变化，运动状态切换、错误及停止不等周期。手动续租仍为 100 ms，成功续租不再单独推送位置。

## v0.4 扩展

POST /api/v1/calibration 使用 generation、seq、sentAt 和整数 calibrationPPM（−50000 至 50000，默认 0）。仅 OFF、无需回中且无其他控制者时允许。成功后代次递增，旧命令失效。GET config、GET status 及 WebSocket 状态返回该字段。旧版 schemaVersion 1 文件缺失时取 0，通用 config 写入保留该值。若偏好写盘失败返回 save_failed，本次运行中的值仍生效。

跟踪分量 rate = 带半球符号的标称速率 × (1 + calibrationPPM / 1000000)。custom 的原倍率及修正后倍率都须在 [0.1, 2] 内。越界返回 invalid_multiplier 或 calibrated_range。手动速度在校准后叠加。界面使用未修正的测量值估算 ppm，公式为 round((标称速率绝对值 × 分钟数 / 60 / 累计转角度数 − 1) × 1000000)。

## v0.6 Inspect 专用接口

启动参数为 `--real`，Android 使用 Inspect 独立安装包。共用会话握手及来源检查，握手后 WebSocket 只用于维护会话，收到应用消息统一返回 read_only。桌面版只运行回环或历史样例，Android Inspect 另有固定目标的手动只读查询。以下路径相对 /api/v1。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | capabilities | readOnly 为 true，motion 为 false。hardware 只在注入固定连接能力的 Android Inspect 为 true，表示支持手动查询。桌面返回 BLOCKED_ON_HARDWARE。 |
| GET | status | connection 固定 DISCONNECTED，motion 固定 UNKNOWN。generation、busy、report 描述本次会话的查询。source 根据报告为 loopback、capture 或 skyportal，无报告时为 offline。 |
| GET / POST | config | 获取独立档案及偏好。POST 仅更新 language、theme。 |
| POST | device / forget | 保存或删除设备档案。字段为 name、model、adapter、ip、port。名称、型号和适配器共同标识实例。IP 可留空，端口范围 1–65535。 |
| POST | sample | 发送下方 JSON 运行本机样例。不接受 IP、端口、原始报文或运动参数。 |
| POST | disconnect | 取消当前查询、清空结果、递增 generation。 |
| POST | connect | 桌面返回 409 BLOCKED_ON_HARDWARE。Android Inspect 按下述条件执行一次读取。其他控制写入返回 403 read_only。 |

```json
{"generation":1,"model":"cg5","adapter":"skyportal","scenario":"","trace":false}
```

对于 sample，另一个有效组合为 heq5 和 synscan。回环 scenario 可为空、dec_timeout、ra_invalid。generation 取最新状态中的值，重复或过期请求返回 409 stale。每轴顺序查询版本与位置，共用 600 ms 超时。report 包含轴的 version、degrees、elapsedMs、sampledAt（Unix 毫秒）和可选 error。缺失的数值不表示零。界面 30 秒后隐藏旧读数，历史日志保留原时间。trace 为 true 时附加最多 48 条本次离线收发记录，每条最多 64 字节。报告不包含实例名称、网络地址或令牌。

### Android Inspect 单次读取

用户核对网络和设备并勾选确认后，向 connect 提交当前 generation，示例如下。

```json
{"generation":1,"model":"cg5","adapter":"skyportal","confirm":true,"trace":false}
```

只允许 cg5、skyportal、空 scenario 和 confirm 为 true 的组合。不接受地址、端口或自定义帧。仅允许一个实机查询在途。取消或完成后旧代次失效。Wi-Fi 检查或绑定失败返回 409 wifi_required，TCP 连接失败返回 502 connect_failed，不自动重试。

成功建立连接后，report.source 为 skyportal，scenario 为 read_once。各轴的 error 对应位置，versionError 对应固件。两者缺失表示相应查询成功，skipped 表示前一步失败后未尝试。sampledAt 是该轴首个有效读数的时间，若无有效值则为 0。elapsedMs 是该轴实际查询总耗时。即使未取得全部数据，仍会返回本轮已获得的读数。详细日志的 tx、echo 和 rx 各对应一个允许的完整帧。顺序及超时见[只读允许列表](PROTOCOL.md#v06-实机只读允许列表)。

### Demo 逐轴回执

模拟状态 confirmed.ra 和 confirmed.dec 分别表示最近一次速率目标的回执。开始操作前均为 false。跟踪时 RA 确认的目标可能非零。simulate 新增 lost-ra-ack、lost-dec-ack。任一停止回执缺失都会进入 FAULT / UNKNOWN。再次明确执行 stop 并得到两轴回执后返回 READ_ONLY，不自动恢复跟踪。

## v0.6.2 屏幕常亮

三个入口均在 GET config 中返回 `keepScreenOn`，缺省关闭。经会话认证的 POST screen 只接受 `{"enabled":true}` 或 `{"enabled":false}`。保存后返回相同对象。POST config 更新主题、语言时保留此项。配置保存失败返回 500 save_failed，不改变窗口设置。该路径不访问驱动。

## Android Zero Check

仅独立测试包启用。Android 宿主每次启动使用新的本地会话密钥。GET capabilities 返回 `zeroCheck=true`、`readOnly=false`、`motion=false`，不提供可控运动。GET status 中 `motion` 恒为 `UNKNOWN`。WebSocket 只用于会话与首次状态，不接收控制指令。除 config、screen 和 disconnect 之外仅接受 POST zero-check。Inspect 和 Demo 无此操作。

每轮四项现场确认分别对应 `safeSetup`、`powerReady`、`exclusive` 和 `confirmZeroOnly`。均须为 true。点击发送时附带当前 `generation`、`sentAt`（Unix 毫秒，不得超前或早于当前时间 5 秒以上）和可选 `trace`。不能传入设备、速率、地址或命令。并发或代次过期返回 409 stale。进入检查即消耗本轮代次。确认无效返回 403 consent_required，Wi-Fi 筛选失败返回 409 wifi_required。其他连接错误返回 502 incomplete。失败不会自动重试。

连接建立后的逐步结果使用 `report.scenario=manual_zero_ack`、`source=skyportal`、`appVersion`、`at`、`motion=UNKNOWN` 和可选 `trace`。`ra` 和 `dec` 分别含可选固件版本、布尔 `ack` 及 `status`。`skipped` 表示未发手动零速，`version_failed` 表示版本读取失败，`mismatch` 表示版本不符，`unconfirmed` 表示未能确认回执，`ack` 表示收到指定回复。HTTP 200 也可能只有部分结果。见[允许的序列](PROTOCOL.md#双轴手动零速回执证据)。断开使本轮失效，丢弃迟到结果。

## v0.6.3 位置对比与请求耗时

- Inspect 的 POST connect 允许可选 `comparePrevious=true`，仍须逐轮确认。只与当前会话的上一份实机报告比较。不能提交参考值、时间或命令。读取前使原代次失效，清除或中断不会保留对比链。两轮必须都是完整的 CG-5 + SkyPortal `read_once`，两轮中同一轴的固件须相同，位置回复间隔须大于 0 且小于 30 秒。对比不会额外触发读取。
- 实机报告新增 `appVersion`、`motion=UNKNOWN`。成功读取位置的轴包含 `position.count`、`position.receivedAt`（Unix 毫秒）和 `position.elapsedMs`（位置查询耗时）。原 `sampledAt` 仍用于界面过期，RA 可能先收到版本回复。
- 结果的 `comparison.ra` 和 `comparison.dec` 各含 `fromCount`、`toCount`、`deltaCounts`、`intervalMs`、`deltaArcsec` 和 `meanArcsecPerSec`。实机另含 `fromAt`、`toAt`。间隔用单调时钟计算。任一位置回复耗时达到 1 秒时该轴附 `slowReply=true`。如果有轴无法比较，整组不返回，`comparisonIssue` 为 `incomplete`、`firmware_changed`、`interval_invalid` 或 `ambiguous`。保留当前成功读数。
- POST sample 的 `scenario=position_pair` 限 cg5 和 skyportal。`source=capture`，使用[历史计数](PROTOCOL.md#v063-位置对比与断线记录)计算，`ra.degrees` 与 `dec.degrees` 取第二次位置。无固件或本次采样，`sampledAt`、`elapsedMs` 均为 0。不生成本次报文，不接受 `comparePrevious=true`。
- Zero Check 报告新增 `timing.ra` 和 `timing.dec`。`versionMs`、`manualZeroMs` 表示已尝试的请求从开始到验证结束或失败的耗时，单位毫秒。未尝试时省略。`error` 可为 `timeout`、`connection_lost`、`invalid_reply`、`cancelled`。这些时间无需记录原始报文，不能作为机械响应时间。

## v0.6.8 北半球恒星短测

沿用 Jog 认证 WebSocket、序号、代次及 250 ms 输入新鲜度检查。`arm_sidereal` 要求 `acceptSidereal`、`clear`、`power`、`exclusive`、`stationary` 全为真，其他授权均为假，档位为零且方向为空。预检依次核对固件、双轴跟踪清零与初始位置。`ready` 更新代次，15 秒内仅接受新鲜的 `start_sidereal` 启动。`starting` 或 `tracking` 期间用 `keepalive` 在本地续租。`stop` 优先处理。手动点动及跟踪清零各有独立授权。

状态 `siderealNorth=true` 时，`trackingZeroAttempted`、`trackingZeroAck` 表示预检清零，导出时收录为 `preflightTrackingZero.attempted` 和 `preflightTrackingZero.ack`。`result.startAck`、`result.raZeroAck`、`result.decZeroAck` 为本次启动和停止回执。`commandIntervalMs` 取启动与首次停止写入之间的单调时间差。`reason=limit` 表示到时，`lease` 表示心跳中断，`unconfirmed` 表示关键回执不全，`recheck_failed` 表示复测缺失或停后计数变化。

导出 `scenario=sidereal_north`。`changes` 按初始与清零后的实际采样间隔计算，含等待开始的时间。`postChanges` 比较清零后两组读数。`estimatedRaArcsecPerSec` 以 `changes[0].deltaArcsec × 1000 / result.commandIntervalMs` 估算，缺少必要样本、回执或正时长时省略。`targetArcsecPerSec` 是目标值。`observation.movement` 与 `observation.stop` 由用户填写。

## v0.6.7 Android Jog 日志

初始版本读取出错时，`jog.firmwareIssue` 给出 `axis`（RA 或 DEC）、`elapsedMs` 及 `kind`（`timeout`、`connection_lost`、`cancelled` 或 `exchange_failed`）。耗时只涵盖该轴本次版本查询。`connection_lost` 对应读取时提前到达流末尾，其余未分类错误保留为 `exchange_failed`。固件不符仍用 `reason=mismatch`。点动按键后的二次查询沿用原有处理。

Jog 在分享的 JSON 中添加 `startedAtUtc`，对应 `armedAt` 毫秒时间的 ISO 8601 UTC 表示。位置、帧时间及现场选择均保留。`/share` 继续由本机 WebView 在用户点击时拦截。Jog 改为分享[带时间戳的附件](ANDROID.md#蓝牙分享验收文件)，未新增网络接口。

## v0.6.6 Android Jog

沿用下方的单个认证 WebSocket。`action=tracking_zero` 要求本轮 `acceptTrackingZero=true` 及 `clear`、`power`、`exclusive`、`stationary` 全为真，禁止点动授权、非零档位与方向。`arm` 也拒绝跟踪清零授权。代次、序号和新鲜度沿用点动规则。只有用户点击并确认才建立设备连接。

- `trackingZero=true` 时经历 checking、zeroing、measuring、observing、sampling，最终为 done、locked 或 fault。`observing` 的 `remainingMs` 为距复测的时间。`stop`、B 键、中断及关闭会话取消剩余流程。
- `trackingZeroAttempted` 与 `trackingZeroAck` 均按 RA、DEC 排列。`before`、`after`、`followUp` 为清零前、双轴回执后及复测位置。`changes` 比较前两组，`postChanges` 比较后两组，`encoder` 以两轴复测差为准。样本缺失的轴返回 null，汇总为 unknown。`done` 仍可能缺失测量。
- 清零日志的 `scenario` 为 `tracking_zero`，`observation.stillness` 是人工选择的 unknown、stationarySeen 或 continued。点动继续使用 `jog_once`。两者均保留 `motion=UNKNOWN`、版本、时间戳与原始帧。摘要绘制异常时仍能导出原始 JSON。

## v0.6.5 Android Jog

Jog 只接受通过 Host、Origin、启动密钥和会话校验的本地 WebSocket。REST 只开放配置和常亮偏好。会话断开时撤销控制。服务端推送 `appVersion` 与 `jog`，完成后可在本机查看一轮报告。

- `arm` 指定整数 `rate` 1～9。现场清单下方一次确认同时声明 `clear`、`power`、`exclusive`、`stationary` 和 `acceptMotion`，后端逐项校验。预检前清除上一轮读数。`start` 只允许就绪期内新按下的 ra+、ra-、dec+ 或 dec-。`hold` 只能续期同一方向。两者均禁止另选档位。请求校验代次、递增序号和 250 ms 新鲜度。`release` 和 `stop` 始终可请求结束。Android 可直接通知 Go 撤销输入。
- `phase` 依次涉及 locked、checking、ready、starting、held、stopping、measuring、done，启动或停止回执不完整时为 fault。`remainingMs` 对应 15 秒就绪窗口或从按下起 10 秒上限。500 ms 租约只维持输入。`reason` 记录结束原因。`armedAt`、`pressedAt`、`stopRequestedAt` 为确认受理、按下、请求停止的 Unix 毫秒时间，未发生时可省略。
- `versions`、`preflight`、`before`、`after`、`changes` 按 RA、DEC 排列。位置为 `{count,at}`。`changes` 沿用位置比较字段，含 `deltaCounts`、`intervalMs`、`deltaArcsec` 及区间平均值。缺值或无法比较时为 null。`positionIssue` 为 before 或 after 时指出读数失败阶段。后读失败保留已取得的回执与样本。
- `result.attempted` 表示已开始尝试写非零帧。`startAck`、`raZeroAck`、`decZeroAck` 分别记录匹配结果。`startAt`、`zeroAt`、`endAt` 为开始启动写入、开始首轴零速写入及驱动结束的 Unix 毫秒时间。`commandIntervalMs` 用单调时钟计算前两者的间隔。`trace` 记录本轮实收发的 `{at,direction,hex}`，方向为 tx、echo、rx，时间为发送前或收到帧末字节时的 Unix 毫秒。按实际字节保留异常和残帧，回显须通过单独的协议校验。
- `communication` 以两轴版本回复标记 both_replied 或 unconfirmed。`acknowledgements` 为 not_sent、confirmed 或 unconfirmed，后两项针对启动和双轴零速。`encoder` 针对本次点动轴，取 changed、unchanged 或 unknown。`motion` 始终为 UNKNOWN。用户导出 `scenario=jog_once` 时附带 `observation.movement` 和 `observation.stop`，均来自现场手动选择，默认 unknown。详见[报文与时序](PROTOCOL.md#v065-档位与位置)。

## Jog v0.7.1 模拟偏好

已认证的 GET /api/v1/config 可能返回 lab 对象。Jog 可在 POST /api/v1/config 的 language、theme 旁附带该对象。省略时沿用已保存值。

```json
{"language":"zh","theme":"night","lab":{"mode":"sidereal","south":false,"multiplier":1,"seconds":30}}
```

mode 允许 sidereal、solar、lunar、custom。倍率范围为 0.1 至 2，seconds 允许 30、60、300、600、1800 或 0（持续模拟）。配置不包含控制权、运动状态或报文。修改配置不会启动会话。模拟状态与日志只在当前前端会话内。

## v0.7.2 北半球分档与统计

arm_sidereal 可带 seconds，省略或 0 沿用 30 秒。v0.7.3 接受 30、60、120、300。启动和续租均使用准备时锁定的档位。60、120、300 秒档在启动发送后 0.5 秒首次采样，每 5 秒依次查 RA、DEC，停止后随完整日志返回。30 秒档沿用原流程。

- result.startAt、startAckAt、zeroAt、raZeroAckAt、decZeroAt、decZeroAckAt 分别为主机请求启动、启动回执、RA 清零、RA 回执、DEC 清零、DEC 回执时间。trace 记录实际套接字边界。时间戳为 Unix 毫秒。commandIntervalMs 使用单调时钟。
- result.trackingSamples 包含轴、requestAt、sampleAt、elapsedMs、count。sampleAt 为主机收到并解析回复的时间。elapsedMs 相对启动请求。trackingStats.positions 只取清零前数据。expectedCount 从初值按 RA 15.041067″/s、DEC 0 外推并处理 24 位回绕，actualCount 为编码器值，errorArcsec 为实测减理论。
- 从首秒后至少三个 RA 点最小二乘拟合位移与时间。斜率为 steadyArcsecPerSec，拟合零位交点给出 estimatedStartupMs，指令区间减去该值为 estimatedMotionMs。斜率非正、交点在区间外或样本不足时省略相应估算。通信延迟、起停瞬态及编码器量化均影响估算。光学跟踪精度需独立观测。


### v0.7.3 停止确认

- result.zeroAttempts 按 RA、DEC 顺序记录恒星跟踪停止的写入尝试数，含重试。各轴回执按其零速回显独立确认。超时前收到有效的另一轴回执时也会记录。采样出错仍在 sampleFault 中保留。
- powerCycleRequired 表示停止未确认或安全记录未能清除。WebSocket 重连沿用锁定。服务器重启时读取同一应用目录下的持久记录。
- 本地已认证控制连接可发送 recover_power_cycle，须使用当前 generation、有效 seq 和 sentAt，显式确认 powerCycled=true 及 stationary=true。界面要求先实际切断赤道仪电源，恢复后检查双轴静止、跟踪关闭。该操作只解除应用锁定。

### v0.7.4 短测速率与日志

仅 `arm_sidereal` 可选 `rateProfile`，省略沿用 Original，其他合法值为 Calibration A、Calibration B、Calibration C。禁止传寄存器值。启动、续租不能改档，停止优先。四档均在 0.5 秒起每 5 秒依次采两轴。

日志沿用 `scenario=sidereal_north`。实机 source 为 skyportal，内存测试端标记 simulation。保留 result、trace、trackingStats、estimatedRaArcsecPerSec。完整 TX 确认后报告 rateWordHex 和 rateWordDecimal。trackingSamples 中 requestAt、sampleAt 是请求和回复的 Unix 毫秒，elapsedMs 是自启动起的单调时间差，rttMs 为往返耗时。communicationLatency 对比三种时间基准。sampleCount 只计稳态 RA 拟合点。详见[统计定义](PROTOCOL.md#v074-恒星校准)。

stopRequestedAt 取首个停止请求（含驱动自身故障），firstStopTxAt 取预检后首条完整停止 TX，raZeroAckAt 和 decZeroAckAt 取各自匹配的 ACK，stopVerificationCompletedAt 取停后第二对位置读完时刻。未发生的事件不补造时间。完成复测仍须检查 postChanges。v0.7.1～0.7.3 缺省速率名的日志按 Original 显示，缺少新字段的记录只供对照。

### v0.7.5

通过 Jog 的认证 WebSocket 发送 `action=diagnose`，使用当前 generation、递增 seq 和新鲜 sentAt。stationary、trackingOff、exclusive 均须为 true，rounds 取 100 / 300 / 1000，intervalMs 取 500 / 1000 / 2000，axes 取 RA / DEC / both。禁止携带动作参数或和运动重叠。stop 取消当前只读流程。diagnostics 返回汇总计数，结束时附加 rows。[诊断字段](COMMUNICATION_DIAGNOSTICS.md)

sidereal_north 新增 [transactions 与 stopAttempts](AUX_TRANSACTION_MODEL.md)、timeoutReason、faultReason、lateAckCount、ambiguousAckCount、unmatchedFrameCount、各次发送及回执时标。首次清零的 TX 和回显取首个尝试。ACK 是实际被接受的回执。起停流程证据不足时检查 result 及原始 trace。trackingStats 增加 measurementQuality、robustArcsecPerSec、robustFitRmsArcsec、robustRateErrorArcsecPerSec、fitSensitivityArcsecPerSec 和 [RTT 分布](TRACKING_CALIBRATION.md)。旧字段保留。

### v0.7.6

诊断可传 timeoutMs，选项为 800、1500、3000、5000，省略时用 3000。导出附加 schemaVersion 2、完整回复率、晚到与无回复计数、RTT 汇总和缓冲残片。保留原字段，老报告的 timeout 用历史的 400 ms 口径解析。[通信诊断字段和区间](COMMUNICATION_DIAGNOSTICS.md)

trackingStats 另返回 highRttRatio、validSampleCount、withoutHighRtt 与 recommendationEligible。[跟踪统计定义](TRACKING_CALIBRATION.md)

### v0.7.7

只读诊断 rounds 新增 3000。WebSocket 发布实时状态和计数，最终明细通过 `GET /api/v1/diagnostic-report?format=json&armedAt=...` 获取，format 也可为 csv。请求使用当前 Jog 会话的 Bearer token，armedAt 必须与已结束的诊断一致。JSON schemaVersion 3 逐行标明连接代次和类型。CSV 用 recordType 区分原查询、验证、补测、事件和尝试。详情见 [通信诊断](COMMUNICATION_DIAGNOSTICS.md)。
