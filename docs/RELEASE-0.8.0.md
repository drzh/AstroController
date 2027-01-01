# AstroController v0.8.0 开发报告

从 v0.7.9（`c175605`）开发。三端 Jog 共用同一停止与复查策略。

- [v0.7.9 用户现场摘要与数据来源](ACCEPTANCE.md#v079-用户现场摘要)
- [TCP/AUX 审计、严格策略与停止后恢复](TRACKING_RECOVERY.md)
- [滚动通信监测及报告字段](COMMUNICATION_HEALTH.md)
- [校准统计及候选策略](TRACKING_CALIBRATION.md)
- [3600 秒离线模拟与实机时长限制](LONG_DURATION_TRACKING.md)
- [Retroid 安装及现场步骤](ANDROID.md)

合成 Case A 使用 299.878 秒运行、73 ms 停止确认和 5 秒 DEC 检查失败的用户摘要。原始基线保留，新连接仅查位置并重做五阶段。Case B 在内存套接字模拟 4085 ms 的位置回复和两轴停止回执同批到达。严格模式在约 3000 ms 的读取期限触发停止，晚到的位置数据不进入该轮拟合。还覆盖拨号和恢复预算、五次耗尽、代次数据不符、计数跨零运动和用户取消。合成回归记录为离线证据。

真实设备运行时保持严格停止策略。独立急停与 TCP 队头阻塞风险仍需现场处理。3600 秒是在离线模型用注入时间验证。真实恢复、Win 原生联调、Retroid 蓝牙和实拍跟踪待验。


## 验证与产物

- Go 模块校验与 vet 通过。Go 常规及 race 各 289 项（各 98 个顶层测试）。Python 12 项、Node 8 项通过。
- 最终源码完整 Playwright 回归 52 项通过。含 30/60 秒停机、完整五阶段复查、真实时间的读取取消、断电锁以及新位置连接与窄屏 STOP。
- 内存套接字模拟 4085 ms 长延迟及局部 AUX 帧。回环模拟进程在恢复中异常退出后，重启仍读取 `incomplete` 记录且保留断电锁。Linux x64 成品完成回环会话、文件导入、重启和导出检查。Windows x64 交叉构建成功，原生运行待验。
- Android JVM 11 项通过。APK 为 `org.astrocontroller.demo.jog`、`0.8.0-jog`、versionCode 27。两个 ABI（arm64-v8a、x86_64）的嵌入资源、16 KiB 对齐和签名检查通过。签名证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`。

| 平台 | 文件（`dist/`） | 字节 | SHA-256 |
|---|---|---:|---|
| Android | `AstroController-jog-debug.apk` | 18,375,323 | `c45bc4a8187df11a1dcba44748ed8e627a1841a3d116cf449903c420a69ec896` |
| Windows x64 | `AstroController.exe` | 12,183,552 | `bee1f5bdd5b38cf08af8b94797a7fd95aee8ce2fafce0fdccf57b26d146a35ed` |
| Linux x64 | `astrocontroller` | 11,976,132 | `8c4694b9c473abd07b8d3f36f6a2ee8c9704d653a793895dccb0d6185ee17c83` |

五份产物通过 `sha256sum -c SHA256SUMS`。本地标签 `v0.8.0` 指向含本报告的提交。

## 实现入口

| 功能 | 源码 |
|---|---|
| 通信健康快照 | [communication_health.go](../core/safety/communication_health.go#L89) |
| 串行运动采样与退出 | [sampling.go](../drivers/celestron/sampling.go#L47) |
| 停止后五阶段检查 | [stop_verification.go](../core/safety/stop_verification.go#L87) |
| 只读恢复预算与代次 | [stop_recovery.go](../core/safety/stop_recovery.go#L10) |
| 逐方法估计及误差 | [calibration_quality.go](../server/calibration_quality.go#L118) |
| 实机与模拟时长策略 | [jog.go](../core/mount/jog.go#L21) |
| 三端通信状态与界面 | [jog.js](../web/jog/jog.js#L360) |
