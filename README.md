# musiclog

音楽との出会いを記録し、後から探せるローカルアプリ。現在は接続確認画面まで実装済み。

## 起動

Go 1.26 以降と Node.js 26、npm を用意し、リポジトリのルートから以下を実行する。Go サーバーは `backend/` を作業ディレクトリとして起動する。

```sh
npm --prefix frontend ci
npm --prefix frontend run build
cd backend
go run ./cmd/musiclog
```

http://127.0.0.1:8080/ を開く。SQLite ファイルは初回起動時に `data/musiclog.db` に作成される。終了は Ctrl+C。

画面の開発時は Go を起動したまま、別端末のリポジトリルートで `npm --prefix frontend run dev` を実行し、Vite が表示する URL を開く。`/api` は Go に転送される。

## 構成

- `backend/cmd/musiclog` で SQLite と HTTP サーバーを起動する。
- `backend/internal/httpapi` で API とビルド済みの画面を配信する。
- Go の処理は `backend/internal/<機能名>`、React の画面と通信処理は `frontend/src/features/<機能名>` にまとめる。ソースと設定は各ディレクトリ直下で最大7ファイルとし、超える前に責務で分ける。

[全ユーザーストーリー](docs/user-stories.md) と [画面モック](docs/ui/README.md) に沿って以下の単位で追加する。

| 機能名 | 担当範囲 |
| --- | --- |
| records | 記録、編集、削除、一覧、再生リンク（S1、S3、S4、S8） |
| metadata | URL からの情報取得と一括補完（S2） |
| search | 期間、アーティスト、タグ、キーワード検索（S5〜S7） |
| imports | Facebook 投稿の取り込み（S9） |
| sharing | SNS への投稿（S10） |
