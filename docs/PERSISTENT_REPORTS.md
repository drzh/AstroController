# 报告自动保存与恢复 · v0.7.9

## v0.8.0

历史报告附带通信健康、采样缺失、代次、观察空窗及恢复尝试。CSV 用独立行保留恢复原始信息与各方法速率及误差。 [通信字段](COMMUNICATION_HEALTH.md)

| 平台 | 持久化目录 |
|---|---|
| Android Jog | `filesDir/jog/reports`，属于 `org.astrocontroller.demo.jog` 私有数据 |
| Windows | `%APPDATA%\AstroController\jog\reports` |
| Linux | `${XDG_DATA_HOME:-$HOME/.local/share}/AstroController/reports` |
| Windows／Linux 指定 `--config-dir DIR` | `DIR/jog/reports` |

保留包名及原签名的覆盖安装会保留 Android 私有数据。蓝牙仍通过 Jog 的只读 ContentProvider 分享明确选中的本地副本。持久报告与可回收的分享附件分开存放。

## 记录格式与写入

每轮确认分配唯一 ID 和 schema 1 元数据。后台写入器先写 `meta.json`，再将阶段事件、原始 AUX 帧和只读诊断收发追加到 `events.ndjson`。写入器不持有监督器的锁，也无需网页在线或点击分享。结束时用同目录临时文件、文件同步与替换提交 `report.json`，最后更新元数据。位置采样及停止测量沿用原协议报告的字段。用户的现场观察独立保存，旧文件的原始字节保留。

应用退出后，靠持久化 ID 和元数据定位会话。未完成的回合维持 `incomplete`，仍可导出可解析的日志事件。断电或异常退出可能只留下最近一次已同步的事件。磁盘写入或队列失败时显示“报告保存失败”。急停和输入租约不等待磁盘。正常退出会在停止流程结束后给写入器有限的收尾时间。

## 操作

打开 **历史记录**，可按时间、类型和速率筛选，查看停止回执、位置验证、诊断恢复及来源。单份报告可导出 JSON 或 CSV，Android 通过系统分享，桌面浏览器下载。多份校准报告可勾选后比较。手动删除需再次确认。界面统计已发现文件大小，未启用历史自动清理。

导入支持 ASCII 或 UTF-8 JSON/TXT，来源版本 v0.7.3–v0.7.9，单份最多 64 MiB。去重基于原文件内容，从系统文件选择器或桌面浏览器导入。分别标识设备报告、导入设备报告、模拟、合成、用户确认和摘要。原始文件缺少的字段显示未知。导入数据仅供查看和分析。
