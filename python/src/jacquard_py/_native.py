"""Load a bundled native library and copy/free each owned result exactly once."""

import ctypes
import os
import platform
from functools import lru_cache
from pathlib import Path


def native_name():
    system = platform.system()
    architecture = platform.machine().lower()
    architecture = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(architecture)
    if system not in {"Linux", "Darwin", "Windows"} or architecture is None or (system == "Windows" and architecture != "amd64"):
        raise OSError(f"Unsupported Jacquard platform: {system}/{platform.machine()}")
    suffix = {"Linux": "so", "Darwin": "dylib", "Windows": "dll"}[system]
    return f"jacquard_{system.lower()}_{architecture}.{suffix}"


@lru_cache(maxsize=1)
def library():
    override = os.environ.get("JACQUARD_LIBRARY_PATH")
    path = Path(override) if override else Path(__file__).parent / "_native" / native_name()
    if not path.is_file():
        raise OSError(f"Jacquard native library is missing: {path}. Install the matching binary package or set JACQUARD_LIBRARY_PATH for development.")
    lib = ctypes.CDLL(str(path.resolve()))
    for name in ("RunCheck", "RunAuditSizes", "RunValidationInput", "RunValidationOutput", "RunValidationFunnelInput", "RunValidationFunnelOutput"):
        function = getattr(lib, name)
        function.argtypes = [ctypes.c_char_p]
        function.restype = ctypes.c_void_p
    lib.FreeCString.argtypes = [ctypes.c_void_p]
    lib.FreeCString.restype = None
    return lib


def call(name: str, request: str) -> str:
    if not isinstance(request, str):
        raise TypeError("JSON input must be a string")
    if "\x00" in request:
        raise ValueError("JSON input must not contain an unescaped NUL character")
    encoded = request.encode("utf-8", errors="strict")
    lib = library()
    pointer = getattr(lib, name)(encoded)
    if not pointer:
        raise RuntimeError("Jacquard returned a NULL result")
    try:
        return ctypes.string_at(pointer).decode("utf-8", errors="strict")
    finally:
        lib.FreeCString(pointer)
