# PNL計算リファクタリング方案 - 最終設計

## 📋 核心的な問題と回答

### 1. **Initial Balance（初期残高）**

**定義：** トレーダー作成時の口座純資産（Total Equity）。すべてのPNL計算の基準となります。

**設定タイミング：**
- ✅ **トレーダー作成時に自動取得** - 取引所APIから現在のTotal Equityを取得
- ✅ **ユーザーが手動で更新可能** - 入金/出金後にフロントエンドから能動的に同期可能

**保存場所：**
- データベース：`traders.initial_balance` フィールド

**計算式：**
```
Initial Balance = Total Wallet Balance + Total Unrealized Profit
                = 現在の口座純資産（作成時のスナップショット）
```

---

### 2. **Equity（口座純資産）**

**定義：** 口座のリアルタイム総価値

**計算式：**
```
Total Equity = Total Wallet Balance + Total Unrealized Profit
```

**データソース：** 取引所APIからリアルタイムで取得

**説明：**
- `Total Wallet Balance`: 口座内の実際のUSDT残高（実現損益を含む）
- `Total Unrealized Profit`: すべてのポジションの未実現損益の合計
- Equityは市場価格の変動とポジションの変化に応じてリアルタイムで変動

---

### 3. **PNL（損益）**

#### 3.1 Total PNL（総損益）

**計算式：**
```
Total PNL = Current Equity - Initial Balance
Total PNL % = (Total PNL / Initial Balance) × 100%
```

**例：**
```
Initial Balance: 10,000 USDT  （作成時）
Current Equity:  11,500 USDT  （リアルタイム）
-----------------------------------
Total PNL:       +1,500 USDT
Total PNL %:     +15%
```

#### 3.2 Unrealized PNL（未実現損益）

**定義：** 現在のすべてのポジションの未実現損益の合計

**ソース：** 取引所APIから直接 `totalUnrealizedProfit` を取得

#### 3.3 個別ポジションのPNL%

**計算式：**
```
Position PNL % = (Unrealized PnL / Margin Used) × 100%
```

ただし：`Margin Used = Position Value / Leverage`

---

## 🎯 最終実装方案

### 核心的な原則

| 原則 | 説明 |
|-----|------|
| ❌ **自動同期を無効化** | システムはInitial Balanceを自動で変更**しない** |
| ✅ **作成時に自動取得** | トレーダー作成時に取引所から実際のequityを取得 |
| ✅ **手動更新を許可** | ユーザーがフロントエンドから能動的に同期可能（入金/出金後） |
| 🔒 **通常更新の保護** | UpdateTraderメソッドはInitial Balanceの変更を**許可しない** |

---

## 🔧 実装の詳細

### 1. トレーダー作成時にInitial Balanceを自動取得

**ファイル：** `api/server.go:handleCreateTrader()`

**ロジック：**
```go
// 取引所の残高を照会
balanceInfo, _ := tempTrader.GetBalance()

// ウォレット残高と未実現損益を抽出
totalWalletBalance := balanceInfo["totalWalletBalance"].(float64)
totalUnrealizedProfit := balanceInfo["totalUnrealizedProfit"].(float64)

// Total EquityをInitial Balanceとして計算
initialEquity := totalWalletBalance + totalUnrealizedProfit

// データベースに保存
trader := &config.TraderRecord{
    InitialBalance: initialEquity,  // 自動設定
    // ... その他のフィールド
}
```

---

### 2. 自動同期メカニズムの無効化

**変更：** `trader/auto_trader.go:autoSyncBalanceIfNeeded()`

**操作：**
- 関数名を `autoSyncBalanceIfNeeded_DEPRECATED()` に変更
- `runCycle()` 内の呼び出しをコメントアウト

**効果：** システムの実行中にInitial Balanceが自動で変更**されない**

---

### 3. UpdateTraderメソッドの保護

**ファイル：** `config/database.go:UpdateTrader()`

**変更：** SQL UPDATE文から `initial_balance` フィールドを削除

**効果：** 通常の設定更新操作でInitial Balanceを変更**できない**

---

### 4. 手動更新APIの提供

**エンドポイント：** `POST /traders/:id`

**実装：** `api/server.go:handleUpdateTrader()`

**用途：** Initial Balanceの基準値を含むトレーダーの更新

**リクエストボディ：**
```json
{
  "initial_balance": 10000.0
}
```

**フロー：**
```
1. ユーザーが新しいinitial_balance値を入力
2. データベースのinitial_balanceフィールドを更新
3. トレーダーをメモリに再読み込み
4. 更新前後の比較情報を返す
```

**特徴：**
- ✅ ユーザーは**任意の値**を入力可能（取引所の現在の残高に限定されない）
- ✅ 入金/出金後の基準リセットに使用可能
- ✅ 手動での統計基準の修正や調整にも使用可能

---

## 📊 データフロー設計

```
┌─────────────────────────────────────────┐
│ 1. トレーダー作成                         │
│    - ユーザーがAIモデル、取引所を設定     │
│    - システムが現在のequityを自動取得     │
│    → initial_balance = Total Equity     │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│ 2. 実行中                                │
│    - システムはinitial_balanceを自動変更しない │
│    - リアルタイム計算：                   │
│      current_equity = API取得            │
│      total_pnl = current - initial      │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│ 3. 入金/出金後                           │
│    - ユーザーが「初期残高を更新」ボタンを押す │
│    - initial_balanceを更新               │
│    - PNL計算が新しい基準で再計算          │
└─────────────────────────────────────────┘
```

---

## 📝 フィールド定義のまとめ

| フィールド | 定義 | 計算方法 | 保存場所 | 更新頻度 |
|-----|------|---------|---------|---------|
| **Initial Balance** | 基準残高 | 作成/手動同期時にequityを取得 | DB: traders.initial_balance | 作成時+手動 |
| **Current Equity** | 現在の純資産 | wallet + unrealized | 保存しない（リアルタイム計算） | リアルタイム |
| **Total PNL** | 総損益 | current_equity - initial_balance | 保存しない（リアルタイム計算） | リアルタイム |
| **Total PNL %** | 損益パーセンテージ | (total_pnl / initial_balance) × 100 | 保存しない（リアルタイム計算） | リアルタイム |

---

## 🎮 ユーザー操作シナリオ

### シナリオ1：新しいトレーダーの作成
```
ユーザー操作：基本設定を入力（残高の入力は不要）
システムの動作：取引所から現在のequityを自動取得し、initial_balanceに設定
結果：initial_balance = 現在の口座純資産
```

### シナリオ2：通常の取引実行
```
ユーザー操作：なし
システムの動作：PNLをリアルタイム計算、initial_balanceは変更しない
結果：PNL = 現在のequity - initial_balance
```

### シナリオ3：入金後の再調整
```
ユーザー操作：入金 → 新しいInitial Balanceを入力（例：10000 + 5000 = 15000）
システムの動作：initial_balanceを15000に更新
結果：PNL統計が新しい基準15000で計算
```

### シナリオ4：出金後の再調整
```
ユーザー操作：出金 → 新しいInitial Balanceを入力（例：10000 - 2000 = 8000）
システムの動作：initial_balanceを8000に更新
結果：PNL統計が新しい基準8000で計算
```

### シナリオ5：統計基準の手動調整
```
ユーザー操作：PNL統計をリセットしたい → 現在の口座純資産を新しい基準として入力
システムの動作：initial_balanceをユーザーが入力した値に更新
結果：PNL統計がリセットされ、新しい基準から計算開始
```

---

## ✅ 利点の分析

1. **安定性**：PNL基準が自動で変化しないため、統計がより信頼できる
2. **柔軟性**：ユーザーが必要な時に能動的に調整可能
3. **正確性**：Initial Balanceは実際のequityに基づくため、手動入力のエラーを回避
4. **制御性**：入金/出金後にユーザーがPNL統計をリセット可能

---

## 🚀 フロントエンドで必要な変更

### 1. トレーダー作成ページ
- ✅ 「初期資金」入力欄を削除
- ✅ 説明を追加：システムが自動的に口座純資産を取得します

### 2. トレーダー詳細ページ
- ✅ 「初期残高を更新」ボタン/フォームを追加
- ✅ ポップアップ/入力欄：ユーザーが新しいInitial Balance値を入力できるようにする
- ✅ ヒントテキスト：
   ```
   現在の初期残高: 10,000 USDT
   新しい初期残高を入力してください（PNL統計の再調整用）
   ```


### 4. ユーザー体験の提案
- 💡 入力欄の横に現在の口座純資産を参考として表示
- 💡 入金/出金後にInitial Balanceの更新が必要かユーザーに促す
- 💡 更新前後の比較情報を表示し、ユーザーに確認させる

---

## 📖 重要なコードの場所

| 機能 | ファイル | 行番号/関数 |
|-----|------|----------|
| 作成時にequityを自動取得 | api/server.go | handleCreateTrader:540-625 |
| 自動同期の無効化 | trader/auto_trader.go | autoSyncBalanceIfNeeded_DEPRECATED:291 |
| UpdateTraderの保護 | config/database.go | UpdateTrader:954-969 |
| 手動同期API | api/server.go | handleSyncBalance:937-1050 |
| 手動同期データベースメソッド | config/database.go | UpdateTraderInitialBalance:977-982 |

---

## 🎯 まとめ

この設計は**安定性**と**柔軟性**のバランスを取っています：
- Initial Balanceはシステムによって自動変更されず、PNL統計の一貫性を確保
- ユーザーが主導権を持ち、入金/出金後に再調整可能
- 作成時に実際のequityを自動取得し、手動入力のエラーを回避
