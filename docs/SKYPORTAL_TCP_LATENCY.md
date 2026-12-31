# SkyPortal TCP 长延迟

## 已核实的现场证据

九份 Android 只读日志及三份 Windows CSV 已归档。两个完整 pcapng 的原始副本及校验值在本地 `tmp/acceptance-v0.7.6/`。为了在 Git 中保留可复核证据并排除同一捕获中的其他会话，仓库保存了两条 SkyPortal TCP 流及各自的 SHA-256。表中包号对应原始 pcapng，裁剪后的文件会重新编号。任务提到的独立 `skyportal_test.py` 源文件仍缺失。

| 证据 | 独立核对结果 |
|---|---|
| [Android v0.7.5](ACCEPTANCE.md#v076-网络证据) | 301 次的七组与任务数字相符。其中 293 次按时、1 次有效迟到、7 次到期无完整回复。全部九组共 728 次，715 次按时、5 次有效迟到、8 次到期无完整回复。无位置变化 |
| [Windows 20:41 CSV](acceptance/windows-0.7.6/skyportal_test_20261230_204117.csv) | 24/25 完成。最后 RA 请求在 811.11 ms 时已取得回显，缓冲中还有 7 字节位置残片 |
| [Windows 20:45 CSV](acceptance/windows-0.7.6/skyportal_test_20261230_204509.csv)及[抓包](acceptance/windows-0.7.6/skyportal_windows-stream5.pcap) | 应用 225/226。原抓包流 5 的第 1053 包为最后的 DEC 查询，第 1059 包含完整回显和位置，晚 896.9877 ms 到达 |
| [Windows 20:53 CSV](acceptance/windows-0.7.6/skyportal_test_20261230_205343.csv)及[抓包](acceptance/windows-0.7.6/test2-stream3.pcap) | 应用和流 3 重组各有 600 次完整位置回复，双轴位置分别固定 16772174 和 17958。CSV 中位数 30.665 ms，平均 66.1358 ms，最大 2568.31 ms，使用线性内插复算 P95 66.70 ms、P99 1097.18 ms（最近秩分别为 66.60、1097.13 ms）。20 次 >400 ms、11 次 >800 ms、2 次 >2000 ms |

以 TCP 相对序列号分别重组两个方向，核对重叠字节一致，从到达顺序计算最后缺口填满的时刻，再逐条校验请求、回显及位置帧。流 3 共见 3 处先收到越过缺口的数据，Wireshark 标记客户端 9 个、模块侧 14 个重传段。第 149 轮 RA 的原始包 1260 发起查询。包 1262 在 63.5483 ms 到达，序号 4448，长度 8。此时等待序号 4441。包 1266 在 2567.3492 ms 补齐序号 4441 起的 7 字节，应用才可按序取得完整的 15 字节回显及位置回复。应用记录 2568.31 ms，包含本机接收和处理时间。

以上证据验证了所捕获连接的 TCP 长尾和队头阻塞。无线信道、SkyPortal 固件与 TCP 协议栈各自的贡献仍未知。同一连接上的本地停止写入、可信停止 ACK、停后位置复测和现场观察各提供一层证据。清零本地写入后依然可能等待 TCP 重传。

## Windows 独立只读采集

1. 确认跟踪关闭、双轴静止、连接独占。连接同一 SkyPortal Wi-Fi。用 Wireshark 选择该 Wi-Fi 接口，可以先用捕获过滤器 `host 1.2.3.4 and tcp port 2000`。
2. 在 PowerShell 进入项目目录，执行下列命令。默认双轴、300 轮、1000 ms、3000 ms。加 `--version` 会在开始时查询固件。Ctrl+C 关闭会话并保存已采集内容。检测到移动、到期无完整回复、坏帧或断线时结束。
3. 保存原始 pcapng 与同一轮 JSON、CSV。用显示过滤器 `ip.addr == 1.2.3.4 && tcp.port == 2000`，在对应 `tcp.stream` 内检查相对序号、TCP 段长度和接收时间。可用 `tcp.analysis.retransmission || tcp.analysis.out_of_order || tcp.analysis.lost_segment` 辅助定位，再查看前后帧和重组结果。抓包侧漏包也会出现序号缺口。用工具记录的 UTC TX、Echo、RX 和每次 recv 的时间戳对齐日志，计算完整 AUX RTT。
4. 归档三份文件与轴、轮数、间隔、等待上限和现场观察。仅处理采集文件，Windows 桌面应用仍处于原有隔离模式。

```powershell
py -3 tools/skyportal_probe.py --confirm-stationary
```
