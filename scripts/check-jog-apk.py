"""Check that the APK embeds this checkout's Jog assets in both Go libraries."""
import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from zipfile import ZipFile

root = Path(__file__).resolve().parent.parent
apk = root / 'dist/AstroController-jog-debug.apk'
version = json.loads((root / 'package.json').read_text())['version']
tools = Path(os.environ['ANDROID_HOME']) / 'build-tools/35.0.0'
strip = next(Path(os.environ['ANDROID_NDK_HOME']).glob('toolchains/llvm/prebuilt/*/bin/llvm-strip'))
subprocess.run([tools / 'apksigner', 'verify', '--print-certs', apk], check=True)
package = subprocess.check_output([tools / 'aapt', 'dump', 'badging', apk], text=True).splitlines()[0]
print(package)
if f"versionName='{version}-jog'" not in package or "name='org.astrocontroller.demo.jog'" not in package:
    raise ValueError('Jog package/version mismatch')
with TemporaryDirectory() as tmp, ZipFile(apk) as app, ZipFile(root / 'dist/astrocontroller.aar') as aar:
    for arch in ('arm64-v8a', 'x86_64'):
        name = f'{arch}/libgojni.so'
        lib = Path(tmp) / 'libgojni.so'
        lib.write_bytes(aar.read('jni/' + name))
        subprocess.run([strip, '--strip-unneeded', lib], check=True)
        binary = app.read('lib/' + name)
        if lib.read_bytes() != binary:
            raise ValueError(f'{arch} differs from stripped AAR')
        for asset in (root / 'web/jog').iterdir():
            if asset.is_file() and asset.read_bytes() not in binary:
                raise ValueError(f'{arch} missing {asset}')
        print(arch, 'Jog assets and library OK')
