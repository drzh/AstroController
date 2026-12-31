# AstroController v0.7.7 开发报告

基线为 v0.7.6（1787710）。三份新增现场 JSON 已逐字节归档，完整帧、编码器结果和查询数见 [验收记录](ACCEPTANCE.md#v076-实机诊断追加证据)。第 527 次查询在 5000 ms 到期时已收到回显和 3 字节位置残片，之前 526 次有完整回复，最大成功 RTT 4254 ms。这些数据来自 v0.7.6。

## 发布验证 · 2026-12-31

从源码提交 `3c3869f` 完成最终测试和构建。本地标签 `v0.7.7` 指向含本报告的发布提交，可用 `git rev-parse 'v0.7.7^{commit}'` 核对。

- `go mod verify` 和 `go vet ./...` 通过。Go 常规与 race 各通过 263 项（各 85 个顶层测试），Python 抓包解析 12 项和 Node 日志兼容 6 项通过。
- Playwright 分批通过全部 49 项，包含只读重连、双轴验证、诊断导出、桌面手柄断开和 30／60 秒限时停机及复测。各批通过用例与完整测试清单逐项匹配。
- Android 从干净的模块构建目录完成 10 项 Jog JVM 测试和 APK 打包。已核对包名 `org.astrocontroller.demo.jog`、版本 `0.7.7-jog`、versionCode 24、双 ABI（arm64-v8a 和 x86_64）及两种 ABI 内嵌的 Jog 页面。APK 通过签名及对齐检查，签名证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`。
- Linux x64 成品通过回环 Jog 页面、本地会话密钥和进程退出检查。Windows x64 交叉构建成功，原生运行待验。开发和自动化测试均在离线或回环环境完成。

## 产物及 SHA-256

| 平台 | 文件（`dist/`） | 字节 | SHA-256 |
|---|---|---:|---|
| Android | `AstroController-jog-debug.apk` | 17,919,447 | `f2722d8a17e6f74aee00d4c9972932a79b339a39c3578c4c9f24d78ec684632f` |
| Windows x64 | `AstroController.exe` | 11,869,184 | `039f08485fdcad2ca0aa1f2e4e6885015cb0844c9bd72306069c05398feb1e8f` |
| Linux x64 | `astrocontroller` | 11,686,273 | `e679a21077fa89e123fc3abc3db1943c08558b107e1bab7576660b2b49c29959` |

`dist/SHA256SUMS` 同时记录 AAR 和源码 JAR，五份产物均通过 `sha256sum -c SHA256SUMS` 校验。

## Windows 和 Linux Jog

桌面 `--jog --skyportal-interface <Wi-Fi 网卡名称>` 使用与 Android 相同的 Jog 驱动、白名单、时限、租约和故障锁定。指定网卡必须匹配 Wi-Fi 类型、SkyPortal 直连子网及网关。新 TCP Socket 绑定到该网卡和源地址。浏览器通过启动密钥打开本地会话，支持标准手柄和下载。Windows 和 Linux 的实机路由、手柄及停机待验。[桌面启动说明](DESKTOP_JOG.md)

## 只读恢复与报告

诊断设置新增 3000 轮。失败的逻辑查询保留原记录，新连接使用 3000 ms 的拨号限时，按 500、1000、2000、4000、5000 ms 退避逐次重连。每次先验证 RA、DEC，再补测失败的查询。代次对应单个 Socket，关闭后清除该连接的缓冲。校验或补测失败共同占用五次额度，取消可在退避、拨号和读取时结束。原先的编码器基线跨代次保留。

Schema 3 记录物理查询、连接代次、重连事件、恢复耗时和每次尝试。逻辑查询统计采用最终结果。3000 轮双轴报告可含 6000 个逻辑查询和额外验证记录，Android 通过已认证的本地 HTTP 会话下载为 JSON 或 CSV，再交给系统分享。WebSocket 只推送计数和当前状态。[字段和操作说明](COMMUNICATION_DIAGNOSTICS.md)

原有运动控制路径的安全边界继续适用。停止未确认时保持故障锁定并按现场断电流程处理。TCP 重传仍可能延迟停止帧传输。自动恢复率、实际停止、蓝牙传输及光学精度等待现场测试。

## 关键源码位置

| 文件 | 行 | 用途 |
|---|---:|---|
| cmd/astrocontroller/jog.go、jog_linux.go、jog_windows.go | 53、13、17 | 桌面网卡校验、绑定、会话入口 |
| web/jog/desktop-input.js | 4 | 桌面浏览器标准手柄 |
| core/safety/diagnostics.go | 102 | 诊断会话确认与互斥 |
| core/safety/diagnostic_session.go | 74、189、227 | 串行查询、双轴验证、代次、退避、补测与取消 |
| server/jog.go | 32 | 单独的诊断连接入口 |
| server/jog_diagnostic_report.go | 24 | 已认证、已结束的诊断导出 |
| web/jog/index.html | 84 | 3000 轮选项 |
| web/jog/jog.js | 823 | 诊断报表下载的会话参数 |
| platform/android/app/src/main/java/org/astrocontroller/demo/JogReports.kt | 29 | 流式保存长报告 |
| platform/android/app/src/main/java/org/astrocontroller/demo/JogReportProvider.kt | 33 | Android 本地下载与分享 |

## 现场顺序

在 Retroid 安装 Jog。保持已核实的 CG-5 和 SkyPortal 环境，现场确认双轴静止、跟踪关闭且连接独占。首先用双轴、100 轮、1000 ms 间隔、5000 ms 等待，对照 v0.7.6。观察是否恢复、每次尝试的时间和两轴校验。通过后可按相同设置尝试 1000 或 3000 轮。按 B 可取消，结束后分享 JSON 和 CSV。实机运动仍按已有 30、60 秒现场步骤复验。详见 [Android 验收](ANDROID.md)。

## 历史暂停交接 · 2026-12-30 23:10 CST

以下保留暂停时的记录。当时待执行的测试和构建结果见上文。

按用户要求停止本轮后续测试、构建和发布。当前 HEAD 仍为 `1787710`（v0.7.6）。v0.7.7 未提交、未打标签、未推送。保存了已暂存的诊断重连改动和后来加入的桌面 Jog 改动。交接时工作区包含暂存、未暂存和新文件，续做前先检查 `git status -sb` 及 `git diff HEAD`，避免遗漏桌面端增量。

### 已完成与已验证

- v0.7.7 的只读诊断支持按 500、1000、2000、4000、5000 ms 退避、每次拨号 3000 ms、每个故障查询最多五次重连。新 Socket 单独计代次，依次验证 RA 和 DEC 后才补测。原始失败、残片、验证、补测和最终逻辑计数都已保留。新增 3000 轮选项和 JSON schema 3、CSV 流式分享。诊断在停止故障锁定时无法启动。
- 归档并复核了三份 v0.7.6 现场只读日志，共核对 3453 条完整 AUX 帧。最长一组第 527 次查询到期，526 次完整回复，最高成功 RTT 4254 ms，失败时留有 3 字节位置回复残片。历史网络证据保留在 ACCEPTANCE.md 和 docs/acceptance。
- **加入桌面支持之前的诊断版本**通过 Go vet、Go 常规及 race 各 259 项（各 81 个顶层测试）、Python 12 项、Node 6 项和 Android JVM 10 项。Playwright 的非 Jog 22 项、Jog 第一批 14 项、只读诊断及重连专项两项通过。后续实时界面批次 c/c1 有超时及下载测试失败，期间观察到宿主内存紧张和外部编译进程。原因尚未完全排除，不能把该批记为通过。`.tools/077-normal.json`、`.tools/077-race.json`、`.tools/077-ui-*.log` 保存详情。
- **最新桌面增量**实现了 Windows 与 Linux 共用 Android 的 Jog UI、后端、时限、租约及锁定逻辑。桌面用 `--jog --skyportal-interface <网卡名>`，每次连接检查所选 Wi-Fi、直连网段、网关及本地地址，并把 Socket 绑定到该接口。增加浏览器标准手柄输入与本地日志下载。Go 的网卡筛查、回环拒绝和本地会话密钥专项已通过。Windows 交叉编译检查产物为 `.tools/077-desktop-check.exe`，它是中间验证包。最新整套桌面游戏手柄用例已写入 `tests/jog.spec.js`，本轮暂停时尚未运行。桌面与 Android 均未操作实机。

### 产物状态

`dist/` 内的 0.7.7 产物生成于桌面增量之前，**作为诊断阶段存档，不能作为最终交付**。原 Android APK 为 `0.7.7-jog`、versionCode 24、17,915,799 字节，已通过原签名与双 ABI 核对，哈希为 `031a0c965b34fbf42eb5969a9f8eb0dfbddc31d563c0d733e0c484e69d9bafe9`。当前 `dist/AstroController.exe` 和 `dist/astrocontroller` 尚未包含最终桌面 Jog。最新源码还改动了 Android 共用的 Web 和本地服务，恢复后也要重建 APK。

### 恢复顺序

1. 保留已暂存和未暂存改动。先在空闲宿主运行桌面游戏手柄及诊断专项，再复跑失败的实时界面测试，定位卡点。保留原产品安全限时与测试断言。剩余 60 秒、长读取取消、断线锁定等界面回归也要跑完。
2. 运行最终 Go vet、Go 全量与竞态、Python 和 Node 测试。与浏览器分开构建 Windows、Linux 与 Android，运行 Android 单元测试并核对同签名、双 ABI、版本及 SHA-256。此前使用 `source scripts/dev-env.sh` 和 `bash .tools/serial074.sh`。
3. 所有必要测试通过后更新验收统计、提交并打 `v0.7.7`，保留 v0.7.6 证据，不推送。Desktop 连接、手柄和停机，以及 Android 诊断重连和长日志蓝牙实际传输均待实机验收。
