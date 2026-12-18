import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

from calculate_coverage import parse_coverage_file


class CoverageTests(unittest.TestCase):
    def parse(self, profile, go_output):
        with TemporaryDirectory() as directory, patch('subprocess.run') as run:
            path = Path(directory) / 'coverage.out'
            path.write_text(profile)
            run.return_value.stdout = go_output
            return parse_coverage_file(str(path))

    def test_unequal_functions(self):
        result = self.parse(
            "mode: set\np/a.go:3.1,3.20 1 1\np/a.go:5.1,15.2 9 0\n",
            "p/a.go:3: Small 100.0%\np/a.go:5: Large 0.0%\n"
            "total: (statements) 10.0%\n",
        )
        self.assertEqual(result, (10.0, {'p': 10.0}))

    def test_multiple_packages_and_repeated_hits(self):
        result = self.parse(
            "mode: count\n"
            "p/a.go:1.1,4.2 3 5\n"
            "p/b.go:1.1,2.2 1 0\n"
            "q/a.go:1.1,4.2 3 0\n",
            "total: (statements) 42.9%\n",
        )
        self.assertEqual(result, (42.9, {'p': 75.0, 'q': 0.0}))

    def test_zero_statements(self):
        result = self.parse("mode: atomic\np/a.go:1.1,1.2 0 0\n",
                            "total: (statements) 0.0%\n")
        self.assertEqual(result, (0.0, {'p': 0.0}))

    def test_duplicate_blocks_are_merged(self):
        # -coverpkg makes every test binary report every package.
        result = self.parse(
            "mode: atomic\n"
            "p/a.go:1.1,2.2 1 1\n"
            "p/a.go:3.1,4.2 1 0\n"
            "p/a.go:1.1,2.2 1 0\n"
            "p/a.go:3.1,4.2 1 0\n",
            "total: (statements) 50.0%\n",
        )
        self.assertEqual(result, (50.0, {'p': 50.0}))

    def test_malformed_lines_are_skipped(self):
        result = self.parse(
            "mode: set\nnot a profile row\np/a.go:1.1,2.2 1 1\n\n",
            "total: (statements) 100.0%\n",
        )
        self.assertEqual(result, (100.0, {'p': 100.0}))

    def test_empty_profile(self):
        result = self.parse("mode: set\n", "total: (statements) 0.0%\n")
        self.assertEqual(result, (0.0, {}))


if __name__ == '__main__':
    unittest.main()
