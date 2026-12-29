# valo-api-go

VALORANTのデイリーストアを表示するiOSアプリ **VALO APP** のAPIを、Go + MySQL + Docker で作り直したもの。

```bash
git clone https://github.com/CuteCatMovie/valo-api-go.git
cd valo-api-go
cp .env.example .env
make up && make schema && make run
```

`.env.example` には開発用のダミー値が入っている。`cp` するだけで動く。本番の値を使う場合は `.env` を編集する。`.env` は `.gitignore` で除外している。

---

## なぜ作り直したか

VALO APPは既にリリース済みで、App Storeで配信している。そのバックエンドはこの構成だった。

```
API Gateway → Lambda → DynamoDB
認証は Cognito Identity Pool（未認証ID）
```

**動いている。設計としても間違っていない。** ストアは1日1回しか更新されず、アクセスパターンは「このユーザーの今日のストア」の一点読みだけ。キーで引くだけならDynamoDBが最適で、サーバーの運用も要らない。

問題は**自分の側**にあった。

```
常駐プロセスを書いたことがない      Lambdaは呼ばれて終わる
コネクションを管理したことがない    DynamoDBはHTTP API
スキーマを設計したことがない        DynamoDBはスキーマレス
認証を実装したことがない            Cognitoがやっていた
```

サーバーエンジニアを目指すうえで、この4つを経験していないのは弱点だと判断した。**同じ機能を、全部自分で書く構成で作り直す。**

---

## 構成

```
Go 1.27（常駐プロセス）
MySQL 8.4
Docker Compose
外部API: valorant-api.com（スキンのマスタデータ）
```

13テーブル。マスタ側4つとユーザー側9つに分かれている。

---

## 設計判断

| 項目 | 判断 | 理由 |
|---|---|---|
| 主キー | 代理キー(INT)。UUIDはUNIQUE制約 | InnoDBは主キーが全二次インデックスに含まれる。CHAR(36)を主キーにするとインデックスが太る。**一意性はUUID、結合はidで担当を分けた** |
| 正規化の範囲 | ティアは別テーブル。アクセサリの`type`は列のまま | **従属する属性を持つものだけ分割した。** ティアは色とアイコンを持つ。`type`はラベルしか無い |
| 空値の表現 | NULL。空文字は使わない | 元データの`""`は「動画が無い」の意味。RDBではNULLが正しい表現 |
| 削除連動 | 子（levels/chromas）に`ON DELETE CASCADE`。`tier_id`には付けない | レベルとクロマは親が消えたら意味を失う。ティアは独立している |
| エラーの翻訳 | データアクセス層で行う | HTTPハンドラが`sql`パッケージを知らずに済む |
| 重複登録の検出 | UNIQUE制約違反を捕まえる。事前のSELECTはしない | SELECTとINSERTの間に別のリクエストが入ると両方通る |
| DELETEの応答 | 0件でも204 | 冪等にした。ネットワークのリトライで2回届いても壊れない |
| 認証 | サーバー発行のトークンをBearerで照合 | 有効期限と失効は未実装。理由は後述 |

### 全部正規化するのは設計していないのと同じ

テーブルを分けるかどうかの基準を1つに決めた。

```
従属する属性を持つもの  → 別テーブル
ラベルしか無いもの      → 列のまま
```

ティアは `色` と `アイコン` を持っている。DynamoDB版では21ユーザー × 4スキン × 毎日の全レコードに同じ色コードが重複していた。**従属するものがあるから分けた。**

アクセサリの `type` は4種類の文字列だが、typeに従属するデータが無い。**分けてもJOINが1つ増えるだけ。**

---

## 層の分離がこのプロジェクトの主題

ハンドラとデータアクセスを分けた。**その結果、データソースをハードコードからMySQLに差し替えたとき、HTTPハンドラを1行も変えずに済んだ。**

```mermaid
flowchart TB
    CL["iOSアプリ"]
    H["handler.go<br/>HTTPの入出力<br/>404 / 400 / 500 を決める<br/>sql パッケージを知らない"]
    S["skin.go<br/>SQLの実行<br/>sql.ErrNoRows を ErrSkinNotFound に翻訳<br/>HTTP を知らない"]
    DB[("MySQL")]

    CL -->|"GET /skins/1"| H
    H -->|"findSkin(db, 1)"| S
    S -->|"SELECT ... LEFT JOIN tiers"| DB
    DB -.->|"該当0件"| S
    S -.->|"ErrSkinNotFound"| H
    H -.->|"404 Not Found"| CL
```

点線が復路。**3つの言葉を1段ずつ翻訳している。**

```
MySQLは「0件」としか言わない        SQLの言葉
skin.go が「見つからない」に訳す      アプリの言葉
handler.go が「404」に訳す           HTTPの言葉
```

制約違反も同じ経路で訳している。

| DBが返すもの | アプリの言葉 | HTTP |
|---|---|---|
| `sql.ErrNoRows` | `ErrSkinNotFound` | 404 |
| エラー1062 Duplicate entry | `ErrAlreadyWished` | 409 |
| エラー1452 Cannot add child row | `ErrSkinNotFound` | 404 |

**MySQLのエラー番号を知っているのは `wishlist.go` だけ。** ハンドラは `ErrAlreadyWished` しか見ていない。ドライバを差し替えても、直すのは1ファイルで済む。

### アプリ側で存在確認をしていない

「もう登録済みか」「そのスキンは実在するか」をSELECTで調べていない。**INSERTして、失敗の種類で分岐している。**

```go
_, err := db.Exec(`INSERT INTO wishlists (account_id, skin_id) VALUES (?, ?)`, accountID, skinID)

var me *mysql.MySQLError
if errors.As(err, &me) {
    switch me.Number {
    case 1062:
        return ErrAlreadyWished   // UNIQUE (account_id, skin_id)
    case 1452:
        return ErrSkinNotFound    // 外部キー制約
    }
}
```

事前にSELECTする実装も検討したが、**SELECTとINSERTの間に別のリクエストが入ると両方通ってしまう。** 一意性はDBに保証させるのが正しいと判断した。

---

## 認証：Cognitoが何をしていたのかを、自分で書いて初めて理解した

DynamoDB版ではCognito Identity Poolを使っていた。

```
端末がCognitoに問い合わせる        IdentityId と一時認証情報が返る
API Gateway が IAM認可で検証        偽装できない
Lambda が検証済みのIDを受け取る     requestContext から取るだけ
```

**クライアントが「私は○○です」と自称しているのではない。AWSが検証した結果が渡ってきていた。** コードは1行も書いていない。

Goで作り直すと、この検証を誰もやってくれない。3案を比較した。

| 案 | 内容 | 判断 |
|---|---|---|
| A | IdentityIdをヘッダでそのまま受ける | **却下。** IdentityIdは秘密として設計されていない。他人のIDを知っていれば他人のリストを書き換えられる。AWSがやっていた部分を落とすことになる |
| B | サーバーがトークンを発行して照合する | **採用** |
| C | JWT + 有効期限 + リフレッシュ | 却下。署名・期限・リフレッシュ・失効の4つが増え、このプロジェクトの主題であるデータモデリングと層の分離が薄まる |

採用した形。
```
POST /accounts  →  { "accountId": 1, "accessToken": "<64文字のhex>" }
以降             →  Authorization: Bearer <accessToken>
```

```mermaid
sequenceDiagram
    participant C as iOSアプリ
    participant M as withAuth
    participant H as handler.go
    participant D as account.go
    participant DB as MySQL

    Note over C,DB: 初回。アカウント作成
    C->>H: POST /accounts
    H->>D: createAccount(db, riotName)
    D->>D: crypto/rand で32バイト → hex 64文字
    D->>DB: INSERT INTO accounts
    DB-->>D: id
    D-->>H: Account
    H-->>C: 201 accountId と accessToken

    Note over C,DB: 2回目以降。トークンで認証
    C->>M: POST /wishlists<br/>Authorization: Bearer xxx
    M->>M: CutPrefix で "Bearer " を外す
    M->>D: findAccountByToken(db, token)
    D->>DB: SELECT ... WHERE access_token = ?
    alt 一致する行がある
        DB-->>D: id, riot_name
        D-->>M: Account
        M->>H: next(w, r, a)
        H-->>C: 201 Created
    else 無い
        DB-->>D: sql.ErrNoRows
        D-->>M: ErrUnauthorized
        M-->>C: 401 Unauthorized
    end
```


トークンは `crypto/rand` で32バイトを生成してhexにしている。**`math/rand` は使えない。** シードが分かれば次が予測できるため。importを間違えてもコンパイルは通り、動きもする。安全性だけが壊れる。

### 分かっていて切ったもの

```
有効期限がない
失効させる手段がない
トークンのローテーションがない
```

本番運用ならJWTかセッションストアが要る。**今回は個人開発のスコープとして切った。** 認証に時間を使うと主題が薄まると判断した。

---

## クロージャを却下してから採用するまで

同じ道具を一度却下して、後で採用した。

**1回目（却下）。** ハンドラに `*sql.DB` を渡す方法を3案で比較した。

```go
// 却下したクロージャ案
func makeSkinsHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) { ... }
}
```

依存を1つ渡すだけなら、構造体にまとめてメソッドにするほうが素直だと判断した。

```go
// 採用した案
type server struct {
    db *sql.DB
}

func (s *server) skinsHandler(w http.ResponseWriter, r *http.Request) { ... }
```

**2回目（採用）。** 認証が3つのハンドラで重複したとき、同じクロージャが最適だった。

```go
type authedHandler func(w http.ResponseWriter, r *http.Request, a Account)

func (s *server) withAuth(next authedHandler) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        a, err := s.authenticate(r)
        if err != nil { /* 401 または 500 */ return }
        next(w, r, a)
    }
}
```

```
依存を渡すだけ            → 構造体のメソッド
全ハンドラの前に処理を挟む → クロージャ
```

**道具を知っているかではなく、どちらが合う場面かを判断できるかの問題だった。**

---

## エンドポイント

| メソッド | パス | 認証 | 応答 |
|---|---|---|---|
| `GET` | `/health` | — | 200 |
| `GET` | `/skins` | — | 200 + スキン一覧 |
| `GET` | `/skins/{id}` | — | 200 / 404 |
| `POST` | `/accounts` | — | 201 + トークン |
| `GET` | `/wishlists` | 要 | 200 + スキン一覧 |
| `POST` | `/wishlists` | 要 | 201 / 404 / 409 |
| `DELETE` | `/wishlists/skins/{skinId}` | 要 | 204 |

### 中間テーブルをAPIに出していない

`DELETE` が `wishlists.id` ではなく `skin_id` を受け取る。

```
DELETE /wishlists/42           wishlists.id。RESTとしては素直
DELETE /wishlists/skins/123    skin_id。こちらを採用
```

クライアントがやりたいのは「このスキンを外す」。スキン画面には `skin_id` がある。**`wishlists.id` はDBの都合なので、一度も外に出していない。**

`GET /wishlists` が `[]Skin` を返すのも同じ理由。中間テーブルの存在をクライアントに見せない。

---

## 設計してみて見つかった、元データの問題

ほしいものリストには「この2つは同じスキンか」の判定が要る。DynamoDB版の既存データを見て、**スキンのIDが保存されていないことに気づいた。**

```
保存されていたもの   スキン名、価格、画像URL
保存されていないもの スキンのUUID
```

名前をキーにすると壊れる。実データに `\n` と `\r\n` の混在があった。

```
ユーザーが登録: 「サイラックス ヴァンダル」
今日のストア:   「サイラックス ヴァンダル\n」
→ 一致しないので通知が飛ばない
```

UUIDは画像URLの中にしか存在していなかった。URLをパースして取り出す手もあるが、**URLの形式が変わったら壊れる。**

対処として `valorant-api.com` からゲーム内の全スキンをマスタとして取り込むことにした。

```
取り込んだもの
  tiers          5件
  skins          1443件
  skin_levels    2746件
  skin_chromas   2997件
```

**何を作るかが決まって初めて、既存の設計の問題が見えた。** 機能を決めずにスキーマだけ考えていたら気づけなかった。

`tier_id` がNULLのスキンが42件ある。デフォルト武器スキンにはティアが無い。**NULL許可にした判断がここで検証された。** 一覧を取るときに `LEFT JOIN` でなければこの42件が消える。

一方で `wishlists` から `skins` への結合は内部結合にしている。**外部キー制約があるので、登録されている `skin_id` は必ず存在する。** 制約が保証していることは結合でも前提にできる。

---

## イメージサイズ

マルチステージビルドで **10.5MB**（`docker images` の CONTENT SIZE）。

```dockerfile
FROM golang:1.27 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /valo-api

FROM alpine:3
COPY --from=builder /valo-api /valo-api
EXPOSE 8080
CMD ["/valo-api"]
```

**ビルド環境を捨てて成果物だけを `alpine` に移している。** Goの開発環境を含んだままだと数百MBになる。`CGO_ENABLED=0` で静的リンクにしているのでglibcが要らない。

---

## 起動の順番

コンテナが起動していることと、サービスが応答することは別物。

```yaml
healthcheck:
  test: ["CMD-SHELL", "mysqladmin ping -h 127.0.0.1 -u root -p$$MYSQL_ROOT_PASSWORD --silent"]
  interval: 3s
  timeout: 5s
  retries: 20
```

```bash
docker compose up -d --wait
```

`--wait` でhealthcheckの通過を待つ。これが無いと `invalid connection` でGo側が落ちる。

アプリ側も `net.Listen` と `http.Serve` を分けている。

```go
ln, err := net.Listen("tcp", ":8080")
if err != nil {
    log.Fatal(err)
}
log.Printf("listening on %s", ln.Addr())
log.Fatal(http.Serve(ln, nil))
```

`ListenAndServe` だと、ポートが埋まっていても「起動した」とログが出てしまう。**bindが成功してからログを出す。**

---

## 次にやること

```
認証の有効期限と失効（JWTかセッションストア）
カタログ取得を起動時処理から独立したコマンドに分離
通知の送信（ほしいスキンが今日のストアに出たら送る）
テスト
```

カタログの取得は今は起動のたびに走る。1443件のINSERTに5秒かかる。**本来は日次のバッチで十分。**

---

## 関連

- **VALO APP**（App Storeで配信中のiOSアプリ。Flutter）
- `valorant-api.com`（スキンのマスタデータ提供元）