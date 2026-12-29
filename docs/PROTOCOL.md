# 设备协议证据与验证边界

v0.6.0 在 Android Inspect 增加手动只读联调。v0.6.2 的手动零速测试有独立入口与证据。以下记录区分官方 App 实录、模拟样本和待验收项目。每套实际设备仍需独立核验。

## Celestron CG-5 与 SkyPortal

[Celestron 兼容表](https://www.celestron.com/products/skyportal-wifi-module)列出 CG-5 搭配专用 AUX 分线器的组合。参见[专用转接线说明](https://www.celestron.com/products/cable-starsense-to-cg5-cable)。该兼容表不能验证自制转接器的接线或本机 MC 5.07 回包。

研究日期 2026-12-18。参考 INDI indi-celestronaux 于提交 a8abe24e17d27c8ff0b0483deaa9347a82e636f0 的 [auxproto.h](https://github.com/indilib/indi-3rdparty/blob/a8abe24e17d27c8ff0b0483deaa9347a82e636f0/indi-celestronaux/auxproto.h) 与 [auxproto.cpp](https://github.com/indilib/indi-3rdparty/blob/a8abe24e17d27c8ff0b0483deaa9347a82e636f0/indi-celestronaux/auxproto.cpp)。这两个文件的许可头为 LGPL-2.1-or-later。只核对字段、常数和校验规则，独立实现，无链接或移植。运行时 WebSocket 库 github.com/coder/websocket v1.8.17 为 ISC，见 THIRD_PARTY.txt。

模拟帧为 3B、长度 n、源、目的、命令、数据、校验。n = 3 + 数据字节数。长度至校验的字节和模 256 为零。模拟器仅接受 APP 20 到 10/11 的无数据 FE（版本）或 01（位置）。响应对调地址。示例按上述字段手算，非抓包。RA 版本请求 3B 03 20 10 FE CF，回复 3B 05 10 20 FE 05 07 C1。位置采用一圈 2^24 单位大端无符号，版本用两个字节，均为模拟约定。解码只接受 n=3…32，遇噪声或校验错误重同步。模拟只读客户端每次请求使用独立连接，超时或取消即关闭，忽略回显、错误地址和非匹配帧。

[Celestron 串口文档](https://s3.amazonaws.com/celestron-site-support-files/support_files/1154108406_nexstarcommprot.pdf) 面向手柄。不能据此向 AUX 直接发送手柄命令。[NexStar Site](https://www.nexstarsite.com/) 与 [HBG3 讨论](https://www.cloudynights.com/forums/topic/854327-homebrew-gen3-pcb-wifibtgpsmusbrelay/) 为后续线索，未作为本机验证依据。

### 2026-12-28 SkyPortal 实录

来源为用户提交的 `PCAPdroid_28_12_17_27_04.pcap`。按 TCP 序列号离线重组双向字节流，通过 AUX 长度和校验和筛选帧。AUX 在 TCP 流 5，经 `1.2.3.4:2000` 收发。抓包中的客户端地址为 PCAPdroid 虚拟地址 `10.215.173.1`，Retroid Wi-Fi 地址由用户报告为 `1.2.3.5/28`。前一条同端口会话查询模块自身信息。

| 查询 | 实录 |
|---|---|
| RA 版本 `0xFE` | 包 37 发请求，包 39 含回显和有效回复 `3b051020fe0507c1`，数据为 5.07。 |
| DEC 版本 `0xFE` | 官方 App 本次未查询 DEC 版本。下方 Inspect 实录已取得该轴回复。 |
| RA 位置 `0x01` | 27 条有效回复，包 140 首次返回数据 `04 82 12`。 |
| DEC 位置 `0x01` | 26 条有效回复，包 143 首次返回数据 `ff f9 ac`。 |

观察到源地址 `0x20` 向 RA `0x10`、DEC `0x11` 发送，应用收到请求回显及独立应答。读数有变化，记录也包含官方 App 发出的控制类流量。Inspect 离线验证只使用上述读查询与匹配回复。实录未验证转接器的电气条件、轴位置的物理精度或停止语义。用户随后确认已核实接线、电平及供电，并授权手动读取版本和位置。

### v0.6 实机只读允许列表

仅 Android Inspect 可在每轮确认后建立一个 TCP 连接。拨号上限 2.5 秒，整轮上限 7 秒。每次查询最多等待 1 秒，最多读取 4096 字节。只接受当前请求的完整回显之后出现的反向回复。核对地址、命令、长度和校验，跳过其他帧。首个查询失败后关闭连接，尚未查询项为 skipped。无用户可编辑的出站字节。

| 顺序 | tx 十六进制 | 回复数据长度 | 依据 |
|---|---|---|---|
| RA 版本 | `3b032010fecf` | 2 | 包 37、39 |
| RA 位置 | `3b03201001cc` | 3 | 包 138、140 |
| DEC 位置 | `3b03201101cb` | 3 | 包 141、143 |
| DEC 版本 | `3b032011fece` | 2 | Inspect 实录中 DEC 返回 5.07 |

### Inspect 双轴回读实录

2026-12-28，用户提供 Retroid 上一次 `source=skyportal`、`scenario=read_once` 的 CG-5 诊断报告。四个 tx 依次与上表一致，每个 echo 均与对应 tx 字节相同。下表按日志中的毫秒时间戳计算从 tx 到 rx 的间隔。

| 查询 | 匹配的 rx | 数据 | 间隔 |
|---|---|---|---|
| RA 版本 | `3b051020fe0507c1` | `05 07`，5.07 | 25 ms |
| RA 位置 | `3b06102001fffffecd` | `FF FF FE`，359.99995708465576° | 32 ms |
| DEC 位置 | `3b06112001000000c8` | `00 00 00`，0° | 26 ms |
| DEC 版本 | `3b051120fe0507c0` | `05 07`，5.07 | 22 ms |

12 帧长度和校验均正确。四条回复的源、目的、命令及载荷长度与各自请求相符。首条 tx 至末条 rx 跨度 106 ms，其中两次 DEC 查询间有 1 ms 的时间戳差。报告中的 RA 和 DEC 耗时分别为 56.802 ms 和 48.858 ms。日志按匹配规则过滤，不能替代全量总线抓包。

RA 计数为 2²⁴ − 2，比一圈少两个计数。换算为角度后距 0° 约 0.1545 角秒。按四位小数显示会舍入到 360.0000°，v0.6.2 在此处显示 359.999957°。DEC 的全零数据是有效读数。单次轴位置不能说明天球坐标、机械零位或运动状态。

[回归测试](../drivers/skyportal_test.go)在内存流重现上述四组查询、回显及回复。另用官方 App 的不同位置样本覆盖 DEC 版本缺失的情形。未打包抓包文件，未重放其他指令。角度暂按无符号 24 位计数换算，未经位置精度校准。日志中 tx 是已成功写入连接的查询，echo 和 rx 分别为匹配回显和有效回复，不保留其他总线数据。

### 双轴手动零速回执证据

2026-12-28 离线复查同一份官方 App 抓包的 TCP 流 5。表中包号对应原文件，时间为请求至回执的抓包时间差。两个回复包都先包含与请求相同的回显，再有独立的反向帧。回显不能单独计为回执。

| 轴 | 请求包与完整帧 | 回执包与独立回复 | 间隔 |
|---|---|---|---|
| RA | 44 · `3b0420102400a8` | 46 · `3b0410202401a7` | 29.149 ms |
| DEC | 47 · `3b0420112400a7` | 49 · `3b0411202401a6` | 75.364 ms |

两次请求均为 `0x24`，载荷只有 `00`。回执对调源和目标，命令相同，载荷只有 `01`。长度和校验和正确。后续同类零速请求包括 RA 包 240、276 和 DEC 包 306、357。参考 Paquette 的 NexStar GPS AUX 资料中[手动移动](https://paquettefamily.ca/nexstar/NexStar_AUX_Commands_10.pdf#page=25)和[跟踪速率](https://paquettefamily.ca/nexstar/NexStar_AUX_Commands_10.pdf#page=27)的区别。旧型号资料仅用于解释，测试帧以本机抓包为依据。

包 369 的 RA 速率请求载荷为 `003bb7`，包 372 的 DEC 速率请求载荷为 `000000`。之后 RA 位置从包 379 的 `04ae55` 变到包 441 的 `04b23a`。不能据此认定手动零速关闭跟踪。此抓包没有 RA 跟踪清零的证据。Zero Check 不发送跟踪速率，不能验证跟踪停止或机械停转。

v0.6.2 仅在单独授权的 Android Zero Check 中复用固定 Wi-Fi 路径和 TCP 端点。经逐次现场确认，在同一连接依次查询 RA、DEC 的 `FE`，均匹配 `05 07` 后才按表中顺序各发一次。每步严格核对首帧回显、第二帧回复及校验。协议异常、超时、版本不符或取消均终止，不重同步、不重连、不重发。日志默认省略帧，启用后仅记录已写出的帧与匹配的回显、回复。连接超时 2.5 秒，单步最多 1 秒，整轮上限 7 秒。[内存流测试](../server/zero_test.go)覆盖上述正常与失败序列。用户已提交一次实机回执，见下表。

### Zero Check 双轴实机回执

2026-12-28，用户提交 Android Zero Check v0.6.2 日志，`source=skyportal`、`scenario=manual_zero_ack`、`at=1798508654518`。时间以报告中的 `at` 为起点，单位为毫秒。每步的 echo 与对应 tx 逐字节相同。echo 与 rx 虽在同一毫秒记录，但为两条独立的帧。

| 步骤 | tx | rx | tx / echo / rx 相对时间 | tx 至 rx |
|---|---|---|---|---|
| RA 版本 | `3b032010fecf` | `3b051020fe0507c1` | 37 / 64 / 64 | 27 ms |
| DEC 版本 | `3b032011fece` | `3b051120fe0507c0` | 64 / 144 / 144 | 80 ms |
| RA 手动零速 | `3b0420102400a8` | `3b0410202401a7` | 145 / 166 / 166 | 21 ms |
| DEC 手动零速 | `3b0420112400a7` | `3b0411202401a6` | 167 / 197 / 197 | 30 ms |

全部 12 帧长度和校验和正确。固件回复均为 `05 07`。两条零速请求及各自反向回复与上方官方 App 包 44、46、47、49 一致。两轴回复的载荷均为 `01`，两轴的 `ack=true`、`status=ack` 与报文相符。DEC 手动零速在 RA 回执后 1 ms 发出。本次日志中没有重复请求或跟踪设置。

首条 tx 到末条 rx 共 160 ms，其中两条手动零速从 RA 发出到 DEC 回执共 52 ms。报告起点到最后回执共 197 ms。这些是 App 记录的通信时间，不能用作电机停转耗时或超时阈值。`motion=UNKNOWN` 符合预期。此次只验证本机这一次的协议回执，没有运动前后位置序列或机械状态观测。

## Sky-Watcher HEQ5 与 SynScan Wi-Fi Adapter

候选设备为 [HEQ5 SynScan GoTo](https://www.skywatcher.com/product/heq5-synscan/) 和[赤道仪用 SynScan Wi-Fi Adapter](https://www.skywatcherusa.com/products/synscan-wifi-adapter)。厂商的[开发资料目录](https://www.skywatcher.com/download/manual/application-development/)分别提供电机控制器、SynScan App 及手柄串口协议。

| 连接路径 | 通信对端和依据 | 计划范围 |
|---|---|---|
| 适配器直连 | [Motor Controller Command Set 第 5 页](https://inter-static.skywatcher.com/downloads/skywatcher_motor_controller_command_set.pdf#page=5)描述 UDP 11880，请求和响应各自使用单个数据报。接入点模式与加入已有网络时地址来源不同。 | 首选研究路径。v0.5 只在回环或内存中验证数据报边界和查询匹配。 |
| 经 SynScan App 转发 | [SynScan App Protocol](https://www.skywatcher.com/download/manual/application-development/) 的对端是运行该应用的设备。 | 独立候选驱动，不能把应用端点当成适配器地址。 |
| 经手柄串口 | 同一目录的 SynScan Serial Communication Protocol 描述手柄接口。 | 后续按手柄型号和固件独立评估。 |

文档中的端口只供研究，禁止据此自动访问硬件。实机前需核实具体 HEQ5 版本、适配器与电机板固件、网络模式、每轴计数和方向、可用只读查询及回复格式。离线样本标注来源，区分手册推导、模拟生成和设备实录。

## 新增组合的证据记录

每份记录注明赤道仪型号与实例、控制板和固件、适配器和固件、协议版本、平台、日期、样本来源、允许操作、预期与实测结果、失败情形和未验证项。日志按需开启，导出前移除令牌、网络标识和设备唯一标识。更换接口或固件后复核受影响的能力，禁止沿用其他组合的运动授权。

## v0.5 本机测试向量

- Celestron AUX 沿用前述模拟约定。回环服务回显请求，拆分应答，位置固定为 90° 和 270°。支持模拟无效校验与 DEC 无回复。
- Sky-Watcher 依据[厂商命令表第 4 页](https://inter-static.skywatcher.com/downloads/skywatcher_motor_controller_command_set.pdf#page=4)构造只读测试向量。使用小写 e、a、j 分别查询控制板版本、每圈计数和轴位置。通道 1、2 分别作为 RA、DEC。版本以原始六位十六进制字符串表示。每圈 0x100000 计数及版本码 032F00 均为人为选取的测试数据，不能据此推断 HEQ5 的真实参数。位置低字节在前，去除 0x800000 偏置后按每圈计数换算到 [0,360) 度。
- 数据报单次完整收发。每次查询使用单独的已连接 UDP 套接字，保留该端口到整轮读取结束，防止前一查询的重复包混入。样例故意重复回复，测试另覆盖不同来源、截断、多余字节和无效十六进制。
- 记录报文默认关闭。TCP 日志按实际读写分段，单行不保证恰好一帧。UDP 单条对应一个数据报。未加入任何设备直连或电机运动报文。
