# AstroController v0.5.0

本版提供两个独立入口。**尚未开放实机通信。** 两个入口都只使用本机数据，无法控制或停止真实电机。

| 入口 | Android 调试包 | 桌面启动参数 | 用途 |
|---|---|---|---|
| Inspect | `dist/AstroController-inspect-debug.apk` | `--real` | 设备档案、离线协议测试及日志 |
| Demo | `dist/AstroController-demo-debug.apk` | `--demo` | 手柄、触控、模拟跟踪和校准 |

两款 APK 可并存，Demo 可覆盖安装上一版。参见[安装说明](docs/ANDROID.md)。本工作区在 `dist/v0.4.0/` 保留旧版。桌面版在项目目录执行相应命令，然后访问程序显示的本机网址。

```bash
./dist/astrocontroller --real
```

```powershell
.\dist\AstroController.exe --real
```

## v0.5 只读诊断

1. 打开 Inspect，选择 CG-5 Advanced GT + SkyPortal WiFi（TCP）或 HEQ5 SynScan + SynScan Wi-Fi（UDP）。可直接使用内置档案，无需硬件和 Wi-Fi。
2. 点击“运行离线测试”。两种样例的 RA 和 DEC 机械位置固定为 90° 和 270°。CG-5 版本样例为 5.07，HEQ5 显示原始模拟版本码 032F00。延迟为本机完成该轴查询的总耗时。30 秒后界面隐藏旧读数，日志保留本次采样时间。
3. 切换到“DEC 无响应”或“RA 回包错误”测试异常处理。可取消未完成的测试。勾选“记录本次测试报文”后再运行，可在“诊断日志”中核对收发内容。桌面导出 JSON，Android 打开系统分享面板。
4. “管理档案”允许保存设备名称、型号、适配器、IPv4 地址和端口。地址可留空。相同型号、适配器与名称对应同一档案，同型号的不同设备请用不同名称。最多保存 32 个。修改名称并保存会另建档案。地址和端口仅保存，不参与本机测试。
5. “连接实机”保持禁用。程序没有连接设备地址的路径。`--real` 只打开面向实机的诊断界面，不能与 `--demo` 或非零 `--sim-port` 并用。运行中不能切换入口。配置位于独立的 `real/devices.json`，不会继承 Demo 的校准或运动状态。

[中文界面](docs/inspect-zh.png) · [英文故障示例](docs/inspect-en.png) · [验收记录](docs/ACCEPTANCE.md) · [任务清单](docs/TASKS.md)

## v0.4 跟踪速率校准

Android、Windows、网页统一使用[望远镜图标](docs/icon-preview.png)。进入“赤经跟踪”选择模式、半球，按“校准”打开[校准面板](docs/calibration.png)。校准量对四种模式共用，默认 0 ppm，模拟范围 ±50000 ppm。正值加快，负值减慢。南半球保持负方向。

1. 可以直接填写修正量，或在“根据测量值计算”里输入 0 ppm、未手动移动时的时长和 RA 累计转角（取绝对值，跨 0° 时需计入回绕）。例如太阳模式 30 分钟测得 7.49250749°，计算得到 +1000 ppm。
2. 预览标称速率、校准后速率和 30 分钟位移差。北半球太阳模式的 +1000 ppm 将 15 角秒/秒调至 15.015，30 分钟多转 27 角秒。自定义模式修正前后都须在 0.1–2 倍恒星速内。
3. 停止并松开方向键后按“保存校准”。设置会保留，需要手动开始跟踪。要撤销修正，请按“归零”再保存。直接关闭会放弃编辑。

## v0.3.1 速度显示

单独跟踪和手动调整期间，模拟位置均按每秒 5 次的节奏更新。控制窗口底部显示虚拟电机正在使用的 RA 和 DEC 速度（角秒/秒），与位置（度）分开。上下调整只改变 DEC 速度。按键、松开、停止和故障状态不等待位置刷新。详见 [核对步骤](docs/ANDROID.md#检查-ra-速度)。

## v0.3 新功能

- Android 改用跟踪模式下拉菜单。横屏同时显示跟踪、方向控制和全部停止。[中文界面](docs/android-zh.png) · [English UI](docs/android-en.png)
- APK 中使用 Android 原生手柄事件。先在“输入诊断”查看 Android · Native，按住 L2 并按方向键或推左摇杆。默认 A 开始、B 全部停止、L1/R1 调整档位。触控开关只控制屏幕方向键。详见 [安装与按键验证](docs/ANDROID.md)。
- “跟踪时允许手动移动”默认开启，自动保存。按住方向时在虚拟跟踪速度上叠加手动速度。正常松开后继续原跟踪。超时、全部停止、失焦或断线均不恢复跟踪。关闭选项后手动移动前需先停止跟踪。

## 映射与故障演练

- 打开“输入诊断”，查看实时按钮、轴和按键。在“手柄映射”里调整按钮编号、摇杆、HAT、反转、死区和迟滞。保存后松开所有按钮并回中。非标准手柄先保存映射才能控制。界面见 [截图](docs/profile-en.png)。
- 支持 HAT X/Y，或单轴八向 HAT（从上开始顺时针，-1 至 +1 八档，中心在区间外）。方向冲突时不运动。桌面版使用浏览器列出的第一个已连接手柄，APK 使用统一的 Android 原生映射。
- “倍率微调”默认关闭。分配一个轴后，选自定义模式并停止运动，拨动一次调整 0.001×。回中后可再次调整，仍需手动开始。
- “按键”可更改键盘使能键与四个方向，Esc 固定为全部停止。“恢复默认值”后还要保存。其他已开页面刷新后加载新映射。
- 手动运动时显示租约及两秒上限的剩余时间。“状态与故障”可丢弃续租、模拟停机回执丢失、模拟断线停止或断线继续运动。未知状态下再次全部停止，确认后重新授权。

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
6. 演练故障时，在跟踪中打开诊断，选择“模拟下次停止失败”，再点击全部停止。出现“运动未知”后再次全部停止，确认回到只读。详见 [验收步骤](docs/ACCEPTANCE.md)。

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
```

如已有 Chrome，设置 CHROME_PATH 为其可执行文件绝对路径即可跳过浏览器安装。测试另用 127.0.0.1 的 18765、18766 端口 和 test-results/prefs/demo。Linux race 需支持 cgo 和 C 编译器。

图标源文件为 `web/icon.svg`。只有修改图标时才需要在已安装 Playwright、Chrome、llvm-rc 和 llvm-cvtres 的 Linux 工作区执行 `node scripts/icons.cjs`，同步 Android 矢量资源、Windows amd64 图标资源和预览图。

Make 还提供 `make test` 和 `make demo`。Windows 在 PowerShell 中用 `.\scripts\build.ps1 test`，任务可换成 demo、build-linux 或 build-windows。WSL 可从 Windows 浏览器访问 localhost，需本机转发可用。远程 Linux 可使用 SSH 本地端口转发并保持端口号一致。禁止公开暴露。

## 隔离与模拟选项

仅绑定 127.0.0.1，可用 --port 指定 Web 端口。默认偏好文件位于系统用户配置目录下 AstroController/demo/preferences.json，保存语言、主题、跟踪期间手动移动开关和 RA 校准值，设备映射单独位于 demo/profiles/。--config-dir 可指定 demo 子目录的父目录。

```bash
./dist/astrocontroller --demo --sim-port 18766 --sim-minor 7 --sim-delay 20ms --sim-fault echo
```

TCP 模拟器默认关闭。开启后只响应两轴版本和位置查询，读取与网页相同的虚拟电机。--sim-fault 可选 echo、corrupt、drop、disconnect，分别模拟回显、坏校验、无回复、立即断开。延迟范围 0–4 秒。TCP 故障只作用于这个查询端口。Web 经进程内接口独立控制。无真实设备地址参数。

[计划与评审](docs/DEVELOPMENT_PLAN.md) · [API](docs/API.md) · [协议证据](docs/PROTOCOL.md) · [安全](docs/SAFETY.md) · [测试与门槛](docs/ACCEPTANCE.md) · [许可声明](THIRD_PARTY.txt)
