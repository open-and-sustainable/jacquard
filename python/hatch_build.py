"""Bundle one native library in a platform-tagged Python wheel."""

import hashlib
import os
import platform
import re
import tempfile
import urllib.request
from pathlib import Path

from hatchling.builders.hooks.plugin.interface import BuildHookInterface


class CustomBuildHook(BuildHookInterface):
    def initialize(self, version, build_data):
        root = Path(self.root)
        license_path = root / "LICENSE"
        if not license_path.is_file():
            license_path = root.parent / "LICENSE"
        if not license_path.is_file():
            raise RuntimeError("The Jacquard Apache license file is missing")
        destination = "LICENSE" if self.target_name == "sdist" else "jacquard_py/LICENSE"
        build_data["force_include"][str(license_path)] = destination
        if self.target_name == "sdist":
            fixtures = root.parent / "test" / "fixtures"
            if fixtures.is_dir():
                build_data["force_include"][str(fixtures)] = "tests/fixtures"
            return
        architecture = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(platform.machine().lower())
        system = platform.system().lower()
        if architecture is None or system not in {"linux", "darwin", "windows"} or (system == "windows" and architecture != "amd64"):
            raise RuntimeError("No Jacquard native package is available for this platform")
        suffix = {"linux": "so", "darwin": "dylib", "windows": "dll"}[system]
        filename = f"jacquard_{system}_{architecture}.{suffix}"
        override = os.environ.get("JACQUARD_LIBRARY_PATH")
        path = Path(override).resolve() if override else root / "src" / "jacquard_py" / "_native" / filename
        if not path.is_file():
            if override:
                raise RuntimeError(f"JACQUARD_LIBRARY_PATH does not exist: {path}")
            self._native_cache = tempfile.TemporaryDirectory(prefix="jacquard-native-")
            cache = Path(self._native_cache.name)
            path = cache / filename
            base = f"https://github.com/open-and-sustainable/jacquard/releases/download/v{self.metadata.version}/{filename}"
            with urllib.request.urlopen(base + ".sha256", timeout=60) as response:
                expected = response.read().decode("ascii").split()[0]
            if not re.fullmatch("[0-9a-f]{64}", expected):
                raise RuntimeError("Invalid native-library checksum")
            urllib.request.urlretrieve(base, path)
            if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
                raise RuntimeError("Native-library checksum mismatch")
        build_data["force_include"][str(path)] = f"jacquard_py/_native/{filename}"
        if system == "linux":
            arch = "x86_64" if architecture == "amd64" else "aarch64"
            tag = f"linux_{arch}"
        elif system == "darwin":
            major, minor = platform.mac_ver()[0].split(".")[:2]
            # macOS 11+ wheel tags use the major OS release with minor zero.
            # Tags such as macosx_15_7 are absent from pip's supported tag list.
            if int(major) >= 11:
                minor = "0"
            arch = "x86_64" if architecture == "amd64" else "arm64"
            tag = f"macosx_{major}_{minor}_{arch}"
        else:
            tag = "win_amd64"
        build_data["pure_python"] = False
        build_data["tag"] = f"py3-none-{tag}"

    def finalize(self, version, build_data, artifact_path):
        if hasattr(self, "_native_cache"):
            self._native_cache.cleanup()
