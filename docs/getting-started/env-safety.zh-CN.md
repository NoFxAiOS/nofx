# .env 安全预检工具

启动 NOFX 之前运行 `scripts/check_env_safety.py`，检查 `.env` 中不安全的配置值。脚本仅使用 Python 标准库，从不输出密钥值：检查结果只包含键名、长度和结论，可以直接粘贴到 issue 中。

## 用法

```bash
python3 scripts/check_env_safety.py .env
python3 scripts/check_env_safety.py .env --json
```

退出码：

- `0` — 没有问题
- `1` — 仅有警告
- `2` — 有错误，或无法读取文件

## 检查内容

- `JWT_SECRET`、`DATA_ENCRYPTION_KEY`、`RSA_PRIVATE_KEY` 或 `NOFX_SETUP_TOKEN` 仍为模板占位符
- `JWT_SECRET` 少于 32 字节
- `DATA_ENCRYPTION_KEY` 不是有效的 Base64，或解码后不是 32 字节
- `NOFX_SETUP_TOKEN` 设置了但少于 16 个字符（留空允许；启动时会生成随机令牌）
- `NOFX_BIND_ADDRESS` 或 `NOFX_API_BIND_ADDRESS` 设置为非回环地址
- `NOFX_TRUSTED_PROXIES` 信任所有地址（`0.0.0.0/0`、`::/0`、`*`）
- 绑定地址为公网时 `TRANSPORT_ENCRYPTION=false`
- PostgreSQL（`DB_TYPE=postgres`）在非本地 `DB_HOST` 上使用 `DB_SSLMODE=disable`
- `RSA_PRIVATE_KEY` 缺失或不是 PEM 私钥

## 相关文档

- [远程访问、HTTPS 与首次运行设置](https.md)
- [安全策略](../../SECURITY.md)
