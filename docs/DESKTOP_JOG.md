# Windows 和 Linux Jog

## v0.8.0

三端共用严格停机与停止后只读复查。保持能立即物理断电。实机运动最长 300 秒，Lab 提供长时模拟。 [通信恢复](TRACKING_RECOVERY.md)

## 历史报告和校准

在历史页下载报告或导入旧版文件。默认按 Windows 用户应用数据目录或 Linux XDG 数据目录保存。使用 `--config-dir` 时保存在所选目录内。 [报告](PERSISTENT_REPORTS.md) · [校准](CALIBRATION_LAB.md)

## v0.7.8 停止检查

桌面和 Android 共享停止回执及编码器验证。收到可靠的双轴零速回执后测量位置，再约 1、3、5、10 秒复测。回执未确认、缺少回复或任一轴变化时显示断电提示。保持独立物理断电可用。 [停止验证](SAFE_STOP_VERIFICATION.md)

Windows、Linux 和 Android Jog 运行同一界面、CG-5 驱动与安全控制器。三端共享双轴 5.07 固件预检、点动 1–9 档、10 秒单轴上限、500 ms 前台租约、恒星短测速率与时限、停止确认、故障锁定以及静止诊断和重连流程。

## 启动

连接已核实的 SkyPortal Wi-Fi，现场确认网络名称、双轴静止、跟踪关闭、线路与两轴净空、连接独占并能立即物理断电。打开终端，确认当前 Wi-Fi 网卡名称。

Windows PowerShell 可用 `Get-NetAdapter` 查看网卡。将示例中的 Wi-Fi 换成实际名称。

```powershell
.\dist\AstroController.exe --jog --skyportal-interface "Wi-Fi"
```

Linux 可用 `ip link show` 查看网卡。将示例中的 wlan0 换成实际名称。

```bash
./dist/astrocontroller --jog --skyportal-interface wlan0
```

打开终端打印的完整本地 URL，包括 `#` 后的会话密钥。界面只监听本机。每次连接都会核对明确选择的无线网卡、`1.2.3.0/28` 主机地址及 `1.2.3.4` 网关。桌面端将 Socket 绑定到该网卡和本地地址，只连接 `1.2.3.4:2000`。发现多地址歧义或无法绑定时，界面报告连接问题。Windows 使用系统接口类型与网关信息，Linux 使用无线接口和 IPv4 默认路由。设备身份由现场网络核对及 AUX 固件预检共同约束。Demo 与 Inspect 分别由 `--demo` 和 `--real` 启动，仍是独立模式。

## 控制与验收

1. 使用浏览器的屏幕方向可点动。支持浏览器识别为标准映射的手柄。先让按键回到中立，再按 L2 加方向。A 启动已预检的恒星短测或已确认的只读诊断，B 请求停止运动或取消诊断。关闭页面、失焦或手柄拔出时撤销输入。
2. 诊断设置、校验、停机回执和故障处理见 [安全约束](SAFETY.md) 与 [诊断流程](COMMUNICATION_DIAGNOSTICS.md)。诊断可下载 JSON 或 CSV，点动及跟踪报告下载 JSON。导出文件来自本地会话，检查 source 后再归档。
3. 首轮先做双轴 100 轮、1000 ms 间隔、5000 ms 等待的只读诊断，按 B 验证取消。通信复核后，逐轮执行 Original 30 秒主动停止、30 秒自动停止及 60 秒测试。失去可信停止证据或运动异常时立即物理断电。
4. 完成后按 Ctrl+C 关闭终端服务。进程收到中断时向同一个安全控制器请求停止并等待清理。强制终止或 TCP 队头阻塞依然可留下实际运动。现场确认停转后再离开。
