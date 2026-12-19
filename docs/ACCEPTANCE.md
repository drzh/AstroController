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
