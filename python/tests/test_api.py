"""Synthetic acceptance tests against the installed package and bundled native library."""

import json
import os
from pathlib import Path
import subprocess
import unittest

import jacquard_py as jacquard

LOCAL_FIXTURES = Path(__file__).parent / "fixtures"
FIXTURES = Path(os.environ.get("JACQUARD_FIXTURES", LOCAL_FIXTURES if LOCAL_FIXTURES.is_dir() else Path(__file__).resolve().parents[2] / "test/fixtures"))


def fixture(name):
    return (FIXTURES / (name + ".json")).read_text(encoding="utf-8")


class PackageTest(unittest.TestCase):
    def test_computed_reports(self):
        for operation, source, expected in ((jacquard.check, "check_input", "check_output"), (jacquard.audit_sizes, "funnel_input", "funnel_output")):
            report = operation(fixture(source))
            wanted = json.loads(fixture(expected))
            wanted["jacquard_version"] = report["jacquard_version"]
            self.assertEqual(report, wanted)
            self.assertEqual(report, operation(json.loads(fixture(source))))

    def test_validation_helpers(self):
        for name, source in (("input", "check_input"), ("output", "check_output"), ("funnel_input", "funnel_input"), ("funnel_output", "funnel_output")):
            operation = getattr(jacquard, "validate_" + name)
            raw = getattr(jacquard, "validate_" + name + "_json")
            self.assertEqual(operation(fixture(source)), {"valid": True, "issues": []})
            self.assertEqual(json.loads(raw(fixture(source))), operation(fixture(source)))
            self.assertFalse(operation("{")["valid"])

    def test_failures_and_negative_findings(self):
        for operation in (jacquard.check, jacquard.audit_sizes):
            with self.assertRaises(jacquard.OperationError) as result:
                operation("{")
            self.assertEqual(result.exception.code, "invalid_json")
        request = json.loads(fixture("check_input"))
        request["extraction"]["records"][0]["participants"]["value"] = 999
        self.assertEqual(jacquard.check(request)["summary"]["value_not_in_quote"], 1)

    def test_unicode_exact_integers_and_owned_results(self):
        request = json.loads(fixture("check_input"))
        huge = 10 ** 40 + 7
        phrase = f"Café enrolled {huge} volunteers."
        request["document"]["text"] = phrase
        participant = request["extraction"]["records"][0]["participants"]
        participant.update(value=huge, evidence=phrase)
        for _ in range(30):
            report = jacquard.check(request)
            self.assertEqual(report["claims"][2]["literal_counts"], [huge])
            self.assertEqual(report["claims"][2]["status"], "supported")
        with self.assertRaises(ValueError):
            jacquard.check_json("{}\x00{}")
        with self.assertRaises(UnicodeError):
            jacquard.check_json("\ud800")

    def test_canonical_envelope_and_cli(self):
        for operation, source, command in ((jacquard.check_json, "check_input", "check"), (jacquard.audit_sizes_json, "funnel_input", "audit-sizes")):
            raw = operation(fixture(source))
            self.assertTrue(json.loads(raw)["ok"])
            self.assertEqual(raw, operation(fixture(source)))
            if os.environ.get("JACQUARD_CLI"):
                output = subprocess.run([os.environ["JACQUARD_CLI"], command], input=fixture(source).encode(), capture_output=True, check=True)
                self.assertEqual(raw.encode(), output.stdout.rstrip(b"\n"))


if __name__ == "__main__":
    unittest.main()
