# 设备协议证据与验证边界

截至 v0.5.0，只有本地模拟和回环测试可用。下列资料用于设计驱动和离线测试。每套实际设备仍需独立核验。

## Celestron CG-5 与 SkyPortal

[Celestron 兼容表](https://www.celestron.com/products/skyportal-wifi-module)列出 CG-5 搭配专用 AUX 分线器的组合。参见[专用转接线说明](https://www.celestron.com/products/cable-starsense-to-cg5-cable)。该兼容表不能验证自制转接器的接线或本机 MC 5.07 回包。

研究日期 2026-12-18。参考 INDI indi-celestronaux 于提交 a8abe24e17d27c8ff0b0483deaa9347a82e636f0 的 [auxproto.h](https://github.com/indilib/indi-3rdparty/blob/a8abe24e17d27c8ff0b0483deaa9347a82e636f0/indi-celestronaux/auxproto.h) 与 [auxproto.cpp](https://github.com/indilib/indi-3rdparty/blob/a8abe24e17d27c8ff0b0483deaa9347a82e636f0/indi-celestronaux/auxproto.cpp)。这两个文件的许可头为 LGPL-2.1-or-later。只核对字段、常数和校验规则，独立实现，无链接或移植。运行时 WebSocket 库 github.com/coder/websocket v1.8.17 为 ISC，见 THIRD_PARTY.txt。

模拟帧为 3B、长度 n、源、目的、命令、数据、校验。n = 3 + 数据字节数。长度至校验的字节和模 256 为零。模拟器仅接受 APP 20 到 10/11 的无数据 FE（版本）或 01（位置）。响应对调地址。示例按上述字段手算，非抓包。RA 版本请求 3B 03 20 10 FE CF，回复 3B 05 10 20 FE 05 07 C1。位置采用一圈 2^24 单位大端无符号，版本用两个字节，均为模拟约定。解码只接受 n=3…32，遇噪声或校验错误重同步。模拟只读客户端每次请求使用独立连接，超时或取消即关闭，忽略回显、错误地址和非匹配帧。

[Celestron 串口文档](https://s3.amazonaws.com/celestron-site-support-files/support_files/1154108406_nexstarcommprot.pdf) 面向手柄。不能据此向 AUX 直接发送手柄命令。[NexStar Site](https://www.nexstarsite.com/) 与 [HBG3 讨论](https://www.cloudynights.com/forums/topic/854327-homebrew-gen3-pcb-wifibtgpsmusbrelay/) 为后续线索，未作为本机验证依据。

缺少本机 CG-5 MC 5.07 + 该转接器 + SkyPortal 的被动抓包、总线竞争、源地址、回显与响应长度验证。实机收发均关闭。后续先核实电气与被动流量，核验两轴只读帧，再单独评审允许列表及超时策略。运动方向、速率编码与停止语义未验证。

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
