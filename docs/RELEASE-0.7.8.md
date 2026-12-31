# AstroController v0.7.8 开发报告

基线为 v0.7.7（`c619481`）。本版处理恒星短测停止事务和双轴编码器复测。[停止设计和字段](SAFE_STOP_VERIFICATION.md)

## 现场证据

更新清单给出了 v0.7.7 的两种场景。开发机的项目目录、用户目录与临时目录均未找到 `AstroController_20261231_151224_475_sidereal_north.txt` 和 `AstroController_20261231_151509_571_sidereal_north.txt`。两项回归使用根据清单摘要构造的离线帧和时间。原始实机日志仍待归档。

- Case A 在 16.287 s 手动停机。模拟采用 RA、DEC、重试 RA 的 +0、+501、+2501 ms 写入，以及 +2840 ms 合并的迟到回复。两次 RA 清零前后都没有用来为重试建立锚点的早到回显，RA 仍歧义。DEC 的 2338 ms RTT 记为迟到。组合停止结论为未确认，无位置复测授权。实机机械观察未知。
- Case B 为 29.843 s 自动限时。模拟得到 RA ACK 43 ms、DEC ACK 25 ms，双轴确认 68 ms，均可归属，零重试。用户摘要记录 RA 3103 → 8871 → 8871、DEC 0 → 0 → 0，约 5 s 复测无净变化。v0.7.8 五阶段验证另有注入时钟测试。
- 清单记录 v0.7.7 的双轴 3000 轮诊断完成 6000 个逻辑查询，10 次自动重连全部恢复。开发机缺少对应新增原始文件，历史归档照原样保存。

## 调度与复测

一个运动连接、一个读者和串行写入。正常清零保留 RA 后 DEC，启动 ACK 超时保留已有连续清零。120 ms 写、300 ms 启动 ACK、500 ms 租约、每次 RA 500 ms、DEC 2000 ms，停止阶段总截止 3000 ms、每轴最多两次。双轴回执确认后才观察编码器，按首个双轴位置及约 1、3、5、10 秒各读取两轴。需要读取的新鲜回复缺失，或记录到任何计数变化，均保持断电锁定。等价零速 ACK 的可用条件见[事务模型](SAFE_STOP_VERIFICATION.md#发送与归属)。

现场仍需有人值守并可立即独立物理断电。TCP 队头阻塞可延迟停止命令到达设备。待 Retroid 实机验收按 [Android 步骤](ANDROID.md)进行。

## 验证结果与产物

- Go 模块验证和 vet 通过。Go 常规及 race 分别通过 272 项（各 88 个顶层测试）。Python 12 项及 Node 6 项通过。
- 完整 Playwright 首轮通过 48 项。修复窄屏布局后，STOP 按钮及开始按钮的未通过用例在原视口断言下复测通过，共 49 个配置用例均有通过记录。
- Android JVM 10 项通过，APK 包名 `org.astrocontroller.demo.jog`、版本 `0.7.8-jog`、versionCode 25。已核对 arm64-v8a 和 x86_64 中当前源码 Jog 资源、APK 16 KiB 对齐及既有签名。证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`。
- Windows x64 交叉构建成功，原生运行待验。Linux x64 成品通过 Jog 回环启动、会话密钥和 SIGTERM 清理检查。自动化均使用模拟或回环设备。

| 平台 | 文件（`dist/`） | 字节 | SHA-256 |
|---|---|---:|---|
| Android | `AstroController-jog-debug.apk` | 17,980,027 | `edeca2066cd355168af2d70a3e9d09d88811f7213d31db2054146f357e030ac7` |
| Windows x64 | `AstroController.exe` | 11,901,440 | `ec706152d2c3d2165e0c8333222448d67ca27bbdd4eea19e4ed22023c5e1c465` |
| Linux x64 | `astrocontroller` | 11,723,531 | `73818e60790a13bab97fa6d7a12295e4ee88aa2d3a00482bf64d7146395afb8e` |

五份产物均通过 `sha256sum -c SHA256SUMS`。本地标签 `v0.7.8` 指向包含本文的发布提交。

## 实现入口

| 用途 | 源码 |
|---|---|
| 轴级等价 ACK 归属 | [drivers/celestron/transactions.go 第 252 行](../drivers/celestron/transactions.go#L252) |
| 单连接停止调度与软截止 | [drivers/celestron/tracking_stop.go 第 103 行](../drivers/celestron/tracking_stop.go#L103) |
| 双轴观察状态机 | [core/safety/stop_verification.go 第 57 行](../core/safety/stop_verification.go#L57) |
| 停止状态报告 | [server/jog.go 第 188 行](../server/jog.go#L188) |
| 三端共用界面 | [web/jog/jog.js 第 333 行](../web/jog/jog.js#L333) |
| Case A 与 Case B 合成回归 | [drivers/celestron/stop_evidence_test.go 第 46 行](../drivers/celestron/stop_evidence_test.go#L46) |
