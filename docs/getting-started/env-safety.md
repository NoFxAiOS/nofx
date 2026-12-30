# Checking your .env before first start

`scripts/check_env_safety.py` is a pre-flight check for the safety
requirements documented in `.env.example`. It never prints secret values —
only key names, lengths and verdicts — so its output is safe to paste into
a GitHub issue when asking for help.

```bash
python3 scripts/check_env_safety.py .env           # exit 1 if errors
python3 scripts/check_env_safety.py .env --json    # machine-readable
python3 scripts/check_env_safety.py .env --strict  # warnings fail too (CI)
```

It checks, among others: template placeholders left in place, a
`JWT_SECRET` shorter than 32 characters, a `DATA_ENCRYPTION_KEY` that is
not base64 for 32 bytes, a short `NOFX_SETUP_TOKEN`, public bind
addresses, trust-all `NOFX_TRUSTED_PROXIES`, `TRANSPORT_ENCRYPTION=false`
while bound publicly, plaintext PostgreSQL on a non-local host, duplicate
key definitions, the same secret reused for two purposes, long but
low-variety secrets, and a `.env` file readable by other local users
(`chmod 600 .env`).

Exit codes: `0` no errors (warnings allowed unless `--strict`), `1`
errors found, `2` bad usage. Stdlib only; it never connects anywhere and
never modifies the file.
