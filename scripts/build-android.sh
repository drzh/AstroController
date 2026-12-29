#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/android-env.sh
mkdir -p "$GOBIN" dist
go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
gomobile bind -target=android/arm64,android/amd64 -androidapi 26 -javapkg=org.astrocontroller -o dist/astrocontroller.aar ./platform/android/bridge
platform/android/gradlew --no-daemon --max-workers 1 '-Dorg.gradle.jvmargs=-Xmx640m -Dfile.encoding=UTF-8' -Pkotlin.compiler.execution.strategy=in-process -p platform/android :app:testDebugUnitTest :app:testInspectUnitTest :app:testJogUnitTest :app:testStopcheckUnitTest :app:assembleDebug :app:assembleInspect :app:assembleStopcheck :app:assembleJog
cp platform/android/app/build/outputs/apk/jog/app-jog.apk dist/AstroController-jog-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-jog-debug.apk
cp platform/android/app/build/outputs/apk/stopcheck/app-stopcheck.apk dist/AstroController-stopcheck-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-stopcheck-debug.apk
cp platform/android/app/build/outputs/apk/inspect/app-inspect.apk dist/AstroController-inspect-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-inspect-debug.apk
cp platform/android/app/build/outputs/apk/debug/app-debug.apk dist/AstroController-demo-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-demo-debug.apk
