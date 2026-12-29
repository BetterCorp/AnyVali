import unittest
from unittest.mock import patch

import json
from pathlib import Path
from tempfile import TemporaryDirectory

if __package__:
    from . import report
else:
    import report


class ReportTests(unittest.TestCase):
    def setUp(self):
        self.lines = [
            f"ns {name} {mode} {value * report.CALLS * (2 if name == 'Opis' else 1)}"
            for name in ("AnyVali", "Opis")
            for mode in report.MODES
            for value in (999, 3, 5, 1, 4, 2)
        ]

    def test_rejects_mismatched_comparator_constraints(self):
        report.check_cases()  # The unmodified fixtures must agree first.
        fixtures = Path(__file__).parent
        with TemporaryDirectory() as tmp:
            directory = Path(tmp)
            for name in ("address.json", "cases.json"):
                (directory / name).write_bytes((fixtures / name).read_bytes())
            rules = json.loads((fixtures / "address.schema.json").read_text())
            rules["properties"]["city"]["minLength"] += 1
            (directory / "address.schema.json").write_text(json.dumps(rules))
            with self.assertRaisesRegex(ValueError, "fixture differ"):
                report.check_cases(directory)

    def test_rejects_unknown_series(self):
        for line in ("ns Other valid 100", "ns Opis unknown 100"):
            with self.assertRaisesRegex(ValueError, "Unknown benchmark series"):
                report.summarize("php", [line])

    def test_invalid_runs(self):
        for lines in (self.lines[:-1], self.lines + self.lines[:1],
                      ["ns AnyVali mixed 0"], ["ns AnyVali mixed -5"]):
            with self.assertRaises(ValueError):
                report.summarize("php", lines)

    @patch.dict("os.environ", {"GITHUB_STEP_SUMMARY": ""})
    @patch.object(Path, "write_text")
    @patch("builtins.print")
    def test_warmup_excluded(self, output, write):
        report.summarize("php", self.lines)
        table = output.call_args.args[0]
        self.assertIn("| AnyVali | 3.0 | 3.0 | 3.0 | 1.00× |", table)
        self.assertIn("| Opis | 6.0 | 6.0 | 6.0 | 0.50× |", table)
        saved = json.loads(write.call_args.args[0])
        self.assertEqual(saved["ns_per_call"]["Opis"]["mixed"], [1998, 6, 10, 2, 8, 4])
