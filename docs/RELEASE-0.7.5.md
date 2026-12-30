# AstroController v0.7.5 开发报告

基线为 v0.7.4（bc80193）。本地发布标识 v0.7.5，提交号可通过 `git rev-parse 'v0.7.5^{commit}'` 查询。本轮没有用开发机连接真实赤道仪。v0.7.5 的实机通信、停机、蓝牙、校准和光学跟踪仍待现场验证。

## 结果与限制

四份 v0.7.4 现场文件见[原始记录与结论](ACCEPTANCE.md)。第一次 B 启动超时后旧程序跳过 RA 停止回执的关联。新程序保留未决启动，先停止，再按实际帧顺序识别迟到回执。严格配对也无法从协议中得到独立事务号。无法可靠归属时保持故障锁定，要求物理断电。未延长运动等待，未增加速率或自动恢复。[协议、重试与时标](AUX_TRANSACTION_MODEL.md)

默认 Original 不变，B 仅作为优先实验候选，C 备选。三组时基、稳健回归、RTT 分位数及测量质量见[实录复算](TRACKING_CALIBRATION.md)。首轮应先做[只读诊断](COMMUNICATION_DIAGNOSTICS.md)，确认正常后再按[现场验收步骤](ANDROID.md)测试 30、60 秒。暂停 120、300 秒测试。

## 关键源码行号

以下行号对应 v0.7.5 工作树。Android Kotlin 路径以 platform/android/app/src/main/java/org/astrocontroller/demo 为根。

| 文件 | 行 | 修改 |
|---|---|---|
| core/mount/jog.go | 35、61、82 | 采集时钟、停机耗时、代次 |
| core/mount/diagnostics.go | 6、10 | 只读接口与逐次记录 |
| core/safety/jog.go | 241、265、386、532 | 互斥、代次传递、启动超时故障 |
| core/safety/diagnostics.go | 31、91 | 授权、取消、串行调度及位移检查 |
| drivers/jog.go | 64、130 | 单调时标与诊断入口 |
| drivers/celestron/jog.go | 24、75、105 | 写时限，独立的跟踪和手动路径 |
| drivers/celestron/transactions.go | 12、59、100、228 | 时限、请求登记、帧关联、日志审计 |
| drivers/celestron/tracking_stop.go | 15、99 | 启动与清零交接、有界重试 |
| drivers/celestron/sampling.go | 15、42 | 采样中断及分类 |
| drivers/celestron/zero.go | 70 | 预检超时常量 |
| drivers/celestron/diagnostics.go | 16 | 只允许位置查询，迟到观察 |
| server/jog.go | 81、117 | 导出事务及故障 |
| server/tracking_stats.go | 84、197 | RTT 分布与稳健拟合 |
| server/server.go、package.json、package-lock.json | 20、3、3 | 版本 |
| web/jog/index.html、jog.css | 24、80、142 | 诊断入口与布局 |
| web/jog/jog.js | 7、147、622、791、804、814 | 双语、实验优先级、时间线与诊断导出 |
| web/jog/calibration.mjs | 14 | 排除时基敏感或通信异常的推荐记录 |
| platform/android/app/build.gradle | 14 | 版本及代码 |
| MainActivity.kt、JogReportProvider.kt、JogReports.kt | 71、22、19 | 诊断文件分享、MIME 和文件名 |
| core/safety/diagnostics_test.go、drivers/celestron/transactions_test.go | 1 起 | 互斥、报文模拟、故障与现场回放 |
| drivers/celestron/jog_test.go | 244 | 无法归属同载荷重试时不确认 |
| server/tracking_stats_test.go | 79 | 旧日志、尖峰、抖动与跨零 |
| tests/calibration.test.mjs、tests/jog.spec.js | 57、766 | 兼容性、控制器与导出 |
| platform/android/app/src/test/java/org/astrocontroller/demo/JogReportsTest.kt | 39 | 长文件和扩展名 |

## 安装包

- 路径为 `dist/AstroController-jog-debug.apk`，17,765,723 字节。
- 包名 org.astrocontroller.demo.jog，versionName 0.7.5-jog，versionCode 22。arm64-v8a 和 x86_64 的内嵌库、界面资源与本轮 AAR 和源码一致。
- APK SHA-256 为 `b0521c5037290a372f8e611dcd4ab3a98b9b0a565bf036edaa2672aa5cb569ea`。
- 签名证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`，沿用上版签名。覆盖安装尚未在 Retroid 上验证。

## 自动化结果

Linux 开发机离线执行，Go 模块校验和 go vet 通过。以下为修正断线分类后最终结果。

| 流程 | 通过 | 失败 |
|---|---:|---:|
| Go 常规（含子测试，71 个顶层） | 227 | 0 |
| Go race（含子测试，71 个顶层） | 227 | 0 |
| Python PCAP 解析与回放样例 | 7 | 0 |
| Node 日志兼容与推荐 | 4 | 0 |
| Android JVM 单测 | 9 | 0 |
| Playwright 桌面 Chrome，分四批 | 46 | 0 |

浏览器通过列表已和 7 个测试文件的全部用例核对。Linux 与 Windows 构建成功，dist 校验通过。内存设备重放 v0.7.4 的关键帧和顺序变体，包括分片、合并、迟到、重复、歧义、旧代次、丢失和重试。开发中断线发生在请求发送后、设置读取期限前的测试暴露状态分类错误，已修正并复测。通信诊断通过短时取消和故障注入验证。未在 Retroid 完整运行 100、300 或 1000 轮。
