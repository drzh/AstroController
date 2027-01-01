[English](README.md) | [简体中文](README.zh-CN.md)

# AstroController v0.8.0

Jog can reconnect for position checks after trusted stop acknowledgements. Motion uses Strict Safety. The offline Lab includes trials up to 3600 seconds. [Recovery](docs/TRACKING_RECOVERY.md) · [Communication health](docs/COMMUNICATION_HEALTH.md)

Jog saves reports in application data during supervised trials. Open **History** to review, share or compare completed and interrupted runs. The **Sidereal Calibration** plan selects profiles and durations for manual confirmation. [Reports](docs/PERSISTENT_REPORTS.md) · [Calibration](docs/CALIBRATION_LAB.md)

Stationary diagnostics can reconnect after a lost or invalid reply. A fresh connection verifies RA and DEC before repeating the interrupted read. The report records connection generations and recovery attempts. Up to 3000 rounds are available. Follow the [field steps](docs/ANDROID.md) for stop verification.

**Field validation pending.** With both axes stationary and tracking off, tap **Link → Communication Diagnostics**. Start with 100 rounds, RA + DEC, 1000 ms intervals and the default 3000 ms read deadline. Press A to query, B to cancel reads, then share JSON and CSV. The diagnostic issues position queries only. Its 800, 1500, 3000 and 5000 ms choices apply only to stationary diagnostics. Motion sampling is limited to 3000 ms and is cancelled on stop, lease expiry or the trial deadline. Unexpected movement or uncertain stopping requires immediate physical power-off. [Windows probe and capture guide](docs/SKYPORTAL_TCP_LATENCY.md) · [Diagnostic guide](docs/COMMUNICATION_DIAGNOSTICS.md) · [ACK handling](docs/AUX_TRANSACTION_MODEL.md) · [Timing sensitivity](docs/TRACKING_CALIBRATION.md)

Choose hemisphere and sidereal, solar, mean lunar or custom rate (0.1–2× sidereal) in **Lab**. Save preferences explicitly. Press A to start and B to stop. After the recheck, hold L2 then press a direction to jog. AUX values are offline estimates. See the [release report](docs/RELEASE-0.7.1.md).

In **Lab**, choose the simulation mode capped at 3600 seconds. Press B or Stop and wait for the recheck before holding a jog button or starting again. After a simulated disconnect, read status and stop explicitly. Live continuous tracking is disabled.

Open **Lab** for 30, 60, 300, 600 or 1800 seconds of offline encoder data. Compare target and measured travel, mean rate and errors. Export after the 5 s recheck. Live trials default to 30 seconds. All four supervised limits (30, 60, 120 and 300 seconds) sample RA and DEC every five seconds. If stop remains unconfirmed, cut mount power and verify both axes are stationary with tracking off before unlocking.

**Android Jog is the only APK needed for this release.** Install the same-signed update over earlier Jog versions. Use only the verified CG-5, custom AUX adapter and SkyPortal setup. Wireless loss can leave a motor running. Stay next to the power switch. The UI starts in Chinese. Tap **EN** for English.

| App | Build or startup | Purpose |
|---|---|---|
| Jog | Android APK or desktop `--jog` | Single-axis jogs at rates 1–9, tracking-zero checks, northern sidereal trials and logs |
| Inspect | `--real` or Android Inspect | Offline diagnostics on desktop. Existing Android installs allow manually confirmed reads |
| Zero Check | Android Zero Check | Standalone manual zero test for both axes |
| Demo | `--demo` or Android Demo | Simulated gamepad, tracking and calibration |

For field testing see [Android setup](docs/ANDROID.md) or [Windows and Linux Jog](docs/DESKTOP_JOG.md). Desktop live Jog uses `--jog --skyportal-interface <Wi-Fi interface>`. All three platforms use the same safety limits. For offline desktop Inspect, run the corresponding command and open its local URL.

```bash
./dist/astrocontroller --real
```

```powershell
.\dist\AstroController.exe --real
```

## Northern sidereal trial on Android

**Original** (0x003BB7) remains the default. The v0.7.3 CG-5 completed a 300 s trial. The operator stopped the 120 s trial early. In v0.7.4 one B stop remained unconfirmed, another B trial stopped on a sample timeout and C completed 60 seconds with a timing spike. After diagnostics use [30 and 60 s only](docs/ANDROID.md#北半球恒星短测). Experimental B (0x003C29) is first for retesting, C (0x003C2A) is the alternate and A (0x003C28) is an extra control. Defer 120 and 300 s until communications safety is verified. Select the profile and time before each confirmation.

Read the steady rate, relative error, travel error Δ and fit count n during the trial. **Results & log → Compare session trials** ranks candidates for further testing only. No recommendation changes settings. To compare saved logs across sessions, run `node scripts/compare-trials.mjs file1.txt file2.txt`. The 0.05% goal and optical performance await field validation.

Use the verified CG-5 and SkyPortal setup with both axes stationary and tracking off. Remove the tube and counterweights, check clearance, close other controllers and stay at the power switch.

1. Tap **Sidereal → Prepare test**. Confirm the checklist for one run. Jog checks both MCs for 5.07, clears both tracking rates and reads the initial positions.
2. Within [15 seconds](docs/jog-sidereal-ready.png), tap **Start tracking** or press **A**. The app rechecks RA and requests one fixed positive RA rate. DEC stays at zero. Watch the mount during the [countdown](docs/sidereal-072.png).
3. Tap **STOP** or press **B** at any time. Jog requests both zeros automatically just before the selected limit. A connection failure can leave tracking active. **Cut power immediately if motion is unexpected or stopping is uncertain.**
4. After trustworthy zero replies, Jog reads both axes and checks them again at roughly 1, 3, 5 and 10 seconds. Keep physical power cutoff within reach during verification. Record what you saw and share the [report](docs/jog-sidereal-report.png) ending in `_sidereal_north.txt`. The rate estimate uses RA travel divided by the command interval. These screenshots show simulated data.

[Field steps](docs/ANDROID.md#北半球恒星短测) · [Stop verification](docs/SAFE_STOP_VERIFICATION.md) · [Acceptance criteria](docs/ACCEPTANCE.md)

## Tracking zero and report access

**Results & log → Share log** sends the full JSON in a [timestamped Bluetooth attachment](docs/ANDROID.md#蓝牙分享验收文件). For example, `AstroController_20261229_203041_650_tracking_zero.txt` uses the round’s local start time to the millisecond. Manual jog files end in `_jog_once.txt`. The JSON also includes `startedAtUtc`.

On v0.6.7, the stationary CG-5 returned both tracking-zero acknowledgements. All three encoder samples agreed, and the operator recorded the mount as stationary. The exported filename and JSON also passed validation. Version 0.6.7 reports the affected axis, failure category and elapsed time if an initial firmware query fails.

1. Remove the tube and counterweights, check axis and cable clearance, stay at the power switch and verify the mount is stationary with tracking off. Close other controllers and verify your SkyPortal hotspot.
2. Tap **Tracking zero → Check zeros**. Review the [checklist](docs/jog-tracking-confirm.png) and confirm once. The app checks both MCs for 5.07, reads both positions, then sends one zero each to RA and DEC. Both zero requests were acknowledged during the stationary v0.6.7 trial.
3. After both replies, Jog reads the axes again and waits five seconds before sampling once more. Compare the two [post-zero readings](docs/jog-tracking-zero.png), enter your observation in [Results & log](docs/jog-tracking-report.png) and share the JSON. B cancels remaining steps. **Cut power immediately if movement is unexpected or uncertain.** A zero difference records only the net change during that interval. [Test criteria](docs/ACCEPTANCE.md#v067-验收文件) · [Wire evidence](docs/PROTOCOL.md#v066-跟踪清零)

## Real manual control

1. Check for v0.8.0 beside the logo on the [Jog home screen](docs/jog-071.png). Remove the tube and counterweights. Check clearance for both axes and cables. Verify the mount is stationary with tracking off. Close other controllers and verify your hotspot.
2. Select a rate from 1 to 9. For the first trial, use a brief press at the default rate 6. Tap **Prepare jog**. Review the [on-site checklist](docs/jog-confirm.png) and confirm every item with one selection below the list. Both MC 5.07 versions, manual zero replies and baseline readings must pass before [Ready to jog](docs/jog-ready.png).
3. Within 15 seconds, hold one arrow or hold L2 first and then press the D-pad. Left/right request RA−/RA+ and up/down request DEC+/DEC−. Jog rechecks the chosen motor before issuing one single-axis command. The hold limit is 10 seconds and the input timeout is 500 ms. Jog stop clears manual rates only.
4. Release, press B or tap **STOP JOG** to request manual zero on the active motor first and then the other. **Cut physical power immediately if motion is unexpected or stopping is uncertain.** Missing start or stop replies [lock the session](docs/jog-fault.png).
5. Jog reads both final positions after the zero replies. Open [Results & log](docs/jog-report.png), check communication, acknowledgments and encoder counts, record physical movement and stopping by sight, then share the JSON. [Acceptance](docs/ACCEPTANCE.md#v065-jog-验收) · [Protocol evidence](docs/PROTOCOL.md#v065-档位与位置) · [Safety limits](docs/SAFETY.md)

## Keep the screen on

Tap **Keep screen on** (**Keep on** in compact view) in the header. It defaults to off. Each app saves its own setting. Android releases it on pause and restores it on return. Desktop requires a browser with screen wake lock support. This option never starts a connection or resumes a test.

## Read the CG-5 on Android

1. Use the verified CG-5 and SkyPortal setup only. Close the official SkyPortal app and other mount clients. Join the module's direct Wi-Fi network and stay connected even if Android reports no Internet. Check the network name yourself. The app checks for a non-VPN Wi-Fi network with a host address on `1.2.3.0/28` and gateway `1.2.3.4`. It does not authenticate the module.
2. Open **Inspect**, select the built-in **CG-5 Advanced GT**, and optionally enable **Include packets in log**. Tap **Read mount**, check the target `1.2.3.4:2000`, tick the confirmation box and tap **Read once**. Each scan requires fresh confirmation. Launching, resuming, saving a profile and running an offline test never query the mount.
3. **Mount axis angles** shows raw axis positions in [0°, 360°) and MC firmware versions. These angles cannot be used directly as sky coordinates. The first Inspect scan on the tested CG-5 returned 5.07 for both axes. Near a full turn, Inspect uses extra digits to show values such as 359.999957°. See the log for the full reading or any partial results. A dash indicates a missing or expired value.
4. The scan ends on the first failure or after the fourth query. **Cancel** aborts the read. The connection closes without polling or automatic retry. Use **Diagnostic log → Share log** to save the result before leaving the app. The log omits the device name, network addresses and session details. It includes readings and timestamps. Optional frame logging keeps only queries, matching echoes and valid replies. Review before sharing.

[Confirmation screen](docs/inspect-confirm.png) · [Protocol evidence](docs/PROTOCOL.md) · [Safety limits](docs/SAFETY.md)

## Compare two CG-5 readings

**Offline example.** In Inspect choose CG-5, select **CG-5 captured positions** and tap **Run offline test**. The [comparison](docs/inspect-pair.png) uses two positions per axis from the official app capture. The source is `capture`. No device connection is opened and no new packets are recorded. A historical example never becomes the reference for a live reading.

**Android Inspect.** Use the same verified mount and hotspot for both readings. Keep the mount stationary and tracking off. After a complete **Read once**, tap **Compare → Read again…** and confirm the next read within 30 seconds. The normal **Read mount** button also works. Each tap opens a new confirmation. The app never polls. A single position reply can take up to 3 seconds within the existing 7-second scan limit.

The [results screen](docs/inspect-delta.png) shows the two 24-bit counts, time between position replies, signed change and mean change per second. It assumes less than half a turn. Communication delays can affect the estimate. Equal counts cannot establish a physical stop. A failed read, expired reference, profile change, clearing the results or leaving the session breaks the pair. Save the second diagnostic log to keep both counts.

## Zero Check on Android

**Only for the verified CG-5 and SkyPortal setup.** Do not use this test as an emergency stop. It cannot disable tracking. The [first device log](docs/PROTOCOL.md#zero-check-双轴实机回执) shows a reply from each axis. Motion remains unknown. The [example screen](docs/zero-replies.png) uses simulated replies.

1. Keep the mount stationary with tracking off. Remove the tube and counterweights, check both axes and cables for clearance, and stay within reach of physical power. Close other mount clients and verify your own SkyPortal hotspot.
2. Open [Zero Check](docs/zero-ready.png), optionally select **Log frames**, then tap **Review test**. Check all four items on the [confirmation screen](docs/zero-confirm.png) for this run. **Cancel** sends nothing. **Send once** checks RA and DEC firmware on the same connection. Only if both return 5.07 does it send one manual zero to RA, then one to DEC after a valid RA reply.
3. The first failure ends the test. There is no automatic retry. Check the mount directly. Motion stays **unknown** even with both replies. Use **Log → Share log** before leaving the app. Look for `manual_zero_ack` and per-axis `ack` values. Each axis also shows the time spent on its version and manual zero requests. These durations include communication and reply validation.

## Offline diagnostics

1. In Inspect, choose **CG-5 Advanced GT + SkyPortal WiFi** (TCP) or **HEQ5 SynScan + SynScan Wi-Fi** (UDP). HEQ5, custom profiles and desktop Inspect support offline tests only.
2. **Run offline test** shows **Sample readings** from loopback. RA and DEC positions are 90° and 270°. CG-5 firmware is 5.07 and HEQ5 displays the mock code 032F00. The time per axis sums its queries. Readings disappear after 30 seconds. Logs retain sample times.
3. Try **DEC timeout** or **Invalid RA reply**. Cancel an active scan, or enable packet logging before starting. Open **Diagnostic log** to download JSON on desktop or open the Android share sheet.
4. **Profiles** stores up to 32 records. A model, adapter and name identify one profile. Renaming creates a new one. The optional IPv4 address and port are metadata only and cannot change the scan target.
5. Desktop `--real` is mutually exclusive with `--demo` and a nonzero `--sim-port`. Restart to change apps. Inspect uses `real/devices.json` independently of Demo calibration and motion.

[Chinese UI](docs/inspect-zh.png) · [English fault example](docs/inspect-en.png) · [Acceptance](docs/ACCEPTANCE.md) · [Tasks](docs/TASKS.md)

## Try Demo

Run one command from the project root, open [http://localhost:8765](http://localhost:8765) and press Ctrl+C to quit.

```bash
./dist/astrocontroller --demo
```

```powershell
.\dist\AstroController.exe --demo
```

1. Connect the simulator. Check both versions read 5.07, then take control. Other tabs may observe and stop all motion.
2. Select sidereal, solar, lunar or custom (0.100–2.000×), select the hemisphere and start tracking. Stop before changing modes. Solar and lunar rates are nominal averages. The display separates target and current rates.
3. Hold Shift with an arrow key, or L2 with the D-pad or left stick. For touch, enable the on-screen controls and hold a direction. Manual speeds 1–4 are 60, 120, 180 and 240 arcseconds per second. Only one manual axis can move at a time. Release and press again after two seconds.
4. Esc, B or **STOP ALL** stops all simulated motion. Losing focus also cancels tracking for the controlling tab. Reconnect and take control after a session closes.
5. Open input diagnostics even when disconnected. On a standard gamepad, A starts tracking, X cycles modes, Y selects sidereal, L1/R1 change speed, Start opens diagnostics and Select toggles the theme. Some browsers need a button press to detect the controller.
6. While tracking, open diagnostics and simulate a failed stop or a missing RA or DEC stop acknowledgment. Press **STOP ALL**. If motion is unknown, press **STOP ALL** again. Acknowledgment by both axes returns the session to read-only. Take control again explicitly.

## Tracking and input

- Android uses a mode dropdown and native controller events. Check **Android · Native** in diagnostics. The touch switch only enables on-screen arrows. [Chinese layout](docs/android-zh.png) · [English layout](docs/android-en.png) · [Icon](docs/icon-preview.png)
- **Allow manual moves while tracking** is on by default and saved. Manual rates add to tracking. Normal release retains the base rate. Timeout, stop, focus loss and disconnect clear tracking. With this option off, stop tracking before manual moves.
- Motion updates at 5 Hz. The footer shows actual simulated RA and DEC rates in arcseconds per second. Up and down change only DEC speed. Control events and faults take priority over position updates. [Check RA speed](docs/ANDROID.md#检查-ra-速度)
- In [Gamepad](docs/profile-en.png), set buttons, analog axes, HAT, inversion, dead zone and hysteresis. Nonstandard controllers need a saved mapping. Release all buttons and center the stick after saving. Desktop uses the first connected gamepad. Android uses one shared native mapping.
- Use separate HAT X/Y axes or a single eight-way HAT with values clockwise from up, −1 to +1 and neutral outside that range. Conflicting directions inhibit movement. Optional fine adjustment changes the custom multiplier by 0.001× per deflection while stopped. Center before repeating.
- Remap the keyboard enable key and arrows as needed. Esc always stops all motion. Save after restoring defaults. Reload other tabs to pick up mapping changes. Diagnostics shows the manual lease and two-second limit. Simulate missed renewals and disconnections with or without continued motion.

## Simulated RA calibration

Open [Calibration](docs/calibration.png) after selecting the tracking mode and hemisphere. One correction applies to all four modes. Default 0 ppm, range ±50000 ppm. Positive values increase speed. Southern rates stay negative.

1. Enter ppm directly or use duration and total absolute RA angle measured at 0 ppm without manual moves. Include full turns across zero. In solar mode, 7.49250749° in 30 minutes gives +1000 ppm.
2. Preview the nominal rate, corrected rate and 30-minute difference. For northern solar tracking, +1000 ppm changes 15 to 15.015 arcseconds per second, adding 27 arcseconds in 30 minutes. Custom rates must stay in the 0.1–2× sidereal range before and after correction.
3. Stop and release directional controls before saving. Start tracking explicitly. Reset to zero and save to undo. Closing the panel discards edits.

## Build and test

Use Go 1.27.5, Node 22 and npm. Node runs Playwright and icon generation. Initial dependency downloads need network access. In the prepared Linux workspace run `source scripts/dev-env.sh` to select local tools. Other environments can use existing toolchains.

```bash
go run ./cmd/astrocontroller --demo
# Run tests in a second terminal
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

Set `CHROME_PATH` to an existing Chrome binary to skip browser installation. Tests use loopback ports 18765 and 18766 and `test-results/prefs/`. Linux race tests need cgo and a C compiler. See [Android build requirements](docs/ANDROID.md).

After editing `web/icon.svg`, run `node scripts/icons.cjs` on Linux with Playwright, Chrome, llvm-rc and llvm-cvtres to refresh Android, Windows amd64 and preview assets.

Make also provides `make test` and `make demo`. In PowerShell run `.\scripts\build.ps1 test` or replace test with demo, build-linux, build-windows or build-android. WSL requires localhost forwarding for Windows browsers. Remote Linux users can forward the same port over SSH. Keep the service private.

## Configuration and simulator

The web service binds to 127.0.0.1. Set `--port` to change the port. Under the OS user configuration directory, `AstroController/demo/preferences.json` stores language, theme, the screen setting, manual tracking policy and calibration. Mappings live in `demo/profiles/`. Use `--config-dir` to change the parent of the demo and real directories.

```bash
./dist/astrocontroller --demo --sim-port 18766 --sim-minor 7 --sim-delay 20ms --sim-fault echo
```

The optional TCP simulator shares virtual motor data with Demo and responds only to version and position queries. It is off by default. `--sim-fault` accepts echo, corrupt, drop or disconnect. Delay ranges from 0 to 4 seconds. These faults affect only the query port. Web controls use the in-process simulator. The CLI accepts no mount address.

[Changes](CHANGELOG.md) · [API](docs/API.md) · [Protocol](docs/PROTOCOL.md) · [Safety](docs/SAFETY.md) · [Validation](docs/ACCEPTANCE.md) · [Licenses](THIRD_PARTY.txt)
