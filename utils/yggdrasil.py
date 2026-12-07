"""Create or update the Yggdrasil recipe for a checked-out Jacquard release."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tomllib


def render_recipe(source, tag, existing):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag):
        raise SystemExit("Use a stable Jacquard release tag such as v0.1.0")
    version = tomllib.loads((source / "julia/Jacquard/Project.toml").read_text(encoding="utf-8"))["version"]
    if tag != f"v{version}":
        raise SystemExit(f"Release tag {tag} does not match the package version {version}")
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=source, text=True).strip()

    env = dict(os.environ, GOPROXY="https://proxy.golang.org", GOWORK="off")
    modcache = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], cwd=source, env=env, text=True).strip())
    downloads = subprocess.check_output(["go", "mod", "download", "-json"], cwd=source, env=env, text=True)
    sources = []
    prepare = []
    decoder = json.JSONDecoder()
    # go mod download writes one JSON object per module, without an enclosing array.
    while downloads.strip():
        module, end = decoder.raw_decode(downloads.lstrip())
        downloads = downloads.lstrip()[end:]
        archive = Path(module["Zip"])
        with archive.open("rb") as stream:
            checksum = hashlib.file_digest(stream, "sha256").hexdigest()
        archive_path = archive.relative_to(modcache / "cache/download").as_posix()
        sources.append(f'    ArchiveSource("https://proxy.golang.org/{archive_path}", "{checksum}"),')
        name = module["Path"]
        module_dir = f'${{WORKSPACE}}/srcdir/{name}@{module["Version"]}'
        prepare.extend([
            f'go mod edit -replace "{name}={module_dir}"',
            f'install -m 644 "{module_dir}/LICENSE" "${{prefix}}/share/licenses/jacquard/{name.replace("/", "-")}.txt"',
        ])

    release_inputs = f'''# Begin Jacquard release sources
version = v"{version}"

sources = [
    GitSource("https://github.com/open-and-sustainable/jacquard", "{commit}"; tag="{tag}"),
{os.linesep.join(sources)}
]

prepare_sources = raw"""
release_tag={tag}
{os.linesep.join(prepare)}
"""
# End Jacquard release sources'''

    if existing:
        block = r"(?ms)^# Begin Jacquard release sources\n.*?^# End Jacquard release sources$"
        match = re.search(block, existing)
        if match is None:
            raise SystemExit("The upstream recipe needs a manual update to its source pins")
        prior = re.search(r'^version = v"([0-9]+\.[0-9]+\.[0-9]+)"$', match[0], re.MULTILINE)
        if prior is None or tuple(map(int, version.split("."))) < tuple(map(int, prior[1].split("."))):
            raise SystemExit(f"Refusing to replace the upstream recipe with {tag}")
        return existing[:match.start()] + release_inputs + existing[match.end():]

    return f'''using BinaryBuilder

name = "jacquard"
{release_inputs}

script = raw"""
cd "${{WORKSPACE}}/srcdir/jacquard"
install_license LICENSE
export CGO_ENABLED=1 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off
""" * prepare_sources * raw"""
mkdir -p "${{libdir}}" "${{includedir}}"
go build -mod=readonly -trimpath -buildvcs=false -buildmode=c-shared \\
    -ldflags "-X github.com/open-and-sustainable/jacquard/internal/buildinfo.version=${{release_tag}}" \\
    -o "${{libdir}}/libjacquard.${{dlext}}" ./utils/sharedlib
mv "${{libdir}}/libjacquard.h" "${{includedir}}/"
"""

platforms = [
    Platform("x86_64", "linux"),
    Platform("aarch64", "linux"),
    Platform("x86_64", "macos"),
    Platform("aarch64", "macos"),
    Platform("x86_64", "windows"),
]
products = [LibraryProduct("libjacquard", :libjacquard)]

build_tarballs(ARGS, name, version, sources, script, platforms, products, Dependency[];
               compilers=[:c, :go], preferred_gcc_version=v"13", julia_compat="1.10")
'''


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path, help="Path to the checked-out release")
    parser.add_argument("tag", help="Published release tag")
    parser.add_argument("recipe", type=Path, help="Path to Yggdrasil's build_tarballs.jl")
    args = parser.parse_args()
    existing = args.recipe.read_text(encoding="utf-8") if args.recipe.is_file() else ""
    args.recipe.write_text(render_recipe(args.source, args.tag, existing), encoding="utf-8")
