# v0.8.0 软件与离线验证

Go 常规及 race 各 289 项、Playwright 最终全量 52 项、Android JVM 11 项、Python 12 项及 Node 8 项通过。Linux 成品回环验证通过，合成恢复和异常退出均保留故障锁及历史证据。开发未连接实机。真实恢复、Retroid 蓝牙和光学性能仍待验。[发布报告](RELEASE-0.8.0.md)

# v0.7.9 用户现场摘要

下面的数据来自更新后的开发清单。当前工作区及常见上传目录缺少对应原始导出，按用户摘要归档。

- 静态双轴诊断 100 轮，200/200 逻辑查询完成。一次硬超时恢复耗时 1715 ms。RTT 中位数 35.5 ms，P95 99 ms，P99 628 ms，成功最大值 2078 ms。
- A 的 60 秒档因采样超时提前停止，双轴停止确认 189 ms，五阶段通过。
- 下面六个 120/300 秒试验均收到双轴停止 ACK。C 300 秒于 73 ms 确认停止，立即、1 秒、3 秒检查通过，5 秒 DEC 位置超时后锁定。B 的 98.502 秒试验中，RA 位置 RTT 为 4085 ms，RA 和 DEC 停止回执分别耗时 1084、581 ms，双轴总确认约 1085 ms，五阶段静止观察通过。

| 档位 | 计划（秒） | 指令区间（秒） | 加权稳健速率（″/s） | 用户结果 |
|---|---:|---:|---:|---|
| Original | 60 | 59.874 | 14.931965 | 初筛 |
| A | 60 | 43.558 | 15.036178 | 采样超时 |
| B | 60 | 59.846 | 15.040453 | 初筛 |
| C | 60 | 59.864 | 15.040966 | 初筛 |
| C | 120 | 119.877 | 15.041448 | 通过 |
| B | 120 | 119.876 | 15.041087 | 通过 |
| C | 300 | 299.878 | 15.041641 | 停止复查失败 |
| B | 300 | 98.502 | 15.038540 | 采样超时 |
| B | 300 | 278.502 | 15.040784 | 采样超时 |
| B | 300 | 23.501 | 15.007802 | 采样超时 |

B 优先复测、C 备用，现有证据不足以确认两者的排名。原始文件待补归档。

# v0.7.9 软件与离线验证

Go 常规与 race 各 276 项、Playwright 51 项、Android JVM 11 项、Python 12 项和 Node 7 项均通过。Linux 实际二进制通过回环历史导出及重启检查。开发机未操作 CG-5。新版现场持久化、Retroid 蓝牙和实际光学精度待验。[验证范围与交付](RELEASE-0.7.9.md)

# v0.7.8 验收记录

## v0.7.8 用户现场摘要

更新清单提供了下列现场结果。本机未找到对应新增原始文件，以下来自用户摘要。

| 场景 | 用户记录 |
|---|---|
| 远距离双轴 100 轮诊断 | 200/200 逻辑查询完成，7 次硬超时，7/7 自动恢复，12 次重连尝试，最迟第 4 次成功 |
| 手动停止 | 跟踪 15.700 秒，双轴停止确认 114 ms，五阶段静止验证通过 |
| 30 秒自动停止 | 双轴停止确认 65 ms，五阶段静止验证通过 |
| 60 秒自动停止 | 双轴停止确认 98 ms，五阶段静止验证通过 |
| 120 秒自动停止 | 双轴停止确认 1311 ms，五阶段静止验证通过 |
| 300 秒自动停止 | `USER_CONFIRMED_LOG_MISSING` |

远距离诊断的距离与环境不同，无法依据该摘要判断软件性能变化。300 秒记录只保留用户确认，具体时长、回执、计数和原始 AUX 数据缺失。

Original 的 30、60、120 秒稳健拟合分别为 14.93776、14.92852、14.92787″/s。排除高延迟后分别为 14.93776、14.92968、14.92826″/s。以上仍为用户摘要，校准和光学验收待进行。

Case A 与 Case B 的模拟输入来自更新清单。两份 v0.7.7 原始停止日志在本地缺失。Case A 保持未确认，Case B 的回执确认耗时为 68 ms。清单另记录 v0.7.7 的 3000 轮双轴诊断完成 6000 个逻辑查询，10 次重连均恢复。该统计来自用户摘要。[证据文件与测试范围](RELEASE-0.7.8.md)

Go vet、Go 常规及 race 各 272 项、Python 12 项、Node 6 项、Android JVM 10 项和 Playwright 49 项通过。开发机测试未连接 CG-5。三端现场停止和编码器复测、Retroid 蓝牙分享及 Windows 原生运行待验。安装包及现场步骤见[开发报告](RELEASE-0.7.8.md)。

# v0.7.7 验收记录（历史）

## v0.7.7 软件和离线验证 · 2026-12-31

Go vet、Go 常规及 race 各 263 项（各 85 个顶层测试）、Python 12 项、Node 6 项、Android JVM 10 项及 Playwright 49 项通过。重连、双轴验证、诊断导出和停止锁定通过单元测试及回环模拟验证。Linux 成品通过本地 Jog 启动检查。Windows x64 交叉构建成功，原生运行待验。Android 签名、双 ABI、产物校验值及现场步骤见 [开发报告](RELEASE-0.7.7.md)。

v0.7.7 开发和测试期间未连接 CG-5 实机。三端实机通信及机械停转、Retroid 长报告蓝牙分享与光学精度均待现场验收。

## v0.7.6 实机诊断追加证据

三份原始 JSON 与 tmp 文件逐字节一致。已校验 3453 条完整 AUX 帧及位置字段。三轮均为双轴、1000 ms 间隔、5000 ms 等待。编码器无净变化。

| 实机日志 | 计划轮数 | 查询 / 完整回复 | 最大成功 RTT | 结果 |
|---|---:|---|---:|---|
| [21:58:06](acceptance/AstroController_20261230_215806_528_communication_diagnostics.json) | 300 | 600 / 600 | 4029 ms | 完成 |
| [22:08:54](acceptance/AstroController_20261230_220854_829_communication_diagnostics.json) | 1000 | 25 / 24 | 225 ms | 第 25 次 RA 查询超时，未收到回显 |
| [22:22:10](acceptance/AstroController_20261230_222210_102_communication_diagnostics.json) | 1000 | 527 / 526 | 4254 ms | 第 527 次 RA 查询超时，回显及 3 字节回复残片已到 |

两个失败都在 5000 ms 窗口停止。从这些日志无法判断剩余字节是否最终到达，也无法单独定位其物理原因。v0.7.7 的重连在离线环境验证。实际恢复率、实机停机、Retroid 蓝牙分享与光学精度待现场验收。

# v0.7.6 验收记录（历史）

## v0.7.6 软件及离线验证通过

Go vet、Go 常规与竞态各 244 项、Python 12 项、Node 5 项、Android JVM 9 项及 Playwright 47 项通过。签名、APK 版本、两种 ABI 和产物校验见[开发报告](RELEASE-0.7.6.md)。新版实机通信、停机和光学验收待进行。

## v0.7.6 网络证据

v0.7.5 的九份 Android 原始 JSON 与 tmp 逐字节一致。核对了 2171 条记录帧的长度、校验和、轴地址、请求回显及位置值。九组均无编码器变化，且发送的都是单轴位置只读查询。表内“到期”指旧版 800 ms 窗口内缺少完整有效回复。

| 现场日志 | 轴 / 间隔 ms | 查询 | 按时 / 迟到 / 到期 |
|---|---|---:|---:|
| [19:07:06](acceptance/AstroController_20261230_190706_549_communication_diagnostics.json) | 双轴 / 1000 | 200 | 200 / 0 / 0 |
| [19:09:31](acceptance/AstroController_20261230_190931_523_communication_diagnostics.json) | 双轴 / 500 | 12 | 11 / 0 / 1 |
| [19:12:54](acceptance/AstroController_20261230_191254_267_communication_diagnostics.json) | 双轴 / 500 | 63 | 62 / 0 / 1 |
| [19:16:17](acceptance/AstroController_20261230_191617_634_communication_diagnostics.json) | 双轴 / 500 | 83 | 81 / 1 / 1 |
| [19:17:40](acceptance/AstroController_20261230_191740_008_communication_diagnostics.json) | 双轴 / 1000 | 88 | 87 / 0 / 1 |
| [19:21:40](acceptance/AstroController_20261230_192140_853_communication_diagnostics.json) | 双轴 / 1000 | 227 | 222 / 4 / 1 |
| [19:51:41](acceptance/AstroController_20261230_195141_236_communication_diagnostics.json) | RA / 1000 | 20 | 19 / 0 / 1 |
| [19:52:40](acceptance/AstroController_20261230_195240_811_communication_diagnostics.json) | DEC / 1000 | 28 | 27 / 0 / 1 |
| [19:56:47](acceptance/AstroController_20261230_195647_640_communication_diagnostics.json) | 双轴 / 2000 | 7 | 6 / 0 / 1 |
| 合计 | | 728 | 715 / 5 / 8 |

任务摘要的 301 次对应表中除 19:07:06 和 19:21:40 外的七组。Windows 3000 ms 设置的 600 次查询已通过 CSV 和重组流交叉复核，最慢应用 RTT 为 2568.31 ms。原始片段、TCP 序列号及 Windows 采集脚本缺失说明见[延迟报告](SKYPORTAL_TCP_LATENCY.md)。

v0.7.6 新增的长延迟、截止、半帧和停机验证均为离线测试。新版实机通信、物理停止及光学验收仍待完成。

## v0.7.5 历史记录

## v0.7.5 软件和离线测试通过，实机待验

Go vet 通过。Go 常规及竞态各 227 项（含子测试），Python 7、Node 4、Android JVM 9、Playwright 46 项全部通过。原始帧和模拟回放结果分别记录。已核对安装包 0.7.5-jog、versionCode 22、签名与双 ABI。[完整报告、源码行号与 SHA-256](RELEASE-0.7.5.md)。本版未连接或操作真实设备。实机通讯、蓝牙导出、运动停止及夜间光学待验。

## v0.7.4 现场证据 · 2026-12-30

同一台 CG-5，RA 与 DEC 均为 5.07。以下四份原始 JSON 与上传文件逐字节相同，349 帧 AUX 的长度及校验和均已核对。四轮现场 movement 和 stop 都是 unknown。表中时长为指令区间。

| 实机日志 | 配置 | 秒 | 启动 / RA 停止 / DEC 停止 ACK | 停后 RA / DEC 计数差 | 结论 |
|---|---|---:|---|---|---|
| [16:35:36](acceptance/AstroController_20261230_163536_951_sidereal_north.txt) | Original 003BB7 | 59.876 | 是 / 是 / 是 | 0 / 0 | 完整限时，补充对照 |
| [16:37:10](acceptance/AstroController_20261230_163710_665_sidereal_north.txt) | B 003C29 | 0.300 | 未确认 / 未确认 / 是 | 未知 | 启动超时，停机未确认 |
| [16:39:03](acceptance/AstroController_20261230_163903_217_sidereal_north.txt) | B 003C29 | 35.982 | 是 / 是 / 是 | 0 / 0 | DEC 采样超时，提前结束 |
| [16:40:11](acceptance/AstroController_20261230_164011_021_sidereal_north.txt) | C 003C2A | 59.805 | 是 / 是 / 是 | 0 / 0 | 完整限时，189 ms 尖峰 |

第一次 B 记录的单调 commandIntervalMs 为 300，两个 UTC TX 字段相减为 301 ms。首个 RA 清零发送之后 150 ms 才收到启动及清零帧。第二次 B 在 DEC 查询约 401 ms 后请求停止，位置回复约 614 ms 到达。详见[事务复盘](AUX_TRANSACTION_MODEL.md)。离线重放不改变原始停机判定。

B 首选复测、C 备选。仪器时延影响、实机停止与夜间光学仍待验证，未通过最终校准。参见[测量对照](TRACKING_CALIBRATION.md)和[下一轮步骤](ANDROID.md)。

## v0.7.4 软件及离线验证通过 · 2026-12-30

- Linux 上 Go vet 通过，常规与竞态各通过 62 个顶层测试（含子测试各 203 项）。覆盖四种速率帧、校验、跨零、拟合、迟到 DEC 位置帧、重复 ACK、有限重试、采样故障、重连锁定和人工确认后的清零复测。注入时钟覆盖 30、60、120、300 秒。
- 7 项 Python 抓包解析、3 项 Node 日志兼容和推荐算法测试、8 项 Android JVM 单测通过。桌面 Chrome 的 Playwright 测试分批通过 45 个不同用例，包括实际计时的 30、60 秒回环流程、双语、模拟 Retroid A/B 和带延迟及噪声的实验档对比。
- 并行构建时曾发生内存压力、Gradle 退出及模拟租约中断，失败轮次不计入通过。最终串行构建并复测，未放宽时限。Linux 和 Windows 构建成功，Android 两种 ABI 及签名已检查。详见[交付报告](RELEASE-0.7.4.md)。
- 开发机没有操作实机。未在 Retroid 安装本版或实测蓝牙。v0.7.4 实机校准和光学验收待完成。

## v0.7.3 阶段性实机验收通过 · 2026-12-30

原 CG-5，双轴 5.07。五份日志与上传文件逐字节一致，834 帧 AUX 长度及校验和通过。五轮双轴停止 ACK 齐全，停后间隔至少 5 秒的 RA / DEC 计数差均为 0 / 0。时长是指令区间，现场观察单列。

| 原始日志 | 档位 / 指令时长 | 结果 | 现场运动及停转 |
|---|---|---|---|
| [14:59:52](acceptance/AstroController_20261230_145952_106_sidereal_north.txt) | 60 / 30.761 s | 主动停止 | 未记录 |
| [15:01:02](acceptance/AstroController_20261230_150102_588_sidereal_north.txt) | 60 / 59.882 s | 自动停止，稳态 14.9295071″/s | 未记录 |
| [15:02:39](acceptance/AstroController_20261230_150239_035_sidereal_north.txt) | 120 / 93.525 s | 主动停止，稳态 14.9287867″/s | 两项均确认 |
| [15:05:14](acceptance/AstroController_20261230_150514_558_sidereal_north.txt) | 300 / 25.957 s | DEC 采样超时，停止成功，排除校准 | 未记录 |
| [15:06:28](acceptance/AstroController_20261230_150628_847_sidereal_north.txt) | 300 / 299.872 s | 完整自动停止，稳态 14.9294400″/s | 两项均确认 |

15:05:14 的 DEC 位置请求在 400 ms 后触发 RA 清零。172 ms 后，迟到的 DEC 回显及位置回复和 RA 清零回显及 ACK 同时到达。随后 DEC 清零也收到 ACK。旧 stopRequestedAt 比首个停止 TX 晚 201 ms。v0.7.4 用原帧顺序回归并单列请求和 TX。该实录只验证这次故障下的停机，无法保证断线等其他场景。

300 秒实机跟踪通过。120 秒完整自动限时、实验字、断线断电恢复及夜间光学仍待实测。连同以下两次 v0.7.2 完整 60 秒记录，Original 的五个稳态结果约低 0.74%。[下一轮现场方案](ANDROID.md#北半球恒星短测)。

## v0.7.2 实机记录 · 2026-12-30

四份原始日志已逐字节归档，记录帧校验和全部通过。四次现场运动和停转观察均为 unknown。

| 日志 | 档位 / 指令时长 | 结果 | 停后双轴计数差 |
|---|---|---|---|
| [12:31:16](acceptance/AstroController_20261230_123116_070_sidereal_north.txt) | 30 / 16.097 s | 主动中断，双轴清零回执齐全 | 0 / 0 |
| [12:32:15](acceptance/AstroController_20261230_123215_617_sidereal_north.txt) | 60 / 35.901 s | 采样超时，停止未确认 | 缺失 |
| [12:33:57](acceptance/AstroController_20261230_123357_167_sidereal_north.txt) | 60 / 59.750 s | 自动限时，稳态 14.9293866″/s | 0 / 0 |
| [12:35:44](acceptance/AstroController_20261230_123544_366_sidereal_north.txt) | 60 / 59.848 s | 自动限时，稳态 14.9281144″/s | 0 / 0 |

两次完整 60 秒记录各含 12 对采样。平均稳态速度 14.9287505″/s，相对 15.041067″/s 偏差约 −0.747%。实机继续使用 0x003BB7。光学精度待夜间验证。

12:32:15 的 RA 位置请求在 400 ms 超时后触发 RA 清零。又过 84 ms，位置回显、位置回复、清零回显和 RA ACK 一同到达。旧解析器在位置帧处退出，并因 RA 匹配失败跳过 DEC 回执读取。日志只记录了 DEC 清零发送，保留该次未确认结论。

## v0.7.3 自动化验证

- Go vet、Go 全部常规及竞态测试、7 项抓包解析、8 项 Android 单元测试、44 项 Playwright 界面测试全部通过。
- 回环模拟覆盖位置回复和零速 ACK 同批到达、重复回复、丢包、单轴重试和停止超时。界面测试复现了 120 秒档采样中按 B、300 秒档停机失败后重连、断电确认解锁。注入时钟覆盖 120 和 300 秒的完整限时。
- Android Jog APK 版本为 0.7.3-jog，版本代码为 20。已核对 arm64-v8a、x86_64 内嵌页面和原有签名。SHA-256 为 `00eeb53032ca9ecddd5d24cb5d538a30d50ced7450f0011387675ed430a4ff40`。

# v0.7.2 分阶段跟踪验收

**2026-12-30 · v0.7.1 北半球恒星短测底层实机初步验收通过。** 原 CG-5 双轴 MC 5.07，SkyPortal，固定 RA 06 003BB7。每份日志含 14 组请求、回显和响应，42 帧校验和均正确。两轮启动、预检清零与停止双轴清零回执齐全，DEC 运行段变化均为 0。

| 原始实机日志 | 指令时长 | RA 编码器 | 指令区间估速 | 停止原因及现场记录 | 停后复测 RA / DEC |
|---|---:|---|---:|---|---|
| [11:17:56](acceptance/AstroController_20261230_111756_616_sidereal_north.txt) | 12.763 s | 16777214 → 2450，跨零 +2452 | 14.840646″/s | 主动停止，观察到运动和停止 | 5.072 / 5.076 s，均差 0 |
| [11:19:30](acceptance/AstroController_20261230_111930_997_sidereal_north.txt) | 29.872 s | 2450 → 8224，+5774 | 14.931299″/s | 自动限时，运动和停止观察未记录 | 5.061 / 5.060 s，均差 0 |

两次的 motion 均为 UNKNOWN。第一轮现场记录来自 observation。上述估速用全程位移除以启动至清零的指令区间，含起停瞬态。第二轮自动停转的现场观察、采样对运动的影响和夜间实际星像漂移仍待核实。

| 档位 | 实机状态 | 升级条件 |
|---|---|---|
| 60 s | 开放逐次确认，待验收 | 按[现场步骤](ANDROID.md#北半球恒星短测)记录提前停止和全时长结果 |
| 120 s | 锁定 | 60 s 实机通过并复核记录后更新后端白名单 |
| 300 s | 锁定 | 120 s 实机通过并复核记录后更新后端白名单 |

每级核对采样完整性、速度曲线、停止优先级、双轴清零、5 秒复测及人工观察。异常或记录缺失时保留当前级。模拟通过或单次 ACK 不会解锁下一档。光学精度需另做夜间星像测量。

## v0.7.2 软件与模拟验证

Go vet、常规及竞态测试、7 项抓包解析、8 项 Android JVM 单测和 42 项桌面 Chrome 界面测试通过。[模拟 60 秒记录](stage60.png)指令时长 59.898 秒，12 对采样，114 帧，稳态 15.0410″/s，复测双轴计数差 0。此次拟合交点超出有效范围，启动延迟和运动时间显示“—”。独立合成数据测试验证了 100 ms 延迟的计算。回环故障测试覆盖等待读取时先发 RA 零速、超时、校验失败及锁定。60 秒档尚待 Retroid 和 CG-5 现场验证。

# v0.7.1 · 离线验收

检查南北符号、四类速率、倍率上下限、量化误差、设置重载及 A、B、L2 与方向键。实机白天与夜间验收均待完成。 Go 常规及竞态、Android 8 项、界面 40 项通过。见[开发报告](RELEASE-0.7.1.md)。

# v0.7.0 · 离线验收

覆盖持续运行、超时、模拟断线、停止未确认、重连只读、显式停止及单轴点动互锁。实机白天与夜间验收均待完成。 Go 常规及竞态、Android 8 项、界面 39 项通过。

# v0.6.9 · 离线验收

用虚拟时间覆盖全部时长、24 位双向回绕和半圈歧义。核对每秒样本、终点和 5 秒后复测。实机白天与夜间验收均待完成。 Go 常规及竞态、Android 8 项、界面 38 项通过。

# v0.6.8 北半球恒星短测

**2026-12-30 · 实机验收待记录。** 已取得同一套 CG-5 的北半球恒星短测授权，每轮独立确认，最长 30 秒，随时可停止。v0.6.7 已在静止台架核实跟踪清零。本轮关注 RA 实际方向、从跟踪到停转的行为及停后计数。

## 现场记录

按[操作步骤](ANDROID.md#北半球恒星短测)执行。以下为离线截图，现场数据请保存为 `_sidereal_north.txt`。

| 检查 | 核对内容 | 现场结果 |
|---|---|---|
| 预检 | 检查版本、现场清单、两轴 5.07、预检跟踪零速与初始位置。[等待开始](jog-sidereal-ready.png)期间需有明确的开始操作。 | 待实测 |
| 启动 | 核对[固定 RA 启动报文](PROTOCOL.md#v068-北半球恒星短测)、回显、独立回复和[倒计时](jog-sidereal.png)。观察 RA 实际方向和 DEC 状态。 | 待实测 |
| 停止 | 记录采用的停止方式及实际停转情况。核对 RA、DEC 两条跟踪清零的回显和回复。 | 待实测 |
| 位置 | 核对[验收日志](jog-sidereal-report.png)三组读数，记录指令时长、两轴位移、RA 估算速率及停后复测差。 | 待实测 |
| 导出 | 核对 `scenario=sidereal_north`、`appVersion=0.6.8`、现场选择和时间戳。完整记录应含 14 组、42 帧。异常轮也请保留。 | 待实测 |

目标速率为每秒 15.041067 角秒，按一圈 2²⁴ 计数估算，29.9 秒约增加 5,822 个 RA 计数。现场使用日志中的实际指令时长计算参考值。启动延迟、停止延迟和采样时刻都会影响短测估算。机械状态由现场观察记录，长期精度需单独测量。

## v0.6.8 离线结果

- Go 模块校验、gofmt、go vet、单元与竞态测试通过。验证逐次授权、预检中断、启动回显与清零回显的区分、提前停止、断链、心跳超时、重复输入、复测缺失和停后计数变化。抓包工具 6/6 通过。
- 一轮模拟在 30,003 ms 请求清零。改为提前 100 ms 调度，并要求自动化测试中的指令间隔不超过 30,000 ms。最终复测为 29,900 ms、RA +5,822 计数、DEC 0、停后两轴净变化均为零。样例数据由内存设备生成。
- Linux Chrome Playwright 37/37 通过，含 15 项 Jog 场景。覆盖触摸与手柄操作、自动停止、失焦、丢失回执、停后计数变化和 5 秒复测。另有单元测试覆盖驱动先于安全控制计时结束时，手动点动正确记录 `limit`。
- Android Jog 离线构建及 Kotlin 测试 7/7 通过。`org.astrocontroller.demo.jog`，`0.6.8-jog`，versionCode 15，签名与 v0.6.7 一致。核对 arm64-v8a 和 x86_64 原生库、内嵌页面、日志文件提供程序及 `dist/SHA256SUMS` 五项。
- Linux amd64 启动 Demo 和只读入口通过，Windows amd64 仅交叉编译。Retroid 和 CG-5 实机短测待现场验收。

# v0.6.7 验收文件

**2026-12-29 · 静止状态下的双轴跟踪清零及验收文件通过。** 收到 v0.6.6 通过蓝牙分享的四个 `bluetooth_content_share.*.html` 文件。已在本地提取 JSON，逐帧复核长度、校验和、收发地址、命令、回显和回复，并复算位置变化。原始文件保留在 `tmp/`。

| 文件序号 | 场景 | 指令区间 | RA 计数差 | DEC 计数差 | 双轴手动零速回执用时 |
|---|---|---:|---:|---:|---:|
| 1 | 跟踪清零 | 未发送 | — | — | 不适用 |
| 2 | RA+ 6 档 | 3818 ms | +47,376 | 0 | 58 ms |
| 3 | DEC+ 8 档 | 4240 ms | 0 | +356,329 | 132 ms |
| 4 | RA− 8 档 | 8186 ms | −723,114 | 0 | 48 ms |

第 1 份只有 RA 固件查询 `3b032010fecf`，无回显或回复。`reason=version_failed`，双轴 `trackingZeroAttempted` 和 `trackingZeroAck` 全为假，三组位置为空。此记录未提供失败原因细分。后续三次点动各 36 帧，双轴固件均为 5.07，启动和双轴手动零速回执齐全。回执用时按 `endAt − zeroAt` 计算。各轮均为 `reason=interrupt`，不能据此确定触发动作。现场运动、停转均未填写。各轮计数差只使用本轮读数，记录之间存在采样空档。

## v0.6.7 Retroid 实测结果

用户上传 `tmp/AstroController_20261229_205643_201_tracking_zero.txt`。UTF-8 JSON 可直接解析。文件名与 `armedAt` 对应的本地时间一致，`startedAtUtc` 为 `2026-12-30T02:56:43.201Z`。两轴 MC 均为 5.07。30 帧符合预定的 10 组请求、回显和独立回复，顺序、长度、校验和、地址、命令及数据全部匹配。

| 轴 | 跟踪零速回执耗时 | 清零前计数 | 回执后计数 | 约 5 秒后计数 | 复测间隔 | 复测计数差 |
|---|---:|---:|---:|---:|---:|---:|
| RA | 51 ms | 15,730,809 | 15,730,809 | 15,730,809 | 5.100 s | 0 |
| DEC | 16 ms | 427,811 | 427,811 | 427,811 | 5.099 s | 0 |

回执耗时按报文中的 TX 与 RX 时间戳计算。现场观察记录为 `stationarySeen`，流程结果为 `done / sampled`。本轮覆盖静止状态下的清零、复测与文件导出。运行中的跟踪停转和断线行为待实测。

## Retroid 复验步骤

1. 按[现场步骤](ANDROID.md#跟踪清零与日志复验)只进行一次已授权的跟踪清零，完成后填写现场状态。无需重复点动。
2. 通过“验收与日志 → 分享日志 → 蓝牙”导出。核对[附件命名和内容](ANDROID.md#蓝牙分享验收文件)。若固件查询失败，请保留含 `firmwareIssue` 的文件。
3. 待取得完整 `tracking_zero` 回显、回执、三组位置和现场观察后再评估下一阶段。禁止启动跟踪。

## v0.6.7 离线结果

- 使用编译后的 Kotlin 文件导出代码，按 America/Chicago 时区将四份实录提取的 JSON 分别写入临时目录。逐字节回读一致。文件名时间与 `armedAt` 一致，失败轮为 `AstroController_20261229_203041_650_tracking_zero.txt`。Kotlin 7/7 通过，含 UTC 跨日、同名附件、中文和私有缓存范围。实机导出结果见上节。
- Linux Chrome 33/33 通过，含 11 个 Jog 场景。模拟首条 RA 查询超时及连接提前关闭。两种情况下均只发一次查询，页面和日志分别记录故障，未进入写入步骤。
- gofmt、Go 模块校验、go vet、单元与竞态测试通过。抓包工具测试 6/6 通过。Linux amd64 启动两个桌面入口通过，Windows amd64 仅交叉编译。全程未连接实机。
- Jog APK 为 `org.astrocontroller.demo.jog`，版本 `0.6.7-jog`，versionCode 14。签名与 v0.6.6 一致，核对了私有文件提供程序、两种架构嵌入的页面与原生库。`dist/SHA256SUMS` 五项通过。

# v0.6.6 跟踪清零与日志

**2026-12-29 · 离线通过，Retroid 已导出日志，跟踪清零未完成。** v0.6.5 的四方向运动由用户确认通过。本轮单独授权手动发送双轴跟踪零速及测量位置。开发机只使用内存设备和本地回环。设备应已经静止且跟踪关闭，现场验证范围为清零回执和短时读数。运行中关闭跟踪、自动跟踪和断线后机械行为尚未验证。

## 现场记录

按[操作步骤](ANDROID.md#跟踪清零与日志复验)完成检查。以下图片是离线模拟示例。请逐项记录现场结果。

| 检查项 | 现场记录依据 | 当前结果 |
|---|---|---|
| 日志按钮 | 初次点击可见空记录提示。点动结束、两轴零速已回执后点击，可见摘要或原始 JSON。检查关闭、重开和分享。 | 已收到 4 份导出，重开情况未记录 |
| 清零确认 | 核对 v0.6.6 与清单，取消后可重新确认。双轴固件均为 5.07 且初始位置齐全。 | RA 版本读取失败 |
| 两条跟踪零速 | 查看 `scenario=tracking_zero`，逐轴核对[规定的 TX、回显与独立回复](PROTOCOL.md#v066-跟踪清零)。回执缺失立即结束，记录已尝试的轴。 | 待实测 |
| 编码器变化 | 保存[三组读数](jog-tracking-zero.png)及 `postChanges`。分别记录每轴计数差、间隔与平均角秒/秒。缺失记录未知。 | 待实测 |
| 现场静止情况 | 现场独立观察并填写[验收与日志](jog-tracking-report.png)。零计数差只表示该时间段净变化为零。 | 待实测 |

## v0.6.6 离线结果

- 在桌面 Chrome 模拟缺少 `Element.replaceChildren` 的 WebView，重现双轴零速回执齐全、按钮启用却没有弹窗的现象。修复后同一条件能打开并显示完整日志。额外模拟摘要渲染失败时，仍可查看原始 JSON 和分享入口。Retroid 的 WebView 版本及实际异常原因尚未取得。
- Go 模块校验、gofmt、go vet、单元与 race 测试通过。覆盖单独授权、序号和代次、模式冲突、固件不符、初始读数缺失、清零回执顺序、帧错误、取消、复测时间及故障锁定。抓包脚本 6/6，逐组核对 10 次跟踪速率请求及独立回复。
- Linux Chrome Playwright 31/31 通过，含 9 个 Jog 场景。完整回合记录 10 组 tx、echo、rx。模拟复测跨零、净变化为零、中途取消和首轴回复缺失。Linux amd64 启动 Demo 与只读入口通过。Windows amd64 仅交叉编译，WSL 未实跑。
- Jog 离线打包与 Kotlin 测试 4/4 通过。`org.astrocontroller.demo.jog`，版本 `0.6.6-jog`，versionCode 13，签名与 v0.6.5 一致。核对 arm64-v8a、x86_64 的内嵌页面与原生库。`dist/SHA256SUMS` 五项通过。

# v0.6.5 Jog 验收

**2026-12-29 · 四方向实机验收通过**　用户确认 RA+、RA−、DEC+、DEC− 均正常运动。验收依据为本轮现场反馈。各方向的档位、时长、计数差、单独停止方式和原始日志未提供。跟踪和断线行为单独验收。

沿用 CG-5、自制 AUX 转接器、SkyPortal 与 Retroid。用户报告 v0.6.4 显示双轴固件 5.07，RA+、DEC+ 试验均看到两轴零速回执，未观察到机械运动。该轮缺少前后计数及逐帧启动记录，无法确定是否移动或实际停转。同一套硬件使用官方 App 可见四方向运动。参见[原始反馈](todo.md)与[抓包复核](PROTOCOL.md#v065-档位与位置)。

## v0.6.5 离线结果

开发机只用内存连接和本机回环。四方向运动由用户在现场验证。

| 范围 | 结果 |
|---|---|
| 抓包 | 离线分析脚本 5/5 通过。原始 TCP 流 5 的 10 组手动请求、回显、独立回执全部匹配，含四个 5 档启动帧。 |
| 协议与安全 | gofmt、go mod verify、go vet、Go 测试和 race 测试通过。覆盖 36 种方向和档位组合、越界档位、保持期间换档、提前松开、失联、错帧和残帧、回执缺失、位置读取失败和取消。 |
| 界面 | Linux Chrome Playwright 27/27，通过 Jog 五项测试。含单次确认、按键顺序、B 键、500 ms 续期超时、按住达到 10 秒、跨零差值、缺失与零差值区分、人工观察、故障锁定。模拟连接的完整成功日志含 12 个请求、12 个回显及 12 个回复。 |
| Android | Go Mobile 与 Gradle 离线构建通过。Jog Kotlin 4/4。`org.astrocontroller.demo.jog`，版本 `0.6.5-jog`、versionCode 12，签名证书与 v0.6.4 相同。arm64-v8a、x86_64 的页面与原生库均已核对。用户随后确认实机四方向动作正常。 |
| 交付 | `dist` 只保留 Jog 这一款 APK。`SHA256SUMS` 五项通过。Linux amd64 实跑 Demo 和只读入口。Windows amd64 仅交叉编译，WSL 未实跑。两版 README 的 33 个链接、15 条示例命令一致。

## 现场判定

每次点动单独填写一行，按[安装与操作步骤](ANDROID.md#安装-jog)执行。建议首先选择 6 档，短按并观察。仅当现场安全、设备静止且跟踪关闭时继续。运动异常或无法确认停转时立即物理断电。

| 验收项 | 依据 | 记录方式 |
|---|---|---|
| 双轴通信 | 本轮收到两轴独立版本回复，固件应为 5.07 | 各轴版本及原始回显、回复。某轴缺失记未确认。 |
| 命令回执 | 预检零速、所选方向启动和结束两轴零速都分别核对回显、回复源、目标、命令、载荷及校验和 | 保存 `preflight` 和 `result`。预检成功后没有启动尝试记未尝试。回执缺失记未确认。 |
| 编码器变化 | 比较同轮两轴 `MC_GET_POSITION` 原始值和 24 位短弧有符号计数差 | 选中轴有变化、无变化或未知。也检查另一轴。缺值或半圈歧义记未知，不能填 0。 |
| 机械运动 | 现场目视或独立测量，记录实际轴、方向和松开后是否停转 | 在[验收与日志](jog-report.png)中手动选“看到运动”“未看到运动”或“运动异常”，单独记录停转。无观察时留空或未知。只有现场核实运动、方向正确和停转才能确认该方向的机械验收。 |

| 请求方向 | 档位与发令间隔 | 通信 | 启动和双轴零速回执 | RA / DEC 计数差 | 现场方向、松键或停止方式与停转 | 日志 |
|---|---|---|---|---|---|---|
| RA+ | — | — | — | — | 正常运动，现场通过 | — |
| RA− | — | — | — | — | 正常运动，现场通过 | — |
| DEC+ | — | — | — | — | 正常运动，现场通过 | — |
| DEC− | — | — | — | — | 正常运动，现场通过 | — |

`motion=UNKNOWN` 表示程序无法独立判定机械状态。即使编码器有变化，仍要记录肉眼未看到运动的情况。两次位置相同只能说明净变化为零。断线与自动停止的故障测试限离线模拟。

# v0.6.4 现场单轴点动 · 2026-12-28

**离线验收通过，次日收到 RA+、DEC+ 现场反馈，详见上方记录。** 用户结束 v0.6.3 现场测试，未提交位置对比结果。本版按用户确认的范围，在独立 Android Jog 中提供四方向、固定低速、每轮一轴、按住点动和松开请求停止。无跟踪写入。开发机测试只用内存连接和本机回环，未连接 SkyPortal、CG-5 或 Retroid。

| 项目 | 验收结果 |
|---|---|
| 协议证据 | 官方 App [抓包记录](PROTOCOL.md#v064-单轴点动)覆盖四方向 5 档和手动零速。1 档来自协议推导。v0.6.2 实机日志仅确认两轴 MC 5.07 和手动零速回执。离线抓包脚本 4 项测试通过。 |
| 驱动和安全 | 内存连接核对四方向固定报文、活动轴优先、启动回执前松开、丢失与错误回执、断开。注入时钟验证固件与零速预检、按下复核、过期和冲突输入、500 ms 续期超时、2 秒上限、会话关闭与故障锁定。机械状态始终为 `UNKNOWN`。 |
| 浏览器 | Linux 桌面 Chrome 的 Playwright 25/25 通过。含[逐次确认](jog-confirm.png)、[准备就绪](jog-ready.png)、触控和手柄模拟输入、失焦、B 键、超时、日志与[故障锁定](jog-fault.png)。截图均为模拟连接。 |
| 桌面 | gofmt、go mod verify、go vet、Go 单元测试与 race 测试通过。Linux amd64 实跑 --demo 与 --real，核对参数限制和资源。Windows amd64 仅交叉编译，Windows 与 WSL 均未实跑。 |
| Android | Go Mobile AAR 和 Gradle 离线构建通过。Kotlin 测试 Demo 3/3、Inspect 4/4、Zero Check 4/4、Jog 4/4。四款 APK 的 versionCode 为 11。核对了包名、权限、签名、arm64-v8a 和 x86_64 的内嵌页面和原生库。 |
| 交付 | 中英文 README 的本地链接与示例命令核对一致。dist/SHA256SUMS 的 8 个文件与 dist/v0.6.3/SHA256SUMS 的 7 个文件通过校验。 |

**现场待验收**　按[安装与操作说明](ANDROID.md#安装-jog)核实 Retroid 实体按键、触控、实际速度、方向及松开后的机械状态。遵守[安全限制](SAFETY.md#v064-现场点动)。停止信号可能无法送到，运动异常或无法确认停转时立即物理断电。禁止主动断网试验。

# v0.6.3 位置对比与停转验证准备 · 2026-12-28

**已完成离线验收。** 用户随后结束此版现场测试。[Retroid 位置对比](ANDROID.md#v063-位置对比)和实际屏幕常亮行为未收到现场验收记录。开发机未连接 SkyPortal 或电机。v0.6.2 的实机回执记录仍有效，本轮没有新增实机指令或实机运动授权。

| 项目 | 验收结果 |
|---|---|
| 离线抓包分析 | [脚本](../scripts/inspect_skyportal_capture.py)通过 4 项测试。对用户提供的 PCAPdroid 文件流 5 核对出 27 条 RA 和 26 条 DEC 位置回复，7 次耗时超过 1 秒，5 条未匹配的 DEC 位置请求。所有 RA 速率请求载荷均非零，未取得断线后位置。[复核记录](PROTOCOL.md#v063-位置对比与断线记录) |
| 读数与安全 | 内存通道实测两次确认仅有两个连接和 8 条原有查询。第二次读取不接受外部指定参考数值。跨零点、同值、半圈、首次缺失、过期、版本变化、离线来源与异常间隔均测试。分包位置回复在延迟 1.1 秒后仍能解析。Zero Check 按尝试阶段返回耗时，中断后不补发。 |
| 浏览器 | Linux 桌面 Chrome 22/22 项 Playwright 通过。含[历史样例](inspect-pair.png)、[模拟实机对比](inspect-delta.png)、30 秒过期、取消后无请求、重新确认、日志导出和[模拟回执耗时](zero-replies.png)。 |
| 构建 | gofmt、go mod verify、go vet、Go 单元与 race 测试通过。构建 Linux 和 Windows amd64，实际启动 Linux --demo 和 --real，核对静态资源与互斥参数。Windows 和 WSL 未实跑。 |
| Android | Go Mobile AAR 与离线 Gradle 构建通过，Kotlin 测试 Demo 2/2、Inspect 3/3、Zero Check 3/3。三款 APK 的 versionCode 为 10，包名、权限和签名与上版一致。验证了两种 ABI 的网页资源和从 AAR 独立去除符号后的原生库。未在 Android 实机上安装本版。 |
| 文档和产物 | 两版 README 的 27 个不同链接与 15 条命令一致。dist/SHA256SUMS 和 dist/v0.6.2/SHA256SUMS 各 7 项通过。 |

# v0.6.2 屏幕常亮与手动零速回执测试 · 2026-12-28

用户已确认现场条件，并单独授权在本套 CG-5 上逐次确认手动零速回执测试。已核对官方 App 抓包的[双轴手动零速请求和回执](PROTOCOL.md#双轴手动零速回执证据)。开发机只在内存和回环上测试，未连接 SkyPortal 或电机。

**实机双轴手动零速回执通过一次。** 用户提供的 v0.6.2 [逐帧日志](PROTOCOL.md#zero-check-双轴实机回执)显示 RA、DEC 固件均为 5.07，两个零速请求的独立回执分别耗时 21 ms 和 30 ms。首条版本查询至最后回执共 160 ms。两轴均为 `ack=true`，`motion=UNKNOWN`。这次验收仅覆盖协议回执。没有机械停转或跟踪停止的实测结论。

| 项目 | 本次结果 |
|---|---|
| 安全与协议 | 按抓包逐字节检查两轴版本及零速序列。覆盖现场确认缺项、过期或重复提交、并发、预检中断、固件不符、错误轴、错误载荷、缺回显、只有回显、缺 DEC 回复、损坏帧后跟有效帧。首个错误后无后续写入。有两轴回执也显示 UNKNOWN。Inspect 拒绝零速测试。 |
| Go 与桌面 | Linux 通过 gofmt、go mod verify、go vet、普通和 race 测试。构建 Linux 及 Windows amd64。实跑 Linux 的 Demo 与 Inspect，核对互斥参数、内嵌页面和公共资源。Windows 和 WSL 未运行。 |
| 浏览器 | 桌面 Chrome 的 20 项 Playwright 测试通过。含桌面模拟屏幕唤醒锁释放与恢复、Android 本地宿主偏好持久化、Inspect 的 359.999957° 显示和原始读数、双语横屏与每次重新确认。Zero Check 以内存流提供[初始界面](zero-ready.png)、[现场确认](zero-confirm.png)和[模拟回执](zero-replies.png)示例。 |
| Android | 最终打包时 Gradle 启动中断。使用最新 AAR 离线重新完成 3 个构建。Kotlin 测试 Demo 2/2、Inspect 3/3、Zero Check 3/3。三款 APK 的 versionCode 为 9，最低 API 26，沿用 v0.6.1 的调试证书，apksigner 验签通过。检查了不同包名、权限及两种 ABI 的网页资源。对 AAR 的原生库独立移除调试符号后，与每款 APK 对应库逐字节相符。 |
| 文档与产物 | 补录实机日志后，两版 README 的 25 个不同链接及 15 条命令一致。本地链接均存在。dist/SHA256SUMS 七项、dist/v0.6.1/SHA256SUMS 六项通过。 |

[Retroid 复验](ANDROID.md)包括升级保留设置、超时不熄屏、暂停释放、返回前台、确认框复位及系统分享。这些项目不能从本次通信日志确认。当前只允许静止且跟踪关闭时做手动零速回执测试。任何实际运动或跟踪试验仍须另行授权。

# CG-5 首次 Inspect 双轴只读成功 · 2026-12-28

用户提供 Retroid 上的 AstroController Inspect 诊断日志。设备组合为 CG-5 + SkyPortal，驱动为 celestron-aux。日志中 `source=skyportal`、`scenario=read_once`，没有应用版本字段。

- **通过**。本轮共 4 条允许的只读查询、4 条回显、4 条有效回复。RA 和 DEC 电机控制器均返回 5.07，位置分别为 359.99995708465576° 和 0°。首条请求至最后回复共 106 ms，不含建连时间。详见[逐帧核对](PROTOCOL.md#inspect-双轴回读实录)。
- **待复验**。取消、断线、后台恢复及再次手动读取。旧版按钮不可用的具体成因仍未在设备上确认。本次只读结果不能证明实机停止、方向或跟踪行为。运动权限保持关闭。

# v0.6.1 启动兼容性 · 2026-12-28

用户报告 Retroid 的 Inspect 显示“实机连接未开放”，所有按钮都不可用。在 Linux 本机运行 v0.6.0 Inspect，用浏览器模拟只读能力并移除 `Element.prototype.replaceChildren` 后复现相同症状。未向任何设备发出请求。恢复该方法后，同一测试显示“仅限 CG-5”且操作可用。该实验确认了一种触发条件，Retroid 上的实际原因仍待实测。

- v0.6.1 在相同模拟条件下能加载设备列表、运行离线测试及进入手动确认窗口。模拟本机会话和配置加载失败后，可重试启动，无自动查询。[正常启动](inspect-ready.png) · [读取确认](inspect-confirm.png) · [Demo 横屏](android-zh.png)
- Linux 运行 gofmt 检查、go mod verify、go vet、Go 单元测试和竞态检测通过。桌面 Chrome 通过 18 项 Playwright 测试，包括脚本被阻止时仍显示版本号、紧凑横屏图标与版本号可见。
- Linux 和 Windows amd64 均已构建，Linux 实际启动两个入口并核对内嵌页面。Windows、WSL 未实测。两个 README 的 21 个不同链接和 15 条命令一致。
- Android 初次构建在 Gradle 阶段中断，用已生成的 AAR 和离线 Gradle 重新完成两款 APK。Kotlin 测试 Debug 2/2、Inspect 3/3。apksigner 验签通过，沿用 v0.6.0 证书，versionCode 8。两个架构上的内嵌 UI 已核对。新版及 dist/v0.6.0/ 备份的 SHA256SUMS 各六项通过。
- [Retroid 验证](ANDROID.md)已取得一次实机只读日志，屏幕左上角版本号和底部启动信息仍需单独核对。实机运动与停止继续禁用。

# v0.6.0 只读联调版 · 2026-12-28

用户已确认本套转接器的接线、电平和供电，并授权手动读取 CG-5 版本与位置。Android Inspect 已提供该入口。开发机仅使用自建回环端口和内存流，未连接物理地址。**AstroController 实机回读待验收，实机运动与停止均未开放。**

| 项目 | 已完成的验证 |
|---|---|
| Go | Linux 上通过 gofmt 检查、go mod verify、go vet ./...、go test -count=1 ./...、go test -race -count=1 ./...。 |
| 只读驱动 | 以[实录](PROTOCOL.md#2026-12-28-skyportal-实录)校对三个请求、回显和回复。内存流另测合成 DEC 版本、超时、无回显、错误轴、校验错误、旧回复和中断。DEC 版本缺失时双轴角度仍保留。 |
| 服务与 Demo | 验证未确认、跨型号、地址及原始命令注入、并发和过期请求被拒，取消后无迟到结果。详细日志默认关闭。注入时钟验证单轴确认缺失后停止、撤权和明确恢复。 |
| UI | npm ci --offline 与 npm run test:e2e 成功，桌面 Chrome 共 16/16。通过本机模拟 API 检查[实机确认窗口](inspect-confirm.png)、取消、重复读取需再次确认、Wi-Fi 错误、部分读数和双语横屏。另测[中文离线](inspect-zh.png)和[英文故障](inspect-en.png)。 |
| 桌面 | make build-linux build-windows 成功。实际运行 Linux amd64 的 --real 和 --demo，验证无入口、双入口及 --real 搭配 --sim-port 均被拒绝，内嵌 Web 资源与源文件一致。Windows amd64 仅交叉编译。 |
| Android | make build-android 成功。Kotlin 单元测试 Debug 2/2，Inspect 3/3，含同一套输入测试和 Wi-Fi 网段筛选。两款 APK 均为 versionCode 7，最低 API 26，支持 arm64-v8a 和 x86_64。apksigner 验签通过，与各自 v0.5.0 调试证书一致。aapt 核对包名与权限，仅 Inspect 增加 ACCESS_NETWORK_STATE。两架构内嵌主页面和 JS 均与源码一致。 |
| 文档与产物 | 两个 README 的导航、版本、包名、型号、20 个不同链接及 15 条命令一致，本地链接目标存在。dist/SHA256SUMS 与 dist/v0.5.0/SHA256SUMS 各六项通过。 |

尚未运行 Windows、WSL 或 Android 真机。开发机未安装 platform-tools，没有用 ADB 安装。请在 Retroid Pocket 3 按[首次只读验证](ANDROID.md#retroid-pocket-3-首次实机只读验证)核对 Wi-Fi 路由、四条查询及日志。WebView、后台恢复、分享、实体按键和升级保留设置均需设备验证。启用任何真实运动前还需独立的协议证据、安全评审与用户授权。

# CG-5 官方 App 连通记录 · 2026-12-28

用户报告 Retroid Pocket 3 加入 SkyPortal 热点后，Celestron 官方 SkyPortal App 成功连接 CG-5。使用自制电阻转接器，未接 NexStar+ 手柄。

| 项目 | 用户报告 |
|---|---|
| SSID | Celestron-57 |
| Retroid 地址 | `1.2.3.5/28` |
| 网关 | `1.2.3.4` |
| 子网掩码 | `255.255.255.240` |

已离线分析用户提供的 PCAPdroid 抓包，确认 AUX 会话使用 `1.2.3.4:2000/TCP`。抓包显示 RA 返回版本 5.07，RA 和 DEC 都返回了 3 字节轴位置。该会话没有 DEC 版本查询。逐项证据见[协议记录](PROTOCOL.md#2026-12-28-skyportal-实录)。用户后续报告已核实转接器电气条件。AstroController 后续两轴回读结果见本页首次只读记录。

# v0.5.0 离线验收 · 2026-12-18

**CG-5 和 HEQ5 均为 BLOCKED_ON_HARDWARE。** 用户确认设备尚未验证或暂不可用。测试仅连接本机自建的回环端口，未访问用户填写的设备端点。以下结果不代表官方设备兼容性或运动安全验证。

| 项目 | 测试与结果 |
|---|---|
| Go | gofmt 检查、go mod verify、go vet ./...、go test -count=1 ./... 和 go test -race -count=1 ./... 通过。 |
| 驱动 | 对同一只读查询契约验证 TCP 与 UDP，逐条比对发送字节。覆盖拆包、回显、错误来源、重复、无效回复、超时、位置换算、部分结果和模拟固件变化。 |
| 隔离 | HTTP 及 WebSocket 拒绝运动、停止、授权、原始报文和配置越权请求。检查不匹配组合、同型号设备档案、与 Demo 配置隔离、取消后更换型号及迟到结果丢弃。 |
| 浏览器 | npm run test:e2e 在桌面 Chrome 通过 15/15。包括 Demo 原有 13 项及 Inspect 两项。测试 Android Go 宿主暂停与重建、档案管理、故障、取消、双语、日志脱敏、桌面导出和读数过期。[中文](inspect-zh.png) · [English](inspect-en.png) |
| 桌面 | make build-linux build-windows 成功。实际启动 Linux 两个入口，核对资源及互斥参数。Windows amd64 仅交叉编译，WSL 未运行。 |
| Android | make build-android 成功。Kotlin 测试 2/2，Demo 与 Inspect APK 均为 versionCode 6，支持 API 26 及以上、arm64-v8a 与 x86_64。apksigner 验签通过，aapt 核对包名，两者与 v0.4 Demo 使用相同的调试证书。 |
| 产物 | dist/SHA256SUMS 六项通过。旧版保留在 dist/v0.4.0/，五项校验通过。 |

Pocket 3 安装、真实 WebView 与手柄输入、系统分享面板尚未实测。真实 Wi-Fi 路由、转接器和两轴读回仍需按[计划](DEVELOPMENT_PLAN.md)验证。参见[安装与复验](ANDROID.md)。

# v0.4.0 Demo 验收记录 · 2026-12-18

- 用户反馈上一版功能正常。此次在 Linux 开发机执行 gofmt 检查、go vet ./...、go mod verify、go test ./...、go test -race ./...，全部通过。
- 注入虚拟时钟，检查恒星、太阳、月球和自定义模式在两个半球和四种修正值下的 30 分钟位移。四个方向的手动速度、释放后跟踪速率、停机、越界和旧代次拒绝、配置迁移和重启测试通过。
- npm run test:e2e 13/13 通过。桌面 Chrome 调用 Android Go 宿主验证校准计算、预览、关闭放弃、保存与重启、方向键模拟输入、运动中禁止保存、弹窗停止和最小 600×300 横屏。[中文](android-zh.png) · [英文](android-en.png) · [校准](calibration.png)
- Linux、Windows amd64 构建通过。实际运行 Linux 程序，确认内嵌页面、SVG、JS 和样式与源文件一致。llvm-readobj 检查 Windows 图标资源。Windows 和 WSL 未运行。
- make build-android 已生成 AAR，首次 Gradle 进程中断，以离线、单 worker 和 800 MiB 堆重新执行 :app:testDebugUnitTest 与 :app:assembleDebug 成功，Kotlin 测试 2/2。apksigner 验签通过，证书同 v0.3.1，aapt 验证版本号 5、包名 org.astrocontroller.demo、arm64-v8a 和 x86_64 及自适应图标。dist/SHA256SUMS 五项通过，旧版保存于 dist/v0.3.1/。
- [图标预览](icon-preview.png)由浏览器模拟裁切。Pocket 3 安装、系统桌面、WebView 和实体按键待本版实测。CG-5 仍为 BLOCKED_ON_HARDWARE，未向设备发送数据。

# v0.3.1 Demo 验收记录 · 2026-12-18

- 旧版 Linux 模拟器与桌面 Chrome 复测。跟踪状态位置更新间隔约 1.05 秒，按住上下键时约 0.10 秒。按浏览器收到的角度差和时间差估算，恒星跟踪时 RA 约 15.04 角秒/秒，向上约 15.08，向下约 15.04。未复现大幅超速。设备实测原因尚未确定。
- 新版同一测试下，稳定阶段位置刷新均约 0.20 秒。RA 估算值按上述顺序为 15.041、15.051、15.038 角秒/秒。估算受消息到达时刻影响。底部速度直接取模拟位置积分所用的两轴速度，参见 [显示示例](android-dec.png)。
- go test ./...、go test -race ./...、go vet ./...、go mod verify、gofmt 检查通过。新增 4 种模式 × 2 个半球 × 2 个方向 × 4 档速度的 64 组虚拟时钟测试，每组 15 次手动输入，逐次核对 RA 位移与速度。
- npm run test:e2e 12/12 通过，包括 Android Go 宿主上注入 L2 + 方向键快照，检查上下调整期间两轴位移比例和速率显示。未在 Pocket 3 上运行新版。
- Linux、Windows amd64、Android AAR 和 APK 构建完成，dist/SHA256SUMS 校验通过。APK 版本号 4，apksigner 验证通过，与保留在 dist/v0.3.0/ 的版本号 3 使用同一证书。Windows 未运行，实机通信保持禁用。

# v0.3.0 Demo 验收记录 · 2026-12-18

| 项目 | 已执行的验证 |
|---|---|
| Go | go vet ./...、go test ./...、go test -race ./...、gofmt 通过。项目覆盖率 81.0%（go test -coverpkg=astrocontroller/... -coverprofile=.tools/v03.out ./...） |
| 控制逻辑 | 四个方向与南半球基础速率的位移、普通释放、取消授权、策略禁用、租约、断线、停止与回执故障，旧版偏好默认开启及重启持久化 |
| 浏览器 | npm run test:e2e，12/12 通过。桌面 Chrome 调用 Android Go 宿主，注入模拟原生快照，检查使能、短按、B 停止、输入超时、键盘、触控、跟踪中移动及禁用 |
| 布局 | 中文和英文均在 600×300、640×320、667×327、720×360、800×400、889×450、1334×750 CSS 像素下检查页面无滚动且全部停止按钮完整可见。见 [中文](android-zh.png)、[英文](android-en.png) |
| Android | Gradle :app:testDebugUnitTest 两项 Kotlin 测试通过，覆盖键码、摇杆、扳机、HAT 及重复事件合并。:app:assembleDebug 通过。apksigner 验证签名，aapt 确认 org.astrocontroller.demo 版本号 3，arm64-v8a 和 x86_64，签名证书与本机 v0.2.0 一致 |
| 桌面与产物 | make build-linux build-windows 通过。Linux 实际启动及主页检查通过。校验文件 dist/SHA256SUMS。上一版本保存在 dist/v0.2.0/ |

**实机仍需复验。** 本机没有 Pocket 3、实体手柄或 Android 运行环境。JVM 和浏览器测试未覆盖系统按键拦截、真实 WebView 路由及安装过程。测试步骤见 [ANDROID.md](ANDROID.md)。Windows 和 WSL 未运行。CG-5 和 SkyPortal 仍为 BLOCKED_ON_HARDWARE，未开放收发。

# v0.2.0 验收记录 · 2026-12-18

历史版本。Ubuntu 24.04 x86-64、Go 1.27.5、Node 22.24.0、Chrome 153、Playwright 1.66.1。

| 命令或检查 | 结果 |
|---|---|
| go mod verify、go vet ./...、gofmt | 通过 |
| go test ./...、go test -race ./...、go test -cover ./... | 通过，安全状态机 90.7%，Android Go 宿主 87.5% |
| go test -coverpkg=astrocontroller/... -coverprofile=.tools/v02.out ./... | go tool cover -func .tools/v02.out 汇总 80.9% |
| npm ci、npm run test:e2e | 10/10 通过，包括 6 个首版场景、手柄配置与 HAT、键盘映射、故障演练、Chrome 调用 Go Mobile 宿主。已修复偏好加载时的语言切换竞争 |
| make build-linux build-windows | dist/astrocontroller 与 dist/AstroController.exe，amd64。Linux 检查启动参数、版本、网页、配置模块与回环 TCP 两轴版本查询 |
| make build-android | dist/astrocontroller.aar 与 dist/AstroController-demo-debug.apk 构建通过，apksigner verify 通过，aapt 确认 API 26–目标 35，arm64-v8a 和 x86_64 |
| SHA-256 | dist/SHA256SUMS 与本机 dist/v0.1.0/SHA256SUMS 均核验通过 |

## v0.2 复验与限制

1. 先做首版基础检查。按 README 保存独立设备配置，重新加载后确认复用。验证使能、松开、相反方向、反转和紧急停止。微调轴一次只改变预选值。
2. 取得控制权，在故障页丢弃续租，按住方向，应约 500 ms 停止并要求释放。正常续租应在 2 秒上限停止。
3. 跟踪中演练停止失败或丢失回执，均应显示未知。前者位置继续变化，后者保持不变。主动全部停止后回到只读。“断线并停止”直接断开，“断线后继续运动”撤权并进入未知。
4. Android 复验见 [ANDROID.md](ANDROID.md)。桌面 Chrome 的宿主测试未执行 Android WebView。Windows、PowerShell、WSL、CI 矩阵、Android 设备及模拟器均未运行。BLOCKED_ON_HARDWARE 项目包括实体手柄、Pocket 3、功耗、SkyPortal 与 CG-5。未开放任何实机通信。

# v0.1.0 验收记录

2026-12-18，Ubuntu 24.04 x86-64，Go 1.27.5、Node 22.24.0、Playwright 1.66.1、Google Chrome 153.0.8010.52。全部自动化流量在回环接口。没有接触实机。

## 已执行

| 项目 | 结果 |
|---|---|
| go mod verify、go vet ./...、gofmt 检查 | 通过 |
| go test ./...、go test -race ./... | 通过。覆盖拆包、粘包、坏帧、地址、超时、重复、范围、模拟位置、失联、控制权、认证、Origin 和 STOP 优先 |
| go test -cover ./... | 通过。安全状态机 90.2%、协议 96.4%、速率 100%、查询 87.5%、服务 84.3%。单包统计不包括来自其他包的 TCP 测试 |
| go test -coverpkg=astrocontroller/... -coverprofile=.tools/project.out ./... | go tool cover -func .tools/project.out 汇总项目 Go 语句 78.9%，不含浏览器和独立进程测试 |
| npm ci、npm run test:e2e | 6/6 通过。首次发现限时停机后的心跳留下旧警告，修复后通过 |
| go run ./cmd/astrocontroller --demo | localhost:8765 打开，1334×750 检查了中文初始界面。启动未连接、停止、待授权 |
| make build-linux build-windows | 生成 dist/astrocontroller（Linux amd64 静态 ELF）和 dist/AstroController.exe（Windows amd64 PE32+）。SHA-256 见 dist/SHA256SUMS，附 dist/THIRD_PARTY.txt |
| Linux 二进制启动与 TCP 查询 | 缺少 --demo 时拒绝启动。使用 --demo --port 18767 --sim-port 18768 --sim-fault echo 验证首页与两轴 FE、01 拆分请求、回显、应答和校验 |

浏览器自动化检查自定义南半球跟踪、语言和主题持久化、模拟停止失败及恢复、控制连接重建、Shift 与方向键、两秒上限、Esc、失焦、触控按住与释放、模拟手柄按钮与摇杆、拔出、两窗口抢占、只读窗口停止、过期和重复请求、停机代次失效。

## 人工复验

1. 按 README 运行 Demo。首次打开应为中文夜间。检查 [初始界面](demo-zh.png) 和 [英文授权界面](demo-en.png)。切换日间和语言，刷新后偏好保留。
2. 连接并取得控制权。启动恒星跟踪，确认 RA 角度变化、DEC 保持。改变选择不应改变已执行速率。停止后再开始另一模式。
3. 按 Shift + 单方向键，松开任意一个即停止。连续按住超过两秒后应停机，保持不再运动，松开方向键后重新按下才能继续。触屏先启用，松开、切换窗口或取消触控均检查停机。
4. 打开第二个窗口并确认不能抢占。任意窗口均可全部停止。关闭控制窗口，重新连接后不得自动运动。
5. 通过输入诊断模拟下次停止失败。先检查“运动未知”，再主动全部停止，应退回只读。未确认停止前不允许启动。
6. Windows 原生和 WSL 分别试运行。Chrome / Edge 连接实体手柄，记录设备标识、标准映射、L2、摇杆轴、按键、失焦、拔插和重连结果。若方向不符合预期，仅保留诊断记录。

## 未验证范围

- Windows 二进制仅交叉编译。Windows、PowerShell 脚本、WSL 转发、GitHub Actions 矩阵未在相应环境运行。
- BLOCKED_ON_HARDWARE。实体手柄、Pocket 3、CG-5、SkyPortal、转接器、电机方向、实机跟踪精度、断线与停止语义、功耗均无实测结果。
- 标准映射以外的 HAT、重映射、反向、双轴控制、Android 原生桥接及低功耗策略留给后续版本。TCP 模拟端口与 Web 虚拟控制分离，不能据此推断实机传输安全。
