# DDD + Clean Architecture + Event Sourcing Sample (Golang)

銀行口座管理システムを題材にした、DDD（ドメイン駆動設計）、クリーンアーキテクチャ、Event Sourcingのサンプル実装です。

## アーキテクチャの特徴

### 1. ドメイン駆動設計 (DDD)

- **境界づけられたコンテキスト**: Account境界コンテキストとして実装
- **集約ルート**: `Account` が集約ルートとして、口座の整合性を保証
- **値オブジェクト**: `Money` が不変の値オブジェクトとして実装
- **ドメインイベント**: ビジネス上重要な出来事をイベントとして記録

### 2. クリーンアーキテクチャ

依存関係が外側から内側へ一方向に流れる構造:

```
Presentation Layer (HTTP Handler)
        ↓
Application Layer (Use Cases / Command Handler)
        ↓
Domain Layer (Entities, Value Objects, Domain Events)
        ↑
Infrastructure Layer (Database, Event Store)
```

- **Domain Layer**: ビジネスロジックのみを含み、外部依存なし
- **Application Layer**: ユースケースの実装（コマンドハンドラ）
- **Infrastructure Layer**: 技術的な実装詳細（PostgreSQL等）
- **Presentation Layer**: HTTPインターフェース

### 3. Event Sourcing

- 状態の変更をイベントとして保存
- 集約の現在状態は、過去のイベントをリプレイして再構築
- イベントストアとリードモデルの分離（CQRS）

### 4. CQRS (Command Query Responsibility Segregation)

- **コマンド側**: Event Store から集約を再構築して更新
- **クエリ側**: 最適化されたリードモデル（`account_read_model`）から読み取り

## プロジェクト構成

```
.
├── cmd/
│   └── api/
│       └── main.go                    # エントリーポイント、DI設定
├── account/                           # Account境界コンテキスト
│   ├── domain/                        # ドメイン層
│   │   ├── account.go                 # 集約ルート
│   │   ├── events.go                  # ドメインイベント
│   │   └── repository.go              # リポジトリインターフェース
│   ├── application/                   # アプリケーション層
│   │   ├── command.go                 # コマンド定義
│   │   ├── command_handler.go         # コマンドハンドラ
│   │   ├── query.go                   # クエリDTO
│   │   └── query_service.go           # クエリサービスインターフェース
│   ├── infrastructure/                # インフラ層
│   │   ├── event_serializer.go        # イベントシリアライザ
│   │   ├── postgres_eventstore.go     # Event Store実装
│   │   ├── account_repository.go      # リポジトリ実装
│   │   ├── postgres_query_service.go  # クエリサービス実装
│   │   └── event_projector.go         # イベント投影（リードモデル更新）
│   └── presentation/                  # プレゼンテーション層
│       └── http_handler.go            # HTTPハンドラ
├── shared/                            # 共通カーネル
│   ├── domain/                        # 共通ドメイン
│   │   ├── event.go                   # ドメインイベント基底
│   │   ├── aggregate.go               # 集約ルート基底
│   │   └── value_object.go            # 共通値オブジェクト
│   └── infrastructure/                # 共通インフラ
│       └── eventstore.go              # Event Storeインターフェース
├── migrations/
│   └── 001_create_tables.sql          # DBマイグレーション
├── go.mod
├── go.sum
└── README.md
```

## データベーススキーマ

### events テーブル (Event Store)

```sql
CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    event_id VARCHAR(255) NOT NULL UNIQUE,
    aggregate_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    event_data JSONB NOT NULL,
    version INTEGER NOT NULL,
    occurred_at TIMESTAMP NOT NULL,
    CONSTRAINT unique_aggregate_version UNIQUE (aggregate_id, version)
);
```

### account_read_model テーブル (Read Model)

```sql
CREATE TABLE account_read_model (
    account_id VARCHAR(255) PRIMARY KEY,
    owner_name VARCHAR(255) NOT NULL,
    balance BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL,
    status VARCHAR(50) NOT NULL
);
```

## セットアップ

### 前提条件

- Go 1.21 以降
- PostgreSQL 13 以降

### 1. データベースのセットアップ

```bash
# PostgreSQLデータベースを作成
createdb bankdb

# マイグレーションを実行
psql -d bankdb -f migrations/001_create_tables.sql
```

### 2. 環境変数の設定

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=bankdb
export PORT=8080
```

### 3. アプリケーションの起動

```bash
# 依存関係のインストール
go mod download

# アプリケーションの起動
go run cmd/api/main.go
```

## API エンドポイント

### 口座開設

```bash
POST /accounts
Content-Type: application/json

{
  "owner_name": "山田太郎",
  "initial_amount": 10000,
  "currency": "JPY"
}
```

### 口座情報取得

```bash
GET /accounts/{account_id}
```

### 全口座取得

```bash
GET /accounts
```

### 入金

```bash
POST /accounts/{account_id}/deposit
Content-Type: application/json

{
  "amount": 5000,
  "currency": "JPY"
}
```

### 出金

```bash
POST /accounts/{account_id}/withdraw
Content-Type: application/json

{
  "amount": 3000,
  "currency": "JPY"
}
```

### 口座閉鎖

```bash
POST /accounts/{account_id}/close
```

## 使用例

```bash
# 1. 口座を開設
ACCOUNT_ID=$(curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"owner_name":"山田太郎","initial_amount":10000,"currency":"JPY"}' \
  | jq -r '.account_id')

# 2. 入金
curl -X POST http://localhost:8080/accounts/$ACCOUNT_ID/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount":5000,"currency":"JPY"}'

# 3. 口座情報を確認
curl http://localhost:8080/accounts/$ACCOUNT_ID | jq

# 4. 出金
curl -X POST http://localhost:8080/accounts/$ACCOUNT_ID/withdraw \
  -H "Content-Type: application/json" \
  -d '{"amount":3000,"currency":"JPY"}'

# 5. 残高を確認（12000 JPYになっているはず）
curl http://localhost:8080/accounts/$ACCOUNT_ID | jq
```

## Event Sourcingの動作確認

Event Sourcingでは、集約の現在状態はイベントから再構築されます。

```sql
-- イベントの確認
SELECT
    event_type,
    event_data,
    version,
    occurred_at
FROM events
WHERE aggregate_id = 'YOUR_ACCOUNT_ID'
ORDER BY version;

-- リードモデルの確認
SELECT * FROM account_read_model WHERE account_id = 'YOUR_ACCOUNT_ID';
```

## 主要な設計パターン

### 1. Repository パターン

```go
type AccountRepository interface {
    Save(ctx context.Context, account *Account) error
    FindByID(ctx context.Context, accountID string) (*Account, error)
}
```

ドメイン層でインターフェースを定義し、インフラ層で実装することで、依存関係の逆転を実現。

### 2. Command Handler パターン

```go
func (h *AccountCommandHandler) HandleOpenAccount(ctx context.Context, cmd OpenAccountCommand) (string, error)
```

ユースケースをコマンドとして明示的に表現し、ハンドラで処理。

### 3. Event Sourcing パターン

```go
// イベントを適用して状態を変更
func (a *Account) Apply(event DomainEvent)

// イベントから集約を再構築
func Reconstruct(events []DomainEvent) (*Account, error)
```

### 4. 楽観的ロック

```go
// バージョン番号によるコンフリクト検出
if currentVersion != expectedVersion {
    return errors.New("concurrency conflict: version mismatch")
}
```

## テストの観点

### 1. ドメイン層のテスト

- ビジネスルールの検証
- 集約の不変条件のテスト
- イベント発行のテスト

### 2. アプリケーション層のテスト

- ユースケースのテスト
- モックリポジトリを使用した単体テスト

### 3. インフラ層のテスト

- Event Storeの保存・読み込みテスト
- リードモデルの更新テスト
- 楽観的ロックのテスト

## 今後の拡張案

1. **イベントハンドラの実装**
   - イベントストアからイベントを購読
   - リードモデルを非同期に更新
   - 他の境界コンテキストへのイベント通知

2. **スナップショット機能**
   - イベント数が多い場合のパフォーマンス改善
   - 定期的にスナップショットを保存

3. **他の境界コンテキストの追加**
   - Transaction（取引）境界コンテキスト
   - Customer（顧客）境界コンテキスト

4. **認証・認可**
   - JWT認証の実装
   - ロールベースアクセス制御

5. **監視・ロギング**
   - 構造化ロギング
   - メトリクスの収集
   - 分散トレーシング

## 参考資料

- [Domain-Driven Design (Eric Evans)](https://www.domainlanguage.com/ddd/)
- [Clean Architecture (Robert C. Martin)](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Event Sourcing Pattern](https://martinfowler.com/eaaDev/EventSourcing.html)
- [CQRS Pattern](https://martinfowler.com/bliki/CQRS.html)

## ライセンス

このプロジェクトは学習目的のサンプルコードです。
