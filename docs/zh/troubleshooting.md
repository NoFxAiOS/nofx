# 🔧 故障排查指南

本指南帮助您快速诊断和解决 NOFX 常见的**启动**、**连接**和 **API 密钥**错误。

> 更全面的故障排查（交易、AI 决策、前端、数据库等）请参阅 [完整故障排查指南](../guides/TROUBLESHOOTING.zh-CN.md)。

---

## 📋 快速诊断清单

在排查问题之前，请先确认：

1. ✅ **后端正在运行**：`docker compose ps` 或 `ps aux | grep nofx`
2. ✅ **前端可访问**：在浏览器中打开 http://localhost:3000
3. ✅ **API 正常响应**：`curl http://localhost:8080/api/health`（应返回 `{"status":"ok"}`）
4. ✅ **检查日志中的错误**：`docker compose logs --tail=50 backend`

---

## 🚀 启动问题

### ❌ 端口已被占用：`port 8080 already in use`

**症状：** 后端启动失败，日志显示端口冲突。

**解决步骤：**

1. **查找占用端口的进程：**
   ```bash
   lsof -i :8080
   # 或
   netstat -tulpn | grep 8080
   ```

2. **终止占用进程，或更改端口：**
   ```bash
   # 在 .env 中修改端口
   NOFX_BACKEND_PORT=8081
   ```

3. **重启服务：**
   ```bash
   docker compose down
   docker compose up -d
   ```

---

### ❌ Docker 镜像拉取失败（中国大陆）

**症状：** `docker compose build` 或 `docker compose up` 卡住，出现 `timeout` 或 `connection refused` 错误。

**根本原因：** 中国大陆访问 Docker Hub 受限或速度极慢。

**解决步骤：**

1. **配置 Docker 镜像加速器（推荐）：**
   ```bash
   # 编辑 Docker 配置
   sudo nano /etc/docker/daemon.json
   ```
   添加以下内容：
   ```json
   {
     "registry-mirrors": [
       "https://docker.m.daocloud.io",
       "https://docker.1panel.live",
       "https://hub.rat.dev",
       "https://dockerpull.com"
     ]
   }
   ```

2. **重启 Docker：**
   ```bash
   sudo systemctl restart docker
   ```

3. **重新构建：**
   ```bash
   docker compose build --no-cache
   docker compose up -d
   ```

**备选方案：** 使用 VPN（推荐全局模式）或手动导入镜像文件。

**相关 Issue：** [#168](https://github.com/NoFxAiOS/nofx/issues/168)

---

### ❌ 数据库被锁定：`database is locked`

**原因：** SQLite 数据库被多个进程同时访问。

**解决步骤：**

```bash
# 停止所有 NOFX 进程
docker compose down

# 重启
docker compose up -d
```

---

### ❌ 前端无法连接后端

**症状：** UI 一直显示"加载中..."，浏览器控制台出现 404 或网络错误。

**解决步骤：**

1. **确认后端正在运行：**
   ```bash
   docker compose ps          # 应显示 backend 为 "Up"
   curl http://localhost:8080/api/health  # 应返回 {"status":"ok"}
   ```

2. **检查端口配置：**
   - 后端默认端口：8080
   - 前端默认端口：3000
   - 确认 `.env` 中的设置与实际一致

3. **排查 CORS 问题：**
   - 如果前端和后端运行在不同端口或域名，检查浏览器控制台的 CORS 错误
   - 确保后端允许前端来源

---

## 🔌 连接问题

### ❌ 交易所 API 时间戳错误

**错误信息：**
- `code=-1021, msg=Timestamp for this request is outside of the recvWindow`
- `invalid signature`
- `timestamp` 错误

**根本原因：** 系统时间不准确，与交易所服务器时间相差超过允许范围（通常为 5 秒）。

**解决步骤：**

1. **同步系统时间（推荐）：**
   ```bash
   # 使用 ntpdate
   sudo ntpdate pool.ntp.org

   # 或使用阿里云 NTP（中国大陆更快）
   sudo ntpdate -s ntp.aliyun.com

   # 启用自动时间同步（Linux）
   sudo timedatectl set-ntp true

   # 验证时间
   date
   ```

2. **Docker 环境额外检查：**
   ```bash
   # 检查容器时间
   docker exec nofx-backend date

   # 如果时间不对，重启 Docker
   sudo systemctl restart docker

   # 或在 docker-compose.yml 中设置时区
   # environment:
   #   - TZ=Asia/Shanghai
   ```

**相关 Issue：** [#60](https://github.com/NoFxAiOS/nofx/issues/60)

---

### ❌ 网络连接超时

**症状：** 请求交易所 API 超时，日志中出现 `i/o timeout` 或 `connection refused`。

**解决步骤：**

1. **检查网络连通性：**
   ```bash
   # 测试到交易所 API 的连接
   curl -v https://api.binance.com/api/v3/ping
   curl -v https://api.bybit.com/v5/market/time
   ```

2. **如果使用代理/VPN：**
   - 确认代理配置正确
   - 尝试切换节点
   - Docker 容器内可能需要单独配置代理

3. **检查防火墙规则：**
   ```bash
   sudo ufw status
   # 确保出站连接到交易所 API 域名未被阻止
   ```

---

## 🔑 API 密钥错误

### ❌ 无效的 API 密钥 / 签名错误

**错误信息：** `invalid api key`、`signature error`、`-2015`

**解决步骤：**

1. **验证 API 密钥：**
   - 确认密钥未过期
   - 确认已复制完整的 Key 和 Secret（无多余空格）
   - 在交易所后台重新核对密钥状态

2. **检查权限设置：**
   - 进入交易所 → API 管理
   - 确认已启用**合约交易**权限（如需交易）
   - 确认已启用**读取**权限

3. **检查 IP 白名单：**
   - 如果启用了 IP 白名单，确认服务器 IP 已添加
   - 查看服务器公网 IP：`curl ifconfig.me`
   - 将 IP 添加到交易所 API 白名单中

4. **重新生成密钥：**
   - 删除旧密钥
   - 创建新密钥
   - 在 NOFX 配置中更新密钥

---

### ❌ 子账户权限不足

**症状：** 使用子账户时出现权限错误，如杠杆限制或无法更改持仓模式。

**解决步骤：**

1. **杠杆限制：**
   - 子账户通常限制最高 5 倍杠杆
   - 在 Web UI → 交易员设置中将杠杆设为 5 或更低
   - 或使用主账户（支持更高杠杆）

2. **持仓模式：**
   - 部分子账户无法更改持仓模式
   - 使用主账户或联系交易所客服开通权限

---

### ❌ API 速率限制

**错误信息：** `Too many requests`、`-1003`

**原因：** 短时间内发送了过多请求，触发了交易所的速率限制。

**解决步骤：**

1. **减少请求频率：**
   - 增加决策间隔时间（建议 3-5 分钟）
   - 减少同时运行的交易员数量

2. **等待冷却：**
   - 速率限制通常持续 1-5 分钟
   - 等待后重试

---

## 📝 如何捕获日志

排查问题时，日志是最重要的信息来源：

```bash
# Docker 环境
docker compose logs --tail=100 backend    # 后端日志
docker compose logs --tail=100 frontend   # 前端日志
docker compose logs -f                    # 实时跟踪所有日志

# 非 Docker 环境
# 查看终端输出，或检查日志文件
tail -f nofx.log
```

**关键信息：**
- 错误发生的时间戳
- 完整的错误消息
- 请求的 API 端点
- 返回的 HTTP 状态码

---

## 🔗 更多资源

- [完整故障排查指南](../guides/TROUBLESHOOTING.zh-CN.md) — 涵盖交易、AI 决策、前端、数据库等问题
- [常见问题](../guides/faq.zh-CN.md) — 快速解答常见疑问
- [快速开始](../getting-started/README.zh-CN.md) — 部署与交易所 API 配置指南
- [提交 Bug 报告](https://github.com/NoFxAiOS/nofx/issues/new?template=bug_report.md) — 如果以上方法都无法解决您的问题
