import base64
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "scripts"
sys.path.insert(0, str(SCRIPTS))

import check_env_safety as checker  # noqa: E402


def clean_env():
    return {
        "NOFX_BIND_ADDRESS": "127.0.0.1",
        "NOFX_API_BIND_ADDRESS": "127.0.0.1",
        "TRANSPORT_ENCRYPTION": "false",
        "JWT_SECRET": "a" * 40,
        "DATA_ENCRYPTION_KEY": base64.b64encode(b"k" * 32).decode(),
        "NOFX_SETUP_TOKEN": "",
        "RSA_PRIVATE_KEY": "-----BEGIN RSA PRIVATE KEY-----\\nabc\\n-----END RSA PRIVATE KEY-----",
    }


def keys_for(findings, severity=None):
    return [f["key"] for f in findings if severity is None or f["severity"] == severity]


class CheckEnvSafetyTests(unittest.TestCase):
    def test_clean_env_passes(self):
        findings = checker.check_env(clean_env())
        self.assertEqual(findings, [])
        self.assertEqual(checker.exit_code_for(findings), 0)

    def test_template_placeholders_are_errors(self):
        env = clean_env()
        env["JWT_SECRET"] = "your-jwt-secret-change-this-in-production"
        env["DATA_ENCRYPTION_KEY"] = "your-base64-encoded-32-byte-key"
        env["RSA_PRIVATE_KEY"] = "-----BEGIN RSA PRIVATE KEY-----\\nYOUR_KEY_HERE\\n-----END RSA PRIVATE KEY-----"
        findings = checker.check_env(env)
        self.assertEqual(checker.exit_code_for(findings), 2)
        for key in ("JWT_SECRET", "DATA_ENCRYPTION_KEY", "RSA_PRIVATE_KEY"):
            self.assertIn(key, keys_for(findings, "error"))

    def test_short_jwt_secret_is_error(self):
        env = clean_env()
        env["JWT_SECRET"] = "short-secret"
        findings = checker.check_env(env)
        self.assertEqual(keys_for(findings, "error"), ["JWT_SECRET"])
        self.assertIn("12 bytes", findings[0]["message"])
        self.assertNotIn("short-secret", findings[0]["message"])

    def test_data_encryption_key_malformed_and_wrong_length(self):
        env = clean_env()
        env["DATA_ENCRYPTION_KEY"] = "not valid base64!!!"
        findings = checker.check_env(env)
        self.assertIn("DATA_ENCRYPTION_KEY", keys_for(findings, "error"))

        env["DATA_ENCRYPTION_KEY"] = base64.b64encode(b"k" * 16).decode()
        findings = checker.check_env(env)
        self.assertIn("DATA_ENCRYPTION_KEY", keys_for(findings, "error"))
        self.assertIn("16 bytes", findings[0]["message"])

    def test_setup_token_short_is_error_and_empty_is_allowed(self):
        env = clean_env()
        env["NOFX_SETUP_TOKEN"] = ""
        self.assertEqual(checker.check_env(env), [])

        env["NOFX_SETUP_TOKEN"] = "too-short"
        findings = checker.check_env(env)
        self.assertEqual(keys_for(findings, "error"), ["NOFX_SETUP_TOKEN"])
        self.assertIn("9 characters", findings[0]["message"])

    def test_public_bind_and_transport_warning(self):
        env = clean_env()
        env["NOFX_BIND_ADDRESS"] = "0.0.0.0"
        env["NOFX_API_BIND_ADDRESS"] = "192.168.1.5"
        env["TRANSPORT_ENCRYPTION"] = "false"
        findings = checker.check_env(env)
        self.assertEqual(checker.exit_code_for(findings), 1)
        self.assertIn("NOFX_BIND_ADDRESS", keys_for(findings, "warning"))
        self.assertIn("NOFX_API_BIND_ADDRESS", keys_for(findings, "warning"))
        self.assertIn("TRANSPORT_ENCRYPTION", keys_for(findings, "warning"))

    def test_trust_all_proxies_and_postgres_ssl(self):
        env = clean_env()
        env["NOFX_TRUSTED_PROXIES"] = "10.0.0.1,0.0.0.0/0"
        env["DB_TYPE"] = "postgres"
        env["DB_HOST"] = "db.example.com"
        env["DB_SSLMODE"] = "disable"
        findings = checker.check_env(env)
        self.assertIn("NOFX_TRUSTED_PROXIES", keys_for(findings, "error"))
        self.assertIn("DB_SSLMODE", keys_for(findings, "error"))

        env["DB_HOST"] = "localhost"
        findings = checker.check_env(env)
        self.assertNotIn("DB_SSLMODE", keys_for(findings, "error"))

    def test_no_secret_values_in_findings(self):
        secrets = {
            "JWT_SECRET": "short-SUPERSECRETJWT",
            "DATA_ENCRYPTION_KEY": "SUPERSECRETKEY!!",
            "NOFX_SETUP_TOKEN": "tinyTOKEN",
            "RSA_PRIVATE_KEY": "SUPERSECRETRSA",
            "DB_PASSWORD": "SUPERSECRETDB",
        }
        with tempfile.TemporaryDirectory() as tmp:
            env_path = Path(tmp) / ".env"
            env_path.write_text("".join(f"{key}={value}\n" for key, value in secrets.items()))
            result = subprocess.run(
                [sys.executable, str(SCRIPTS / "check_env_safety.py"), str(env_path), "--json"],
                capture_output=True,
                text=True,
            )
        self.assertEqual(result.returncode, 2)
        data = json.loads(result.stdout)
        self.assertTrue(data["errors"] > 0)
        combined = result.stdout + result.stderr
        for value in secrets.values():
            self.assertNotIn(value, combined)
        self.assertNotIn("SUPERSECRET", combined)


if __name__ == "__main__":
    unittest.main()
