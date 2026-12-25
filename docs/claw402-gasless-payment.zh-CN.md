# 无需 Base ETH 的 Claw402 模型付款

配置好的**费用钱包**使用原生 x402 `upto` 以 Base USDC 付款。该钱包与
Hyperliquid 交易/agent 钱包相互独立。当网关公布标准的
`eip2612GasSponsoring` 扩展时，无需充值 ETH，也无需用户出资的授权交易。

客户端会校验报价、链、USDC 资产、收款方、facilitator、单次调用上限和截止
时间。若 Permit2 额度不足，客户端会读取 USDC permit nonce 并检查链上
domain，然后签署一份有上限的 USDC permit 以及单独的 Permit2 witness。
facilitator 会随结算一起提交该 permit。已有额度充足时跳过这次额外签名。
不会使用无限额度、exact 价格降级，也不会自动重试已付款请求。

共享同一费用钱包的模型调用，会在单个进程内跨客户端实例串行化，直至完成
响应/回执校验。不同的 NOFX 进程应使用不同的费用钱包。与另一个进程/浏览器
共享可能与 USDC 的顺序 permit nonce 竞争；结果不明确的付款失败必须先对账，
不能盲目重新签名。客户端从不把签名成功当作付款成功。

Claw402 报价与最终收费除 token 用量外，还可能包含网关披露的结算服务费。
总额仍在已签署上限之内；NOFX 记录经验证的实际结算金额，而不是用过期的
token 价格估算重构账单。请保留足够 USDC 以覆盖报价上限。

### 付款失败修复（2026-10-14）

- Permit2 nonce 按 facilitator schema 要求，以十进制 uint256 字符串发出。
  Exact EIP-3009 nonce 仍为 bytes32 十六进制。
- 模型付款与数据付款都会在发送任何授权之前，按实时报价检查费用钱包的
  Base USDC 余额。缓存的固定模型价格或 ETH 余额都不能替代这项检查。
  RPC 出错时在提交前停止。
- AI500 不会给已付款请求套外层重试，包括收费后收到格式异常的响应时。
  网关验证拒绝会与结算结果未知分开呈现，但两者都不会自动重新签名。
- 自动数据客户端解析在钱包缺失或无效时 fail closed；策略引擎使用该解析器，
  即使策略配置里还留着旧的 NofxOS API key，也绝不静默切换到 origin。
  费用钱包配置缺失时，已付款数据请求现在会报错。显式构造 `NewClient` 的
  独立 API-key 集成不受影响。
- 已部署模型的官方别名会解析到对应端点。未知/更新的模型会被拒绝，而不是
  静默按 GPT-5.6 收费。这并不意味着网关已启用 Fable 5.1 或 GLM-5.3。

现有 NOFX 安装必须升级才能获得这些修复。仅部署网关无法更新第三方二进制
文件，也无法为余额为空的费用钱包充值。

### 模型兼容性更新（2026-10-14）

- 新增 `gpt-6.1-sol`、`gpt-6-sol` 和 `gpt-6-luna` 的专用映射。发布这些
  模型前，须先上线对应的 Claw402 网关路由，**然后**再发布本 NOFX 选择器。
  网关未升级时不会静默替换模型。
- DeepSeek Flash 选项保留 `deepseek-v4-flash` 作为兼容客户端 ID，并显示
  V4.1 Flash；`deepseek-flash` 也能正确解析。
- 选择器价格包含网关加价，仅供参考，不是付款报价：DeepSeek 显示高峰价格；
  GPT 长上下文倍率与每请求 $0.0012 的结算费会单独披露。
- 仅 token 的成本估算包含该费用，但不会重构实际回执或 DeepSeek 高峰边界
  计费。Claw402 的记账路径仍只记录经验证的结算。
- GPT-6 路由目前支持文本决策，不支持 tool-calling agent 循环。未经验证的
  网关访问/定价，Fable 5.1 与 GLM-5.3 不可选择。

离线测试使用生成的/未充值的密钥和本地 mock RPC，包括与 web 客户端相同的
EIP-712 golden vector。真实的零 ETH、已充值 USDC 钱包 canary 仍需钱包
所有者授权；请将付款方与收款方的余额变化同经验证的回执对照。单元测试通过
并不能证明真实 facilitator 交易成功，也不能消除上游/结算失败的成本。

### HTTPS 已付款传输修正（2026-10-14）

未签名的发现请求可以协商 HTTP/2。克隆出的一次性已付款连接在解析 HTTP/1.1
时，不得保留该传输的 `h2` TLS ALPN 公告。已付款传输现在将 ALPN 与协议
分发都固定为 HTTP/1.1，同时不改变 TLS 证书校验、原客户端配置、proxy/dialer、
单次授权上限以及重定向/重放防护。

回归测试使用真实的本地 TLS 服务器（同时公告 HTTP/2 与 HTTP/1.1），覆盖
GET/POST、JSON/SSE 回执、断开连接与重定向。可选的
`NOFX_LIVE_X402_HTTP_TEST=1` 测试只用公开的 `/health` 端点检查同一传输；
它从不签名或购买请求。

新的付款结果未知错误不会在 UI 中暴露原始传输字节/URL；其类型化原因仍可通过
`Unwrap` 获取。历史记录在显示时格式化，不重写审计数据库。上一笔付款结果
未确认期间，Matrix 重试按钮保持禁用。

未经操作者确认，不要通过重启正在运行的交易容器来应用本地运行时更新：其保存
的配置可能会自动恢复交易。传输测试通过并不等于已充值的结算 canary 通过。

参考：
- https://github.com/x402-foundation/x402/blob/main/specs/schemes/upto/scheme_upto_evm.md
- https://github.com/x402-foundation/x402/blob/main/specs/extensions/eip2612_gas_sponsoring.md
