# Android 技术验证 · v0.5.0

调试签名版本包括 Demo 和 Inspect，可并存。原生手柄输入仅控制 Demo 模拟器。两者均未开放赤道仪通信。

## 安装 Inspect

```bash
adb install -r dist/AstroController-inspect-debug.apk
adb shell am start -n org.astrocontroller.demo.inspect/org.astrocontroller.demo.MainActivity
```

- 安装后选择 AstroController Inspect。检查“实机 · 只读”和“实机连接未开放”提示。保持 Wi-Fi 断开即可测试。
- 分别选择 CG-5、HEQ5，运行正常和两个故障样例。保存自定义设备名称、IP 与端口，切到后台再返回，档案应存在，测试结果应清空。确认实体 A、B、L2 和方向键均不能发出运动指令。
- 勾选报文记录，测试后进入诊断日志。点击“分享日志”应出现系统选择器，取消即可。请勿向他人分享敏感数据。打开系统选择器可能使应用暂停并清除当次结果。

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
5. 不连接赤道仪。APK 没有 SkyPortal 客户端。不要将演练结果当成真实设备的断线或停机证据。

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

Kotlin Activity 在 onResume 按构建类型调用 Bridge.start 或 Bridge.startReadOnly。Inspect 不注册手柄控制通道，仅允许用户主动点击本地分享链接时将当前日志交给系统分享面板。进程内服务仅监听 127.0.0.1 的动态端口。每次启动使用新的随机密钥，URL 片段进入页面后即清除，创建接口会话时通过请求头提供密钥。WebView 仅加载该本地来源，阻止导航并关闭文件和内容访问，不注册 JavaScript 接口。网络安全配置只为 127.0.0.1 开放明文 HTTP。INTERNET 权限用于回环 socket。偏好文件位于应用私有目录。

Activity 通过 dispatchKeyEvent 和 dispatchGenericMotionEvent 接收按键、HAT、摇杆和模拟扳机。合并按键与轴的重复方向，按住时每 90 ms 发送一次数值快照。WebView 只使用原生手柄通道，桌面保留 Gamepad API。Android 设备共用一份逻辑手柄配置，建议一次只操作一套手柄。快照超过 300 ms 或活动期间 350 ms 没有更新时撤销输入，需回中后再按。按键取消、拔出与焦点丢失均清空状态。

onPause 调用 Bridge.stop，先撤销 Go 会话并取消控制，再关闭服务和 WebView。恢复时创建新模拟器，轴位归零，Demo 恢复语言、主题、映射、手动移动偏好及校准量。Inspect 只恢复界面偏好和档案。没有后台运行、唤醒锁或自动恢复运动。

## 构建

本机工具链位于 .tools，执行 `make build-android`。其他机器需要 Go 1.27.5、JDK 17、已接受许可的 Android SDK，设置 JAVA_HOME 和 ANDROID_HOME。参考 [Android SDK 管理工具](https://developer.android.com/tools/sdkmanager) 与 [Gradle 插件兼容表](https://developer.android.com/build/releases/past-releases/agp-8-9-0-release-notes)。

```bash
sdkmanager "platforms;android-35" "build-tools;35.0.0" "ndk;27.2.12479018" "platform-tools"
make build-android
```

使用 Gradle wrapper 8.11.1、Android Gradle Plugin 8.9.2、Kotlin 2.1.21，Go Mobile 版本锁定在 go.mod。脚本生成 dist/astrocontroller.aar、dist/astrocontroller-sources.jar 和两款调试 APK，并分别调用 apksigner verify。Windows 对应命令为 `.\scripts\build.ps1 build-android`。签名为本地自动生成的调试密钥，不提供发行签名或生产包。更新安装需同一签名。不要提交密钥、SDK 或缓存。

## 验证范围

Go 测试验证启动密钥、回环监听、跟踪、暂停断开和恢复。Playwright 通过桌面 Chrome 调用同一桥接入口。APK 打包与签名验证单独记录在 ACCEPTANCE.md。当前主机没有 /dev/kvm，内存为 2.4 GiB，未运行 Android 模拟器。Android 原生生命周期、真实 WebView 行为、手柄、Pocket 3 安装及功耗均待实测。
