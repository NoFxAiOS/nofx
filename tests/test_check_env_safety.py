import unittest, os, tempfile
from scripts.check_env_safety import parse_env, check
class T(unittest.TestCase):
    def test_placeholder_jwt_flagged(self):
        r = check({"JWT_SECRET": "your-jwt-secret-change-this-in-production"})
        self.assertEqual(r[0]["level"], "error")
    def test_short_jwt_flagged(self):
        self.assertTrue(any("32" in x["message"] for x in check({"JWT_SECRET": "abc"})))
    def test_secret_never_printed(self):
        secret = "s3cretvalue-that-is-long-enough-12345678"
        r = check({"JWT_SECRET": secret})
        self.assertNotIn(secret, str(r))
    def test_public_bind_warns(self):
        self.assertTrue(any(x["level"] == "warning" for x in check({"NOFX_BIND_ADDRESS": "0.0.0.0", "JWT_SECRET": "x"*40})))
    def test_trust_all_proxy(self):
        self.assertTrue(any("trust-all" in x["message"] for x in check({"NOFX_TRUSTED_PROXIES": "*", "JWT_SECRET": "x"*40})))
    def test_parse_env_strips_quotes(self):
        fd, p = tempfile.mkstemp(); os.write(fd, b"JWT_SECRET=\"abc\"\n# c\n"); os.close(fd)
        self.assertEqual(parse_env(p)["JWT_SECRET"], "abc"); os.remove(p)

    def test_missing_jwt(self):
        self.assertEqual(check({})[0]["message"], "missing")
    def test_placeholder_key_flagged(self):
        self.assertTrue(any(x["key"] == "DATA_ENCRYPTION_KEY" for x in check({"DATA_ENCRYPTION_KEY": "YOUR_KEY_HERE", "JWT_SECRET": "x"*40})))
