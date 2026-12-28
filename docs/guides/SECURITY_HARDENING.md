# Security Hardening Checklist

NOFX trades with real funds using your exchange API credentials, so a self-hosted instance deserves the same care as the exchange accounts behind it. This checklist walks through securing a NOFX deployment end to end. It complements [Remote access, HTTPS and first-run setup](../getting-started/https.md), which covers how to reach the UI safely — read that first if you have not set up remote access yet.

Work through the sections in order; each item is independent, so you can stop and resume.

## 1. Exchange API Keys

Your exchange keys are the most valuable secrets NOFX holds. A leaked key with withdrawal permission can drain an account; a trade-only key cannot.

- [ ] Create a **dedicated API key for NOFX** on each exchange — never reuse a key across applications
- [ ] Enable **reading + trading only**; keep **withdrawals disabled** on every key (see the per-exchange guides in `docs/getting-started/`)
- [ ] **Whitelist your server's IP** on the key where the exchange supports it
- [ ] Prefer a **subaccount** funded with only the capital NOFX should trade, so a compromised key cannot touch your main balance
- [ ] Enable **2FA** on the exchange account itself
- [ ] **Rotate keys** periodically, and immediately if a key may have leaked (see §7)

## 2. NOFX Secrets

Three secrets in `.env` protect everything NOFX stores. Generate each one yourself; never use the placeholder values from `.env.example`.

- [ ] `JWT_SECRET` — signs login sessions. Generate with `openssl rand -base64 32`. Rotating it logs out all sessions.
- [ ] `DATA_ENCRYPTION_KEY` — AES-256 key (Base64, 32 bytes) that encrypts sensitive fields in the database, including exchange API keys. Generate with `openssl rand -base64 32`.
  - ⚠️ **Back this key up separately from the database.** Without it, encrypted fields cannot be decrypted — including after a database restore. Rotating it requires re-entering stored credentials.
- [ ] `RSA_PRIVATE_KEY` — used for browser-to-server encryption of sensitive fields. Generate with `openssl genrsa 2048` and store it in single-line form with `\n` escapes as shown in `.env.example`.
- [ ] `NOFX_SETUP_TOKEN` — set your own token (16+ characters) before first start on platforms where reading server logs is awkward; otherwise NOFX generates one and prints it to the log (`docker compose logs nofx | grep "Setup token"`). Whoever creates the first account owns the instance, so complete first-run setup promptly and do not leave a fresh instance reachable and unclaimed.

Protect the file itself:

- [ ] `chmod 600 .env` and keep it out of Git
- [ ] Note the trade-off in `docker-compose.yml`: `.env` is bind-mounted into the backend container so the onboarding flow can persist wallet settings. If your threat model cannot accept the file being reachable from inside the container, supply configuration via environment variables only and remove that mount.

## 3. Network Exposure

NOFX serves plain HTTP. Over plain HTTP, your password, session token, and exchange keys are readable by anyone on the network path — which is why the Compose files publish ports on loopback only.

- [ ] Keep `NOFX_BIND_ADDRESS=127.0.0.1`. Do not publish ports 3000 or 8080 on a public interface.
- [ ] For remote access, use an **SSH tunnel** or **HTTPS with a reverse proxy** exactly as described in [https.md](../getting-started/https.md). Do not improvise a public HTTP deployment.
- [ ] If you run your own reverse proxy, terminate TLS there and forward to `127.0.0.1:3000`. Set `CORS_ALLOWED_ORIGINS` to your exact HTTPS origin.
- [ ] Leave `NOFX_TRUSTED_PROXIES` empty unless your proxy connects to the API container directly. Only list exact proxy IPs/CIDRs — never a network that untrusted clients can connect from, since these peers may supply `X-Forwarded-For` / `X-Real-IP` for login rate limiting.
- [ ] Firewall the host so only SSH (and 80/443 if you serve HTTPS) are reachable from the internet.
- [ ] Understand `TRANSPORT_ENCRYPTION`: it encrypts selected API-key fields in the browser using Web Crypto, but it does **not** protect passwords or session tokens and is **not** a substitute for HTTPS. It requires HTTPS or localhost to work at all.

## 4. Account Security

- [ ] Use a long, unique password for the NOFX owner account
- [ ] Know the sign-in throttling behavior: attempts are limited per source address, and after 10 failed attempts per account, further attempts are limited to one per minute. A lockout clears by waiting, or reset on the host with `nofx reset-password`.
- [ ] Treat the setup token as a credential until the first account exists; it is ignored afterwards

## 5. Database and Backups

- [ ] **SQLite (default):** the database lives at `data/data.db` (`DB_PATH`). Back up the `data/` directory on a schedule, and test a restore.
- [ ] **PostgreSQL:** if you set `DB_TYPE=postgres`, use a dedicated database user, a strong `DB_PASSWORD`, and `DB_SSLMODE` appropriate to your setup (`require` or stricter when the database is not on the same host). Do not expose port 5432 publicly.
- [ ] Store backups encrypted and **separately from `DATA_ENCRYPTION_KEY`** — a backup plus the key together defeat the field encryption; a backup without the key cannot be restored into a working instance.
- [ ] Remember what a leaked database does and does not expose: exchange credentials are stored encrypted under `DATA_ENCRYPTION_KEY`, but trade history and configuration are readable. Treat backups as sensitive regardless.

## 6. Operations

- [ ] Run a **supported version** (see the version table in [SECURITY.md](../../SECURITY.md)) and update promptly when security fixes land
- [ ] Review logs regularly: `docker compose logs nofx` — look for repeated sign-in failures, setup-token lines on an instance that should already have an account, and unexpected restarts
- [ ] Use the health endpoints (`/api/health` on the backend, `/health` on the frontend) for uptime monitoring; alert on failure rather than discovering downtime from a missed trade
- [ ] Keep the host OS and Docker updated; NOFX inherits the host's patch level
- [ ] Periodically re-check §1: confirm no exchange key has gained withdrawal permission or lost its IP restriction

## 7. If a Key Leaks

Act in this order — revoking at the exchange stops the bleeding even if NOFX is still running:

1. **Revoke the API key at the exchange** (or disable its permissions) — do this first
2. Check the exchange account for unexpected orders, withdrawals, and new API keys; remove anything you did not create
3. Create a fresh trade-only key, add it in NOFX, and confirm balances load
4. If the leak may have exposed `.env` or the database, rotate `JWT_SECRET` (forces re-login) and consider rotating `DATA_ENCRYPTION_KEY` with credential re-entry
5. Review NOFX and host logs around the suspected exposure window before resuming trading

## Related Documentation

- [Remote access, HTTPS and first-run setup](../getting-started/https.md)
- [Security Policy](../../SECURITY.md) — supported versions and vulnerability reporting
- Per-exchange API setup guides in `docs/getting-started/`
