# Android 技术验证 · v0.6.2

Demo、Inspect 和 Zero Check 可以并存。Demo 仅模拟。Inspect 支持 CG-5 手动只读查询。仅 Zero Check 提供经单独授权的固定手动零速回执测试。三者均无实机急停能力。

## 核对屏幕常亮

不接入赤道仪也可以测试。在顶栏开启“屏幕常亮”，等待超过系统自动熄屏时间，前台屏幕应继续点亮。切到主屏幕后应按系统设置熄屏。再次打开应用应保留开关状态，不恢复设备连接或上次测试。关闭开关，验证前台恢复系统熄屏策略。三个包分别保存此偏好，首次安装和旧版升级均默认关闭。

Android 使用前台 WebView 的 [keepScreenOn](https://developer.android.com/develop/background-work/background-tasks/awake/screen-on)，暂停时主动释放，不申请 WAKE_LOCK 权限。桌面端使用浏览器的 [Screen Wake Lock API](https://developer.mozilla.org/en-US/docs/Web/API/Screen_Wake_Lock_API)，不支持时禁用开关。系统拒绝或中断时会有提示。

## 安装 Zero Check

仅在需要做这次现场回执验证时安装。也可将 `dist/AstroController-stopcheck-debug.apk` 拷贝到 Retroid 后手动打开。使用 ADB 时可执行以下命令。

```bash
adb install -r dist/AstroController-stopcheck-debug.apk
adb shell am start -n org.astrocontroller.demo.stopcheck/org.astrocontroller.demo.MainActivity
```

1. 只使用已核实的这套 CG-5、转接器和 SkyPortal。请再次确认镜筒与配重都已卸下，两轴无碰撞和缠线风险。**设备应静止、跟踪关闭，现场人员能立即物理断电。** 不能确认时不要测试。退出其他控制软件，确认连接 `Celestron-57`。网络与版本检查无法验证设备身份。
2. 选择 AstroController Zero Check，核对左上角 v0.6.2 和 [ZERO CHECK 标志](zero-ready.png)。打开“记录本轮报文”，点“准备测试”。可先点取消，确认没有发出请求。再次打开后，四项应全部未勾选。
3. 每一项均满足时，在[现场确认窗口](zero-confirm.png)重新逐项勾选，点一次“确认发送一次”。先读两轴 MC 版本，均为 5.07 才向 RA 发手动零速，获得有效回执后才向 DEC 发一次。只发送[规定的帧](PROTOCOL.md#双轴手动零速回执证据)。出现异常运动立即物理断电，不等待软件结果。
4. 记录两轴的版本和回执。“回执未确认”表示无法确定结果。“未发送零速”表示该轴没有进入零速写入步骤。本轮失败即结束，不补发。即便显示[已收到两轴回执的模拟示例](zero-replies.png)中的结果，运动也始终为未知。**不能据此启动运动，也不能用本测试停止跟踪。**
5. 离开前点“诊断日志 → 分享日志”保存 JSON。检查 `appVersion`、`scenario=manual_zero_ack`、`motion=UNKNOWN` 和两轴 `ack`、`status`。开启帧记录且成功时共 4 组 tx、echo、rx。打开分享面板可能暂停应用，返回后旧结果会清空。不要为获取遗漏的日志自动重复发送。

## 安装 Inspect

```bash
adb install -r dist/AstroController-inspect-debug.apk
adb shell am start -n org.astrocontroller.demo.inspect/org.astrocontroller.demo.MainActivity
```

- 安装后选择 AstroController Inspect。左上角应显示 AstroController v0.6.2。用内置 CG-5 档案检查“实机 · 只读”和“仅限 CG-5”提示。参见[启动界面示例](inspect-ready.png)。保持 Wi-Fi 断开即可运行离线测试。
- 若所有操作均不可用，检查底部提示。“本机会话创建失败”或“本机通信连接失败”指向应用内的本地服务。“无法加载设备设置”或“设备列表加载失败”发生在读取配置或生成下拉列表时。点击“重试启动”仅重建本机会话，绝不会重发上次实机查询。若仍失败，记录左上角版本号与底部提示。
- v0.6.0 在缺少 `Element.replaceChildren` 的浏览器环境中会卡在设备列表初始化，界面保留“实机连接未开放”的初始提示。v0.6.1 使用下拉框原生选项接口，启动中和失败时分别给出明确提示。
- 分别选择 CG-5、HEQ5，运行正常和两个故障样例。保存自定义设备名称、IP 与端口，切到后台再返回，档案应存在，测试结果应清空。确认实体 A、B、L2 和方向键均不能发出运动指令。
- 勾选报文记录，测试后进入诊断日志。点击“分享日志”应出现系统选择器，取消即可。请勿向他人分享敏感数据。打开系统选择器可能使应用暂停并清除当次结果。

## Retroid Pocket 3 首次实机只读验证

本步骤仅适用于用户已核实并授权的 CG-5、自制电阻转接器和原装 SkyPortal 直连组合。开发机没有访问真实地址。请单独记录本次结果，官方 App 的连通记录不能代替 Inspect 的验收。

1. 退出官方 SkyPortal App 及其他连接赤道仪的软件。确认 Retroid 加入自己的 `Celestron-57` 热点，如提示无互联网则保留该连接。上次 Retroid 地址为 `1.2.3.5/28`，网关为 `1.2.3.4`。不需要开启定位或授予 SSID 读取权限，请自行确认热点身份。
2. 打开 Inspect，选择内置 CG-5 Advanced GT。勾选“记录本次查询报文”。先点“读取实机”，在[确认窗口](inspect-confirm.png)中按取消，确认没有自动查询。HEQ5 和自定义档案的该按钮应禁用。
3. 再次点“读取实机”，确认固定目标为 `1.2.3.4:2000/TCP`，勾选已连接热点并退出其他控制软件，然后点“确认读取一次”。请区分“实机轴位置”和“模拟回读”。实际角度可能与上次抓包不同，不能用来判断是否已停止。无需移动任何轴。
4. 记录 RA、DEC 各自的 MC 版本、角度和耗时。本套设备的[首次 Inspect 日志](PROTOCOL.md#inspect-双轴回读实录)中两轴均返回 5.07。每次都以新收到的回复为准。若 DEC 版本超时，前面三个成功值仍应可见。首次失败即结束本轮。不要根据读数推断运动权限。
5. 点击“诊断日志”，确认 `source` 为 `skyportal`、`scenario` 为 `read_once`。对照[查询顺序](PROTOCOL.md#v06-实机只读允许列表)，正常只有四条 tx。检查回显和 rx。先用“分享日志”保存 JSON，再离开应用。未启用报文记录时仍可导出读数。
6. 如果“未找到匹配的 SkyPortal Wi-Fi”，检查 Wi-Fi 地址、前缀和网关。如果“连接失败”，请确认其他 App 已退出并核对模块连接。查询过程中可点“取消”，或切至后台。恢复后不应重连，任何再次读取均要重新确认。

以下手柄、校准与运动复验适用于 Demo。

## 安装与复验 Demo

1. 使用支持 arm64-v8a 或 x86_64 的测试设备，最低 API 26，重点 API 30。使用近期 Android System WebView。仅在自己的测试设备上启用 USB 调试。
2. 安装已生成的 dist/AstroController-demo-debug.apk。若使用 Android platform-tools，可执行以下命令。

```bash
adb devices
adb install -r dist/AstroController-demo-debug.apk
adb shell am start -n org.astrocontroller.demo/.MainActivity
```

3. 应显示 DEMO、未连接、已停止。测试连接、授权、触控释放、诊断、语言及主题保存。检查下方原生事件诊断，记录按键索引和轴值。
4. 在跟踪中回到主屏幕，再进入应用。应重新显示断开和停止。对手动运动与屏幕关闭重复测试。界面关闭期间不能依赖浏览器发送事件。
5. 不连接赤道仪。Demo 不提供 SkyPortal 入口。不要将演练结果当成真实设备的断线或停机证据。

## v0.4 升级检查

- 使用同一签名的版本可通过上面的安装命令覆盖更新。检查启动器显示深蓝底望远镜和星，参考[不同形状预览](icon-preview.png)。
- 从 v0.3.1 升级时原有偏好和映射应保留，首次校准量为 0 ppm。选太阳模式、北半球，在[校准面板](calibration.png)填 1000，保存后应显示 +1000 ppm。开始跟踪，底部 RA 应为 +15.015 ″/s。按 L2 和上、下时 RA 保持该值。
- 跟踪中校准面板只允许预览。点击“全部停止”后保存按钮才可用。重新进入应用应处于未连接和已停止，校准值保留。按“归零”并保存后再按下面的基准速度核对。

## Pocket 3 按键检查

1. 安装 APK，打开“输入诊断”。应显示 Android · Native。诊断中方向输入不驱动电机，B 仍可停止。直接在 Android 浏览器中打开桌面 Demo 时没有原生输入通道。
2. 实际按下 L2 应显示按钮 6。方向键上、下、左、右分别显示 12、13、14、15。左摇杆为轴 0 和 1。松开应回中。默认 A/B/X/Y 为 0–3，L1/R1 为 4、5，Select/Start 为 8、9。若系统交换 A/B，请在“手柄映射”按诊断结果修改并保存。通用 BUTTON_1 至 BUTTON_16 会显示为 16–31。
3. 若完全无输入，检查系统是否启用了把实体键转换为屏幕点击的映射，记录系统控制器模式和诊断结果。系统截获的事件不会传给应用。
4. 关闭诊断，连接并取得控制权。按住 L2，再按方向或推左摇杆。检查松键、换向、2 秒限时及 B 全部停止。跟踪中重复，正常松开应保留跟踪，取消勾选“跟踪时允许手动移动”后再按方向应无效。

## 检查 RA 速度

取得控制权，选择北半球恒星跟踪，保持手动速度 1 档。正常跟踪时底部显示 RA +15.041、DEC 0。按住 L2 + 上键约一秒，底部应显示 RA +15.041、DEC +60，下键时应为 DEC -60。单位均为角秒/秒。RA 一秒约增加 0.00418°。按动期间可同时查看顶部的 DEC+ 或 DEC-，用于核对方向映射。跟踪速度和轴位移的单位不同。若有故障或安全提示，底部优先显示提示。见 [太阳跟踪下向上调整示例](android-dec.png)。

## 实现

Kotlin Activity 在 onResume 按构建类型调用 Bridge.startDemo、Bridge.startInspect 或 Bridge.startZeroCheck。Inspect 和 Zero Check 不注册手柄控制通道，仅允许用户主动点击本地分享链接时将当前日志交给系统分享面板。进程内服务仅监听 127.0.0.1 的动态端口。每次启动使用新的随机密钥，URL 片段进入页面后即清除，创建接口会话时通过请求头提供密钥。WebView 仅加载该本地来源，阻止导航并关闭文件和内容访问，不注册 JavaScript 接口。网络安全配置只为 127.0.0.1 开放明文 HTTP。三个 APK 均使用 INTERNET 权限。Inspect 和 Zero Check 额外申请 ACCESS_NETWORK_STATE，按 Wi-Fi、非 VPN、直连 IPv4 地址和默认网关筛选唯一网络。Kotlin 用 Network.bindSocket 将 Go 的未连接 TCP 套接字绑定到该网络。匹配或绑定失败即退出，不尝试默认路由。偏好文件位于应用私有目录。

Demo 的 Activity 通过 dispatchKeyEvent 和 dispatchGenericMotionEvent 接收按键、HAT、摇杆和模拟扳机。合并按键与轴的重复方向，按住时每 90 ms 发送一次数值快照。WebView 只使用原生手柄通道，桌面保留 Gamepad API。Android 设备共用一份逻辑手柄配置，建议一次只操作一套手柄。快照超过 300 ms 或活动期间 350 ms 没有更新时撤销输入，需回中后再按。按键取消、拔出与焦点丢失均清空状态。

onPause 调用 Bridge.stop，先撤销 Go 会话并取消控制，再关闭服务和 WebView。恢复时创建新模拟器，轴位归零，Demo 恢复语言、主题、映射、手动移动偏好及校准量。Inspect 只恢复界面偏好和档案。Zero Check 只恢复界面偏好。暂停时释放屏幕常亮，没有后台运行或自动恢复运动。

## 构建

本机工具链位于 .tools，执行 `make build-android`。其他机器需要 Go 1.27.5、JDK 17、已接受许可的 Android SDK，设置 JAVA_HOME 和 ANDROID_HOME。参考 [Android SDK 管理工具](https://developer.android.com/tools/sdkmanager) 与 [Gradle 插件兼容表](https://developer.android.com/build/releases/past-releases/agp-8-9-0-release-notes)。

```bash
sdkmanager "platforms;android-35" "build-tools;35.0.0" "ndk;27.2.12479018" "platform-tools"
make build-android
```

使用 Gradle wrapper 8.11.1、Android Gradle Plugin 8.9.2、Kotlin 2.1.21，Go Mobile 版本锁定在 go.mod。脚本生成 dist/astrocontroller.aar、dist/astrocontroller-sources.jar 和三款调试 APK，并分别调用 apksigner verify。Windows 对应命令为 `.\scripts\build.ps1 build-android`。签名为本地自动生成的调试密钥，不提供发行签名或生产包。更新安装需同一签名。不要提交密钥、SDK 或缓存。

## 验证范围

Go 测试验证启动密钥、回环监听、跟踪、暂停断开和恢复。Playwright 通过桌面 Chrome 调用同一桥接入口。APK 打包与签名验证单独记录在 ACCEPTANCE.md。当前主机没有 /dev/kvm，内存为 2.4 GiB，未运行 Android 模拟器。Android 原生生命周期、真实 WebView 行为、手柄、Pocket 3 安装及功耗均待实测。
