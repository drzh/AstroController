# AstroController v0.7.9 开发报告

基线为 v0.7.8（`1d01318`）。本版增加三端自动报告保存、历史导入导出及恒星校准计划。既有运动安全监督器继续负责全部实机入口。

- [v0.7.8 用户现场摘要及缺失原件](ACCEPTANCE.md#v078-用户现场摘要)
- [校准模型、测量质量、比较资格](CALIBRATION_LAB.md)
- [存储目录、写入失败与异常退出恢复](PERSISTENT_REPORTS.md)
- [停止安全机制](SAFE_STOP_VERIFICATION.md)和[Retroid 实机验收](ANDROID.md)

开发机使用本地回环与模拟设备。v0.7.9 的实机停止、三端持久化现场复核、蓝牙和光学跟踪待验。

## 验证与产物

- Go 模块验证及 vet 通过。Go 常规与 race 各 276 项（各 92 个顶层测试），报告存储服务变更后另测常规与 race。Python 12 项、Node 7 项、Android JVM 11 项通过。
- Playwright 的 51 个配置用例均通过。完整回归首轮有两项未通过，分别为桌面历史刷新与 Zero Check 超时。补上同标签页本地会话续用后，历史、紧凑界面和 Zero Check 原断言复测通过。校准计划验证了选择 300 秒与候选不会自行启动。
- 在内存对端的预检期间终止测试进程，重新启动后保留事件并显示 `incomplete`。Linux 成品通过回环会话、导入、进程重启、原始 JSON 和 CSV 检查。Windows x64 交叉构建通过，原生运行待验。
- APK `org.astrocontroller.demo.jog`，`0.7.9-jog`，versionCode 26。已核对 arm64-v8a 和 x86_64、两种 ABI 的 Jog 资源、16 KiB 对齐及同签名证书。证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`。

| 平台 | 文件（`dist/`） | 字节 | SHA-256 |
|---|---|---:|---|
| Android | `AstroController-jog-debug.apk` | 18,270,395 | `5dd9e270353c0afdc5cc18c37702dd6350659288ed7f63e92a4998f29bf7bd13` |
| Windows x64 | `AstroController.exe` | 12,121,600 | `fbbe3a632533012c6e46cbf93c70f06f64599fdcb79aa9b6e44a20fa2743ae3f` |
| Linux x64 | `astrocontroller` | 11,911,253 | `e85220be10867579ac0d06dbd3888c4320a8301b7b54cd645fffdc2e8d224f77` |

`dist/SHA256SUMS` 中的五份产物均通过校验。本地标签 `v0.7.9` 指向含本报告的提交。

## 实现入口

| 功能 | 源码 |
|---|---|
| 报告事件入队与文件写入 | [server/jog_reports.go](../server/jog_reports.go#L87) |
| 运动与诊断终态 | [core/safety/jog.go](../core/safety/jog.go#L346)、[core/safety/diagnostics.go](../core/safety/diagnostics.go#L133) |
| RTT 桶和校准质量 | [server/calibration_quality.go](../server/calibration_quality.go#L34) |
| 重复试验比较 | [web/jog/calibration.mjs](../web/jog/calibration.mjs#L74) |
| 校准计划和历史报告界面 | [web/jog/report-history.js](../web/jog/report-history.js#L27) |
