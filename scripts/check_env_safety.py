#!/usr/bin/env python3
"""
Environment safety pre-flight checker for NOFX.

Reads a .env file and reports safety issues without printing secret values.
Exit codes:
  0 - No issues found
  1 - Warnings found (non-critical)
  2 - Errors found (critical)

Usage:
  python scripts/check_env_safety.py [.env] [--json]
"""

import argparse
import base64
import json
import re
import sys
from pathlib import Path
from typing import Any


class Finding:
    """Represents a safety finding."""

    def __init__(self, level: str, key: str, message: str, detail: str = ""):
        self.level = level  # "error" or "warning"
        self.key = key
        self.message = message
        self.detail = detail

    def to_dict(self) -> dict[str, Any]:
        result = {"level": self.level, "key": self.key, "message": self.message}
        if self.detail:
            result["detail"] = self.detail
        return result


def parse_env_file(path: Path) -> dict[str, str]:
    """Parse a .env file into a dictionary."""
    env = {}
    if not path.exists():
        return env

    with open(path, "r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            if "=" not in line:
                continue
            key, _, value = line.partition("=")
            key = key.strip()
            value = value.strip()
            # Remove surrounding quotes if present
            if len(value) >= 2:
                if (value[0] == '"' and value[-1] == '"') or (
                    value[0] == "'" and value[-1] == "'"
                ):
                    value = value[1:-1]
            env[key] = value
    return env


def is_template_placeholder(value: str, patterns: list[str]) -> bool:
    """Check if value matches any template placeholder pattern."""
    value_lower = value.lower()
    for pattern in patterns:
        if pattern.lower() in value_lower:
            return True
    return False


def is_public_address(address: str) -> bool:
    """Check if address is public (not localhost/loopback)."""
    if not address:
        return False
    address = address.strip().lower()
    # Localhost variants
    localhost = ["127.0.0.1", "localhost", "::1", "0.0.0.0"]
    if address in localhost:
        return False
    # Check for loopback CIDR
    if address.startswith("127.") or address.startswith("::1"):
        return False
    return True


def is_trust_all_proxies(value: str) -> bool:
    """Check if TRUSTED_PROXIES trusts all IPs."""
    if not value:
        return False
    value = value.strip()
    # Common "trust all" patterns
    trust_all = ["*", "0.0.0.0/0", "::/0", "any", "all"]
    if value.lower() in trust_all:
        return True
    # Check if contains wildcards or overly broad CIDRs
    if "*" in value or "0.0.0.0/0" in value or "::/0" in value:
        return True
    return False


def check_jwt_secret(value: str) -> Finding | None:
    """Check JWT_SECRET for safety issues."""
    if not value:
        return Finding("error", "JWT_SECRET", "JWT_SECRET is empty")

    # Check for template placeholders
    placeholders = [
        "your-jwt-secret",
        "change-this",
        "replace-this",
        "example",
        "placeholder",
    ]
    if is_template_placeholder(value, placeholders):
        return Finding(
            "error",
            "JWT_SECRET",
            "JWT_SECRET contains template placeholder text",
            f"length={len(value)}",
        )

    # Check minimum length
    if len(value) < 32:
        return Finding(
            "error",
            "JWT_SECRET",
            "JWT_SECRET is too short (minimum 32 characters)",
            f"length={len(value)}",
        )

    return None


def check_data_encryption_key(value: str) -> Finding | None:
    """Check DATA_ENCRYPTION_KEY for safety issues."""
    if not value:
        return Finding("error", "DATA_ENCRYPTION_KEY", "DATA_ENCRYPTION_KEY is empty")

    # Check for template placeholders
    placeholders = [
        "your-base64",
        "your-key",
        "change-this",
        "replace-this",
        "example",
        "placeholder",
    ]
    if is_template_placeholder(value, placeholders):
        return Finding(
            "error",
            "DATA_ENCRYPTION_KEY",
            "DATA_ENCRYPTION_KEY contains template placeholder text",
            f"length={len(value)}",
        )

    # Check if valid base64
    try:
        decoded = base64.b64decode(value)
        if len(decoded) != 32:
            return Finding(
                "error",
                "DATA_ENCRYPTION_KEY",
                "DATA_ENCRYPTION_KEY must decode to exactly 32 bytes",
                f"decoded_length={len(decoded)}",
            )
    except Exception:
        return Finding(
            "error",
            "DATA_ENCRYPTION_KEY",
            "DATA_ENCRYPTION_KEY is not valid base64",
            f"length={len(value)}",
        )

    return None


def check_setup_token(value: str) -> Finding | None:
    """Check NOFX_SETUP_TOKEN for safety issues."""
    if not value:
        # Empty is allowed (random token generated at startup)
        return Finding(
            "warning",
            "NOFX_SETUP_TOKEN",
            "NOFX_SETUP_TOKEN is empty (random token will be generated at startup)"
        )

    # Check for template placeholders
    placeholders = ["your-token", "change-this", "replace-this", "example", "placeholder"]
    if is_template_placeholder(value, placeholders):
        return Finding(
            "error",
            "NOFX_SETUP_TOKEN",
            "NOFX_SETUP_TOKEN contains template placeholder text",
            f"length={len(value)}",
        )

    # Check minimum length
    if len(value) < 16:
        return Finding(
            "warning",
            "NOFX_SETUP_TOKEN",
            "NOFX_SETUP_TOKEN is short (recommended minimum 16 characters)",
            f"length={len(value)}",
        )

    return None


def check_bind_address(key: str, value: str) -> Finding | None:
    """Check bind address for public exposure."""
    if not value:
        return None

    if is_public_address(value):
        return Finding(
            "warning",
            key,
            f"{key} is set to a public address",
            f"address={value}",
        )

    return None


def check_trusted_proxies(value: str) -> Finding | None:
    """Check NOFX_TRUSTED_PROXIES for safety issues."""
    if not value:
        return None

    if is_trust_all_proxies(value):
        return Finding(
            "error",
            "NOFX_TRUSTED_PROXIES",
            "NOFX_TRUSTED_PROXIES trusts all IPs (security risk)",
            f"value={value}",
        )

    return None


def check_transport_encryption(value: str, bind_address: str, api_bind_address: str) -> Finding | None:
    """Check TRANSPORT_ENCRYPTION setting."""
    if not value:
        return None

    if value.lower() == "false":
        # Check if binding to public address
        if is_public_address(bind_address) or is_public_address(api_bind_address):
            return Finding(
                "warning",
                "TRANSPORT_ENCRYPTION",
                "TRANSPORT_ENCRYPTION is disabled while binding to public address",
                "Consider enabling for public deployments",
            )

    return None


def check_rsa_private_key(value: str) -> Finding | None:
    """Check RSA_PRIVATE_KEY for template placeholders."""
    if not value:
        return None

    placeholders = ["your_key_here", "your-key-here", "example", "placeholder"]
    if is_template_placeholder(value, placeholders):
        return Finding(
            "error",
            "RSA_PRIVATE_KEY",
            "RSA_PRIVATE_KEY contains template placeholder text",
            f"length={len(value)}",
        )

    return None


def check_db_sslmode(db_type: str, db_host: str, db_sslmode: str) -> Finding | None:
    """Check database SSL mode for non-local hosts."""
    if not db_type or db_type.lower() != "postgres":
        return None

    if not db_host:
        return None

    # Check if host is non-local
    local_hosts = ["localhost", "127.0.0.1", "::1", ""]
    if db_host.lower() in local_hosts or db_host.startswith("127."):
        return None

    # Non-local host with SSL disabled
    if db_sslmode.lower() == "disable":
        return Finding(
            "warning",
            "DB_SSLMODE",
            "DB_SSLMODE is disabled for non-local PostgreSQL host",
            f"db_host={db_host}",
        )

    return None


def check_env_safety(env: dict[str, str]) -> list[Finding]:
    """Run all safety checks on environment variables."""
    findings = []

    # JWT_SECRET
    if "JWT_SECRET" in env:
        finding = check_jwt_secret(env["JWT_SECRET"])
        if finding:
            findings.append(finding)

    # DATA_ENCRYPTION_KEY
    if "DATA_ENCRYPTION_KEY" in env:
        finding = check_data_encryption_key(env["DATA_ENCRYPTION_KEY"])
        if finding:
            findings.append(finding)

    # NOFX_SETUP_TOKEN
    if "NOFX_SETUP_TOKEN" in env:
        finding = check_setup_token(env["NOFX_SETUP_TOKEN"])
        if finding:
            findings.append(finding)

    # Bind addresses
    bind_address = env.get("NOFX_BIND_ADDRESS", "")
    api_bind_address = env.get("NOFX_API_BIND_ADDRESS", "")

    if "NOFX_BIND_ADDRESS" in env:
        finding = check_bind_address("NOFX_BIND_ADDRESS", bind_address)
        if finding:
            findings.append(finding)

    if "NOFX_API_BIND_ADDRESS" in env:
        finding = check_bind_address("NOFX_API_BIND_ADDRESS", api_bind_address)
        if finding:
            findings.append(finding)

    # NOFX_TRUSTED_PROXIES
    if "NOFX_TRUSTED_PROXIES" in env:
        finding = check_trusted_proxies(env["NOFX_TRUSTED_PROXIES"])
        if finding:
            findings.append(finding)

    # TRANSPORT_ENCRYPTION
    if "TRANSPORT_ENCRYPTION" in env:
        finding = check_transport_encryption(
            env["TRANSPORT_ENCRYPTION"], bind_address, api_bind_address
        )
        if finding:
            findings.append(finding)

    # RSA_PRIVATE_KEY
    if "RSA_PRIVATE_KEY" in env:
        finding = check_rsa_private_key(env["RSA_PRIVATE_KEY"])
        if finding:
            findings.append(finding)

    # Database SSL mode
    if "DB_TYPE" in env and "DB_HOST" in env:
        finding = check_db_sslmode(
            env.get("DB_TYPE", ""),
            env.get("DB_HOST", ""),
            env.get("DB_SSLMODE", ""),
        )
        if finding:
            findings.append(finding)

    return findings


def format_findings_text(findings: list[Finding]) -> str:
    """Format findings as human-readable text."""
    if not findings:
        return "✓ No safety issues found"

    lines = []
    errors = [f for f in findings if f.level == "error"]
    warnings = [f for f in findings if f.level == "warning"]

    if errors:
        lines.append(f"✗ {len(errors)} error(s):")
        for f in errors:
            lines.append(f"  [{f.key}] {f.message}")
            if f.detail:
                lines.append(f"    {f.detail}")

    if warnings:
        lines.append(f"⚠ {len(warnings)} warning(s):")
        for f in warnings:
            lines.append(f"  [{f.key}] {f.message}")
            if f.detail:
                lines.append(f"    {f.detail}")

    return "\n".join(lines)


def format_findings_json(findings: list[Finding]) -> str:
    """Format findings as JSON."""
    result = {
        "errors": len([f for f in findings if f.level == "error"]),
        "warnings": len([f for f in findings if f.level == "warning"]),
        "findings": [f.to_dict() for f in findings],
    }
    return json.dumps(result, indent=2)


def main():
    parser = argparse.ArgumentParser(
        description="Check .env file for safety issues",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Exit codes:
  0 - No issues found
  1 - Warnings found (non-critical)
  2 - Errors found (critical)

Examples:
  %(prog)s                    # Check .env in current directory
  %(prog)s /path/to/.env      # Check specific file
  %(prog)s --json             # Output as JSON
        """,
    )
    parser.add_argument(
        "env_file",
        nargs="?",
        default=".env",
        help="Path to .env file (default: .env)",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Output findings as JSON",
    )

    args = parser.parse_args()

    env_path = Path(args.env_file)
    if not env_path.exists():
        print(f"Error: {env_path} not found", file=sys.stderr)
        sys.exit(2)

    env = parse_env_file(env_path)
    findings = check_env_safety(env)

    if args.json:
        print(format_findings_json(findings))
    else:
        print(format_findings_text(findings))

    # Determine exit code
    has_errors = any(f.level == "error" for f in findings)
    has_warnings = any(f.level == "warning" for f in findings)

    if has_errors:
        sys.exit(2)
    elif has_warnings:
        sys.exit(1)
    else:
        sys.exit(0)


if __name__ == "__main__":
    main()
