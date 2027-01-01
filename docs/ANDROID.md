# Android 技术验证 · v0.8.0

## v0.8.0 首轮现场步骤

安装下方同签名 Jog 包。仅限原 CG-5、MC 5.07、SkyPortal、自制电阻转接器、Retroid，无 NexStar+。卸下镜筒及配重，确认线缆与两轴净空、独占设备、跟踪关闭和静止，始终值守且可立即物理断电。

1. 先按[只读通信诊断](COMMUNICATION_DIAGNOSTICS.md)完成双轴 100 轮、1000 ms 间隔、5000 ms 等待，导出 JSON 和 CSV。观察重连状态及两轴验证记录。确认通信稳定后可以追加 1000 或 3000 轮。遇到恢复耗尽或异常运动时暂停，检查链路。
2. 确认链路与现场条件正常后，Original 30 秒，先验证 B 或屏幕停止，另起一轮确认完整自动停止。每轮均核对启动、双轴停机 ACK、独立的人工观察及约 1、3、5、10 秒的双轴静止复测。
3. 两个 Original 30 秒回合通过后再验 Original 60 秒。每轮分享原始日志，检查停止回执、编码器静止和人工观察三个独立结果。保持有人值守。
4. 超时、异常运动、复测漂移或未确认立即终止后续测试。运动异常或停转不明时立即物理断电。不要把重连、诊断或计数不变当成安全证明。120 和 300 秒等通信安全验收后再测。
5. 每轮结束打开 **历史记录**，先核对报告标记和停止、复测结果，再关闭并重启应用，确认仍能打开并用蓝牙分享 JSON 或 CSV。[持久报告](PERSISTENT_REPORTS.md)

停止 ACK 可信后，若静止复查超时或断开，可观察“停止后只读恢复”与新连接代次。保持值守并核对原始基线、失败检查点、观察空窗及新一轮 0/1/3/5/10 秒结果。B 可取消。锁定或停转不明立即物理断电。现场按正常链路运行，留存自然出现的通信故障。 [详细规则](TRACKING_RECOVERY.md)

## v0.7.1 · 离线检查

不连接设备，点模拟，选择南半球、自定义、2 倍，预览应为 07 007854。改成 2.1 时开始与保存均禁用。恢复合法值并保存，重开应用，核对偏好和静止初态。A 开始模拟，B 停止，复测后按住 L2 再按方向键，松开停止。分别用中文和英文验证。蓝牙文件应带时间戳和 tracking_lab，不能用于实机验收。

## v0.7.0 · 离线检查

选择持续并手动开始，点模拟断线。失联时按停止仍应显示未知。只读重连应提示仍在运动，主动停止后等待 5 秒复测，再按住任一轴点动并松开。确认无自动恢复。

## v0.6.9 · 离线检查

不接设备，打开模拟，检查 RA 越过零点、DEC 不变，按 B 提前结束，等待复测再分享。核对 source=simulation、scenario=tracking_lab 和逐秒 samples。

## 安装 Jog

本轮只需安装 **AstroController Jog**。可用同签名包覆盖旧版 Jog，或将 `dist/AstroController-jog-debug.apk` 复制到 Retroid 安装。连接 ADB 的机器可执行以下命令。

```bash
adb install -r dist/AstroController-jog-debug.apk
adb shell am start -n org.astrocontroller.demo.jog/org.astrocontroller.demo.MainActivity
```

## 北半球恒星短测

本版 0.8.0-jog，versionCode 27。请先完成上方首轮现场步骤。原有长时选项保留，首轮不使用。

每轮开始前确认已停止，在“恒星短测”选择速率和时长。30、60、120、300 秒完整测试预计分别有 6、12、24、60 对位置。页面 Δ 是最后一个有效 RA 回复时的累计误差，n 是去掉启动段的 RA 拟合点数。至少 3 点才有拟合值。测试后展开“验收与日志 → 本次会话 · 对照结果”，逐轮蓝牙分享。页面重载后历史不保留，跨会话用 `node scripts/compare-trials.mjs 文件1.txt 文件2.txt`。推荐仅用于决定复测顺序。详见[协议和统计说明](PROTOCOL.md#v074-恒星校准)。

1. 确认左上角显示 v0.8.0，只用原 CG-5、自制 AUX 转接器、SkyPortal 和 Retroid。卸下镜筒和配重，确认两轴及线缆净空、静止且跟踪关闭，电源开关在手边。退出官方 App 和其他控制端，连接 `Celestron-57`。
2. 点顶栏“恒星短测 → 准备短测”，逐项核实后勾选一次，再点“确认并预检”。两轴固件均为 5.07 后，程序依次清除 RA、DEC 跟踪速率并读取初始位置。点“取消”可在确认前退出。
3. [等待开始](jog-sidereal-ready.png)期间有 15 秒可点“开始跟踪”或按 A。程序复核 RA 固件，通过后向 RA 发一次正向速率。DEC 保持零速。启动后松开 A 会继续跟踪。手动方向键在短测期间禁用。
4. [跟踪期间](sidereal-072.png)保持应用在前台。首次可提前按 **B** 或点红色“停止跟踪”，观察实际停转。程序也会在 所选时限前自动请求双轴跟踪清零。**断线可能持续运动。运动异常或停转不明时立即物理断电。** 失焦、切后台及心跳中断会触发停止请求。
5. 启动和两轴清零回执齐全后立即读取两轴位置，约 1、3、5、10 秒分别再测。核对两轴计数差、停后差及 RA 估算速率。回执不全、复测缺失或停后读数变化会锁定本次会话。请在现场核实安全，保留异常日志并结束试验。
6. 在[验收与日志](jog-sidereal-report.png)中如实记录现场运动及停止情况。无法判断时保留“未记录”。点“分享日志”选择蓝牙，保存 `_sidereal_north.txt` 文件。截图均为离线样例，验收以[实机日志及现场观察](ACCEPTANCE.md#v068-北半球恒星短测)为准。

## 蓝牙分享验收文件

1. 本轮结束后，点“验收与日志”，填好现场观察。点击带本轮开始时间的“分享日志”，选择蓝牙和接收设备。打开系统分享面板可能暂停应用，返回时本轮记录会清空。
2. 接收端应收到例如 `AstroController_20261229_203041_650_tracking_zero.txt` 的文件。时间取自 `armedAt`，按导出时设备所在时区显示到毫秒。点动文件以 `_jog_once.txt` 结尾。若同名文件还在缓存，后续导出会追加 `_2` 等序号。
3. 文件内容是 UTF-8 JSON。接收端若更改文件名，可通过 `startedAtUtc`、`armedAt` 和 `scenario` 识别本轮。保留完整文件。已收到 Retroid 的[实测文件](ACCEPTANCE.md#v067-retroid-实测结果)，文件名和内容通过核对。

Jog 使用 [Android 分享面板](https://developer.android.com/training/sharing/send) 发送只读文件 URI。私有 [ContentProvider](https://developer.android.com/reference/android/content/ContentProvider) 提供文件名和字节数，读取权限仅授予所选附件，无需申请存储权限。其他包的导出方式不变。

## 跟踪清零与日志复验

1. 核对左上角 **v0.8.0**。可先离线点“验收与日志”，应出现暂无记录提示。点关闭，切换到顶栏“跟踪清零”。打开“准备清零”后点取消，应直接回到清零页。再次打开时单选框应为空。
2. 只在已核实的 CG-5、自制 AUX 转接器、Retroid 和 SkyPortal 组合上测试。先卸下镜筒和配重，确保两轴及线缆净空，确认现场静止、跟踪关闭、能立即物理断电。退出其他控制端，核对热点 `Celestron-57`。这轮只测静止状态下的清零和位置，勿为试验开启跟踪。
3. 点击“准备清零”，核对[清单](jog-tracking-confirm.png)，勾选一次并点击“发送双轴跟踪零速”。核对两轴 MC 5.07 和初始位置后，程序依次发送 RA、DEC 跟踪零速，各一次。方向键在此页面无法启动点动。B 键或“取消检查”中断剩余步骤，已发送的字节无法撤回。出现异常运动或无法确认静止时立即物理断电。
4. 两轴回执齐全后，程序读取位置，等 5 秒再读一次。查看[三组读数和复测计数差](jog-tracking-zero.png)。复测差为复测计数减回执后计数，按 24 位处理跨零。平均角秒/秒按每轴实际间隔计算。缺失显示 `—`。回执不全时会锁定本次会话，保留日志并结束试验。
5. 点击“验收与日志”，核对[清零记录](jog-tracking-report.png)，手动填写现场状态。展开“完整报文与时间戳”并点“分享日志”保存 JSON。核对 `appVersion=0.7.4`、`scenario=tracking_zero`、`trackingZeroAck`、`before`、`after`、`followUp` 和 `postChanges`。图示是模拟数据。完整流程有 10 条 TX，含 2 次版本读取、6 次位置读取和 2 条跟踪零速。
6. 若初始固件查询失败，检查失败轴、类别及毫秒数。页面会提示“未发送跟踪零速”。保存失败日志并检查热点和连接独占情况。首条查询失败不会自动重试。
7. 在点动页双轴零速已回执且结束位置读取完成时，“验收与日志”也应立即打开。若旧版 WebView 无法生成摘要，直接查看和分享展开的原始日志。日志按轮次保存于本机会话，开始另一轮或暂停前先导出。无需重新验收四个方向。

[协议依据](PROTOCOL.md#v066-跟踪清零) · [验收标准](ACCEPTANCE.md#v067-验收文件) · [安全限制](SAFETY.md#v066-跟踪清零)

## 手动点动

1. 可先离线核对[启动界面](jog-071.png)。左上角应为 v0.8.0，方向键禁用，初始选中 6 档。切换档位并打开“准备点动”，检查档位和全部条件，点取消。下次打开应重新确认。图示使用模拟数据。
2. 实机仅限原有 CG-5、自制 AUX 转接器与 SkyPortal。先卸下镜筒和配重，检查两轴及线缆净空，人在电源旁，确认两轴静止且跟踪关闭。完全退出官方 App 及其他控制客户端，连接自己的 `Celestron-57`。程序核对 Wi-Fi 路由和固件，设备身份仍需人工核对。
3. 初次建议使用 **6 档短按**。10 秒是上限，实际动作范围随速度增大。选定 1～9 档后点“准备点动”，逐项核实[现场清单](jog-confirm.png)，在清单下方选择一次并确认。图示选择 5 档用于与抓包比对。通过双轴 5.07、手动零速回执和两轴初始位置检查后才能[按住方向](jog-ready.png)。准备期 15 秒，档位锁定。
4. 从所有按键松开的状态开始。短暂按住一个屏幕方向，或先按住 L2 再按十字键。左、右为 RA−、RA+，上、下为 DEC+、DEC−。按下时再读所选轴固件，期间松开会取消。一次确认只允许单轴、单方向的一次按住。
5. 松手、松开 L2 或方向键、按 B 或“停止点动”都会请求停止。先发活动轴零速，再发另一轴。**异常、松开后仍在移动或无法确认停转时，立即物理断电。** 不等待回执、读数或界面提示。无线断线后可能持续运动。现场禁止主动断网试验。点动页的停止只清除手动速度。
6. 直接观察设备。两轴零速回执齐全后等待结束读数，查看[验收与日志](jog-report.png)。记录现场运动和松键后情况，点“完整报文与时间戳”展开 JSON，再点“分享日志”保存。每轮单独导出，返回前台或开始下一轮会清空上一轮。另记实际轴和方向。若出现[故障锁定](jog-fault.png)，先确认现场安全，保留日志并结束试验。
7. 每轮结束后核实实际停转，结合日志再决定是否进行下一方向。看不到运动时，先核对启动帧、发令间隔和编码器差值。方向、松键、B 键、屏幕停止分别记录。超时、失焦、链路中断及故障注入使用离线测试覆盖。

[验收标准](ACCEPTANCE.md#v065-jog-验收) · [协议与时序](PROTOCOL.md#v065-档位与位置) · [安全限制](SAFETY.md#v065-现场点动)

以下 Demo、Inspect 和 Zero Check 章节供已有安装及独立开发构建参考。

## 核对屏幕常亮

不接入赤道仪也可以测试。在顶栏开启“屏幕常亮”，等待超过系统自动熄屏时间，前台屏幕应继续点亮。切到主屏幕后应按系统设置熄屏。再次打开应用应保留开关状态，不恢复设备连接或上次测试。关闭开关，验证前台恢复系统熄屏策略。四个包分别保存此偏好，首次安装和旧版升级均默认关闭。

Android 使用前台 WebView 的 [keepScreenOn](https://developer.android.com/develop/background-work/background-tasks/awake/screen-on)，暂停时主动释放，不申请 WAKE_LOCK 权限。桌面端使用浏览器的 [Screen Wake Lock API](https://developer.mozilla.org/en-US/docs/Web/API/Screen_Wake_Lock_API)，不支持时禁用开关。系统拒绝或中断时会有提示。

## 安装 Zero Check

仅在需要做这次现场回执验证时安装。也可将 `dist/AstroController-stopcheck-debug.apk` 拷贝到 Retroid 后手动打开。使用 ADB 时可执行以下命令。

```bash
adb install -r dist/AstroController-stopcheck-debug.apk
adb shell am start -n org.astrocontroller.demo.stopcheck/org.astrocontroller.demo.MainActivity
```

1. 只使用已核实的这套 CG-5、转接器和 SkyPortal。请再次确认镜筒与配重都已卸下，两轴无碰撞和缠线风险。**设备应静止、跟踪关闭，现场人员能立即物理断电。** 不能确认时不要测试。退出其他控制软件，确认连接 `Celestron-57`。网络与版本检查无法验证设备身份。
2. 选择 AstroController Zero Check，核对左上角 v0.6.4 和 [ZERO CHECK 标志](zero-ready.png)。打开“记录本轮报文”，点“准备测试”。可先点取消，确认没有发出请求。再次打开后，四项应全部未勾选。
3. 每一项均满足时，在[现场确认窗口](zero-confirm.png)重新逐项勾选，点一次“确认发送一次”。先读两轴 MC 版本，均为 5.07 才向 RA 发手动零速，获得有效回执后才向 DEC 发一次。只发送[规定的帧](PROTOCOL.md#双轴手动零速回执证据)。出现异常运动立即物理断电，不等待软件结果。
4. 记录两轴的版本和回执。“回执未确认”表示无法确定结果。“未发送零速”表示该轴没有进入零速写入步骤。本轮失败即结束，不补发。即便显示[已收到两轴回执的模拟示例](zero-replies.png)中的结果，运动也始终为未知。**不能据此启动运动，也不能用本测试停止跟踪。**
5. 离开前点“诊断日志 → 分享日志”保存 JSON。检查 `appVersion`、`scenario=manual_zero_ack`、`motion=UNKNOWN` 和两轴 `ack`、`status`。`timing` 单独显示各轴版本和手动零速的请求耗时。已有 v0.6.2 成功日志，无需为查看耗时再次发送。开启帧记录且成功时共 4 组 tx、echo、rx。打开分享面板可能暂停应用，返回后旧结果会清空。不要为获取遗漏的日志自动重复发送。

## 安装 Inspect

```bash
adb install -r dist/AstroController-inspect-debug.apk
adb shell am start -n org.astrocontroller.demo.inspect/org.astrocontroller.demo.MainActivity
```

- 安装后选择 AstroController Inspect。左上角应显示 AstroController v0.6.4。用内置 CG-5 档案检查“实机 · 只读”和“仅限 CG-5”提示。参见[启动界面示例](inspect-ready.png)。保持 Wi-Fi 断开即可运行离线测试。
- 若所有操作均不可用，检查底部提示。“本机会话创建失败”或“本机通信连接失败”指向应用内的本地服务。“无法加载设备设置”或“设备列表加载失败”发生在读取配置或生成下拉列表时。点击“重试启动”仅重建本机会话，绝不会重发上次实机查询。若仍失败，记录左上角版本号与底部提示。
- v0.6.0 在缺少 `Element.replaceChildren` 的浏览器环境中会卡在设备列表初始化，界面保留“实机连接未开放”的初始提示。v0.7.7 使用下拉框原生选项接口，启动中和失败时分别给出明确提示。
- 分别选择 CG-5、HEQ5，运行正常和两个故障样例。保存自定义设备名称、IP 与端口，切到后台再返回，档案应存在，测试结果应清空。确认实体 A、B、L2 和方向键均不能发出运动指令。
- 勾选报文记录，测试后进入诊断日志。点击“分享日志”应出现系统选择器，取消即可。请勿向他人分享敏感数据。打开系统选择器可能使应用暂停并清除当次结果。

## v0.6.3 位置对比

1. **先离线试用。** 无需连接热点。在 Inspect 选内置 CG-5，将离线场景切到“CG-5 抓包 · 位置对比”，点“运行离线测试”。[表格](inspect-pair.png)顶部须显示“抓包样例”。应见 RA 变化 +997，DEC 变化 0。关掉窗口，点“查看对比”可再次查看。该样例不会连接设备。
2. **实机可选复验。** 只在原有只读授权范围内使用同一台静止且跟踪关闭的 CG-5，确认同一热点和已退出其他客户端。按下方步骤读取一次，确认 RA、DEC 的版本和位置齐全。约 5–10 秒后，点“位置对比 → 再次读取…”，重新核实并确认一次。也可在确认页点取消，取消不应发包。不要为测试启动运动。
3. 两次读数在 30 秒内完成时应出现[实机界面模拟图](inspect-delta.png)所示的对比表。两轴的间隔可能不同。数值仅表示两个位置回复之间的净差。若出现慢回复提示，变化率可能受到通信延迟影响。相同计数也不能证明机械停转。
4. 关闭对比表，从“诊断日志 → 分享日志”保存第二次报告。检查 `source=skyportal`、`scenario=read_once`、`comparison` 和 `motion=UNKNOWN`。若启用报文，每轮仍只有原先的四条只读查询。日志中只保留本轮的报文。切换档案、清除、切到后台或等待过期后，应重新建立基准。记录现场观察时请将其与报文结论分开。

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

Kotlin Activity 在 onResume 按构建类型调用 Bridge.startDemo、Bridge.startInspect、Bridge.startZeroCheck 或 Bridge.startJog。Inspect 和 Zero Check 不注册手柄控制通道，仅允许用户主动点击本地分享链接时将当前日志交给系统分享面板。进程内服务仅监听 127.0.0.1 的动态端口。每次启动使用新的随机密钥，URL 片段进入页面后即清除，创建接口会话时通过请求头提供密钥。WebView 仅加载该本地来源，阻止导航并关闭文件和内容访问，不注册 JavaScript 接口。网络安全配置只为 127.0.0.1 开放明文 HTTP。四个 APK 均使用 INTERNET 权限。Inspect、Zero Check 和 Jog 额外申请 ACCESS_NETWORK_STATE，按 Wi-Fi、非 VPN、直连 IPv4 地址和默认网关筛选唯一网络。Kotlin 用 Network.bindSocket 将 Go 的未连接 TCP 套接字绑定到该网络。匹配或绑定失败即退出，不尝试默认路由。偏好文件位于应用私有目录。

Demo 与 Jog 的 Activity 通过 dispatchKeyEvent 和 dispatchGenericMotionEvent 接收按键、HAT、摇杆和模拟扳机。合并按键与轴的重复方向，按住时每 90 ms 发送一次数值快照。WebView 只使用原生手柄通道，桌面保留 Gamepad API。Demo 的 Android 设备共用一份逻辑手柄配置。Jog 只使用固定 L2、十字键及 B 键，不载入 Demo 映射。请仅使用一套手柄。Demo 快照超过 300 ms 或活动期间 350 ms 没有更新时撤销输入。Jog 只接受 200 ms 内的原生快照，Go 端输入租约为 500 ms。撤销后需回中。按键取消、拔出与焦点丢失均清空状态。

onPause 调用 Bridge.stop，先撤销 Go 会话并取消控制，再关闭服务和 WebView。恢复时创建新模拟器，轴位归零，Demo 恢复语言、主题、映射、手动移动偏好及校准量。Inspect 只恢复界面偏好和档案。Zero Check 和 Jog 只恢复界面偏好。Jog 暂停时通过 Go 结束当前点动，不依赖 WebView 发出松键。暂停时释放屏幕常亮，没有后台运行或自动恢复运动。

## 构建

本机工具链位于 .tools，执行 `make build-android`。其他机器需要 Go 1.27.5、JDK 17、已接受许可的 Android SDK，设置 JAVA_HOME 和 ANDROID_HOME。参考 [Android SDK 管理工具](https://developer.android.com/tools/sdkmanager) 与 [Gradle 插件兼容表](https://developer.android.com/build/releases/past-releases/agp-8-9-0-release-notes)。

```bash
sdkmanager "platforms;android-35" "build-tools;35.0.0" "ndk;27.2.12479018" "platform-tools"
make build-android
```

使用 Gradle wrapper 8.11.1、Android Gradle Plugin 8.9.2、Kotlin 2.1.21，Go Mobile 版本锁定在 go.mod。脚本只生成 Jog 调试 APK、dist/astrocontroller.aar 和 dist/astrocontroller-sources.jar，执行 Jog 单元测试及 apksigner verify。已缓存依赖时可用 `bash scripts/build-android.sh --offline`。Windows 对应命令为 `.\scripts\build.ps1 build-android`。签名为本地自动生成的调试密钥，不提供发行签名或生产包。更新安装需同一签名。不要提交密钥、SDK 或缓存。

## 验证范围

Go 测试验证启动密钥、回环监听、跟踪、暂停断开和恢复。Playwright 通过桌面 Chrome 调用同一桥接入口。APK 打包与签名验证单独记录在 ACCEPTANCE.md。当前主机没有 /dev/kvm，内存为 2.4 GiB，未运行 Android 模拟器。Android 原生生命周期、真实 WebView 行为、手柄、Pocket 3 安装及功耗均待实测。
