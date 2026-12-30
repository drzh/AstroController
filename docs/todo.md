# Environment
- repo dir:/home/celaeno/script/AstroController/

# Task

开发 AstroController v0.7.3，以 v0.7.2 commit 61cceaf 为基线。

重点修复实机日志 AstroController_20261230_123215_617_sidereal_north.txt 中的采样超时与停止确认问题。
1. 审计 AUX 请求响应匹配、超时、取消、异步读取及状态机竞争。
2. 复现延迟 RA 位置响应与 RA 停止 ACK 交错到达的情况。原始 trace 存在 RA 停止响应，但 raZeroAck=false。
3. 实现有界停止重试，避免 RA 停止失败阻止 DEC 停止尝试。
4. 停止未确认时禁止重新启动，提供物理断电警告。不得假定断线等于停转。
5. 添加延迟响应、丢包、重复响应、采样期间 B 键停止、停止超时及重连测试。
6. 保持默认速率 0x003BB7，不直接应用候选校准值 0x003C2A。
7. 开放120秒和300秒测试。
8. 归档四份实机日志，记录两次完整60秒稳态速度14.9293866和14.9281144角秒每秒，平均偏差约-0.747%。
9. 完成 Go race、Android 单元及界面测试，更新 README、CHANGELOG、ACCEPTANCE，生成 APK，独立提交并打 v0.7.3 标签。
10. 不将模拟验收视为实机验收。

## v0.7.3 执行记录

已完成 AUX 停止响应修复、有界重试、未确认停机持久化锁定、120 与 300 秒测试档和软件回归。四份原始日志、误差计算、自动化结果及实机待验项已记录。[验收记录](ACCEPTANCE.md)

Android Jog APK 已生成于 `dist/AstroController-jog-debug.apk`。版本为 0.7.3-jog，版本代码为 20。源码对应 Git 标签 `v0.7.3`。
