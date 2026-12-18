#!/usr/bin/env python3
import os
import sys
import tempfile

sys.path.insert(0, '/tmp')
from calculate_coverage_fixed import parse_coverage_file, get_coverage_status


def write_coverage(content: str) -> str:
    f = tempfile.NamedTemporaryFile(mode='w', suffix='.out', delete=False)
    f.write(content)
    f.close()
    return f.name


def test_unequal_function_sizes():
    content = """mode: set
github.com/test/pkg/file1.go:10.5,15.3,5 1
github.com/test/pkg/file1.go:20.1,40.8,20 0
"""
    path = write_coverage(content)
    total, pkgs = parse_coverage_file(path)
    os.unlink(path)
    assert abs(pkgs['github.com/test/pkg'] - 20.0) < 0.1, f"Expected 20%, got {pkgs['github.com/test/pkg']}"
    print("✓ test_unequal_function_sizes passed")


def test_multiple_packages():
    content = """mode: set
github.com/test/pkg1/file1.go:10.5,15.3,10 1
github.com/test/pkg2/file2.go:20.1,40.8,20 1
"""
    path = write_coverage(content)
    total, pkgs = parse_coverage_file(path)
    os.unlink(path)
    assert 'github.com/test/pkg1' in pkgs
    assert 'github.com/test/pkg2' in pkgs
    assert abs(pkgs['github.com/test/pkg1'] - 100.0) < 0.1
    assert abs(pkgs['github.com/test/pkg2'] - 100.0) < 0.1
    print("✓ test_multiple_packages passed")


def test_repeated_hits():
    content = """mode: set
github.com/test/pkg/file1.go:10.5,15.3,10 5
github.com/test/pkg/file1.go:20.1,40.8,20 0
"""
    path = write_coverage(content)
    total, pkgs = parse_coverage_file(path)
    os.unlink(path)
    assert abs(pkgs['github.com/test/pkg'] - 33.33) < 0.1, f"Expected 33.3%, got {pkgs['github.com/test/pkg']}"
    print("✓ test_repeated_hits passed")


def test_zero_statements():
    content = """mode: set
github.com/test/pkg/file1.go:10.5,15.3,0 0
"""
    path = write_coverage(content)
    total, pkgs = parse_coverage_file(path)
    os.unlink(path)
    assert pkgs['github.com/test/pkg'] == 0.0
    print("✓ test_zero_statements passed")


def test_empty_profile():
    content = """mode: set
"""
    path = write_coverage(content)
    total, pkgs = parse_coverage_file(path)
    os.unlink(path)
    assert total == 0.0
    assert pkgs == {}
    print("✓ test_empty_profile passed")


def test_get_coverage_status():
    assert get_coverage_status(85) == ('🟢', 'excellent', 'brightgreen')
    assert get_coverage_status(80) == ('🟢', 'excellent', 'brightgreen')
    assert get_coverage_status(65) == ('🟡', 'good', 'yellow')
    assert get_coverage_status(60) == ('🟡', 'good', 'yellow')
    assert get_coverage_status(45) == ('🟠', 'fair', 'orange')
    assert get_coverage_status(40) == ('🟠', 'fair', 'orange')
    assert get_coverage_status(30) == ('🔴', 'needs improvement', 'red')
    assert get_coverage_status(0) == ('🔴', 'needs improvement', 'red')
    print("✓ test_get_coverage_status passed")


if __name__ == '__main__':
    test_unequal_function_sizes()
    test_multiple_packages()
    test_repeated_hits()
    test_zero_statements()
    test_empty_profile()
    test_get_coverage_status()
    print("\n✅ All tests passed!")
