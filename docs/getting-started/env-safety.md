# .env safety pre-flight checker

Run `scripts/check_env_safety.py` before starting NOFX to catch unsafe `.env` values. The script uses only the Python standard library and never prints secret values: findings name the key, its length and the verdict only, so the output is safe to paste into an issue.

## Usage

```bash
python3 scripts/check_env_safety.py .env
python3 scripts/check_env_safety.py .env --json
```

Exit codes:

- `0` — no issues
- `1` — warnings only
- `2` — errors, or the file could not be read

## What it checks

- Template placeholders left in `JWT_SECRET`, `DATA_ENCRYPTION_KEY`, `RSA_PRIVATE_KEY` or `NOFX_SETUP_TOKEN`
- `JWT_SECRET` shorter than 32 bytes
- `DATA_ENCRYPTION_KEY` that is not valid Base64 or does not decode to 32 bytes
- `NOFX_SETUP_TOKEN` set to fewer than 16 characters (empty is allowed; a random token is generated at startup)
- `NOFX_BIND_ADDRESS` or `NOFX_API_BIND_ADDRESS` set to a non-loopback address
- `NOFX_TRUSTED_PROXIES` trusting every address (`0.0.0.0/0`, `::/0`, `*`)
- `TRANSPORT_ENCRYPTION=false` while a bind address is public
- PostgreSQL (`DB_TYPE=postgres`) with `DB_SSLMODE=disable` on a non-local `DB_HOST`
- `RSA_PRIVATE_KEY` missing or not a PEM private key

## Related

- [Remote access, HTTPS and first-run setup](https.md)
- [Security Policy](../../SECURITY.md)
