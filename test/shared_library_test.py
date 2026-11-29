"""Synthetic smoke test for the C interface; uses only the Python stdlib."""

import ctypes
import json
from pathlib import Path
import sys
import subprocess
import unittest


LIBRARY = Path(sys.argv.pop(1)).resolve() if len(sys.argv) > 1 else None
CLI = Path(sys.argv.pop(1)).resolve() if len(sys.argv) > 1 else None
FIXTURES = Path(__file__).parent / "fixtures"


class SharedLibraryTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        if LIBRARY is None:
            raise RuntimeError("usage: python3 test/shared_library_test.py path/to/jacquard.so")
        cls.lib = ctypes.CDLL(str(LIBRARY))
        cls.lib.FreeCString.argtypes = [ctypes.c_void_p]
        cls.lib.FreeCString.restype = None
        for name in (
            "RunCheck",
            "RunAuditSizes",
            "RunValidationInput",
            "RunValidationOutput",
            "RunValidationFunnelInput",
            "RunValidationFunnelOutput",
        ):
            function = getattr(cls.lib, name)
            function.argtypes = [ctypes.c_char_p]
            function.restype = ctypes.c_void_p

    def call(self, name, data):
        return json.loads(self.call_bytes(name, data))

    def call_bytes(self, name, data):
        pointer = getattr(self.lib, name)(data)
        self.assertTrue(pointer)
        try:
            return ctypes.string_at(pointer)
        finally:
            self.lib.FreeCString(pointer)

    def test_all_synthetic_interfaces(self):
        for function, fixture in (
            ("RunValidationInput", "check_input"),
            ("RunValidationOutput", "check_output"),
            ("RunValidationFunnelInput", "funnel_input"),
            ("RunValidationFunnelOutput", "funnel_output"),
        ):
            with self.subTest(function=function):
                result = self.call(function, (FIXTURES / (fixture + ".json")).read_bytes())
                self.assertEqual(result, {"valid": True, "issues": []})
                if CLI is not None:
                    cli = subprocess.run(
                        [str(CLI), "validate", "-type", fixture.replace("check_", "")],
                        input=(FIXTURES / (fixture + ".json")).read_bytes(),
                        capture_output=True, check=True,
                    )
                    self.assertEqual(json.loads(cli.stdout), result)

    def test_errors_are_json(self):
        self.assertFalse(self.call("RunValidationInput", b"{")["valid"])
        self.assertIn("error", self.call("RunValidationInput", None))
        self.lib.FreeCString(None)

    def test_repeated_allocations(self):
        payload = (FIXTURES / "check_input.json").read_bytes()
        for _ in range(40):
            self.assertTrue(self.call("RunValidationInput", payload)["valid"])

    def test_computed_operations(self):
        for function, command, fixture in (
            ("RunCheck", "check", "check_input"),
            ("RunAuditSizes", "audit-sizes", "funnel_input"),
        ):
            with self.subTest(function=function):
                payload = (FIXTURES / (fixture + ".json")).read_bytes()
                raw = self.call_bytes(function, payload)
                result = json.loads(raw)
                self.assertTrue(result["ok"])
                if function == "RunCheck":
                    self.assertEqual(result["report"]["summary"]["supported"], 5)
                    self.assertEqual(result["report"]["claims"][2]["literal_counts"], [3])
                else:
                    self.assertEqual(result["report"]["cutoffs"]["size"], list(range(1, 11)))
                    self.assertEqual(len(result["report"]["cells"]), 26)
                self.assertEqual(raw, self.call_bytes(function, payload))
                if CLI is not None:
                    cli = subprocess.run([str(CLI), command], input=payload, capture_output=True, check=True)
                    self.assertEqual(raw, cli.stdout.rstrip(b"\n"))
                self.assertEqual(self.call(function, None)["error"]["code"], "invalid_request")
                self.assertEqual(self.call(function, b"{")["error"]["code"], "invalid_json")
                for _ in range(20):
                    self.assertTrue(self.call(function, payload)["ok"])

    def test_negative_evidence_is_a_report(self):
        request = json.loads((FIXTURES / "check_input.json").read_bytes())
        request["extraction"]["records"][0]["participants"]["value"] = 999
        result = self.call("RunCheck", json.dumps(request).encode())
        self.assertTrue(result["ok"])
        self.assertEqual(result["report"]["summary"]["value_not_in_quote"], 1)
        self.assertFalse(result["report"]["format"]["valid"])


if __name__ == "__main__":
    unittest.main()
