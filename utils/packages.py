"""Build the Python, R and Julia distributions around one native release.

Run with Python 3.11+. Build dependencies: build, hatchling; on Linux also
auditwheel and patchelf. Generated files stay under dist/.
"""

import argparse
import hashlib
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
import tarfile
import tomllib

ROOT = Path(__file__).resolve().parents[1]


def version():
    cff = re.search(r'^version: "([^"]+)"$', (ROOT / "CITATION.cff").read_text(), re.M)[1]
    python = tomllib.loads((ROOT / "python/pyproject.toml").read_text())["project"]["version"]
    julia = tomllib.loads((ROOT / "julia/Jacquard/Project.toml").read_text())["version"]
    r = re.search(r"^Version: (.+)$", (ROOT / "r-package/DESCRIPTION").read_text(), re.M)[1]
    if len({cff, python, julia, r}) != 1:
        raise SystemExit(f"Release versions differ: CFF={cff}, Python={python}, R={r}, Julia={julia}")
    if not re.fullmatch(r"\d+\.\d+\.\d+", cff):
        raise SystemExit("Use one MAJOR.MINOR.PATCH version for all packages")
    return cff


def target():
    system = platform.system().lower()
    arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(platform.machine().lower())
    if system not in {"linux", "darwin", "windows"} or arch is None or (system == "windows" and arch != "amd64"):
        raise SystemExit("Unsupported native package platform")
    extension = {"linux": "so", "darwin": "dylib", "windows": "dll"}[system]
    return f"{system}_{arch}", f"jacquard_{system}_{arch}.{extension}"


def copy_source(source, destination):
    shutil.copytree(source, destination, dirs_exist_ok=True,
                    ignore=shutil.ignore_patterns("__pycache__", "*.pyc", "*.o", "*.so", "*.dll", "*.dylib", "Manifest.toml", "build.log", "dist"))


def archive(source, destination, name):
    with tarfile.open(destination, "w:gz") as output:
        output.add(source, arcname=name)


def build(library, output, release_tag):
    release = version()
    if release_tag is not None and release_tag != f"v{release}":
        raise SystemExit(f"Release tag must equal v{release}; update all package metadata together")
    native_target, filename = target()
    library = library.resolve(strict=True)
    output = output.resolve()
    stage = output / "stage"
    assets = output / "release"
    if stage.exists() or assets.exists():
        raise SystemExit(f"Choose a fresh output directory: {output}")
    assets.mkdir(parents=True)
    digest = hashlib.sha256(library.read_bytes()).hexdigest()
    (assets / (filename + ".sha256")).write_text(f"{digest}  {filename}\n", encoding="ascii")

    for name, source, native in (
        ("python", "python", "src/jacquard_py/_native"),
        ("r", "r-package", "inst/native"),
        ("julia", "julia/Jacquard", "deps/lib"),
    ):
        destination = stage / name
        copy_source(ROOT / source, destination)
        (destination / native).mkdir(parents=True, exist_ok=True)
        shutil.copy2(library, destination / native / filename)
        if name == "python":
            shutil.copy2(ROOT / "LICENSE", destination / "LICENSE")
        fixtures = destination / ("test/fixtures" if name == "julia" else "tests/fixtures")
        shutil.copytree(ROOT / "test/fixtures", fixtures, dirs_exist_ok=True)

    environment = os.environ.copy()
    environment.pop("JACQUARD_LIBRARY_PATH", None)
    wheels = output / "wheels"
    subprocess.run([sys.executable, "-m", "build", "--wheel", "--no-isolation", "--outdir", str(wheels), str(stage / "python")], env=environment, check=True)
    wheel, = wheels.glob("*.whl")
    if native_target.startswith("linux_"):
        architecture = "x86_64" if native_target.endswith("amd64") else "aarch64"
        subprocess.run(["auditwheel", "repair", "--plat", f"manylinux_2_34_{architecture}", "--wheel-dir", str(assets), str(wheel)], env=environment, check=True)
    else:
        shutil.copy2(wheel, assets / wheel.name)
    archive(stage / "r", assets / f"jacquard_{release}_r_{native_target}.tar.gz", "jacquard")
    archive(stage / "julia", assets / f"Jacquard_{release}_julia_{native_target}.tar.gz", "Jacquard")
    print(f"Built {release} packages for {native_target}: {assets}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("version", help="Print and verify the common release version")
    command = sub.add_parser("build", help="Bundle an existing native library for all three languages")
    command.add_argument("--library", type=Path, required=True)
    command.add_argument("--output", type=Path, default=ROOT / "dist/packages")
    command.add_argument("--tag", help="Require this GitHub release tag to match the metadata")
    args = parser.parse_args()
    if args.command == "version":
        print(version())
    else:
        build(args.library, args.output, args.tag)


if __name__ == "__main__":
    main()
