# AstroController v0.7.4 · 恒星跟踪速率校准

基线为 v0.7.3（267269e），本地发布标签为 v0.7.4。可用 `git show --stat v0.7.4` 查看提交及变更明细。Android 包名 org.astrocontroller.demo.jog，版本 0.7.4-jog，versionCode 21。仅在开发机进行离线回环验证。

## 校准依据

[五份新增原始记录](ACCEPTANCE.md)支持 v0.7.3 阶段性实机验收。为判断时间基准对估速的影响，对同一批稳态 RA 位置分别使用请求、往返中点和响应时间做最小二乘拟合。以下均使用 Original，单位为 ″/s，末列为响应拟合残差。旧记录 RTT 由时间戳相减。首秒不入拟合。

| 日志时间 | 稳态点数 | 请求 | 中点 | 响应 | RMS ″ |
|---|---:|---:|---:|---:|---:|
| 12:33:57 | 11 | 14.926002 | 14.927699 | 14.929387 | 0.140 |
| 12:35:44 | 11 | 14.929908 | 14.929013 | 14.928114 | 0.062 |
| 15:01:02 | 11 | 14.930814 | 14.930163 | 14.929507 | 0.098 |
| 15:02:39，主动停止 | 18 | 14.928798 | 14.928793 | 14.928787 | 0.142 |
| 15:06:28 | 59 | 14.929262 | 14.929351 | 14.929440 | 0.123 |

这五轮更换时间基准造成的最大速差约 0.0034″/s，低于 Original 相对理论值 15.041067″/s 约 0.112″/s 的偏差。无法由此确定位置锁存时刻、寄存器线性或光学精度。15:02:39 只用于研究时序。异常中断、手动停止及缺失停止证据的试验都不能通过校准验收。

## 本轮变化

- 北半球短测只允许 Original 和三个 Experimental 选项。后端锁定每轮速率、时长及 RA 正向，DEC 维持零速。保持 500 ms 租约、400 ms 采样超时、每轴至多两次清零及跨重连锁定。采样故障路径的停止请求和实际发送分开计时。
- 30 秒档也每 5 秒采样。稳态拟合、启动偏移、最后采样累计误差、残差和通信时延分别记录。会话对照用于建议复测。排序考虑误差、重复性、时长、样本数及噪声，先过滤异常和未核实的停止记录。[计算方法与假设](PROTOCOL.md#v074-恒星校准) · [日志兼容](API.md#v074-短测速率与日志)
- [实机顺序与停止条件](ANDROID.md#北半球恒星短测)适用于同一套 CG-5 和 SkyPortal。禁止无人值守和自动恢复。候选实机、120 秒完整定时及夜间光学待验。断线后仍有持续运动风险。

## 自动化结果

[验收记录](ACCEPTANCE.md)列出逐项范围。Go vet 通过，常规和竞态各通过 62 个顶层测试（含子测试各 203 项），Python 7 项、Node 3 项、Android 8 项、Playwright 分批 45 项通过。构建和浏览器验证分开运行。Retroid 覆盖安装、蓝牙分享、CG-5 校准及夜间光学待现场验证。

## 可复验命令

```bash
source scripts/dev-env.sh
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
python3 -B -m unittest discover -s tests -p test_skyportal_capture.py
node --test tests/calibration.test.mjs
node scripts/compare-trials.mjs docs/acceptance/*_sidereal_north.txt
npm run test:e2e
bash scripts/build-android.sh --offline --rerun-tasks
source scripts/android-env.sh
python3 scripts/check-jog-apk.py
sha256sum dist/AstroController-jog-debug.apk
```

Playwright 的内存设备用 JOG_SIM_BIAS_ARCSEC_S、JOG_SIM_STARTUP_MS、JOG_SIM_RTT_MS、JOG_SIM_NOISE_ARCSEC 注入速差、启动延迟、回复延迟和高斯位置噪声。模拟数据仅检验测量流程，不能据此选择实际电机速率。

## 交付文件

安装包 `dist/AstroController-jog-debug.apk`，SHA-256 为 `ba90025e931edf0ef726fec1b54cb8aace55b31a456fb690ac58bb778bc5a176`。签名证书 SHA-256 为 `4346b7f9a5ebddf82b5118df79f7dffc357799d59961ec8de74e5acfb4bfff95`，与 v0.7.3 一致。已核对 arm64-v8a 和 x86_64 的库及内嵌页面。

本次提交涉及以下 40 个文件。开发计划 `docs/DEVELOPMENT_PLAN.md` 也已在本地更新，按现有 .gitignore 保持本地管理。构建产物留在 dist。

- `AGENTS.md`
- `CHANGELOG.md`
- `README.md`
- `README.zh-CN.md`
- `core/mount/jog.go`
- `core/safety/jog.go`
- `core/safety/jog_test.go`
- `core/safety/sidereal_test.go`
- `docs/ACCEPTANCE.md`
- `docs/ANDROID.md`
- `docs/API.md`
- `docs/PROTOCOL.md`
- `docs/RELEASE-0.7.4.md`
- `docs/SAFETY.md`
- `docs/acceptance/AstroController_20261230_145952_106_sidereal_north.txt`
- `docs/acceptance/AstroController_20261230_150102_588_sidereal_north.txt`
- `docs/acceptance/AstroController_20261230_150239_035_sidereal_north.txt`
- `docs/acceptance/AstroController_20261230_150514_558_sidereal_north.txt`
- `docs/acceptance/AstroController_20261230_150628_847_sidereal_north.txt`
- `docs/todo.md`
- `drivers/celestron/jog.go`
- `drivers/celestron/jog_test.go`
- `drivers/celestron/sampling.go`
- `drivers/jog.go`
- `package-lock.json`
- `package.json`
- `platform/android/app/build.gradle`
- `scripts/compare-trials.mjs`
- `server/inspection.go`
- `server/jog.go`
- `server/server.go`
- `server/tracking_stats.go`
- `server/tracking_stats_test.go`
- `tests/calibration.test.mjs`
- `tests/jog.spec.js`
- `tests/joghost.go`
- `web/jog/calibration.mjs`
- `web/jog/index.html`
- `web/jog/jog.css`
- `web/jog/jog.js`
