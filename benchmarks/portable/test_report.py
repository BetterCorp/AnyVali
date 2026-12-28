import unittest
from unittest.mock import patch

import report


class ReportTests(unittest.TestCase):
    def setUp(self):
        self.lines = [
            f"ns {name} {mode} {value * report.CALLS}"
            for name in ("AnyVali", "Opis")
            for mode in report.MODES
            for value in (999, 3, 5, 1, 4, 2)
        ]

    def test_contract(self):
        report.check_cases()

    def test_invalid_runs(self):
        for lines in (self.lines[:-1], self.lines + self.lines[:1],
                      ["ns AnyVali mixed 0"], ["ns AnyVali mixed -5"]):
            with self.assertRaises(ValueError):
                report.summarize("php", lines)

    @patch.dict("os.environ", {"GITHUB_STEP_SUMMARY": ""})
    @patch("report.Path.write_text")
    @patch("builtins.print")
    def test_warmup_excluded(self, output, write):
        report.summarize("php", self.lines)
        self.assertIn("| Opis | 3.0 | 3.0 | 3.0 | 1.00× |", output.call_args.args[0])
        write.assert_called_once()
