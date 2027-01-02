# 不需要 Base ETH 的 Claw402 模型付款

**語言：** [English](claw402-gasless-payment.md) | [繁體中文](claw402-gasless-payment.zh-TW.md)

已設定好的**手續費錢包**（fee wallet）會使用原生 x402 `upto` 以 Base 上的 USDC 付款。
這個錢包與 Hyperliquid 交易／代理錢包是分開的。當閘道（gateway）支援標準的
`eip2612GasSponsoring` 擴充時，不需要 ETH 儲值，也不需要使用者出資的授權交易。

用戶端會驗證報價、鏈、USDC 資產、收款方、協調器（facilitator）、單次呼叫上限與
期限。如果 Permit2 授權額度不足，則讀取 USDC permit nonce 並檢查鏈上 domain，
接著簽署一個有上限的 USDC permit 以及獨立的 Permit2 witness。協調器會連同結算
一併提交該 permit。已存在且足夠的授權額度則會跳過額外簽章。不使用無限授權額度、
不降級為 exact price、也不使用自動付費重試。

同一程序中共享同一個手續費錢包的模型呼叫，會透過回應／收據驗證在多個用戶端
執行個體之間序列化。不同的 NOFX 程序請使用不同的手續費錢包。與其他程序／瀏覽器
共用時，可能會與 USDC 的依序 permit nonce 產生競爭；語意不明的付費失败必須先
對帳核實，而不是盲目地重新簽章。用戶端絕不會把「簽章成功」當作「付款成功」。

Claw402 的報價與最終扣款可能包含閘道已揭露的結算服務費，以及 token 用量。
總額仍會在已簽署的上限之內；NOFX 記錄的是經驗證的實際結算，而不是用過時的
token 價格估算重組帳單。請保留足夠的 USDC 以支應報價上限。

### 付款失敗修正（2026-10-14）

- Permit2 nonce 會以协调器 schema 要求的十進位 uint256 字串輸出。
  精確的 EIP-3009 nonce 仍為 bytes32 十六進位。
- 模型付款與資料付款在送出任何授權之前，都會將手續費錢包的 Base USDC 餘額
  與即時報價核對。不會以快取的固定模型價格或 ETH 餘額取代此檢查。
  RPC 錯誤會在提交前就停止。
- AI500 不會在外層為付費請求加重試，即使是扣款後收到格式錯誤的回應也一樣。
  閘道驗證拒絕與不明結算會分開呈現，但兩者都不會被自動重新簽章。
- 自動資料用戶端解析在錢包缺失或無效時會 fail closed（失敗時傾向拒絕）；
  策略引擎使用這個解析器，即使策略設定中仍殘留舊的 NofxOS API key，
  也絕不會默默改連 origin。付費資料現在会在手續費錢包設定缺失時回報錯誤。
  明確構築 `NewClient` 的獨立 API key 整合則維持不變。
- 已部署模型的官方别名會解析到對應端點。未知／更新的模型會被拒絕，
  而不是默默以 GPT-5.6 計費。這並不會在閘道上啟用 Fable 5.1 或 GLM-5.3。

現有的 NOFX 安裝必須升級才能收到這些修正。單靠閘道部署無法更新第三方
二進位檔，也無法替空的手續費錢包儲值。

### 模型相容性更新（2026-10-14）

- 新增了 `gpt-6.1-sol`、`gpt-6-sol` 與 `gpt-6-luna` 的專用對應。
  請先上線對應的 Claw402 閘道路由，再使用這個 NOFX selector。
  如果閘道尚未升級，不會默默替換模型。
- DeepSeek Flash 選項保留 `deepseek-v4-flash` 作為相容的用戶端 ID，
  並顯示為 V4.1 Flash；`deepseek-flash` 也能正確解析。
- Selector 價格已含閘道的加價。它們僅供參考，不是付款報價：
  DeepSeek 顯示離峰價格；GPT 長上下文倍率與每筆請求 $0.0012 的結算費
  則另行揭露。
- 僅以 token 計算的成本估算已含手續費，但不會重組實際收據或 DeepSeek
  的離峰邊界計費。記帳路徑對 Claw402 仍然只記錄經驗證的結算。
- GPT-6 路由目前支援文字決策，不支援 tool-calling 代理迴圈。
  Fable 5.1 與 GLM-5.3 在未經證實的閘道存取／價格下無法選取。

離線測試使用產生／未儲值的金鑰與本地 mock RPC，包括與 web 用戶端相同的
EIP-712 golden vector。實際的零 ETH、已儲值 USDC 錢包偵測（canary）仍需要
其擁有者授權；請將付款方與收款方的餘額變化與經驗證的收據比對。
單元測試通過並不能證明協調器的實際鏈上交易，也無法消除上游／結算失敗的成本。

### HTTPS 付費傳輸更正（2026-10-14）

未簽章的探索（discovery）可能協商出 HTTP/2。複製下來的一次性付費連線在解析
HTTP/1.1 時，不得保留該傳輸層的 `h2` TLS ALPN 通告。付費傳輸現在會將 ALPN
與通訊協排程都固定為 HTTP/1.1，且不改變 TLS 憑證驗證、原始用戶端設定、
proxy/dialer、單次授權限制，或轉遞／重放防護。

迴歸測試會使用同時通告 HTTP/2 與 HTTP/1.1 的真實本地 TLS 伺服器，
涵蓋 GET/POST、JSON/SSE 收據、中斷連線與轉遞。可選的
`NOFX_LIVE_X402_HTTP_TEST=1` 測試只針對公開的 `/health` 端點檢查相同的
傳輸層；它絕不簽章，也不購買請求。

新的不明付款錯誤不會在 UI 中暴露原始傳輸位元組／URL；其型別化的原因
仍可透過 `Unwrap` 取得。歷史紀錄在顯示時才格式化，不會改寫稽核資料庫。
在前一筆付款結果尚未確認之前，Matrix 重試按鈕會被停用。

請不要在未經操作者確認的情況下，只靠重啟實際執行中的交易容器來套用本地執行時更新：
其儲存的設定可能會自動恢復交易。傳輸測試通過並不等於已儲值的結算偵測。

參考資料：
- https://github.com/x402-foundation/x402/blob/main/specs/schemes/upto/scheme_upto_evm.md
- https://github.com/x402-foundation/x402/blob/main/specs/extensions/eip2612_gas_sponsoring.md
