# musiclog

音楽との出会いを記録し、後から探せるローカルアプリ。

## 起動

Go 1.26 以降と Node.js 26、npm を用意し、リポジトリのルートから以下を実行する。Go サーバーは `backend/` を作業ディレクトリとして起動する。

```sh
npm --prefix frontend ci
npm --prefix frontend run build
cd backend
go run ./cmd/musiclog
```

http://musiclog.localhost:8080/ を開く。ブラウザで開けない場合は http://127.0.0.1:8080/ も使える。SQLite ファイルは初回起動時に `data/musiclog.db` に作成される。終了は Ctrl+C。

画面の開発時は Go を起動したまま、別端末のリポジトリルートで `npm --prefix frontend run dev` を実行し、Vite が表示する URL を開く。`/api` は Go に転送される。

## 使い方

Spotify の楽曲を自動補完する場合は、[Spotify Web API の設定](docs/metadata.md#spotify-web-api-の設定)を済ませてから Go サーバーを起動する。

- URL を入力して Enter を押すと、その時点で保存される。同じ URL でも出会いごとに記録できる。YouTube の動画は oEmbed から動画タイトルとチャンネル名を取得し、曲名とアーティスト名を推定する。推定結果は詳細画面で修正できる。
- 「補完待ち」では空欄をまとめて取得できる。表での修正は欄を離れると保存される。詳しくは[曲名とアーティスト名の補完の仕組み](docs/metadata.md)を参照。
- 推定に自信がない記録は Claude Code に判定させられる。「まとめて取得」が `data/claude-fill/` に依頼ファイルを書き出すので、Claude Code で `/claude-fill <依頼ファイル>` を実行し、結果を補完待ちの画面で確認して反映する。保存済みの記録は `backend/` で `go run ./cmd/musiclog claude-fill export` を実行して書き出す。CLI は `claude-fill status`、`claude-fill apply [-dry-run] <バッチ>` もある。詳しくは[Claude Code で補完](docs/metadata.md#claude-code-で補完)を参照。
- `/` で検索欄に移動し、↑↓ と Enter でタグかキーワードを選ぶ。複数タグはすべてを含む記録に絞る。期間は月のドラッグや年表の日付指定で変更できる。アーティスト別の曲数は曲名を正規化して集計し、曲名が空なら URL を使う。
- Facebook の投稿は JSON 形式で書き出す。投稿 JSON またはそれを含む ZIP を選ぶと、ローカルで投稿文と添付リンクから YouTube、Spotify、Apple Music などのリンクを抽出する。ファイルは 256 MiB まで、展開後の投稿 JSON は合計 64 MiB まで。大きい場合は投稿 JSON を個別に選ぶ。同一日・同一 URL は重複として除く。以前の投稿も選ぶには最新の取り込み済み投稿による絞り込みを外す。
- 共有時は投稿文をコピーし、Facebook の画面で貼り付けてから自分で投稿する。

## Facebook 取り込みの検証

通常の `go test ./...` は架空の投稿で検証する。手元の書き出しファイルでも確認する場合は、`backend/` で環境変数 `MUSICLOG_FACEBOOK_EXPORT` に ZIP または JSON のパスを設定し、次を実行する。

```sh
go test -count=1 -v -run TestLocalFacebookExport ./internal/httpapi
```

候補が1件以上あるファイルを対象に、プレビュー、全件保存、重複拒否、保存した URL・投稿日時・メモの一致を確認する。テストにはメモリ上の SQLite を使い、投稿内容は出力しない。

## 構成

- `backend/cmd/musiclog` で SQLite と HTTP サーバーを起動する。
- `backend/internal/httpapi` で API とビルド済みの画面を配信する。
- Go の処理は `backend/internal/<機能名>`、React の画面と通信処理は `frontend/src/features/<機能名>` にまとめる。ソースと設定は各ディレクトリ直下で最大7ファイルとし、超える前に責務で分ける。

[全ユーザーストーリー](docs/user-stories.md) と [画面モック](docs/ui/README.md) に沿って実装。検索は全記録を読み込み、ブラウザ上で正規化して部分一致を判定する。1〜2文字の日本語も対象になる。

| 機能名 | 担当範囲 |
| --- | --- |
| records | 記録、編集、削除、一覧、再生リンク（S1、S3、S4、S8） |
| metadata | URL からの情報取得と一括補完（S2）。Claude Code との連携は `backend/internal/claudefill` |
| search | 期間、アーティスト、タグ、キーワード検索（S5〜S7） |
| imports | Facebook 投稿の取り込み（S9） |
| records 内の Share | SNS への投稿（S10） |
