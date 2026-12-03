"""Deterministic evidence verification using Jacquard's native library.

``check`` and ``audit_sizes`` accept a request dictionary or JSON string and
return parsed reports. Their ``_json`` counterparts return the exact native JSON
envelope, including ``ok`` and ``report``/``error``, without numeric conversion.
"""

import json
from importlib.metadata import PackageNotFoundError, version

from ._native import call

try:
    __version__ = version("jacquard_py")
except PackageNotFoundError:
    __version__ = "uninstalled"


class OperationError(RuntimeError):
    """A malformed request, invalid contract, or native operation failure."""

    def __init__(self, code: str, message: str):
        self.code = code
        self.message = message
        super().__init__(f"{code}: {message}")


def _request(value):
    if isinstance(value, str):
        return value
    if not isinstance(value, dict):
        raise TypeError("request must be a dictionary or a UTF-8 JSON string")
    return json.dumps(value, ensure_ascii=False, allow_nan=False)


def check_json(request: str) -> str:
    """Return the exact native evidence verification envelope for a JSON request."""
    return call("RunCheck", request)


def audit_sizes_json(request: str) -> str:
    """Return the exact native audit envelope for one JSON request string."""
    return call("RunAuditSizes", request)


def _report(raw):
    envelope = json.loads(raw)
    if not envelope["ok"]:
        error = envelope["error"]
        raise OperationError(error["code"], error["message"])
    return envelope["report"]


def check(request):
    """Verify documentary evidence and return a parsed report with all findings.

    Operational failures raise OperationError. Python integers retain exact count
    and amount values. Use check_json to retain canonical serialization.
    """
    return _report(check_json(_request(request)))


def audit_sizes(request):
    """Return a parsed size-audit report, raising OperationError on invalid input."""
    return _report(audit_sizes_json(_request(request)))


def validate_input_json(request: str) -> str:
    """Return the native structural validation result for a verification request."""
    return call("RunValidationInput", request)


def validate_output_json(request: str) -> str:
    """Return the native structural validation result for a verification report."""
    return call("RunValidationOutput", request)


def validate_funnel_input_json(request: str) -> str:
    """Return the native structural validation result for an audit request."""
    return call("RunValidationFunnelInput", request)


def validate_funnel_output_json(request: str) -> str:
    """Return the native structural validation result for an audit report."""
    return call("RunValidationFunnelOutput", request)


def _validation(function, request):
    result = json.loads(function(_request(request)))
    if result.get("error"):
        raise OperationError("internal_error", result["error"])
    return result


def validate_input(request):
    """Return validity and issues for a verification request's JSON structure."""
    return _validation(validate_input_json, request)


def validate_output(request):
    """Return validity and issues for a verification report's JSON structure."""
    return _validation(validate_output_json, request)


def validate_funnel_input(request):
    """Return validity and issues for an audit request's JSON structure."""
    return _validation(validate_funnel_input_json, request)


def validate_funnel_output(request):
    """Return validity and issues for an audit report's JSON structure."""
    return _validation(validate_funnel_output_json, request)
