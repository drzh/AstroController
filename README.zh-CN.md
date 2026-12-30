[English](README.md) | [简体中文](README.zh-CN.md)

# AstroController v0.6.6

**本版只需安装 Android Jog。** 同签名 APK 可覆盖升级 v0.6.5。仅限已核实的 CG-5、自制 AUX 转接器和 SkyPortal。无线断线可能导致电机持续运动。使用时须在场并能随时物理断电。界面默认中文，点 EN 可切换英文。

| 入口 | 构建或启动方式 | 用途 |
|---|---|---|
| Jog | `dist/AstroController-jog-debug.apk` | 1～9 档单轴点动、跟踪清零、双轴读数和日志 |
| Inspect | `--real` 或 Android Inspect | 桌面离线诊断。已安装的 Android 版可手动只读查询 |
| Zero Check | Android Zero Check | 独立双轴手动零速测试 |
| Demo | `--demo` 或 Android Demo | 模拟手柄、跟踪和校准 |

[Android 安装与测试](docs/ANDROID.md)提供实机步骤。桌面程序在项目目录执行下列命令之一后访问本机网址。

```bash
./dist/astrocontroller --real
```

```powershell
.\dist\AstroController.exe --real
```

## 跟踪清零与日志

用户确认 v0.6.5 在 CG-5 上的四方向点动均正常。v0.6.6 增加单独确认的跟踪零速检查，禁止启动跟踪。可先离线点“验收与日志”核对空记录提示。旧 WebView 无法显示摘要时仍可打开原始 JSON 并分享。

1. 卸下镜筒和配重，检查两轴与线缆净空，人在电源旁，确认两轴静止且跟踪已关闭。退出其他控制软件，核实 SkyPortal 热点。
2. 点击“跟踪清零 → 准备清零”，核实[清单](docs/jog-tracking-confirm.png)并确认一次。程序核对两轴 MC 5.07、读取初始位置，依次发送 RA 和 DEC 跟踪零速，各一次。RA 帧由资料推导，DEC 帧与官方 App 抓包一致。
3. 回执齐全后程序读一次位置，等 5 秒再读一次。核对[两次清零后读数](docs/jog-tracking-zero.png)，在[验收与日志](docs/jog-tracking-report.png)填写现场状态并分享 JSON。B 键可取消剩余步骤。**运动异常或无法确认静止时立即物理断电。** 读数相同只表示该时段净变化为零。[验收标准](docs/ACCEPTANCE.md#v066-跟踪清零与日志) · [协议证据](docs/PROTOCOL.md#v066-跟踪清零)

## Android 实机点动

1. 打开 [Jog v0.6.6](docs/jog-locked.png)，确认左上角版本。卸下镜筒和配重，确认两轴与线缆有足够空间，设备静止且跟踪已关闭。退出其他控制软件，核实热点。
2. 在 1～9 档中选择档位。初次建议用默认 6 档短按。点“准备点动”，核对[现场清单](docs/jog-confirm.png)，在清单下方一次确认全部条件。双轴 MC 5.07、手动零速回执和位置读数通过后出现[就绪界面](docs/jog-ready.png)。
3. 15 秒内按住一个屏幕方向，或按住 L2 再按十字键。左右为 RA−、RA+，上下为 DEC+、DEC−。每轮只动一轴，复核所选轴固件后发令。10 秒为按住上限，输入超时为 500 ms。点动停止只清除手动速度。
4. 松开、按 B 或“停止点动”请求两轴手动零速，活动轴优先。**运动异常或无法确认停转时立即物理断电。** 回执不完整会[锁定会话](docs/jog-fault.png)。
5. 双轴零速回复后读取结束位置。打开[验收与日志](docs/jog-report.png)，核对通信、回执与两轴计数变化，手动记录机械运动和停转，分享 JSON。[验收标准](docs/ACCEPTANCE.md#v065-jog-验收) · [协议证据](docs/PROTOCOL.md#v065-档位与位置) · [安全限制](docs/SAFETY.md)

## 屏幕常亮

点击顶栏的“屏幕常亮”。默认关闭，各应用分别保存。Android 在应用暂停时释放常亮，返回前台后恢复偏好。桌面端需浏览器支持屏幕唤醒锁。开关不会建立设备连接，也不会恢复上次测试。

## Android 读取 CG-5

1. 仅使用已核实的 CG-5 和 SkyPortal 组合。退出官方 SkyPortal App 及其他控制软件，连接模块的直连热点。若 Android 提示无互联网，选择保持连接。请自行核对热点名称。应用检查非 VPN 的 Wi-Fi、`1.2.3.0/28` 网段及网关 `1.2.3.4`，无法认证模块身份。
2. 打开 **Inspect**，选内置 **CG-5 Advanced GT**。可先勾选“记录本次查询报文”。点“读取实机”，核对地址 `1.2.3.4:2000`，勾选确认框，再点“确认读取一次”。每次查询都需要重新确认。启动、从后台恢复、保存档案和离线测试均不会访问赤道仪。
3. “实机轴位置”显示 [0°, 360°) 范围内的轴角度和 MC 版本。轴角度不能直接当作天球坐标。本套 CG-5 的首次 Inspect 实测中两轴均返回 5.07。接近一圈时会增加显示位数，例如 359.999957°。完整读数或部分成功的结果可在日志中查看。横线表示缺少数值或数据已过期。
4. 首次失败或四项查询结束后即断开，不轮询、不自动重试。按“取消”可中止。离开应用前通过“诊断日志 → 分享日志”保存结果。日志包含读数和时间，省略设备名、地址及会话信息。可选报文记录只含发出的查询、匹配的回显和有效回复。分享前请检查内容。

[确认窗口](docs/inspect-confirm.png) · [协议证据](docs/PROTOCOL.md) · [安全限制](docs/SAFETY.md)

## 对比两次 CG-5 读数

**离线示例。** 在 Inspect 中选择 CG-5，选“CG-5 抓包 · 位置对比”，点击“运行离线测试”。[对比表](docs/inspect-pair.png)使用官方 App 抓包中每轴两次历史位置，来源为 `capture`。不连接设备，不记录新报文，也不会把历史样例用作实机基准。

**Android Inspect。** 两次读取须使用同一台已核实的赤道仪和同一热点，保持设备静止、跟踪关闭。完整读取一次后，点“位置对比 → 再次读取…”，在 30 秒内重新确认读取。也可直接点“读取实机”。每次都需单独确认，不自动轮询。单次位置查询最多等待 3 秒，整轮仍限 7 秒。

[结果示例](docs/inspect-delta.png)列出两个 24 位计数、位置回复间隔、带符号的差值及平均变化率。按短弧计算，假定期间转动不足半圈。通信延迟会影响估计，计数相同也不能证明机械停转。读取失败、基准过期、切换档案、清除结果或退出会话后需重新建立基准。保存第二次诊断日志即可保留两组计数。

## Android 双轴手动零速回执测试

**仅限已验证的这套 CG-5 和 SkyPortal。** 本测试不能用于急停，也不关闭跟踪。[首次实机日志](docs/PROTOCOL.md#zero-check-双轴实机回执)已确认两轴分别回执，运动状态仍为未知。[回执示例](docs/zero-replies.png)截图使用模拟数据。

1. 确认设备静止、跟踪已关闭，镜筒和配重已卸下，两轴无碰撞或缠线风险，人在现场且能立即物理断电。关闭其他控制软件，核对自己的 SkyPortal 热点。
2. 打开 [Zero Check](docs/zero-ready.png)，可选“记录本轮报文”，点击“准备测试”。每轮在[现场确认窗口](docs/zero-confirm.png)逐项勾选四项。取消不会发包。点“确认发送一次”后，在同一连接上查询 RA、DEC 固件。两轴均为 5.07 才向 RA 发一次手动零速，收到有效 RA 回执后才向 DEC 发一次。
3. 任一步失败即结束，不自动重试。请现场核实设备状态。收到两轴回执后仍显示**运动状态未知**。离开前通过“诊断日志 → 分享日志”保存结果，核对 `manual_zero_ack` 和各轴的 `ack` 值。每轴还显示版本查询和手动零速请求的耗时，包含通信和回执验证时间。

## 离线诊断

1. 打开 Inspect，选择 CG-5 Advanced GT + SkyPortal WiFi（TCP）或 HEQ5 SynScan + SynScan Wi-Fi（UDP）。可直接使用内置档案，无需硬件和 Wi-Fi。
2. 点击“运行离线测试”。两种样例的 RA 和 DEC 机械位置固定为 90° 和 270°。CG-5 版本样例为 5.07，HEQ5 显示原始模拟版本码 032F00。延迟为本机完成该轴查询的总耗时。30 秒后界面隐藏旧读数，日志保留本次采样时间。
3. 切换到“DEC 无响应”或“RA 回包错误”测试异常处理。可取消未完成的测试。勾选“记录本次查询报文”后再运行，可在“诊断日志”中核对收发内容。桌面导出 JSON，Android 打开系统分享面板。
4. “管理档案”允许保存设备名称、型号、适配器、IPv4 地址和端口。地址可留空。相同型号、适配器与名称对应同一档案，同型号的不同设备请用不同名称。最多保存 32 个。修改名称并保存会另建档案。地址和端口仅作档案信息，无法改变实机查询目标。
5. HEQ5、自定义档案和桌面版 Inspect 只支持离线测试。桌面版 `--real` 不能与 `--demo` 或非零 `--sim-port` 并用。运行中不能切换入口。配置位于独立的 `real/devices.json`，不会继承 Demo 的校准或运动状态。

[中文界面](docs/inspect-zh.png) · [英文故障示例](docs/inspect-en.png) · [验收记录](docs/ACCEPTANCE.md) · [任务清单](docs/TASKS.md)

## Demo 快速试用

在项目根目录执行对应命令，打开 [http://localhost:8765](http://localhost:8765)。按 Ctrl+C 退出。

```bash
./dist/astrocontroller --demo
```

```powershell
.\dist\AstroController.exe --demo
```

1. 选择“连接模拟器”，确认 RA、DEC 均显示 5.07。选择“取得控制权”。其他页面只读，仍可全部停止。
2. 选恒星、太阳、月球或自定义（0.100–2.000×），选择半球，点击“开始跟踪”。目标与当前速率分开显示，换模式需先停止。太阳和月球仅为名义平均速率。
3. 按住 Shift 和方向键，或 L2 和十字键 / 左摇杆。触屏先“启用触控”，再按住方向。单轴一次最多 2 秒，松开后才能再次按下。手动速度 1–4 档，各为 60、120、180、240 角秒/秒。
4. Esc、手柄 B 或“全部停止”取消运动。焦点丢失会停止当前窗口控制的运动，包括跟踪。控制会话关闭后重新连接和授权。
5. “输入诊断”无需连接模拟器。标准手柄 A 开始、X 循环选择、Y 选恒星、L1/R1 调速、Start 诊断、Select 切换主题。浏览器可能要求先按一次实体键。非标准设备先查看诊断，映射尚待实测。
6. 演练故障时，在跟踪中打开诊断，选择“模拟下次停止失败”或丢失单轴停止回执，再点击全部停止。出现“运动未知”后再次全部停止，双轴确认后回到只读，需重新授权。详见 [验收步骤](docs/ACCEPTANCE.md)。

## 模拟 RA 跟踪速率校准

Android、Windows、网页统一使用[望远镜图标](docs/icon-preview.png)。进入“赤经跟踪”选择模式、半球，按“校准”打开[校准面板](docs/calibration.png)。校准量对四种模式共用，默认 0 ppm，模拟范围 ±50000 ppm。正值加快，负值减慢。南半球保持负方向。

1. 可以直接填写修正量，或在“根据测量值计算”里输入 0 ppm、未手动移动时的时长和 RA 累计转角（取绝对值，跨 0° 时需计入回绕）。例如太阳模式 30 分钟测得 7.49250749°，计算得到 +1000 ppm。
2. 预览标称速率、校准后速率和 30 分钟位移差。北半球太阳模式的 +1000 ppm 将 15 角秒/秒调至 15.015，30 分钟多转 27 角秒。自定义模式修正前后都须在 0.1–2 倍恒星速内。
3. 停止并松开方向键后按“保存校准”。设置会保留，需要手动开始跟踪。要撤销修正，请按“归零”再保存。直接关闭会放弃编辑。

## 跟踪与输入

单独跟踪和手动调整期间，模拟位置均按每秒 5 次的节奏更新。控制窗口底部显示虚拟电机正在使用的 RA 和 DEC 速度（角秒/秒），与位置（度）分开。上下调整只改变 DEC 速度。按键、松开、停止和故障状态不等待位置刷新。详见 [核对步骤](docs/ANDROID.md#检查-ra-速度)。

- Android 改用跟踪模式下拉菜单。横屏同时显示跟踪、方向控制和全部停止。[中文界面](docs/android-zh.png) · [English UI](docs/android-en.png)
- APK 中使用 Android 原生手柄事件。先在“输入诊断”查看 Android · Native，按住 L2 并按方向键或推左摇杆。默认 A 开始、B 全部停止、L1/R1 调整档位。触控开关只控制屏幕方向键。详见 [安装与按键验证](docs/ANDROID.md)。
- “跟踪时允许手动移动”默认开启，自动保存。按住方向时在虚拟跟踪速度上叠加手动速度。正常松开后继续原跟踪。超时、全部停止、失焦或断线均不恢复跟踪。关闭选项后手动移动前需先停止跟踪。

## 映射与故障演练

- 打开“输入诊断”，查看实时按钮、轴和按键。在“手柄映射”里调整按钮编号、摇杆、HAT、反转、死区和迟滞。保存后松开所有按钮并回中。非标准手柄先保存映射才能控制。界面见 [截图](docs/profile-en.png)。
- 支持 HAT X/Y，或单轴八向 HAT（从上开始顺时针，-1 至 +1 八档，中心在区间外）。方向冲突时不运动。桌面版使用浏览器列出的第一个已连接手柄，APK 使用统一的 Android 原生映射。
- “倍率微调”默认关闭。分配一个轴后，选自定义模式并停止运动，拨动一次调整 0.001×。回中后可再次调整，仍需手动开始。
- “按键”可更改键盘使能键与四个方向，Esc 固定为全部停止。“恢复默认值”后还要保存。其他已开页面刷新后加载新映射。
- 手动运动时显示租约及两秒上限的剩余时间。“状态与故障”可丢弃续租、模拟 RA、DEC 单轴或双轴停止回执丢失、模拟断线停止或断线继续运动。未知状态下再次全部停止，确认后重新授权。

## 本地构建与测试

使用 Go 1.27.5、Node 22 和 npm。Node 用于 Playwright 和图标生成。首次下载需要网络。当前 Linux 工作区已准备项目内工具，执行 `source scripts/dev-env.sh` 加入当前 shell 的 PATH。其他环境可以使用已有工具链。

```bash
go run ./cmd/astrocontroller --demo
# 在另一终端运行测试
go test ./...
go test -race ./...
go test -cover ./...
go vet ./...
make build-linux build-windows
npm ci
npx playwright install --with-deps chromium
npm run test:e2e
make build-android
```

如已有 Chrome，设置 CHROME_PATH 为其可执行文件绝对路径即可跳过浏览器安装。测试另用 127.0.0.1 的 18765、18766 端口和 `test-results/prefs/`。Android 构建环境见[安装说明](docs/ANDROID.md)。Linux race 需支持 cgo 和 C 编译器。

图标源文件为 `web/icon.svg`。只有修改图标时才需要在已安装 Playwright、Chrome、llvm-rc 和 llvm-cvtres 的 Linux 工作区执行 `node scripts/icons.cjs`，同步 Android 矢量资源、Windows amd64 图标资源和预览图。

Make 还提供 `make test` 和 `make demo`。Windows 在 PowerShell 中用 `.\scripts\build.ps1 test`，任务可换成 demo、build-linux、build-windows 或 build-android。WSL 可从 Windows 浏览器访问 localhost，需本机转发可用。远程 Linux 可使用 SSH 本地端口转发并保持端口号一致。禁止公开暴露。

## 隔离与模拟选项

仅绑定 127.0.0.1，可用 --port 指定 Web 端口。默认偏好文件位于系统用户配置目录下 AstroController/demo/preferences.json，保存语言、主题、屏幕常亮、跟踪期间手动移动开关和 RA 校准值，设备映射单独位于 demo/profiles/。--config-dir 可指定 demo 和 real 子目录的父目录。

```bash
./dist/astrocontroller --demo --sim-port 18766 --sim-minor 7 --sim-delay 20ms --sim-fault echo
```

TCP 模拟器默认关闭。开启后只响应两轴版本和位置查询，读取与网页相同的虚拟电机。--sim-fault 可选 echo、corrupt、drop、disconnect，分别模拟回显、坏校验、无回复、立即断开。延迟范围 0–4 秒。TCP 故障只作用于这个查询端口。Web 经进程内接口独立控制。无真实设备地址参数。

[变更记录](CHANGELOG.md) · [API](docs/API.md) · [协议证据](docs/PROTOCOL.md) · [安全](docs/SAFETY.md) · [测试与门槛](docs/ACCEPTANCE.md) · [许可声明](THIRD_PARTY.txt)
