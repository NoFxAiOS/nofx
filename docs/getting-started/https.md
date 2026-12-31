# Remote access, HTTPS and first-run setup

**Language:** [English](https.md) | [עברית](https.he.md)

NOFX serves plain HTTP. Over plain HTTP, your login password, session token and exchange API keys are readable by anyone on the network path. All Compose files therefore publish the web UI and API on `127.0.0.1` only. Pick one of the two options below for remote access; do not publish ports 3000 or 8080 on a public interface.

## Option 1: SSH tunnel (no domain needed)

```bash
ssh -N -L 3000:127.0.0.1:3000 user@your-server
```

Then open `http://127.0.0.1:3000` on your own machine. The traffic is encrypted by SSH.

## Option 2: HTTPS with automatic certificates

You need a domain whose DNS points at the server, and ports 80 and 443 reachable from the internet.

```bash
echo "NOFX_DOMAIN=nofx.example.com" >> .env
echo "CORS_ALLOWED_ORIGINS=https://nofx.example.com" >> .env
docker compose -f docker-compose.prod.yml -f docker-compose.https.yml up -d
```

`docker-compose.https.yml` adds a Caddy container that obtains and renews a Let's Encrypt certificate and forwards to the NOFX frontend over the internal Compose network. Keep `NOFX_BIND_ADDRESS=127.0.0.1`.

If you run your own reverse proxy instead, terminate TLS there and forward to `127.0.0.1:3000`. Leave `NOFX_TRUSTED_PROXIES` empty unless your proxy connects to the API container directly, and never list a network that untrusted clients can connect from.

`TRANSPORT_ENCRYPTION` encrypts selected API-key fields only. It does not protect passwords or session tokens and is not a substitute for HTTPS.

## First-run setup token

Whoever creates the first account owns the instance. Creating it requires a setup token, so that reaching the port is not enough to claim a fresh instance.

- By default the server generates a random token at startup and prints it to its log while no account exists:

  ```bash
  docker compose logs nofx | grep "Setup token"
  ```

  `install.sh` prints it at the end of installation. A native binary prints it to the console.
- To choose your own, set `NOFX_SETUP_TOKEN` (16 characters or more) before the first start. Use this on platforms such as Railway, where you configure variables before deploying.

Enter the token on the registration page together with your email and password. The token is ignored once an account exists. A generated token changes on every restart until then.

## Sign-in throttling

Sign-in attempts are limited per source address, and failed attempts are also limited per account across all addresses: after 10 failed attempts, one further attempt per minute. If you are locked out, wait a minute, or reset the password on the host with `nofx reset-password`.
