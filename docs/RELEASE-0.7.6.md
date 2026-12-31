# AstroController v0.7.6 开发报告

基线为 `bb7a6c7`（v0.7.5）。九份 Android 诊断 JSON 已归档并核对。Windows 三份 CSV 和两条对应 TCP 流已独立复核。归档及复核边界见 [TCP 延迟报告](SKYPORTAL_TCP_LATENCY.md)。新的软件测试在内存连接和本地回环完成。

## 实际参数

| 操作 | v0.7.6 上限 |
|---|---:|
| 静止诊断单次读取 | 默认 3000 ms，可选 800、1500、5000 ms |
| 通用版本及位置读取 | 3000 ms |
| 按 A 后的启动前版本复核 | 250 ms |
| 跟踪中位置读取 | 3000 ms，受试验截止与停止信号约束 |
| 启动 ACK / 前台租约 | 300 / 500 ms |
| 跟踪 RA / DEC 清零 ACK | 500 / 2000 ms，每轴最多两次 |

跟踪采样每 5 秒计划一次。遇到在途查询时跳过过期轮次。长读可取消，归还同一个缓冲区后由唯一读者处理清零回执。可区分软件停止请求、本地 TCP 写入、可信回执和复测读数。失联及协议歧义仍可能使运动状态未知。停机帧会受到 TCP 队头阻塞影响，实机上须保留立即物理断电能力。详见 [AUX 事务与停止确认](AUX_TRANSACTION_MODEL.md)。

## 源码位置

| 路径 | 行号 | 内容 |
|---|---:|---|
| drivers/celestron/transactions.go | 12 | 读取与运动时限，迟到事务 |
| drivers/celestron/sampling.go | 45 | 串行采样、到期与停止解耦、跳过过期轮次 |
| drivers/celestron/tracking_stop.go | 63 | 取消在途读取并保留半帧 |
| drivers/celestron/diagnostics.go | 16 | 只读帧、回显延迟、残片 |
| core/safety/diagnostics.go | 106 | 诊断调度、实际间隔、运动检测 |
| core/safety/diagnostic_stats.go | 22 | RTT 分位数及不重叠分桶 |
| server/tracking_stats.go | 96 | 全量拟合、排除高 RTT 的敏感性对照与推荐资格 |
| web/jog/jog.js | 796 | 双语网络状态、诊断设置和导出 |
| tools/skyportal_probe.py | 24 | 独立 Windows 标准库工具，固定只读指令 |
| drivers/celestron/latency_test.go | 14 | 长延迟、边界、分片、停止及版本读取测试 |

## 现场下一步

先在 Retroid 上运行双轴、100 轮、1000 ms 间隔、3000 ms 等待的只读诊断，保存 JSON 和 CSV。需要复核 Windows 网络证据时使用独立探针配合 Wireshark。同一设备完成通信复核后，按 Original 30 秒主动停机、30 秒自动停机、60 秒自动停机顺序逐轮验收。有异常或停转不明立即终止并物理断电。实机通信、运动停止、蓝牙分享、速率校准及光学精度都待复验，先暂缓 120、300 秒。[Android 验收步骤](ANDROID.md)


## Android 和桌面产物

[AstroController-jog-debug.apk](../dist/AstroController-jog-debug.apk) 为 17,803,291 字节，包名 org.astrocontroller.demo.jog，versionName 0.7.6-jog，versionCode 23。arm64-v8a 与 x86_64 的内嵌库及界面资源已和 AAR、源码核对。与上一版的签名证书一致，证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`。

APK SHA-256 为 `9665315908f00b4b4bfe887c5dcd8dc937838719b1e46efdbc4323b24d3f646c`。同时生成 Windows `dist/AstroController.exe` 与 Linux `dist/astrocontroller`，校验见 `dist/SHA256SUMS`。发布标签为 `v0.7.6`，可用 `git rev-parse 'v0.7.6^{commit}'` 查提交号。

## 自动化结果

| 流程 | 通过 | 失败 |
|---|---:|---:|
| Go 常规，76 个顶层测试（含子测试） | 244 | 0 |
| Go race，76 个顶层测试（含子测试） | 244 | 0 |
| Python，既有 PCAP 解析与独立工具 | 12 | 0 |
| Node，日志及推荐资格 | 5 | 0 |
| Android JVM | 9 | 0 |
| Playwright 桌面 Chrome，四批 | 47 | 0 |

Go vet、产物校验和、双架构及签名核对均通过。完整 30 和 60 秒运行及取消均用模拟设备。长读中的 B 键、租约失效、自动截止和双轴回复均有离线回归。Windows 工具通过 Python 模拟测试，Windows EXE 在 Linux 上交叉构建。本轮开发机未连接真实设备，Retroid 的实机验收待进行。
