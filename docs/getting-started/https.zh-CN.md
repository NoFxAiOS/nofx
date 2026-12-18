# 远程访问、HTTPS 与首次运行设置

NOFX 默认提供纯 HTTP 服务。通过纯 HTTP 传输时，您的登录密码、会话令牌（Session Token）和交易所 API 密钥都可能被网络路径上的任何人截获。因此，所有 Docker Compose 配置文件默认仅将 Web 界面和 API 绑定在 `127.0.0.1` 上。请从以下两种远程访问方式中选择一种；切勿将 3000 或 8080 端口直接暴露在公网接口上。

## 方式一：SSH 隧道（无需域名）

```bash
ssh -N -L 3000:127.0.0.1:3000 user@your-server
```

然后在本地电脑浏览器中打开 `http://127.0.0.1:3000`。所有流量均通过 SSH 加密传输。

## 方式二：配置自动证书的 HTTPS

您需要一个已将 DNS 解析指向该服务器的域名，并确保公网可以访问服务器的 80 和 443 端口。

```bash
echo "NOFX_DOMAIN=https://example.com" >> .env
echo "CORS_ALLOWED_ORIGINS=https://example.com" >> .env
docker compose -f docker-compose.prod.yml -f docker-compose.https.yml up -d
```

`docker-compose.https.yml` 会启动一个 Caddy 容器，自动申请并续期 Let's Encrypt 证书，并通过 Compose 内部网络将流量转发至 NOFX 前端。请保持 `NOFX_BIND_ADDRESS=127.0.0.1`。

如果您使用自己的反向代理，请在反向代理层终止 TLS 并将请求转发至 `127.0.0.1:3000`。除非反向代理直接连接到 API 容器，否则请将 `NOFX_TRUSTED_PROXIES` 留空，切勿将不受信任的客户端所在网络列入信任列表。

`TRANSPORT_ENCRYPTION` 仅对特定的 API 密钥字段进行加密，不会保护登录密码或会话令牌，也不能替代 HTTPS。

## 首次运行设置令牌（Setup Token）

首个创建账户的用户将成为实例所有者。创建第一个账户需要提供设置令牌，以防止仅能访问端口的未授权人员抢注全新实例。

- 默认情况下，当系统中尚无账户时，服务器会在启动时生成一个随机令牌并输出到日志中：

  ```bash
  docker compose logs nofx | grep "Setup token"
  ```

  `install.sh` 会在安装结束时打印该令牌；原生二进制文件则会直接将其输出到控制台。
- 如需自定义令牌，请在首次启动前设置 `NOFX_SETUP_TOKEN`（不少于 16 个字符）。在 Railway 等需在部署前配置环境变量的平台上，请使用此方式。

在注册页面输入该令牌以及您的邮箱和密码。一旦首个账户创建完成，该令牌即失效。在此之前，每次重启服务都会重新生成随机令牌。

## 登录限流保护

系统会按来源 IP 地址限制登录尝试次数，同时针对单个账户跨所有 IP 限制失败次数：连续失败 10 次后，每分钟仅允许再次尝试 1 次。如果账户被临时锁定，请等待一分钟，或在宿主机上运行 `nofx reset-password` 重置密码。
