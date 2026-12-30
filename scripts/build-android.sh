#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/android-env.sh
mkdir -p "$GOBIN" dist
go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
gomobile bind -target=android/arm64,android/amd64 -androidapi 26 -javapkg=org.astrocontroller -o dist/astrocontroller.aar ./platform/android/bridge
platform/android/gradlew "$@" --no-daemon --max-workers 1 '-Dorg.gradle.jvmargs=-Xmx640m -Dfile.encoding=UTF-8' -Pkotlin.compiler.execution.strategy=in-process -p platform/android :app:testJogUnitTest :app:assembleJog
cp platform/android/app/build/outputs/apk/jog/app-jog.apk dist/AstroController-jog-debug.apk
"$ANDROID_HOME/build-tools/35.0.0/apksigner" verify dist/AstroController-jog-debug.apk
