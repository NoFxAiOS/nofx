import base64
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent / "scripts"))
from check_env_safety import check, parse_env  # noqa: E402

GOOD_KEY = base64.b64encode(b"k" * 32).decode()
GOOD = f"""
NOFX_BIND_ADDRESS=127.0.0.1
NOFX_API_BIND_ADDRESS=127.0.0.1
NOFX_TRUSTED_PROXIES=
NOFX_SETUP_TOKEN=
JWT_SECRET={'x' * 40}
DATA_ENCRYPTION_KEY={GOOD_KEY}
TRANSPORT_ENCRYPTION=false
DB_TYPE=sqlite
"""


def levels(findings, key):
    return [f["level"] for f in findings if f["key"] == key]


class TestCheckEnvSafety(unittest.TestCase):
    def test_good_config_has_no_errors(self):
        findings = check(parse_env(GOOD))
        self.assertEqual([f for f in findings if f["level"] == "error"], [])

    def test_placeholders_and_short_jwt_are_errors(self):
        env = parse_env("JWT_SECRET=changeme\nDATA_ENCRYPTION_KEY=your-base64-encoded-32-byte-key\n")
        findings = check(env)
        self.assertIn("error", levels(findings, "JWT_SECRET"))
        self.assertIn("error", levels(findings, "DATA_ENCRYPTION_KEY"))

    def test_wrong_length_encryption_key(self):
        env = parse_env(GOOD.replace(GOOD_KEY, base64.b64encode(b"short").decode()))
        self.assertIn("error", levels(check(env), "DATA_ENCRYPTION_KEY"))

    def test_public_bind_warns_and_transport_encryption_warns(self):
        env = parse_env(GOOD.replace("NOFX_BIND_ADDRESS=127.0.0.1", "NOFX_BIND_ADDRESS=0.0.0.0"))
        findings = check(env)
        self.assertIn("warning", levels(findings, "NOFX_BIND_ADDRESS"))
        self.assertIn("warning", levels(findings, "TRANSPORT_ENCRYPTION"))

    def test_trust_all_proxies_is_error(self):
        env = parse_env(GOOD.replace("NOFX_TRUSTED_PROXIES=", "NOFX_TRUSTED_PROXIES=0.0.0.0/0"))
        self.assertIn("error", levels(check(env), "NOFX_TRUSTED_PROXIES"))

    def test_short_setup_token_is_error(self):
        env = parse_env(GOOD.replace("NOFX_SETUP_TOKEN=", "NOFX_SETUP_TOKEN=abc123"))
        self.assertIn("error", levels(check(env), "NOFX_SETUP_TOKEN"))

    def test_postgres_plaintext_remote_warns(self):
        env = parse_env(GOOD + "\nDB_TYPE=postgres\nDB_HOST=db.example.internal\n"
                               "DB_PASSWORD=not-a-real-password\nDB_SSLMODE=disable\n")
        self.assertIn("warning", levels(check(env), "DB_SSLMODE"))

    def test_secret_values_never_appear_in_findings(self):
        secret = "s3cr3t-value-that-must-not-leak"
        env = parse_env(f"JWT_SECRET={secret}\nDATA_ENCRYPTION_KEY={GOOD_KEY}\n")
        for f in check(env):
            self.assertNotIn(secret, f["message"])



class TestCheckEnvSafetyExtra(unittest.TestCase):
    """Checks beyond the original proposal scope."""

    def test_duplicate_key_warns(self):
        from check_env_safety import parse_env_detailed
        env, dup = parse_env_detailed(GOOD + "\nJWT_SECRET=" + "z" * 40 + "\n")
        self.assertEqual(dup, ["JWT_SECRET"])
        self.assertIn("warning", levels(check(env, duplicates=dup), "JWT_SECRET"))

    def test_export_prefix_is_parsed(self):
        env = parse_env("export JWT_SECRET=" + "z" * 40 + "\n")
        self.assertIn("JWT_SECRET", env)

    def test_reused_secret_is_error(self):
        env = parse_env(GOOD)
        env["NOFX_SETUP_TOKEN"] = env["JWT_SECRET"]
        self.assertIn("error", levels(check(env), "JWT_SECRET"))

    def test_low_variety_secret_warns(self):
        env = parse_env(GOOD)
        env["JWT_SECRET"] = "a" * 40
        self.assertIn("warning", levels(check(env), "JWT_SECRET"))

    def test_world_readable_env_warns(self):
        import stat
        env = parse_env(GOOD)
        findings = check(env, file_mode=stat.S_IFREG | 0o644)
        self.assertIn("warning", levels(findings, ".env"))
        findings = check(env, file_mode=stat.S_IFREG | 0o600)
        self.assertEqual(levels(findings, ".env"), [])

    def test_strict_mode_fails_on_warnings(self):
        import subprocess, sys, tempfile
        script = Path(__file__).parent.parent / "scripts" / "check_env_safety.py"
        with tempfile.TemporaryDirectory() as td:
            env_file = Path(td) / ".env"
            env_file.write_text(GOOD.replace("NOFX_BIND_ADDRESS=127.0.0.1",
                                             "NOFX_BIND_ADDRESS=0.0.0.0"))
            env_file.chmod(0o600)
            plain = subprocess.run([sys.executable, str(script), str(env_file)],
                                   capture_output=True, text=True)
            strict = subprocess.run([sys.executable, str(script), "--strict",
                                     str(env_file)], capture_output=True, text=True)
        self.assertEqual(plain.returncode, 0)
        self.assertEqual(strict.returncode, 1)
if __name__ == "__main__":
    unittest.main()
