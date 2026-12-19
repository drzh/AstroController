#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/android-env.sh
mkdir -p "$GOBIN" dist
go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
gomobile bind -target=android/arm64,android/amd64 -androidapi 26 -javapkg=org.astrocontroller -o dist/astrocontroller.aar ./platform/android/bridge
platform/android/gradlew --no-daemon --max-workers 1 '-Dorg.gradle.jvmargs=-Xmx800m -Dfile.encoding=UTF-8' -p platform/android :app:testDebugUnitTest :app:assembleDebug :app:assembleInspect
cp platform/android/app/build/outputs/apk/inspect/app-inspect.apk dist/AstroController-inspect-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-inspect-debug.apk
cp platform/android/app/build/outputs/apk/debug/app-debug.apk dist/AstroController-demo-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-demo-debug.apk
