# From the project root, run: source scripts/dev-env.sh
if [ -x "$PWD/.tools/go/bin/go" ]; then export PATH="$PWD/.tools/go/bin:$PATH"; fi
if [ -x "$PWD/.tools/node_modules/.bin/node" ]; then export PATH="$PWD/.tools/node_modules/.bin:$PATH"; fi
if [ -z "${CHROME_PATH:-}" ] && command -v google-chrome >/dev/null; then
  export CHROME_PATH="$(command -v google-chrome)"
fi
