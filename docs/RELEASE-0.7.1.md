# AstroController v0.6.9 至 v0.7.1 开发报告

2026-12-30 · Android Jog · 本地版本记录

## 交付范围

从 main 上的 b6dbd4c 恢复。中断时 v0.6.7、v0.6.8 的实现、测试、现场资料和图片已在工作树。核对原 dist/SHA256SUMS 中的五项文件后保存 v0.6.8 基线 2e47271。保留原任务清单 [todo.md](todo.md) 和原测量记录。原 APK 已另存 dist/v0.6.8/AstroController-jog-debug.apk，SHA-256 为 fb0aadb5d4847174b52c3d9297cdb9a86a30eaddc40907ac06b2f9b09f6e261e。新旧版使用同一调试证书，Android 通常不允许直接覆盖降级。

| 标签 | 软件功能 | 自动化结果 | 白天实机 | 夜间天文 |
|---|---|---|---|---|
| v0.6.9 · e57b94f | 5 档时长、编码器差值、误差、复测与日志 | Go 及竞态通过，Python 6、Android 8、界面 38 通过 | 未验收 | 未验收 |
| v0.7.0 · fe4c99f | 持续模拟、点动互锁、超时与只读重连 | Go 及竞态通过，Python 6、Android 8、界面 39 通过 | 未验收 | 未验收 |
| v0.7.1 | 半球、速率、保存、按键、双语及离线 AUX 对照 | Go 及竞态通过，Python 7、Android 8、界面 40 通过 | 未验收 | 未验收 |

## 安装包

| 文件或标识 | 内容 |
|---|---|
| 安装包 | dist/AstroController-jog-debug.apk |
| 应用 | org.astrocontroller.demo.jog · 0.7.1-jog · versionCode 18 |
| 架构 | arm64-v8a、x86_64 |
| APK SHA-256 | c3067b099d7057fc6ccfdf7240aea4f9608953713366fcc95987de15f1a402c1 |
| 调试签名证书 SHA-256 | 4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95 |

## 使用与测量

打开 [Jog](jog-071.png)，核对左上角版本，在空闲时点[“模拟”](lab-071.png)。可离线使用。选定半球、模式和时长，点“保存设置”将偏好写入本机文件。重载后保持空闲。点开始或按 A，按 B 或屏幕停止，等 5 秒复测结束后导出本轮文件。下一次开始会替换本轮数据。Android 系统分享可能销毁当前 WebView，先保存再退出。模拟文件名带时间戳及 tracking_lab，JSON 以 source=simulation、motion=UNKNOWN 标识。实机日志另走“验收与日志”。

- 以单调时钟每秒取一对模拟位置，记录起点、终点、停后 5 秒复测和提前停止时的不足 1 秒尾段。报告 samples 按 columns 顺序存储。定时测试覆盖 30、60、300、600 和 1800 秒。自动化用注入时间验证长时计算，未做半小时实机或真机耐久测试。
- 位置每圈 2²⁴ 计数，换算因子 1296000 / 2²⁴ 角秒。相邻采样按最短有符号差累加，正反跨零均处理，恰好半圈拒绝。间断过长可能无法判断跨圈数。均速按运行段计算，零时长不计算均速。复测单独记录漂移。理论值按目标速率积分，模拟编码器按量化后速率舍入到整计数。误差为模拟读数减理论值。
- 持续模拟与单轴按住点动互斥。停止并复测后才可开始另一种动作。点动采用模拟速度 30″/s，限 10 秒。实体键先按住 L2 再按方向，释放、失焦或心跳过期结束操作。失联进入运动未知，模拟驱动继续运行。只读重连后必须显式停止。持续模拟日志最多保存起点和最近 7199 个运行样本，另加复测及最近 256 条事件。
- [速率模型与原始抓包](PROTOCOL.md#v071-离线速率核对) 对照发现比例仍不确定。南半球是符号反转模型，月球使用平均速率，不包含实际月球星历或赤纬补偿。速率预览无法直接驱动 CG-5。

## 验证环境与复现

Linux amd64，Go 1.27.5，Node 22.24.0，桌面 Chrome 153，JDK 17，Gradle 8.11.1，Android SDK 35。每版均在本地运行下列检查。Android 单测为主机 JVM 测试，界面端使用 Playwright、回环设备和模拟原生输入。Windows 仅交叉编译。没有连接实机或通过 ADB 安装。

```bash
source scripts/dev-env.sh
export GOPROXY=off GOMAXPROCS=2
go mod verify
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
python3 -B -m unittest discover -s tests -p test_skyportal_capture.py
make build-linux build-windows
bash scripts/build-android.sh --offline --rerun-tasks
source scripts/android-env.sh
python3 scripts/check-jog-apk.py
npm run test:e2e
```

校验脚本检查包名及版本、APK 签名、两份原生库与对应 AAR 剥离符号后的字节一致性，并逐文件核对内嵌 Jog 界面。发布目录的 SHA256SUMS 包含当次构建五个产物。在 dist 下运行 sha256sum -c SHA256SUMS 复核。

## 仍需实机证据

1. 既有四方向点动和静止状态跟踪清零记录继续有效。运动中的双轴清零、RA 方向和速率仍需按[原短测流程](ANDROID.md#北半球恒星短测)在场验证。限定同一 CG-5、两轴 MC 5.07 和已核实的转接器。每轮独立确认，主机约 29.9 秒请求停止，500 ms 前台租约，保留 B 和屏幕停止。限时不保证机械在期限内停下。
2. 硬件通信看门狗能力未确认。断电之外不能依赖 Wi-Fi 丢失、应用退出或收到回执来证明停转。保持有人值守、可立即物理断电。缺回执、漂移或异常时停止试验，保留日志和独立现场观察。
3. 长时、持续、南半球、多速率和无人值守实机跟踪均未开放。开放前还需独立验证传输故障、恢复、断线后实际轴状态、速度比例、方向、机械净空和限位，并重新授权。
4. Retroid 真机布局、按键映射、后台切换、蓝牙接收长日志及长时间运行功耗待复验。夜间需另行核对极轴、恒星漂移和跟踪精度。离线结果无法提供这些证据。
