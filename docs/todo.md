# AstroController v0.7.8 — Safe Stop & Encoder Verification

## 1. 开发基线

项目目录：

`/home/celaeno/script/AstroController`

当前版本：

- v0.7.7
- Commit: `c619481`
- Tag: `v0.7.7`
- 工作区干净

首先检查 Git 状态、现有源码和验收文档。保留所有历史验收证据。

本版目标是提高长延迟情况下的停止事务可靠性，完善编码器静止验证，而不是增加新的运动模式。

## 2. 归档实机证据

查找并归档以下两份 v0.7.7 实机日志：

- `AstroController_20261231_151224_475_sidereal_north.txt`
- `AstroController_20261231_151509_571_sidereal_north.txt`

如果本地不存在，明确报告缺失，不得伪造日志。

### Case A：手动停止异常

- Original：`0x003BB7`
- 30秒模式，16.287秒时手动停止。
- START ACK：182 ms。
- 跟踪采样最大 RTT：99 ms。
- 以停止请求为时间零点：
  - 0 ms：发送 RA ZERO。
  - 501 ms：发送 DEC ZERO。
  - 2501 ms：再次发送 RA ZERO。
  - 2840 ms：收到 RA 和 DEC 回显及 ACK。
  - 3001 ms：进入故障锁定。
- RA ACK 被标记为 ambiguous。
- DEC ACK 被标记为 late，RTT 2338 ms。
- 两次 RA ZERO 的请求内容完全相同。
- 未完成停止后编码器复查。
- `powerCycleRequired=true`。
- 实际机械停止状态 UNKNOWN，用户无法通过肉眼观察缓慢的恒星跟踪运动。

### Case B：正常自动停止

- Original：`0x003BB7`
- 实际指令间隔：29.843秒。
- START ACK：45 ms。
- RA ZERO ACK：43 ms。
- DEC ZERO ACK：25 ms。
- 双轴停止确认：68 ms。
- RA 编码器：3103 → 8871 → 8871。
- DEC 编码器：0 → 0 → 0。
- 停止后约5秒复查，双轴变化量均为0。
- 无停止重试，无 ACK 歧义。
- phase=done，reason=limit。

将两种场景建立为独立的自动化回归测试。

保留此前 v0.7.7 的3000轮只读诊断验收结果：6000次逻辑查询全部完成，10次自动重连全部恢复成功。

## 3. P0：重新审计停止事务模型

重点检查以下文件及其实际调用链：

- `drivers/celestron/transactions.go`
- `drivers/celestron/tracking_stop.go`
- `drivers/celestron/sampling.go`
- `core/safety/`
- `server/jog.go`
- `web/jog/jog.js`

以实际源码路径为准。

明确区分：

1. START 与 ZERO 的 ACK 歧义。
2. 不同轴之间的 ACK。
3. 相同轴、相同命令、相同零速率 payload 的重复 ZERO。
4. 旧连接或旧运动周期遗留的 ACK。
5. 延迟回显、延迟 ACK、重复 ACK。
6. TCP 写入成功与电机实际执行之间的区别。

AUX 协议没有可直接用于事务匹配的线上事务 ID。本地 transactionId 和 generation 不能单独证明 ACK 的真实归属。

## 4. P0：相同 ZERO 指令的语义等价处理

研究并实现安全的 equivalent-zero ACK 分类。

如果多个未确认事务全部满足：

- 同一轴。
- 同一 AUX 命令。
- payload 全部为零速率。
- 属于同一停止周期。
- 没有可能混入未解决的 START 或其他非零运动事务。
- 没有旧周期 ACK 污染的合理可能性。

允许将收到的有效 ACK 标记为：

`equivalent_zero_ack`

该状态仅表示收到与等价零速率事务集合相容的 ACK，不表示所有重试均已执行，也不直接证明机械停止。

禁止：

- 将 START/ZERO 歧义直接转换为成功。
- 将旧连接 ACK 自动归属于新事务。
- 重复使用同一个 ACK 确认多个独立事务。
- 因为 payload 相同而忽略旧事务污染。
- 因收到 equivalent-zero ACK 就自动解除故障锁定。

如果无法排除其他可能来源，继续标记为 ambiguous。

## 5. P0：停止指令优先级

审计当前 RA ZERO 等待导致 DEC ZERO 延后501 ms 的原因。

目标：

- B 键停止、自动限时停止、前台租约失效及故障停止进入最高优先级。
- 立即取消普通位置采样和排队的非必要读取。
- 在协议及驱动允许的前提下，尽快依次发送双轴 ZERO，而不是必须等待第一轴完整 ACK 才开始第二轴。
- 保持单一 TCP reader、受控 writer 和确定性的帧解析。
- 如果协议证据不足以支持双轴连续发送，则保留安全的串行方案，并明确报告原因。
- 停止请求之后不得发送任何非零运动指令。
- 保留现有有界停止重试机制，不进行无限重试。

不要通过多个无序 TCP reader 或多个并发运动控制连接解决问题。

不允许仅通过延长停止超时掩盖故障。

保留现有 START ACK 限时、前台租约、运动时限及停止安全截止时间。若需要调整内部事务调度，必须证明不会削弱原有安全边界。

## 6. P0：停止后编码器静止验证

在现有停止后约5秒复查基础上，增加可审计的多阶段静止验证。

建议验证时间点：

- 双轴停止 ACK 后立即读取位置。
- 约1秒。
- 约3秒。
- 约5秒。
- 约10秒。

使用实际请求和回复时间戳，不得把计划时间当作实际测量时间。

要求：

- RA、DEC 均需验证。
- 正确处理24位编码器跨零点。
- 默认严格检查零计数变化。
- 不得把读取失败当作零变化。
- 不得将缓存位置作为新的有效测量。
- 不得将不同连接代次的过期回复当作当前测量。
- 记录每次位置、变化量、RTT、实际采样间隔和验证结果。

停止确认存在歧义时，可在不延迟人工断电、不妨碍紧急停止且协议状态允许的前提下，进行额外的只读位置验证。

但必须保持故障锁定，不得因为编码器暂时静止就自动解除锁定。

停止安全截止时间与后续编码器观察窗口必须独立。不能因为需要等待10秒复查而延迟故障报警或物理断电提示。

## 7. P0：明确区分停止状态

建立清晰的状态及报告字段，具体命名可根据现有架构调整：

- `stop_requested`
- `zero_commands_written`
- `zero_ack_confirmed`
- `equivalent_zero_ack`
- `zero_ack_ambiguous`
- `encoder_verification_pending`
- `encoder_stationary_verified`
- `encoder_motion_detected`
- `stop_unconfirmed`
- `power_cycle_required`

分别记录：

- 停止请求时间。
- RA/DEC ZERO 写入时间。
- RA/DEC 回显时间。
- RA/DEC ACK 时间。
- ACK 归属可信程度。
- 停止确认耗时。
- 编码器静止验证耗时。
- 故障锁定状态。
- 人工机械观察结果。

不要将 ACK 已确认、编码器静止和实际机械停止混为一个字段。

人工观察未知时继续记录 UNKNOWN。

## 8. P0：故障锁定与人工断电

以下情况必须保持故障锁定：

- 停止安全截止时间内无法确认必要的停止事务。
- 存在 START/ZERO 歧义。
- 停止后编码器仍发生变化。
- 必要的位置验证失败。
- TCP 断开且运动停止状态未知。
- 发现可能影响停止安全的旧事务污染。

明确显示中英文提示：

“停止未确认，请立即物理断电。禁止继续运动。”

“Stop unconfirmed. Disconnect mount power immediately. Further motion is blocked.”

禁止自动恢复 Jog 或恒星跟踪。

禁止通过只读诊断重连成功自动清除运动故障。

保留原有重新上电及安全解锁流程，不增加绕过方式。

## 9. 保留 v0.7.7 只读通信恢复机制

完整保留：

- 3000轮诊断。
- 最多5次自动重连。
- 双轴位置验证。
- 跨连接编码器基线。
- 失败逻辑查询补测。
- JSON/CSV 流式导出。
- Android 蓝牙分享。
- Windows/Linux Jog 支持。

自动重连仍仅适用于静止只读诊断。

运动故障不得等待五次重连后才进入紧急停止处理。

## 10. 自动化测试

至少增加以下回归场景：

### 正常停止

- 双轴 ACK 正常返回。
- 30秒自动停止。
- 30秒模式手动 B 停止。
- 60秒自动停止。
- 停止后1/3/5/10秒编码器均静止。

### 延迟和歧义

- 精确重现 Case A 的2840 ms迟到回复。
- 精确重现 Case B 的68 ms停止确认。
- 相同 RA ZERO 重复发送，仅返回一个 ACK。
- 相同 RA ZERO 重复发送，返回多个 ACK。
- START/ZERO ACK 歧义。
- 上一个运动周期遗留 ZERO ACK。
- RA ACK 延迟、DEC ACK 正常。
- DEC ACK 延迟、RA ACK 正常。
- 回显与 ACK 分离、分片和合并。
- 停止截止时间后收到 ACK。

### 安全验证

- 停止后编码器继续变化。
- 停止后编码器跨零点。
- 停止后位置查询超时。
- 停止期间 TCP 断开。
- TCP 队头阻塞导致停止帧延迟。
- 长位置读取期间按 B。
- 长位置读取期间运动时限到期。
- 前台租约失效。
- 故障锁定后尝试重新启动运动。
- 故障锁定后只读重连成功，但不得自动解锁。
- 验证期间取消、退出及断开连接。
- 无后台 goroutine、socket 或定时器泄漏。

Case A 不得仅通过改变 ACK 分类就被强制判定为 PASS。

如果安全截止时间内仍无法可靠确认停止，预期结果应继续是故障锁定。

## 11. UI 与日志

Android、Windows、Linux 共用现有 Jog UI。

增加中英文停止状态显示：

- 正在发送停止指令。
- 等待双轴 ACK。
- 收到等价零速率 ACK。
- 正在验证编码器静止。
- 编码器静止已验证。
- 停止未确认。
- 需要物理断电。

显示双轴当前位置、停止后变化量及验证进度。

日志保留完整 AUX 原始帧、事务记录和时间戳。

保持旧版日志读取兼容性。

## 12. 本版禁止事项

- 不开发 GoTo。
- 不开放无人值守连续跟踪。
- 不增加新的运动模式。
- 不提高最大运动时间。
- 不修改默认恒星速率。
- 不自动选择 Candidate B/C。
- 不通过延长停止超时掩盖通信问题。
- 不自动恢复电机运动。
- 不降低故障锁定要求。
- 不进行真实硬件运动测试。
- 不开始 v0.7.9。

保留速率白名单：

- Original：`0x003BB7`，默认。
- Candidate A：`0x003C28`。
- Candidate B：`0x003C29`。
- Candidate C：`0x003C2A`。

## 13. 完整回归及构建

执行：

- `go mod verify`
- `go vet ./...`
- Go 全量测试。
- Go race 全量测试。
- Python 测试。
- Node 测试。
- Android JVM 测试。
- Playwright 全量测试。

保留实际测试数量和日志。不得通过放宽安全断言解决测试失败。

构建：

- `dist/AstroController-jog-debug.apk`
- `dist/AstroController.exe`
- `dist/astrocontroller`
- `dist/SHA256SUMS`

Android：

- VersionName：`0.7.8-jog`
- VersionCode：25
- 保持现有包名。
- 保持现有签名证书。
- 支持 arm64-v8a 和 x86_64。

检查 APK 签名、对齐、ABI、版本及 SHA-256。

Windows 完成交叉构建，Linux 完成回环启动检查。

## 14. 文档

更新：

- README 及中文版。
- CHANGELOG。
- `docs/ACCEPTANCE.md`
- `docs/ANDROID.md`
- `docs/AUX_TRANSACTION_MODEL.md`
- `docs/TRACKING_CALIBRATION.md`
- `docs/COMMUNICATION_DIAGNOSTICS.md`
- `docs/DESKTOP_JOG.md`

新增：

- `docs/SAFE_STOP_VERIFICATION.md`
- `docs/RELEASE-0.7.8.md`

明确说明：

软件停止确认不能替代独立的物理急停。SkyPortal Wi-Fi/TCP 长延迟和队头阻塞仍可能延迟停止指令到达电机控制器。

## 15. 提交与交付

全部必要测试通过后：

- 提交本地 Git commit。
- 创建 `v0.7.8` 标签。
- 确认工作区干净。
- 不推送远程仓库。

最终报告包含：

1. 停止事务模型审计结果。
2. Case A 和 Case B 的回归结果。
3. equivalent-zero ACK 的适用条件和限制。
4. 双轴停止指令调度方式。
5. 实际安全限时及重试参数。
6. 编码器验证状态机。
7. 关键源码路径及行号。
8. 全部测试结果。
9. 三平台产物及 SHA-256。
10. 尚未解决的安全风险。
11. Retroid 实机验收步骤。
12. Git commit 和 tag。

开发完成后停止，等待用户进行实机验收。