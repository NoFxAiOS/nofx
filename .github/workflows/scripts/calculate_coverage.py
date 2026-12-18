#!/usr/bin/env python3
"""
Calculate Go test coverage and generate reports.
"""

import sys
import re
import os
from typing import Dict, List, Tuple


def parse_coverage_file(coverage_file: str) -> Tuple[float, Dict[str, float]]:
    if not os.path.exists(coverage_file):
        print(f"Error: Coverage file {coverage_file} not found", file=sys.stderr)
        sys.exit(1)

    package_statements = {}
    total_covered = 0
    total_statements = 0

    try:
        with open(coverage_file, 'r') as f:
            for line in f:
                line = line.strip()
                if not line or line.startswith('mode:'):
                    continue

                match = re.match(r'([^:]+):\d+\.\d+,\d+\.\d+,(\d+)\s+(\d+)', line)
                if match:
                    file_path = match.group(1)
                    num_statements = int(match.group(2))
                    hit_count = int(match.group(3))

                    package = file_path.split(':')[0] if ':' in file_path else file_path
                    package_name = '/'.join(package.split('/')[:-1]) if '/' in package else package

                    if package_name not in package_statements:
                        package_statements[package_name] = [0, 0]
                    package_statements[package_name][1] += num_statements
                    total_statements += num_statements

                    if hit_count > 0:
                        package_statements[package_name][0] += num_statements
                        total_covered += num_statements
    except Exception as e:
        print(f"Error parsing coverage file: {e}", file=sys.stderr)
        sys.exit(1)

    package_coverage = {}
    for pkg, (covered, total) in package_statements.items():
        if total > 0:
            package_coverage[pkg] = (covered / total) * 100.0
        else:
            package_coverage[pkg] = 0.0

    total_coverage = (total_covered / total_statements * 100.0) if total_statements > 0 else 0.0

    return total_coverage, package_coverage


def get_coverage_status(coverage: float) -> Tuple[str, str, str]:
    if coverage >= 80:
        return '🟢', 'excellent', 'brightgreen'
    elif coverage >= 60:
        return '🟡', 'good', 'yellow'
    elif coverage >= 40:
        return '🟠', 'fair', 'orange'
    else:
        return '🔴', 'needs improvement', 'red'


def main():
    if len(sys.argv) < 2:
        print("Usage: calculate_coverage.py <coverage_file> [output_file]", file=sys.stderr)
        sys.exit(1)

    coverage_file = sys.argv[1]

    total_coverage, package_coverage = parse_coverage_file(coverage_file)
    emoji, status, badge_color = get_coverage_status(total_coverage)

    print(f"Total Coverage: {total_coverage:.1f}%")
    print(f"Status: {status}")
    print(f"Badge Color: {badge_color}")

    if package_coverage:
        print("\nCoverage by Package:")
        for package, coverage in sorted(package_coverage.items()):
            print(f"  {package}: {coverage:.1f}%")


if __name__ == '__main__':
    main()
