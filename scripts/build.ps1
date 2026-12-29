param([ValidateSet("test","demo","build-windows","build-linux","build-android")][string]$Task="test")
$ErrorActionPreference="Stop"
Push-Location "$PSScriptRoot/.."
$oldOS,$oldArch,$oldCGO=$env:GOOS,$env:GOARCH,$env:CGO_ENABLED
$oldPath,$oldBin,$oldNdk=$env:PATH,$env:GOBIN,$env:ANDROID_NDK_HOME
try {
    switch ($Task) {
        "test" { go test ./... }
        "demo" { go run ./cmd/astrocontroller --demo }
        "build-android" {
            if (!$env:ANDROID_HOME -or !$env:JAVA_HOME) { throw "Set ANDROID_HOME and JAVA_HOME" }
            $env:ANDROID_NDK_HOME=Join-Path $env:ANDROID_HOME "ndk/27.2.12479018"
            $env:GOBIN=Join-Path $PWD ".tools/bin"
            $env:PATH="$env:GOBIN;$env:JAVA_HOME/bin;$env:PATH"
            New-Item -ItemType Directory -Force -Path dist,$env:GOBIN | Out-Null
            go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
            if ($LASTEXITCODE) { throw "Go mobile tools failed" }
            gomobile bind -target=android/arm64,android/amd64 -androidapi 26 -javapkg=org.astrocontroller -o dist/astrocontroller.aar ./platform/android/bridge
            if ($LASTEXITCODE) { throw "AAR build failed" }
            & ./platform/android/gradlew.bat --no-daemon -p platform/android :app:testDebugUnitTest :app:testInspectUnitTest :app:testJogUnitTest :app:testStopcheckUnitTest :app:assembleDebug :app:assembleInspect :app:assembleStopcheck :app:assembleJog
            if ($LASTEXITCODE) { throw "APK build failed" }
            Copy-Item platform/android/app/build/outputs/apk/jog/app-jog.apk dist/AstroController-jog-debug.apk
            & "$env:ANDROID_HOME/build-tools/35.0.0/apksigner.bat" verify dist/AstroController-jog-debug.apk
            if ($LASTEXITCODE) { throw "Jog signing check failed" }
            Copy-Item platform/android/app/build/outputs/apk/stopcheck/app-stopcheck.apk dist/AstroController-stopcheck-debug.apk
            & "$env:ANDROID_HOME/build-tools/35.0.0/apksigner.bat" verify dist/AstroController-stopcheck-debug.apk
            if ($LASTEXITCODE) { throw "Zero Check signing check failed" }
            Copy-Item platform/android/app/build/outputs/apk/inspect/app-inspect.apk dist/AstroController-inspect-debug.apk
            & "$env:ANDROID_HOME/build-tools/35.0.0/apksigner.bat" verify dist/AstroController-inspect-debug.apk
            if ($LASTEXITCODE) { throw "Inspect signing check failed" }
            Copy-Item platform/android/app/build/outputs/apk/debug/app-debug.apk dist/AstroController-demo-debug.apk
            & "$env:ANDROID_HOME/build-tools/35.0.0/apksigner.bat" verify dist/AstroController-demo-debug.apk
        }
        default {
            $env:GOOS=$Task.Substring(6)
            $env:GOARCH="amd64"
            $env:CGO_ENABLED="0"
            $out=if ($env:GOOS -eq "windows") {"dist/AstroController.exe"} else {"dist/astrocontroller"}
            go build -o $out ./cmd/astrocontroller
        }
    }
    if ($LASTEXITCODE -ne 0) { throw "Go command failed" }
} finally {
    $env:GOOS,$env:GOARCH,$env:CGO_ENABLED=$oldOS,$oldArch,$oldCGO
    $env:PATH,$env:GOBIN,$env:ANDROID_NDK_HOME=$oldPath,$oldBin,$oldNdk
    Pop-Location
}
