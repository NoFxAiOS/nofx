#!/usr/bin/env python3
import sys, json
PH = ("your-jwt-secret-change-this-in-production", "your-base64-encoded-32-byte-key", "YOUR_KEY_HERE")
def parse_env(path):
    env = {}
    with open(path, encoding="utf-8") as fh:
      for line in fh:
        s = line.strip()
        if not s or s.startswith("#") or "=" not in s: continue
        k, v = s.split("=", 1)
        env[k.strip()] = v.strip().strip("\"").strip("\x27")
    return env
def check(env):
    f = []
    def add(lvl, key, msg): f.append({"level": lvl, "key": key, "message": msg})
    jwt = env.get("JWT_SECRET", "")
    if not jwt: add("error", "JWT_SECRET", "missing")
    elif jwt in PH: add("error", "JWT_SECRET", "template placeholder still set")
    elif len(jwt) < 32: add("error", "JWT_SECRET", "shorter than 32 chars (length=%d)" % len(jwt))
    if env.get("NOFX_BIND_ADDRESS", "127.0.0.1") not in ("127.0.0.1", "localhost", "::1"): add("warning", "NOFX_BIND_ADDRESS", "publicly bound")
    if env.get("NOFX_TRUSTED_PROXIES", "").strip() == "*": add("error", "NOFX_TRUSTED_PROXIES", "trust-all proxies")
    if env.get("DATA_ENCRYPTION_KEY", "") in PH: add("error", "DATA_ENCRYPTION_KEY", "template placeholder still set")
    return f
if __name__ == "__main__":
    p = sys.argv[1] if len(sys.argv) > 1 else ".env"
    res = check(parse_env(p))
    print(json.dumps(res, indent=2) if "--json" in sys.argv else "\n".join("%s %s: %s" % (r["level"], r["key"], r["message"]) for r in res) or "OK")
    sys.exit(1 if any(r["level"] == "error" for r in res) else 0)
