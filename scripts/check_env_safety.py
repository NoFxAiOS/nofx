#!/usr/bin/env python3
"""Pre-flight safety checks for a NOFX .env file.

Reads a .env file and reports configuration problems without ever printing
secret values: findings carry the key name, its length and the verdict only.
Exit codes: 0 clean, 1 warnings only, 2 errors.
"""

import argparse
import base64
import binascii
import ipaddress
import json
import sys
from pathlib import Path

MIN_JWT_SECRET_BYTES = 32
MIN_SETUP_TOKEN_CHARS = 16
DATA_ENCRYPTION_KEY_BYTES = 32

PLACEHOLDER_MARKERS = (
    "change-this",
    "change_this",
    "change-me",
    "change_me",
    "changeme",
    "your-",
    "your_",
    "replace-me",
    "replace_me",
    "placeholder",
    "todo",
    "fixme",
)


def parse_env_file(path):
    """Parse KEY=VALUE lines, with the last occurrence winning like dotenv."""
    values = {}
    text = Path(path).read_text(encoding="utf-8-sig")
    for raw in text.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("export "):
            line = line[len("export "):].lstrip()
        if "=" not in line:
            continue
        key, value = line.split("=", 1)
        key = key.strip()
        value = value.strip()
        if value[:1] in ("'", '"'):
            quote = value[0]
            end = value.find(quote, 1)
            if end != -1:
                value = value[1:end]
        else:
            comment = value.find(" #")
            if comment != -1:
                value = value[:comment].rstrip()
        values[key] = value
    return values


def is_placeholder(value):
    lowered = value.lower()
    return any(marker in lowered for marker in PLACEHOLDER_MARKERS)


def is_local_host(host):
    host = host.strip().strip("[]")
    if not host:
        return True
    if host.lower() == "localhost":
        return True
    try:
        return ipaddress.ip_address(host).is_loopback
    except ValueError:
        return False


def is_trust_all_proxy(entry):
    entry = entry.strip()
    if not entry:
        return False
    if entry == "*":
        return True
    try:
        if "/" in entry:
            return ipaddress.ip_network(entry, strict=False).prefixlen == 0
        return ipaddress.ip_address(entry).is_unspecified
    except ValueError:
        return False


def add_finding(findings, severity, key, message):
    findings.append({"severity": severity, "key": key, "message": message})


def check_env(values):
    findings = []

    jwt = values.get("JWT_SECRET", "").strip()
    if not jwt:
        add_finding(findings, "error", "JWT_SECRET", "JWT_SECRET is missing; the server refuses to start without it")
    elif is_placeholder(jwt):
        add_finding(findings, "error", "JWT_SECRET", "JWT_SECRET is still the template placeholder")
    elif len(jwt.encode("utf-8")) < MIN_JWT_SECRET_BYTES:
        add_finding(
            findings,
            "error",
            "JWT_SECRET",
            f"JWT_SECRET is {len(jwt.encode('utf-8'))} bytes; minimum is {MIN_JWT_SECRET_BYTES} bytes",
        )

    data_key = values.get("DATA_ENCRYPTION_KEY", "").strip()
    if not data_key:
        add_finding(findings, "error", "DATA_ENCRYPTION_KEY", "DATA_ENCRYPTION_KEY is missing")
    elif is_placeholder(data_key):
        add_finding(findings, "error", "DATA_ENCRYPTION_KEY", "DATA_ENCRYPTION_KEY is still the template placeholder")
    else:
        try:
            decoded = base64.b64decode(data_key, validate=True)
        except (binascii.Error, ValueError):
            add_finding(findings, "error", "DATA_ENCRYPTION_KEY", "DATA_ENCRYPTION_KEY is not valid Base64")
        else:
            if len(decoded) != DATA_ENCRYPTION_KEY_BYTES:
                add_finding(
                    findings,
                    "error",
                    "DATA_ENCRYPTION_KEY",
                    f"DATA_ENCRYPTION_KEY decodes to {len(decoded)} bytes; expected {DATA_ENCRYPTION_KEY_BYTES}",
                )

    setup_token = values.get("NOFX_SETUP_TOKEN", "").strip()
    if setup_token:
        if is_placeholder(setup_token):
            add_finding(findings, "error", "NOFX_SETUP_TOKEN", "NOFX_SETUP_TOKEN is still the template placeholder")
        elif len(setup_token) < MIN_SETUP_TOKEN_CHARS:
            add_finding(
                findings,
                "error",
                "NOFX_SETUP_TOKEN",
                f"NOFX_SETUP_TOKEN is {len(setup_token)} characters; minimum is {MIN_SETUP_TOKEN_CHARS}",
            )

    rsa_key = values.get("RSA_PRIVATE_KEY", "").strip()
    if not rsa_key:
        add_finding(findings, "error", "RSA_PRIVATE_KEY", "RSA_PRIVATE_KEY is missing")
    elif is_placeholder(rsa_key):
        add_finding(findings, "error", "RSA_PRIVATE_KEY", "RSA_PRIVATE_KEY is still the template placeholder")
    elif "-----BEGIN" not in rsa_key or "PRIVATE KEY-----" not in rsa_key:
        add_finding(findings, "error", "RSA_PRIVATE_KEY", "RSA_PRIVATE_KEY is not a PEM private key")

    public_binds = []
    for key in ("NOFX_BIND_ADDRESS", "NOFX_API_BIND_ADDRESS"):
        address = values.get(key, "").strip()
        if address and not is_local_host(address):
            public_binds.append(key)
            add_finding(
                findings,
                "warning",
                key,
                f"{key} is set to a non-loopback address; bind 127.0.0.1 and use an SSH tunnel or an HTTPS reverse proxy",
            )

    transport_enabled = values.get("TRANSPORT_ENCRYPTION", "").strip().lower() == "true"
    if public_binds and not transport_enabled:
        add_finding(
            findings,
            "warning",
            "TRANSPORT_ENCRYPTION",
            "TRANSPORT_ENCRYPTION is false while a bind address is public; it requires HTTPS or localhost and is not a substitute for HTTPS",
        )

    proxies = values.get("NOFX_TRUSTED_PROXIES", "").strip()
    if proxies:
        for entry in proxies.split(","):
            if is_trust_all_proxy(entry):
                add_finding(
                    findings,
                    "error",
                    "NOFX_TRUSTED_PROXIES",
                    "NOFX_TRUSTED_PROXIES trusts every address; list only exact proxy IPs or CIDRs",
                )
                break

    db_type = values.get("DB_TYPE", "sqlite").strip().lower() or "sqlite"
    if db_type == "postgres":
        db_host = values.get("DB_HOST", "localhost").strip() or "localhost"
        ssl_mode = values.get("DB_SSLMODE", "disable").strip().lower() or "disable"
        if ssl_mode == "disable" and not is_local_host(db_host):
            add_finding(
                findings,
                "error",
                "DB_SSLMODE",
                "DB_SSLMODE=disable with a non-local PostgreSQL host; use require or verify-full",
            )

    return findings


def exit_code_for(findings):
    if any(finding["severity"] == "error" for finding in findings):
        return 2
    if any(finding["severity"] == "warning" for finding in findings):
        return 1
    return 0


def main(argv=None):
    parser = argparse.ArgumentParser(
        description="Check a NOFX .env file for unsafe configuration. Never prints secret values.",
    )
    parser.add_argument("env_file", nargs="?", default=".env", help="path to the .env file (default: .env)")
    parser.add_argument("--json", action="store_true", help="emit findings as JSON")
    args = parser.parse_args(argv)

    try:
        values = parse_env_file(args.env_file)
    except OSError as exc:
        print(f"error: cannot read {args.env_file}: {exc.strerror or exc}", file=sys.stderr)
        return 2

    findings = check_env(values)
    errors = sum(1 for finding in findings if finding["severity"] == "error")
    warnings = sum(1 for finding in findings if finding["severity"] == "warning")
    exit_code = exit_code_for(findings)

    if args.json:
        print(json.dumps({"ok": exit_code == 0, "errors": errors, "warnings": warnings, "findings": findings}, indent=2))
    else:
        for finding in findings:
            print(f"{finding['severity'].upper()} {finding['key']}: {finding['message']}")
        if exit_code == 0:
            print("OK: no safety issues found")
        else:
            print(f"{errors} error(s), {warnings} warning(s)")

    return exit_code


if __name__ == "__main__":
    sys.exit(main())
