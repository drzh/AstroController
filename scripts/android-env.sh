# Source from the repository root. Project-local SDK paths take precedence when installed.
root="$PWD"
if [ -d "$root/.tools/sdk" ]; then
  export ANDROID_HOME="$root/.tools/sdk" ANDROID_USER_HOME="$root/.tools/android-user"
fi
if [ -d "$root/.tools/jdk" ]; then export JAVA_HOME="$root/.tools/jdk"; fi
export ANDROID_NDK_HOME="${ANDROID_HOME:?Set ANDROID_HOME}/ndk/27.2.12479018"
export GRADLE_USER_HOME="$root/.tools/gradle-cache" GOBIN="$root/.tools/bin"
export PATH="$GOBIN:$root/.tools/go/bin:${JAVA_HOME:?Set JAVA_HOME}/bin:$PATH"
