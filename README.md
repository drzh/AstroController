[English](README.md) | [简体中文](README.zh-CN.md)

# AstroController v0.6.4

**Android Jog can move a physical CG-5.** The fixed rate and actual stop behavior have not been verified on this mount. Use it only at the mount with immediate access to the power switch. Wireless loss can leave a motor running.

Android Inspect can make a **single, manually confirmed read** of motor versions and axis positions on a CG-5 with SkyPortal WiFi. One scan on a Retroid Pocket 3 returned both axis positions and both firmware versions. **Zero Check** is a separate Android test that sends manual zero-rate commands to this specific CG-5. A reply cannot establish that the mount has stopped. The UI starts in Chinese. Choose **EN** to switch to English. Each app remembers its own preference.

| App | Android debug build | Desktop flag | Purpose |
|---|---|---|---|
| Jog | `dist/AstroController-jog-debug.apk` | — | One low-speed RA or DEC jog per confirmation. No tracking control. |
| Inspect | `dist/AstroController-inspect-debug.apk` | `--real` | Profiles, offline tests, position comparison and logs. Hardware reads are Android only. |
| Zero Check | `dist/AstroController-stopcheck-debug.apk` | — | One manual zero per axis after confirmation and two firmware checks. No tracking commands. |
| Demo | `dist/AstroController-demo-debug.apk` | `--demo` | Gamepad, touch, simulated tracking and calibration |

All four APKs can coexist. To keep settings, update each installed v0.6.3 app with its corresponding same-signed APK. See [Android setup](docs/ANDROID.md). This workspace keeps previous builds in `dist/v0.6.3/`. On desktop, run one command from the project root and open the local URL shown.

```bash
./dist/astrocontroller --real
```

```powershell
.\dist\AstroController.exe --real
```

## Real manual control on Android

Install [Jog](docs/jog-locked.png) separately. Demo is still simulated, Inspect still reads only and Zero Check is still limited to manual zeros. No app sets or clears physical tracking. v0.6.3 testing has ended without a device comparison result.

1. Use only the verified CG-5, adapter and SkyPortal setup. With the telescope tube and counterweights removed, check cable and axis clearance. Stay next to the power switch. Confirm the mount is stationary and tracking is off. Close all other controller apps and check your own hotspot.
2. Tap **Prepare jog** and complete the [on-site checklist](docs/jog-confirm.png). The app verifies both MC 5.07 versions and both manual zero replies. Wait for [Ready to jog](docs/jog-ready.png).
3. Within 15 seconds, hold **one** on-screen arrow, or hold L2 first and then press one D-pad direction. Left and right request RA− and RA+. Up and down request DEC+ and DEC−. The signs denote command directions. The app rechecks the selected MC before sending the fixed rate 1 command. Use a brief press for the first trial.
4. Release to request manual zero, or use **STOP JOG** or B. The app attempts zero on the active axis first and then the other. The 2-second command limit and 500 ms input watchdog depend on a working connection. **Cut physical power immediately if motion continues unexpectedly or stop is uncertain.** An acknowledgment cannot establish a mechanical stop.
5. Check the mount directly. A failed start or stop reply after a move attempt [locks out this session](docs/jog-fault.png). Do not repeat a failed trial. Save **Log → Share log** and record the physical direction and stop separately. See [protocol evidence](docs/PROTOCOL.md#v064-单轴点动) and [safety limits](docs/SAFETY.md).

## Check the installed version

All four apps show **v0.6.4** beside the logo before the local session starts. In Android Inspect the built-in CG-5 profile should show **CG-5 only** and an enabled **Read mount** button, even with Wi-Fi off. See the [expected startup screen](docs/inspect-ready.png). Wi-Fi is checked only after you confirm a read.

If Inspect startup fails, the footer identifies the step. **Retry startup** only reopens the local session. The older “Hardware unavailable” message could appear when a WebView failed to populate the profile list. Desktop Inspect continues to support offline tests only.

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
