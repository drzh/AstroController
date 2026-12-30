
# Task

实机测试日志已上传/home/celaeno/script/AstroController/tmp

# AstroController v0.7.5 开发任务

## 1. 开发基线

基于当前 AstroController v0.7.4 继续开发 v0.7.5。

项目目录：

`/home/celaeno/script/AstroController`

硬件环境：

- Celestron CG-5 Advanced GT
- RA/DEC Motor Controller Firmware 5.07
- SkyPortal Wi-Fi
- 自制 AUX 电阻转接器
- 不连接 NexStar+ 手柄
- Android Retroid
- SkyPortal TCP 1.2.3.4:2000

开始前检查 git status、commit、tag、现有测试及实机验收记录。保留已有用户修改，不覆盖未提交文件。

## 2. 本次实机测试证据

v0.7.4 第一轮实机测试：

| 项目 | B 第一次 | B 第二次 | C |
|---|---:|---:|---:|
| Rate Word | 0x003C29 | 0x003C29 | 0x003C2A |
| 指令间隔 | 0.301s | 35.982s | 59.805s |
| Start ACK | 未确认 | 成功 | 成功 |
| RA Zero ACK | 未确认 | 成功 | 成功 |
| DEC Zero ACK | 成功 | 成功 | 成功 |
| Post-stop RA Drift | 未知 | 0 | 0 |
| Post-stop DEC Drift | 未知 | 0 | 0 |
| 结束原因 | stop unconfirmed | sample_failed | limit |

在现有日志目录中定位这三份 v0.7.4 实机 JSON，归档并写入 ACCEPTANCE.md。

如果文件尚未进入仓库，不得伪造原始日志。明确报告缺失文件。

### 校准数据

目标恒星速率：15.041067 arcsec/s。

Original 0x003BB7：

- 实测稳态速率：14.929440 arcsec/s
- 相对误差：约 -0.742%

Calibration B：

- Request fit：15.0492620983
- Midpoint fit：15.0411523721
- Response fit：15.0330343593
- Mean RTT：40.6ms
- Max RTT：81ms
- Response fit RMS：0.122479 arcsec

Calibration C：

- Request fit：15.0493231150
- Midpoint fit：15.0374722754
- Response fit：15.0256006751
- Mean RTT：45.04ms
- Max RTT：189ms
- Response fit RMS：0.467183 arcsec

B 暂时作为首选校准候选值，C 作为备选值，但不得宣布最终校准通过。

## 3. P0：修复启动与停止 ACK 交错问题

检查 AUX transport、TCP frame parser、transaction manager、tracking controller、stop state machine 的现有实现。

必须理解以下实机故障：

RA 启动：

`3b06201006003c295f`

RA 停止：

`3b06201006000000c4`

两者 ACK 内容相同：

`3b0410200601c5`

启动 ACK 超时后发送停止指令，随后启动 ACK、停止 Echo 和停止 ACK 可能在同一 TCP read 中到达。

因此不能仅依据 source、destination、command 和 ACK payload 判断停止成功。

要求：

1. 正确处理 TCP fragmentation、coalescing、partial frame、multiple frames。
2. 按实际接收顺序处理完整 AUX 帧。
3. Echo 与 ACK 分别处理。
4. 增加本地 transaction ID、generation、request type、request payload、TX timestamp、Echo timestamp、ACK timestamp。
5. 明确区分 START、ZERO、POSITION、VERSION 事务。
6. 超时事务保留必要的关联信息，防止迟到 ACK 被错误匹配。
7. 不得将同一个 ACK 同时用于确认两个事务。
8. 不得仅依赖本地 transaction ID 或 Echo 就声称已经消除协议层 ACK 歧义。
9. 如果无法可靠确定 ACK 属于哪次请求，记录 ambiguous ACK，保持安全故障状态。
10. 不允许通过忽略旧 ACK、清空缓冲区或无条件接受下一 ACK 来伪造停止确认。
11. 检查现有停止重试是否覆盖尚未处理的有效 ACK。
12. 每次重试保留独立记录，不覆盖第一次停止尝试。

优先保证安全停止，而不是追求测试通过率。

## 4. P0：停止状态机及安全机制

保留并完善：

- RA ZERO
- DEC ZERO
- bounded stop retry
- 双轴 ACK 检查
- 停止后编码器复测
- fault latch
- physical power-off requirement

要求：

- B 键及屏幕 STOP 始终优先于普通采样。
- 启动超时立即进入现有安全停止流程。
- 不得等待普通查询完成才处理 STOP。
- 不得因 RA ACK 超时而无限推迟 DEC 停止指令。
- 停止开始后禁止任何新的非零速率命令。
- 不允许自动恢复跟踪。
- 不允许通过重新连接自动解除未确认停止的故障锁定。
- 不得扩大实机运动范围。
- 不得放宽原有停止时限来掩盖通信问题。

停止后编码器静止是额外证据，不能代替协议 ACK，也不能证明物理设备绝对安全。

如果停止无法确认，明确提示用户物理断电。

## 5. P0：完整时间戳和故障记录

检查并完善以下字段：

- stopRequestedAt
- firstStopTxAt
- startTxAt
- startEchoAt
- startAckAt
- raZeroTxAt
- raZeroEchoAt
- raZeroAckAt
- decZeroTxAt
- decZeroEchoAt
- decZeroAckAt
- stopVerificationCompletedAt

新增或完善：

- transactionId
- transactionGeneration
- transactionType
- transactionStatus
- lateAckCount
- ambiguousAckCount
- unmatchedFrameCount
- stopAttempts
- timeoutReason
- faultReason
- stopLatencyMs

使用 monotonic clock 计算持续时间，同时保留 UTC 时间用于日志分析。

区分：

- 未收到 ACK
- ACK 延迟
- ACK 归属不明确
- 采样超时
- TCP 断开
- 停止验证失败

保持旧版 JSON 字段兼容，不删除已有日志字段。

## 6. P1：通信超时策略

分析当前启动、位置采样和停止超时的实际代码路径。

实机观察：

- START 约300ms触发超时，相关回复约451ms到达。
- DEC 查询约401ms触发超时，回复约614ms到达。
- 正常查询 RTT 通常约20–80ms。
- C 测试中出现189ms RTT。

要求：

- 分离 START timeout、POSITION timeout、STOP timeout。
- 将超时配置集中管理。
- 不得简单统一增大所有超时。
- 不得因为普通采样等待而阻塞 STOP。
- 不得自动重发非零跟踪启动指令。
- 本版本默认保持保守的采样故障停止策略。
- 如果建议调整超时，必须给出代码依据、风险分析及离线测试证据。
- 所有等待、重试及恢复过程必须有明确上限。

## 7. P1：校准测量算法改进

保留现有：

- Request timestamp fit
- Midpoint timestamp fit
- Response timestamp fit
- Original OLS fit
- Startup offset
- Cumulative error
- RA wrap handling

新增：

- RTT median
- RTT P95
- RTT P99
- RTT maximum
- RTT jitter
- High RTT sample count
- Robust regression
- Robust fit RMS
- Robust rate error
- Fit sensitivity to timestamp basis
- Measurement quality indicator

稳健回归可以采用 Huber 或 Theil-Sen 等合理方法，优先使用现有依赖或轻量实现。

要求：

- 原始样本必须完整保留。
- 不得静默删除异常采样点。
- 标记高 RTT 样本并记录判断依据。
- 分别输出原始拟合与稳健拟合结果。
- 不得把 midpoint 当成真实电机采样时间。
- 样本不足时明确显示结果不可靠。
- 不得仅因稳健拟合结果更接近理论速率就选择该结果。
- 说明不同时间基准下结果的敏感性，不将其误称为严格统计置信区间。

增加针对以下场景的离线测试：

- 固定通信延迟
- 随机 RTT jitter
- 189ms RTT spike
- 614ms late response
- 缺失采样
- RA encoder wrap
- 启动延迟
- 不同真实跟踪速率
- 样本不足

特别验证 Calibration C 在50.690秒出现 -2.392 arcsec 误差、下一次恢复到 -0.569 arcsec 的情况。

## 8. P1：增加只读通信诊断模式

新增 Communication Diagnostics / 通信诊断功能。

目的：在不驱动电机的条件下，测试 SkyPortal、AUX 和 Android 通信链路。

支持：

- 100次查询
- 300次查询
- 1000次查询
- 500ms、1000ms、2000ms 查询间隔
- RA only
- DEC only
- RA + DEC

允许发送的命令仅限经过源码和协议确认的只读查询：

- MC_GET_POSITION
- MC_GET_VER（可选）

严禁发送：

- 非零 tracking rate
- Slew
- GoTo
- 其他运动或配置修改指令

进入诊断模式前要求跟踪关闭、没有未完成运动事务、没有未解除的停止故障，并由用户确认设备处于静止状态。

诊断模式本身不发送运动指令，也不能作为紧急停止功能的替代。

诊断期间：

- 禁用运动启动功能。
- 保留现有紧急停止能力。
- 允许随时取消诊断。
- 查询串行执行，禁止请求堆积。
- 记录每次 TX、Echo、RX、RTT、timeout。
- 统计成功率、超时率、迟到回复率。
- 记录 RA/DEC 编码器变化。
- 如果检测到非预期编码器移动，立即终止诊断并提示用户检查设备。
- 不允许自动恢复跟踪。

支持导出 JSON 和 CSV。

默认配置：RA + DEC、100轮、1000ms间隔。

增加中英文 UI，并适配 Retroid 屏幕和手柄操作。

## 9. 校准速率白名单

保留 v0.7.4 的四个速率：

| Profile | Rate Word | Decimal |
|---|---|---:|
| Original | 0x003BB7 | 15287 |
| Calibration A | 0x003C28 | 15400 |
| Calibration B | 0x003C29 | 15401 |
| Calibration C | 0x003C2A | 15402 |

要求：

- Original 继续作为默认值。
- B 标记为首选实验候选。
- C 标记为备选实验候选。
- A 保留。
- 不新增其他速率字。
- 不允许任意速率输入。
- 不自动应用校准值。
- 不增加新的跟踪模式。

保留现有30/60/120/300秒选项，但 v0.7.5 首轮实机验收暂时只使用30秒和60秒。120秒和300秒待通信安全验收后再测试。

## 10. 离线回归测试

必须覆盖：

1. 正常启动和停止。
2. START ACK 超时。
3. START ACK 在 STOP TX 后到达。
4. START ACK 与 STOP ACK 内容完全相同。
5. 多个 Echo 和 ACK 在同一个 TCP read 中到达。
6. TCP frame fragmentation。
7. TCP frame coalescing。
8. RA ZERO ACK 延迟。
9. DEC ZERO ACK 延迟。
10. RA ZERO ACK 缺失。
11. DEC ZERO ACK 缺失。
12. STOP retry 与迟到 ACK 交错。
13. 重复 ACK。
14. 无法区分 ACK 归属。
15. 采样超时后迟到 POSITION response。
16. STOP 过程中出现 POSITION response。
17. 用户在采样等待期间按 B。
18. 用户在启动等待期间按 B。
19. TCP disconnect。
20. 故障后禁止重新启动。
21. 重连后禁止自动恢复。
22. 停止后编码器继续移动。
23. 诊断模式取消。
24. 诊断模式查询超时。
25. 诊断模式禁止发送运动指令。
26. 原始校准日志兼容性。
27. RTT spike 对拟合结果的影响。
28. 旧 generation 的 ACK 不得污染新事务。

对于 ACK 无法可靠归属的场景，正确测试结果应当是保持故障锁定，而不是强行判定停止成功。

使用 mock transport 或 simulator 重现本次三份实机日志中的关键帧序列。

## 11. 文档更新

更新现有：

- README.md
- CHANGELOG.md
- docs/ANDROID.md
- docs/ACCEPTANCE.md

如有必要新增：

- docs/AUX_TRANSACTION_MODEL.md
- docs/COMMUNICATION_DIAGNOSTICS.md
- docs/TRACKING_CALIBRATION.md

明确记录：

- v0.7.4 实机故障证据。
- ACK 歧义产生原因。
- 已确认问题与尚未确认的根本原因。
- v0.7.5 修改内容。
- 安全限制。
- 校准算法的测量不确定性。
- 通信诊断操作方法。
- 后续实机验收流程。

不得将离线测试通过描述为实机验收通过。

## 12. 构建与交付

执行项目已有的完整测试流程，包括适用的：

- Go tests
- Go race tests
- go vet
- Android unit tests
- Playwright/UI tests
- PCAP replay tests
- AUX transaction regression tests

保持原有 APK 签名方式及安装升级兼容性。

生成：

`dist/AstroController-jog-debug.apk`

要求：

- VersionName：0.7.5-jog
- VersionCode：在当前实际值基础上递增
- 保留 arm64-v8a 和 x86_64 支持
- 输出 APK 文件大小
- 输出 SHA256
- 检查 APK manifest 和签名信息

所有必要测试通过后：

- 创建 git commit。
- 创建 tag v0.7.5。
- 不覆盖已有 tag。
- 不执行 git push。
- 检查最终 git status。

如果存在无法解决的测试失败，不得声称发布完成。

## 13. 禁止事项

本次任务不得：

- 连接或操作真实赤道仪。
- 自动执行实机测试。
- 增加 GoTo。
- 增加连续跟踪。
- 增加无人值守跟踪。
- 增加自动恢复跟踪。
- 修改默认恒星速率。
- 解除现有安全限制。
- 修改远程仓库。
- 开始 v0.7.6 开发。

## 14. 最终报告

完成后提供：

1. 当前版本和 commit。
2. 修改的源码文件及关键行号。
3. v0.7.4 故障根本原因分析。
4. ACK 歧义处理机制。
5. 无法可靠消除的协议限制。
6. 停止安全机制变化。
7. 通信诊断功能操作方法。
8. 校准算法变化。
9. 所有测试通过/失败数量。
10. APK 路径、大小、版本、SHA256。
11. Git tag 和工作区状态。
12. 下一轮实机测试的具体操作步骤。
13. 未解决问题及风险。

直接执行源码分析、实现、测试、构建和文档更新，不要只输出开发计划。

完成 v0.7.5 后停止，等待用户进行实机验收。