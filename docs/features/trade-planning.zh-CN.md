# NOFX 一次性交易规划

本特性把 Vergex SI 的确定性数学和有界 LLM 框架集成进 NOFX。它是一个由用户发起的规划工作区，不是持续运行的策略，也不是历史回测要求。

## 打开工作区

1. 构建前先初始化固定的 TradingView 源：`git submodule update --init web/vendor/charting`。
2. 按现有说明构建/运行 NOFX。`npm run build` 和 `npm run dev` 会把 vendor 资源复制进生成的 `web/public/charting_library/`。
3. 登录后在导航中打开 **Frontier**（`/frontier`；`/planning` 仍是别名）。
4. 选择一个已启用的 Binance USDT 永续账户或 Hyperliquid 主网账户。Hyperliquid 使用 NOFX 现有的 owner 钱包、agent 和 builder 授权。选择一个已启用的 NOFX AI 配置。
5. 打开一个原生 symbol（`BTCUSDT`、`BTC` 或匹配场所上的 `xyz:GOOGL`），选择图表时间范围，然后描述要比较的交易。选择一个候选会清除其他候选的图表叠加。比较最多显示三个带标签的假设。图中的时间位置只是布局辅助，不是历史信号或未来执行时间戳。
6. 审查价格、数量、计划、成本假设和账户。只有在审查对话框中点击 **Approve and execute live trade** 才会锁定并启动该计划；不需要输入短语。本特性没有纸面执行选项。

不需要新的模型密钥或钱包密钥。模型请求使用 NOFX 注册的 provider 客户端，包括其现有计费机制。生成计划可能产生模型/provider 费用。私钥从不进入 prompt 或浏览器响应。会话和讨论偏好按登录用户保存。偏好不能降低已提交的硬性风险限制。

## 支持的真实执行与实际限制

- 真实 Binance 永续限制和条件退出；真实 Hyperliquid core 永续和 `xyz` HIP-3 永续。OKX 公共行情已实现，但本工作区暂不提供 OKX 真实执行。没有到另一交易所或订单类型的适配器回退。
- **1–20x 选定杠杆，新计划默认 5x**（受场所限制），仅限有限 GTC 限价单。`limit` 是一个入场；`ladder` 接受 2–8 个加权价格；`twap` 接受 2–24 个固定价格切片、间隔 5–300 秒，总释放时间不超过一小时。它不追价，也不执行任意生成的代码。迟到的 TWAP 切片会过期，而不是以追赶突发释放。
- 所有子单共享已批准的 stop/target；每个子单和聚合都必须通过精确小数的 fee/slippage、净 reward/risk、tick/step、最小数量、最小名义、预算和账本流动性检查。部分成交可能留下过小的数量，使交易所保护单无法成立；失败需要立即人工干预。Stop 不保证最大已实现损失。
- 实际权益、可用余额、费用（含 Hyperliquid builder 费用）、新鲜账本和账户身份在执行时重新检查。该 symbol 上已有持仓或挂单会被阻止。自动 NOFX trader 不能在租用的规划账户上启动，包括 manager/restoration 启动路径。Binance 身份当前使用其 API key；同一 Binance 账户的两个不同 API key 需要运营协调。
- 入场成交约每两秒观察一次；对新观察到的成交数量提交对应的 reduce-only SL 和 TP 单。这**不是原子交易所 bracket**：存在成交到保护的间隔，且保护提交可能失败。确认回执从不替代对原生交易所订单的确认。外部持仓变化会暂停新入场。当工作区显示 **Needs attention** 时立即检查真实交易所。
- 计划在执行前五分钟过期。一旦启动，订单监控继续管理已批准的篮子。未成交的限价入场在 15 分钟窗口后过期；TWAP 的窗口在其最后一次释放后两分钟结束。停止会取消未发送/待定的入场；**它不会关闭已成交持仓或移除其活动保护**。

## 批准、持久性和恢复

不可变的批准摘要绑定完整计划、登录 owner、配置账户和执行策略。AI 工具不能批准、提交、取消、转账或更改凭证。数据库所有权适用于草稿、运行和会话。一次只有一个未解决的已批准计划租用一个账户。

每个子单有确定性的 client order ID。意图在提交**之前**持久化。缺失/超时的回执变为 `UNKNOWN`；它们按 client ID 查询，从不盲目重提。原生回执必须匹配锁定的意图和单调的成交数量。释放租约前必须确认或取消剩余保护单；未知订单保留租约。

重启后，活动运行变为 `needs_attention`；它们不恢复新入场或重放订单。打开 **Previous executions → Reconcile exchange state** 恢复对账和保护监控。交易所侧已有的 stop/target 单独立于进程继续。中断/重启可能延迟新成交的保护：继续前直接在交易所验证持仓和订单。对未解决订单没有自动账户解锁。

## 框架、图表和插件

有界工具循环读取选定的原生市场、可见图表范围和比较时间范围；它可以提议、修订、绘制或运行只读数据工具。数据来源随草稿捕获。历史和偏好按 NOFX 用户 scoped；瞬时的 provider 推理不保存在 chat JSON 中。

公共 funding/open-interest 源和付费 holder 分析通过数据插件注册表暴露。Holder cost/win-rate 源需要 Claw402 且只适用于其匹配的 Hyperliquid 市场；从不替换为 Binance 或 OKX 数据。没有付费目录端点的利润源仍不可用；没有公共源回退。打开 **Market data and indicators** 为 AI 使用的同一用户注册表启用或禁用单个源，并显式读取选定市场。Funding/OI 指标、cost/liquidation 分布、带标签的 long/short win-rate 热图和 7/30 天利润表由有界 typed 数据渲染。缺失/不完整数据显式显示。没有后台付费数据轮询。切换市场会丢弃待定/陈旧的视觉响应。

站内入场计算器使用有界 Starlark 运行时、测试用例、不可变源哈希和会话 scoped 启用。它们可以输出提议的有限分配；没有网络、shell、密钥或订单 API。常规数学编译器和独立人工批准仍是强制的。

TradingView 运行时源是用户要求的 `tinkle-community/charting_library` 仓库，固定为 Git submodule。生成的运行时资源被忽略。这些资源的分发受适用的 TradingView/library 许可约束；上游库不被修改。

## 验证边界

自动化测试使用本地 HTTP 交易所 fixture 和临时数据库，从不使用有资金的钱包或生产订单提交。测试/构建通过不证明账户有交易权限或真实实盘订单已成功。本集成不得在没有授权、观察到的真实交易时声称此类成功。常规验证不得下真实订单。

## 与 dev 的本地集成

该特性已本地合并到上游 dev `294d0641`，包括其支付授权、gasless 批准、回执验证和模型更新。未知的付费调用结果保留其安全的上游分类，并显示为需要支付对账，从不显示为重发指令。验证不提交真实交易。owner 在检查成功后单独授权直接合并到 main；不创建 PR。

## Builder 和 Broker 路由

AI 和连接账户配置是 NOFX 现有的按用户记录。已批准的计划现在通过共享的 `trader/execution.Trader` 契约调用 NOFX 的交易所 trader。规划桥只转发调用；它不包含交易所 SDK 或签名/提交代码。原 NOFX `PlaceLimitOrder` 入口也调用同一 `SubmitOrder` 实现。Binance 使用通用凭证/客户端工厂（含 NOFX hooks），打开工作区时不改变持仓模式。Hyperliquid 使用现有 trader、钱包授权和 Builder 提交助手。

单限价、加权 ladder 和 TWAP 仍是规划/调度选择：只有已批准的篮子被释放进共享订单 API。批准、持久意图、部分成交保护、取消、账户排除和重启对账仍留在有限控制器中。现有规划运行 JSON 和历史 client ID 仍可读；此重构不把规划运行合并进自动策略决策历史。

现有限价 API 现在保留稳定 client 身份，遵守 maker-only 和 reduce-only 标志，在杠杆错误时 fail closed，并返回真实 Hyperliquid 订单 ID 而非合成时间戳。现有 grid 标签确定性地映射到 128-bit client ID；精确计划 ID 直通。Hyperliquid 状态查询使用原生订单状态并与规划共享状态解码：缺失订单是错误，不是 presumed 成交。状态端点不提供加权平均成交价或佣金；这些字段在成交交易数据提供前保持为零。

Hyperliquid 规划入场和保护单携带现有 NOFX `defaultBuilder` 地址和费用（50 tenths of a basis point = 0.05%）。Binance 入场和保护单使用与 NOFX 自动订单相同的 `x-KzrpZaP9` 前缀。前缀作为常量共享，持久 128-bit ID 的无损 base64url 编码使完整 client ID 保持在 32 字符内。原生路由 ID 在发送前持久化，并复用于查询/取消；历史无标签订单保留其原始查找 ID。

这些字段建立请求的路由，不是已验证的收益。Builder 费用属于配置的 builder，Binance rebate 资格属于注册的 Link/Broker 账户。账户所有权和成功的 rebate 结算在此均未验证。测试未产生真实订单或费用回执。

## 付费数据、语言和请求完成

规划 UI、图表标签、prompt 和模块错误是英语。Unicode 场所 symbol 兼容性用转义的测试 fixture 保留，不翻译资源标识符。现有用户撰写的历史不被重写。

Holder 分析解码器没有公共源 HTTP 回退。其传输由 NOFX 的按用户 Claw402 钱包解析器和现有 Vergex x402 客户端提供。Cost/liquidation 使用 `/api/v1/vergex/cost-liquidation-heatmap`；holder win rate 使用 `/api/v1/vergex/holder-winrate-map`。付费结果和失败按用户、组件和市场缓存五分钟，没有自动应用层重试。Funding 和 open interest 仍是原生公共读取。此次变更中检查的 Claw402 公共目录不发布利润排行榜端点。该组件显式报告不可用，而不是直接调用 Hyperdata 或发明付费路由。

Binance 图表通过 `/api/planning/ai500` 暴露完整返回的 AI500 板，带搜索和快速选择，使用现有 Claw402 数据客户端和 `/api/v1/nofx/ai500/list`。成功和模糊结果按用户隔离并保留五分钟。该窗口内的 UI 刷新不发出另一次付费上游请求。AI500 成员资格不保证 Binance 工具仍上市；打开 symbol 仍验证场所元数据。

规划回合有 180 秒墙钟限制，每个模型回合上限 75 秒。进度保持可见并带 Stop 动作。上下文数据有界，重复的相同工具读取被缓存；持久读取循环以解释结束。流在成功或失败时发出终止事件，包括模型/回合超时。没有终止结果的意外 EOF 是可见错误，从不自动付费重试。自动化 fixture 测试未执行真实付费调用、支付转账或真实交易。

## 公共场所选择和回执兼容性

市场场所选择独立于执行账户选择。Binance USDT 永续图表和 Claw402 AI500 板即使只连接 Hyperliquid 交易账户也可见。公共规划草稿可以使用空执行账户绑定；批准仍禁用，后端在批准或执行前仍要求实际拥有、启用的账户。交易前选择账户并重新生成计划；公共草稿从不静默重绑到账户。

JSON 使用回执接受标准或遗留回执头，并可能在回执内携带其结算金额。缺失辅助金额头不抹去该值；冲突值仍无效。验证可以通过只读 RPC 轮询同一待定交易回执。它从不重签或重发付费请求，仍验证 payer、金额、链、facilitator 和 Permit2 calldata。未知结果携带固定的、脱敏的诊断类别，使 UI 能区分回执/RPC 失败而不暴露 provider payload 或凭证。

### 模型工具能力

规划复用配置的 NOFX 模型客户端和费用钱包。原生 function call 对 DeepSeek 保持启用。拒绝 `tools` 的 Claw402 OpenAI 路由使用请求前选择的显式文本工具协议：schema 作为文本提供，模型返回有界 JSON 信封，Go 在分发前验证每个工具名和参数对象。可用工具只读取市场数据、标注图表和创建风险验证的草稿。批准和订单执行从不作为模型工具。畸形信封或未授权工具名失败且不分发。失败的付费请求从不自动用不同协议或新支付授权重试。

网关 HTTP 400 不是没有发生支付的证明。UI 只保留允许列表的错误分类，从不显示上游响应体。

### 规划进度和入场结构

回合用其现有回合/工具预算做修正，并最多保留五个唯一草稿。部分接受的批次不再阻止该回合内对被拒候选的修正。先前接受的想法独立于名称和解释去重，原始选定草稿只修订一次。风险限制、每子单验证和单独执行批准不变。

事件流发布候选验证开始/结果和每个结构的拒绝原因。模型等待心跳每两秒到达。Activity 面板跟随这些真实事件并测量经过时间；它不模拟模型推理或捏造进度百分比。当用户回滚检查早期步骤时它停止跟随。

选择 TWAP 草稿会在附加到图表的始终可见带中显示每个计划子单数量、公共限价和释放偏移。该带有自己的秒轴：T+0 意味着批准后的执行开始，从不是历史蜡烛时间戳。Ladder 预览显示一起放置的不同价格层级。这些预览不是提交订单，也不暗示释放或成交。

### 自动账户规模

有连接账户时，服务器在规划前和最终订单审查前读取 NOFX 权益、自由保证金和费率。货币预算是派生的，不是输入的：当前权益的 1% 是计划 stop-risk 上限，自由保证金的 95%（在预留估计成本后）设置杠杆名义上限。场所最小值、流动性、子单取整和 stop 风险可以减小规模。这不是使用整个账户的指令，也不是已实现最大损失的保证。

审查显示最终数量、计划损失、杠杆和估计初始保证金。刷新旧草稿创建需要显式审查点击的新哈希；已批准订单从不静默改规模。执行重新检查实际篮子的保证金加成本预留，而不是把整个未用预算与可用余额比较。共享 NOFX Binance/Hyperliquid 适配器在任何入场前设置锁定杠杆。失败的杠杆设置阻止订单。保守的 stop-distance 守卫拒绝在选定杠杆下消耗 80% 初始保证金的计划；它不是场所清算价计算。

### Frontier 和统一账户抵押

导航和工作区命名为 **Frontier**，位于 `/frontier`。现有 `/planning` 链接在应用内重定向，认证 API 路由保持兼容。新地址还避免旧图表资源目录丢弃非标准本地端口的历史缓存重定向。对话和实时活动共享一个滚动区域，composer 保持可达。在事件流开始前被拒绝的请求不积累幽灵 chat 回合。过期草稿留在保存计划披露中，而不是作为可交易候选出现。

共享的 Hyperliquid 执行快照遵循 NOFX 的统一账户策略：Spot USDC 总额是权益，总额减权威 hold 是可用抵押。Core/xyz 抵押视图和未实现 PnL 不重复相加。值保持精确十进制字符串。缺失或畸形预留数据 fail closed；独立账户从不通过此路径花费 Spot 抵押。

### 账户优先的交易工作区

Frontier 现在在图表上方显示选定 NOFX 账户的完整持仓列表：方向、数量、平均成交、mark、未实现 PnL 和杠杆。它复用认证的 `/api/my-traders` 和 `/api/positions`，带精确交易所账户绑定。读取每十秒刷新且不重叠，并在隐藏标签中暂停。读取失败保留显式陈旧值，而不是呈现空账户。初始加载时选择唯一连接账户，除非用户已选择不同市场。

原生 `/api/open-orders` 结果 scoped 到命名图表市场。退出订单显示在持仓旁；原生当前订单读取和持久 Frontier 执行记录分别标签。活动执行跨账户显示，使切换市场不能隐藏未解决交易。

Buy / Long 和 Sell / Short 打开手动 limit/ladder/TWAP ticket，无需模型请求。现有编译器、账户规模、审查、批准和 NOFX 执行路径仍在使用。现有同市场持仓必须在另一独立入场前关闭。市场入场单未由此 ticket 实现；手动 close 动作是市场 close。

每个持仓有关闭审查，带显式最终点击，无输入短语。它复用 NOFX 现有的 `/api/traders/:id/close-position` 操作。匹配的 Frontier 入场先被停止；UI 在关闭前验证其取消，重读持仓，并拒绝审查后增长或改变入场的持仓。账户 Autopilot 运行时它阻止手动 close，并再次检查当前账户绑定。模糊的关闭响应从不自动重复。现有交易所/API 权限检查仍是服务器边界；此 UI 不添加新的订单执行适配器。

数据插件和先前执行被折叠。插件视觉仅在显式打开时挂载。手动入场和关闭路径用 mocked-API 测试覆盖；开发验证从不提交实时订单。

持仓和挂单读取路由从存储的 NOFX 账户解析所有权，无需加载自主 trader。因此未解决的规划租约不能隐藏现有持仓。Binance 检查使用不改变账户 hedge 模式的现有构造函数。Hyperliquid 订单读取使用 `frontendOpenOrders`，带精确 core/xyz 市场，并保留 stop/take-profit 触发价和 reduce-only 方向。这些读取不提交订单。

Frontier 把图表和计划备选放在前面，账户持仓表在其下。存储的执行记录折叠，而需审查状态保持可见。新鲜规划和手动入场 ticket 默认 5x；这不重写已批准计划或改变现有持仓杠杆。

## CI 中的私有图表源

固定的图表库是私有的。前端和镜像工作流用 Actions secret `CHARTING_LIBRARY_SSH_KEY` 获取其精确 Git 修订，一个 scoped 到 `tinkle-community/charting_library` 的专用只读 deploy key。初始应用 checkout 不获取私有 submodule，因此仅 Go 检查不需要该密钥。Checkout 凭证不持久化在工作区。owner 的本地 SSH 私钥不被复用或上传。fork 的 pull request 不接收仓库 secret，且没有 maintainer 授权环境时不能运行许可资源构建；没有公共镜像回退。

## 首次使用和快速市场

Frontier 在配置前保持图表打开。紧凑的两步设置条直接链接到工作区内的 AI 钱包和交易所流程。在没有配置/已充值 Claw402 模型时启动 AI 请求会打开设置并保留想法；完成设置不提交该请求或任何交易。现有 owner 配置的直连 AI provider 不需要 Claw402 存款即可调用模型。付费 AI500/holder 源仍需要其自己的费用钱包路径。

新的认证 GET/POST `/api/planning/setup-wallet` 端点只返回公共钱包详情。创建对当前 owner 显式且幂等。它要求加密存储，不写进程全局凭证或 .env，不收养其他用户的钱包，不导出私钥。余额读取区分未知 RPC 结果和零。存款 QR/地址使用 Base USDC；交易所资金保持独立。Hyperliquid 复用 NOFX 现有的 wallet/Agent/Builder 授权 UI。Binance 复用加密 NOFX API-key 配置，在此限制为主网 Futures。两个流程都不启动 Autopilot 或提交订单。实时权限、费用、余额和风险仍受订单审查和执行预检约束。

AI500 在市场选择器中可见，而不是藏在折叠菜单内。公共 Top volume、Stocks 和 All markets 标签在没有费用钱包或交易账户时工作。Binance 市场来自 USD-M exchangeInfo 和 ticker/24hr，包括活动的 PERPETUAL 和 TRADIFI_PERPETUAL USDT 合约。股票过滤器使用场所股票分类，包括国际股票子类。Hyperliquid 用 perpDexs、perpCategories 和 metaAndAssetCtxs 发现 core 和 builder DEX。排名使用 24h 名义量，不是基础资产数量。原生 builder 前缀保持完整；缺失的 DEX/类别读取报告为部分覆盖。发现缓存持续一分钟并合并请求。不使用付费回退。除当前集成的 core/xyz 执行路径外的 builder 标记为 Chart only；发现不添加订单适配器或绕过抵押/账户验证。

最新 opt-in 公共数据 smoke 检查观察到 745 个 Binance 市场（182 个股票分类合约）和 333 个 Hyperliquid 市场（128 个股票分类合约），无缺失覆盖警告。这些是变化的快照，不是硬编码 universe，也不是交易所账户资格的承诺。

### Frontier 工作区布局

工作区遵循三步：探索市场、比较计划、然后审查交易。交易所、账户和原生 symbol 选择共享一个工具栏。AI500、按量排名的市场和股票合约在紧凑市场条中保持可见。

主图表显示选定计划。右侧助手在对话和计划结果间切换，无需重建图表；新鲜结果自动打开 Plans 视图。Idea starters 只填 composer。它们不调用模型、不扣钱包或提交订单。Generate plans 在使用时填入的想法。模型选择、图表数据插件和高级入场工具是可选展开节。

真实持仓和当前市场交易所订单在工作区下方有单独的全宽账户节，可通过 Positions & orders 到达。历史计划与有效草稿分开折叠，执行历史与账户活动同处。现有账户审查、批准和交易所执行守卫保持原位。响应式布局在窄屏把助手堆在图表下。

现有持仓和活动订单不阻止草稿生成。自动规模使用剩余自由保证金并保留其现有预留和每计划风险上限。从锁定交易启动讨论创建单独草稿上下文；它不修订、撤销或执行旧交易。执行仍拒绝把独立入场与现有同市场暴露混合。持仓感知的 scale-ins、hedging 和 amendments 需要显式执行支持；生成草稿不授予该权限。