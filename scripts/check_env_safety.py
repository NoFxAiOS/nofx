#!/usr/bin/env python3
"""check_env_safety.py - pre-flight safety check for a NOFX .env file.

Reads a .env file and reports dangerous *configuration shapes* without ever
printing a secret value: only key names, lengths and verdicts are shown, so
the output is safe to paste into a GitHub issue when asking for help.

Checks (grounded in NOFX's own .env.example on the dev branch):
  - placeholder values left in place (your-..., YOUR_KEY_HERE, changeme...)
  - JWT_SECRET shorter than the documented 32 characters
  - DATA_ENCRYPTION_KEY not base64 for 32 bytes
  - NOFX_SETUP_TOKEN set but shorter than the documented 16 characters
  - NOFX_BIND_ADDRESS / NOFX_API_BIND_ADDRESS bound to 0.0.0.0 (public)
  - NOFX_TRUSTED_PROXIES trusting everyone (0.0.0.0/0, ::/0, *)
  - TRANSPORT_ENCRYPTION=false while bound publicly (warning only:
    .env.example says keep HTTP loopback-only or use an SSH tunnel)
  - DB_TYPE=postgres with DB_SSLMODE=disable and a non-local DB_HOST
  - RSA_PRIVATE_KEY still containing the template placeholder
  - duplicate key definitions (which value wins depends on the loader)
  - the same secret value reused for two different purposes
  - long but low-variety secrets (e.g. one repeated character)
  - .env file readable by group/other users (POSIX permission bits)

Exit code: 0 = no errors (warnings allowed), 1 = errors found, 2 = bad usage.
Stdlib only. Never connects anywhere, never modifies the file.
"""
from __future__ import annotations

import argparse
import base64
import binascii
import json
import os
import re
import stat
import sys
from pathlib import Path

PLACEHOLDER_MARKERS = ("your-", "your_", "YOUR_", "changeme", "change-me",
                       "example", "placeholder", "TODO", "<redacted>")
LOOPBACK = {"127.0.0.1", "localhost", "::1"}
PUBLIC_BINDS = {"0.0.0.0", "::", "*", ""}
TRUST_ALL = {"0.0.0.0/0", "::/0", "*"}


def parse_env(text: str) -> dict[str, str]:
    env, _ = parse_env_detailed(text)
    return env


def parse_env_detailed(text: str) -> tuple[dict[str, str], list[str]]:
    """Parse .env text; also return keys defined more than once."""
    env: dict[str, str] = {}
    duplicates: list[str] = []
    for raw in text.splitlines():
        line = raw.strip()
        if line.startswith("export "):
            line = line[len("export "):].lstrip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, _, value = line.partition("=")
        key = key.strip()
        value = value.strip().strip('"').strip("'")
        # .env.example packs a commented postgres example onto one line with
        # commas; only accept well-formed KEY names so that line is ignored
        # unless it is a real assignment.
        if re.fullmatch(r"[A-Z][A-Z0-9_]*", key):
            if key in env and key not in duplicates:
                duplicates.append(key)
            env[key] = value
    return env, duplicates


def is_placeholder(value: str) -> bool:
    return any(marker in value for marker in PLACEHOLDER_MARKERS)


def check(env: dict[str, str], duplicates: list[str] | None = None,
          file_mode: int | None = None) -> list[dict]:
    findings: list[dict] = []

    def add(level: str, key: str, message: str) -> None:
        findings.append({"level": level, "key": key, "message": message})

    for key, value in env.items():
        if value and is_placeholder(value):
            add("error", key, "still contains a template placeholder value")

    jwt = env.get("JWT_SECRET", "")
    if not jwt:
        add("error", "JWT_SECRET", "missing or empty (required, at least 32 characters)")
    elif not is_placeholder(jwt) and len(jwt) < 32:
        add("error", "JWT_SECRET", f"only {len(jwt)} characters; .env.example requires at least 32")

    dek = env.get("DATA_ENCRYPTION_KEY", "")
    if not dek:
        add("error", "DATA_ENCRYPTION_KEY", "missing or empty (required, base64-encoded 32 bytes)")
    elif not is_placeholder(dek):
        try:
            decoded = base64.b64decode(dek, validate=True)
            if len(decoded) != 32:
                add("error", "DATA_ENCRYPTION_KEY",
                    f"decodes to {len(decoded)} bytes, expected 32 (AES-256)")
        except (binascii.Error, ValueError):
            add("error", "DATA_ENCRYPTION_KEY", "not valid base64")

    token = env.get("NOFX_SETUP_TOKEN", "")
    if token and len(token) < 16:
        add("error", "NOFX_SETUP_TOKEN",
            f"only {len(token)} characters; .env.example says 16+ (or leave empty for a random one)")

    public_bind = False
    for key in ("NOFX_BIND_ADDRESS", "NOFX_API_BIND_ADDRESS"):
        value = env.get(key)
        if value is not None and value in PUBLIC_BINDS:
            public_bind = True
            add("warning", key,
                f"bound to '{value or '(empty)'}' (all interfaces); .env.example defaults to "
                "127.0.0.1 and says to use an authenticated TLS reverse proxy for remote access")

    proxies = env.get("NOFX_TRUSTED_PROXIES", "")
    if proxies:
        entries = {p.strip() for p in proxies.split(",") if p.strip()}
        if entries & TRUST_ALL:
            add("error", "NOFX_TRUSTED_PROXIES",
                "trusts all IPs; .env.example says never trust all IPs or a network "
                "containing untrusted clients (login rate limiting can be spoofed)")

    if env.get("TRANSPORT_ENCRYPTION", "false").lower() != "true" and public_bind:
        add("warning", "TRANSPORT_ENCRYPTION",
            "false while bound publicly; keep HTTP loopback-only, use an SSH tunnel, "
            "or enable it behind HTTPS (it needs HTTPS or localhost)")

    if env.get("DB_TYPE", "sqlite").lower() == "postgres":
        host = env.get("DB_HOST", "")
        if env.get("DB_SSLMODE", "").lower() == "disable" and host not in LOOPBACK:
            add("warning", "DB_SSLMODE",
                f"disable with non-local DB_HOST '{host}'; database traffic would be plaintext")
        if not env.get("DB_PASSWORD"):
            add("error", "DB_PASSWORD", "empty while DB_TYPE=postgres")

    for key in duplicates or []:
        add("warning", key,
            "defined more than once; which value wins depends on the loader, "
            "so the value you reviewed may not be the value that runs")

    secret_keys = [k for k in ("JWT_SECRET", "DATA_ENCRYPTION_KEY",
                               "NOFX_SETUP_TOKEN", "DB_PASSWORD")
                   if env.get(k) and not is_placeholder(env[k])]
    for i, a in enumerate(secret_keys):
        for b in secret_keys[i + 1:]:
            if env[a] == env[b]:
                add("error", a,
                    f"same value as {b}; one leaked secret must not unlock "
                    "two different purposes, generate each independently")
    for key in ("JWT_SECRET", "NOFX_SETUP_TOKEN"):
        value = env.get(key, "")
        if len(value) >= 16 and len(set(value)) <= 4:
            add("warning", key,
                f"{len(value)} characters but only {len(set(value))} distinct "
                "characters; length without variety is still guessable, "
                "generate it randomly (e.g. openssl rand -base64 32)")

    if file_mode is not None and file_mode & (stat.S_IRWXG | stat.S_IRWXO):
        add("warning", ".env",
            f"file mode {oct(stat.S_IMODE(file_mode))} lets other local users "
            "read your secrets; restrict it with: chmod 600 .env")

    rsa = env.get("RSA_PRIVATE_KEY", "")
    if rsa and "YOUR_KEY_HERE" in rsa:
        add("error", "RSA_PRIVATE_KEY", "still the template key; generate one with: openssl genrsa 2048")

    return findings


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("env_file", help="path to .env (values are never printed)")
    ap.add_argument("--json", action="store_true", help="machine-readable output")
    ap.add_argument("--strict", action="store_true",
                    help="exit 1 on warnings too (for CI / pre-start hooks)")
    args = ap.parse_args(argv)

    path = Path(args.env_file)
    if not path.is_file():
        print(f"error: {path} not found", file=sys.stderr)
        return 2
    env, duplicates = parse_env_detailed(
        path.read_text(encoding="utf-8", errors="replace"))
    mode = path.stat().st_mode if os.name == "posix" else None
    findings = check(env, duplicates=duplicates, file_mode=mode)
    errors = [f for f in findings if f["level"] == "error"]

    if args.json:
        print(json.dumps({"file": str(path), "errors": len(errors),
                          "warnings": len(findings) - len(errors),
                          "findings": findings}, indent=2))
    else:
        for f in findings:
            print(f"[{f['level'].upper():7}] {f['key']}: {f['message']}")
        print(f"\n{len(errors)} error(s), {len(findings) - len(errors)} warning(s) "
              f"in {path} (no secret values shown)")
    return 1 if errors or (args.strict and findings) else 0


if __name__ == "__main__":
    sys.exit(main())
